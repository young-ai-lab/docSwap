// Package writer 提供文档写入功能。
//
// 负责将文档模型序列化为 XML 格式，并打包成 Word (.docx) 格式的 ZIP 文件。
package writer

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/zhangyang/docSwap/domain"
)

// DocxWriter Word 文档写入器
type DocxWriter struct {
	doc             domain.Document
	files           map[string][]byte
	images          map[string][]byte
	imagePaths      map[string]string  // 图片路径到文件名的映射
	imageRelIDs     map[string]string  // 图片路径到关系 ID 的映射
	headerFiles     []map[domain.HeaderType]string // 页眉文件名
	footerFiles     []map[domain.FooterType]string // 页脚文件名
	headerRelIDs    []map[domain.HeaderType]string // 每个节的页眉关系 ID
	footerRelIDs    []map[domain.FooterType]string // 每个节的页脚关系 ID
	relID           int
	imageID         int
	styleID         int
}

// NewDocxWriter 创建一个新的 Word 文档写入器
func NewDocxWriter(doc domain.Document) *DocxWriter {
	sections := doc.Sections()
	headerRelIDs := make([]map[domain.HeaderType]string, len(sections))
	footerRelIDs := make([]map[domain.FooterType]string, len(sections))
	headerFiles := make([]map[domain.HeaderType]string, len(sections))
	footerFiles := make([]map[domain.FooterType]string, len(sections))
	for i := range sections {
		headerRelIDs[i] = make(map[domain.HeaderType]string)
		footerRelIDs[i] = make(map[domain.FooterType]string)
		headerFiles[i] = make(map[domain.HeaderType]string)
		footerFiles[i] = make(map[domain.FooterType]string)
	}

	return &DocxWriter{
		doc:           doc,
		files:         make(map[string][]byte),
		images:        make(map[string][]byte),
		imagePaths:    make(map[string]string),
		imageRelIDs:   make(map[string]string),
		relID:         1,
		imageID:       1,
		styleID:       1,
		headerRelIDs:  headerRelIDs,
		footerRelIDs:  footerRelIDs,
		headerFiles:   headerFiles,
		footerFiles:   footerFiles,
	}
}

// AddFile 添加文件到文档
func (w *DocxWriter) AddFile(name string, data []byte) {
	w.files[name] = data
}

// AddImage 添加图片到文档
func (w *DocxWriter) AddImage(name string, data []byte) {
	w.images[name] = data
}

// nextRelID 生成下一个关系 ID
func (w *DocxWriter) nextRelID() string {
	id := fmt.Sprintf("rId%d", w.relID)
	w.relID++
	return id
}

// Build 构建文档文件
func (w *DocxWriter) Build() error {
	// 生成必需的文件
	if err := w.buildContentTypes(); err != nil {
		return err
	}
	if err := w.buildRels(); err != nil {
		return err
	}
	if err := w.buildAppProps(); err != nil {
		return err
	}
	if err := w.buildCoreProps(); err != nil {
		return err
	}
	if err := w.buildStyles(); err != nil {
		return err
	}
	if err := w.buildSettings(); err != nil {
		return err
	}
	// 加载所有图片以建立图片映射
	if err := w.loadImages(); err != nil {
		return err
	}
	// buildHeadersFooters 必须在 buildDocumentRels 之前调用，以便生成页眉页脚文件
	if err := w.buildHeadersFooters(); err != nil {
		return err
	}
	// buildDocumentRels 现在可以包含图片和页眉页脚的关系
	if err := w.buildDocumentRels(); err != nil {
		return err
	}
	if err := w.buildDocument(); err != nil {
		return err
	}

	return nil
}

// buildContentTypes 生成内容类型定义
func (w *DocxWriter) buildContentTypes() error {
	ct := ContentTypes{
		Default: []Default{
			{Extension: "rels", ContentType: "application/vnd.openxmlformats-package.relationships+xml"},
			{Extension: "xml", ContentType: "application/xml"},
		},
		Override: []Override{
			{PartName: "/word/document.xml", ContentType: "application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"},
			{PartName: "/word/styles.xml", ContentType: "application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"},
			{PartName: "/docProps/app.xml", ContentType: "application/vnd.openxmlformats-officedocument.extended-properties+xml"},
			{PartName: "/docProps/core.xml", ContentType: "application/vnd.openxmlformats-package.core-properties+xml"},
			{PartName: "/word/settings.xml", ContentType: "application/vnd.openxmlformats-officedocument.wordprocessingml.settings+xml"},
		},
	}

	// 添加图片的内容类型
	for name := range w.images {
		ext := strings.ToLower(filepath.Ext(name))
		var ctType string
		switch ext {
		case ".png":
			ctType = "image/png"
		case ".jpeg", ".jpg":
			ctType = "image/jpeg"
		case ".gif":
			ctType = "image/gif"
		case ".bmp":
			ctType = "image/bmp"
		default:
			ctType = "image/png"
		}
		ct.Override = append(ct.Override, Override{
			PartName:    "/word/media/" + name,
			ContentType: ctType,
		})
	}

	// 添加页眉页脚的内容类型
	for _, sectionHeaders := range w.headerFiles {
		for _, filename := range sectionHeaders {
			if filename != "" {
				ct.Override = append(ct.Override, Override{
					PartName:    "/word/" + filename,
					ContentType: "application/vnd.openxmlformats-officedocument.wordprocessingml.header+xml",
				})
			}
		}
	}

	for _, sectionFooters := range w.footerFiles {
		for _, filename := range sectionFooters {
			if filename != "" {
				ct.Override = append(ct.Override, Override{
					PartName:    "/word/" + filename,
					ContentType: "application/vnd.openxmlformats-officedocument.wordprocessingml.footer+xml",
				})
			}
		}
	}

	data, err := xml.Marshal(ct)
	if err != nil {
		return err
	}
	w.files["[Content_Types].xml"] = data
	return nil
}

// buildRels 生成关系定义
func (w *DocxWriter) buildRels() error {
	rels := Relationships{
		XMLName: xml.Name{Local: "Relationships"},
		Relationships: []Relationship{
			{
				ID:     "rId1",
				Type:   "http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument",
				Target: "word/document.xml",
			},
			{
				ID:     "rId2",
				Type:   "http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties",
				Target: "docProps/core.xml",
			},
			{
				ID:     "rId3",
				Type:   "http://schemas.openxmlformats.org/officeDocument/2006/relationships/extended-properties",
				Target: "docProps/app.xml",
			},
		},
	}

	data, err := xml.Marshal(rels)
	if err != nil {
		return err
	}
	w.files["_rels/.rels"] = data
	return nil
}

// buildAppProps 生成应用属性
func (w *DocxWriter) buildAppProps() error {
	app := AppProps{
		XMLNamespaces: "http://schemas.openxmlformats.org/officeDocument/2006/extended-properties xmlns:vt=\"http://schemas.openxmlformats.org/officeDocument/2006/docPropsVTypes\"",
		Application:   "docSwap",
		AppVersion:    "1.0.0",
	}

	data, err := xml.Marshal(app)
	if err != nil {
		return err
	}
	w.files["docProps/app.xml"] = data
	return nil
}

// buildCoreProps 生成核心属性
func (w *DocxWriter) buildCoreProps() error {
	now := time.Now().Format("2006-01-02T15:04:05Z")
	core := CoreProps{
		Created:   now,
		Modified:  now,
		Title:     w.doc.Title(),
		Author:    w.doc.Author(),
		Subject:   w.doc.Subject(),
		Keywords:  w.doc.Keywords(),
		Comments:  w.doc.Comments(),
	}

	data, err := xml.Marshal(core)
	if err != nil {
		return err
	}
	w.files["docProps/core.xml"] = data
	return nil
}

// buildDocument 生成主文档
func (w *DocxWriter) buildDocument() error {
	document := WDocument{
		XMLName:  xml.Name{Local: "w:document"},
		Body:     WBody{},
		XmlnsW:   "http://schemas.openxmlformats.org/wordprocessingml/2006/main",
		XmlnsWp:  "http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing",
		XmlnsA:   "http://schemas.openxmlformats.org/drawingml/2006/main",
		XmlnsPic: "http://schemas.openxmlformats.org/drawingml/2006/picture",
		XmlnsR:   "http://schemas.openxmlformats.org/officeDocument/2006/relationships",
	}

	// 添加段落
	for _, para := range w.doc.Paragraphs() {
		wpara := w.convertParagraph(para)
		document.Body.Paragraphs = append(document.Body.Paragraphs, wpara)
	}

	// 添加表格
	for _, table := range w.doc.Tables() {
		wtbl := w.convertTable(table)
		document.Body.Tables = append(document.Body.Tables, wtbl)
	}

	// 添加节属性（使用第一个节，如果有的话）
	sections := w.doc.Sections()
	if len(sections) > 0 {
		section := sections[0]
		wsect := w.convertSection(section, 0)
		document.Body.Section = wsect
	} else {
		document.Body.Section = WSection{}
	}

	// 生成编号定义（如果有）
	if len(w.doc.Numberings()) > 0 {
		if err := w.buildNumbering(); err != nil {
			return err
		}
	}

	data, err := xml.Marshal(document)
	if err != nil {
		return err
	}
	w.files["word/document.xml"] = data
	return nil
}

// convertImage 转换图片为 WRun
func (w *DocxWriter) convertImage(img domain.Image) WRun {
	// 获取图片路径
	path := img.Path()

	// 检查图片是否已加载
	if _, exists := w.images[path]; !exists {
		// 图片应该在 loadImages() 中已经加载
		// 如果这里没有找到，返回错误信息
		return WRun{Text: fmt.Sprintf("[Image not found: %s]", path)}
	}

	// 获取图片尺寸（默认为 2x2 英寸）
	width, widthUnit := img.Width()
	height, heightUnit := img.Height()

	// 转换为 EMU (English Metric Units, 1 inch = 914400 EMU)
	var cx, cy int

	// 处理宽度
	if width > 0 {
		if widthUnit == "in" {
			cx = int(width * 914400)
		} else if widthUnit == "cm" {
			cx = int(width * 360000)
		} else if widthUnit == "px" {
			cx = int(width * 9525)
		} else {
			cx = int(2 * 914400) // 默认 2 英寸
		}
	} else {
		cx = int(2 * 914400) // 默认 2 英寸
	}

	// 处理高度
	if height > 0 {
		if heightUnit == "in" {
			cy = int(height * 914400)
		} else if heightUnit == "cm" {
			cy = int(height * 360000)
		} else if heightUnit == "px" {
			cy = int(height * 9525)
		} else {
			cy = int(2 * 914400) // 默认 2 英寸
		}
	} else {
		cy = int(2 * 914400) // 默认 2 英寸
	}

	// 获取关系 ID（已在 buildDocumentRels 中生成）
	relID := w.imageRelIDs[path]

	// 创建图片 run
	wrun := WRun{}
	wrun.Drawing = &WDrawing{
		Inline: &WInline{
			Extent: WExtent{
				CX: fmt.Sprintf("%d", cx),
				CY: fmt.Sprintf("%d", cy),
			},
			EffectExtent: WEffectExtent{
				L: "0",
				T: "0",
				R: "0",
				B: "0",
			},
			DocPr: WDocPr{
				ID:   w.imageID,
				Name: fmt.Sprintf("Picture %d", w.imageID),
			},
			Graphic: WGraphic{
				GraphicData: WGraphicData{
					URI: "http://schemas.openxmlformats.org/drawingml/2006/picture",
					Pic: WPic{
						BlipFill: WBlipFill{
							Blip: WBlip{
								Embed: relID,
							},
						},
						SpPr: WSpPr{
							Xfrm: WXfrm{
								Ext: WExt{
									CX: fmt.Sprintf("%d", cx),
									CY: fmt.Sprintf("%d", cy),
								},
							},
						},
					},
				},
			},
		},
	}

	w.imageID++

	return wrun
}

// convertSection 转换节
func (w *DocxWriter) convertSection(section domain.Section, sectionIdx int) WSection {
	wsect := WSection{}

	// 转换页面大小（单位：缇，1 英寸 = 1440 缇）
	pageSize := section.PageSize()
	wsect.PageSize = &WPageSize{
		Width:  fmt.Sprintf("%d", int(pageSize.Width*1440)),
		Height: fmt.Sprintf("%d", int(pageSize.Height*1440)),
	}

	// 转换页边距（单位：缇）
	margins := section.Margins()
	wsect.PageMargins = &WPageMargins{
		Top:    fmt.Sprintf("%d", int(margins.Top*1440)),
		Bottom: fmt.Sprintf("%d", int(margins.Bottom*1440)),
		Left:   fmt.Sprintf("%d", int(margins.Left*1440)),
		Right:  fmt.Sprintf("%d", int(margins.Right*1440)),
	}

	// 添加页眉引用
	if sectionIdx < len(w.headerRelIDs) {
		headerTypes := []struct {
			typ   domain.HeaderType
			name  string
		}{
			{domain.HeaderDefault, "default"},
			{domain.HeaderEven, "even"},
			{domain.HeaderFirst, "first"},
		}

		for _, ht := range headerTypes {
			if relID, exists := w.headerRelIDs[sectionIdx][ht.typ]; exists {
				wsect.Headers = append(wsect.Headers, WHeaderReference{
					Type: ht.name,
					ID:   relID,
				})
			}
		}
	}

	// 添加页脚引用
	if sectionIdx < len(w.footerRelIDs) {
		footerTypes := []struct {
			typ   domain.FooterType
			name  string
		}{
			{domain.FooterDefault, "default"},
			{domain.FooterEven, "even"},
			{domain.FooterFirst, "first"},
		}

		for _, ft := range footerTypes {
			if relID, exists := w.footerRelIDs[sectionIdx][ft.typ]; exists {
				wsect.Footers = append(wsect.Footers, WFooterReference{
					Type: ft.name,
					ID:   relID,
				})
			}
		}
	}

	return wsect
}

// convertParagraph 转换段落
func (w *DocxWriter) convertParagraph(para domain.Paragraph) WParagraph {
	wpara := WParagraph{
		Runs: []WRun{},
	}

	for _, run := range para.Runs() {
		wrun := WRun{
			Text: run.Text(),
		}

		// 提取样式属性
		props := &WRunProperties{}
		hasStyle := false

		// 粗体
		if run.IsBold() {
			props.Bold = &WOnOff{Val: "true"}
			hasStyle = true
		}

		// 斜体
		if run.IsItalic() {
			props.Italic = &WOnOff{Val: "true"}
			hasStyle = true
		}

		// 字体大小
		fontSize := run.FontSize()
		if fontSize > 0 {
			props.FontSize = &WFontSize{Val: fmt.Sprintf("%.0f", fontSize*2)}
			hasStyle = true
		}

		// 字体名称
		fontName := run.Font()
		if fontName != "" {
			props.FontFamily = &WFontFamily{ASCII: fontName}
			hasStyle = true
		}

		// 颜色
		color := run.Color()
		if color != 0 {
			props.Color = &WColor{Val: fmt.Sprintf("%06X", color)}
			hasStyle = true
		}

		// 如果有样式属性，添加到运行
		if hasStyle {
			wrun.Properties = props
		}

		// 处理字段
		for _, field := range run.Fields() {
			wrun.Field = &WField{
				Instr: field.Code(),
			}
		}

		wpara.Runs = append(wpara.Runs, wrun)
	}

	// 设置段落编号引用（如果有）
 numbering := para.Numbering()
	if numbering.ID > 0 {
		wpara.Properties = &WParagraphProperties{
			Numbering: &WNumbering{
				ID:    fmt.Sprintf("%d", numbering.ID),
				Level: numbering.Level,
			},
		}
	}

	// 处理图片
	for _, img := range para.Images() {
		wrun := w.convertImage(img)
		wpara.Runs = append(wpara.Runs, wrun)
	}

	// 处理分页符
	for _, breakType := range para.Breaks() {
		wrun := WRun{
			Break: &WBreak{
				Type: string(breakType),
			},
		}
		wpara.Runs = append(wpara.Runs, wrun)
	}

	return wpara
}

// convertTable 转换表格
func (w *DocxWriter) convertTable(table domain.Table) WTable {
	wtbl := WTable{
		Rows: []WRow{},
	}

	// 设置表格属性
	props := &WTableProperties{}

	// 设置表格宽度
	width := table.Width()
	if width > 0 {
		// Word 宽度单位是缇（twips），1英寸 = 1440缇
		// 这里简化处理，假设传入的是百分比
		props.Width = fmt.Sprintf("%.0f", width*50) // 转换为百分比宽度
		props.Width += "%"
	} else {
		props.Width = "0" // 自动宽度
		props.Width += "auto"
	}

	// 设置表格样式
	props.Style = string(table.Style())

	// 设置默认边框
	props.Borders = &WTableBorders{
		Top:    &WBorder{Val: "single", Sz: "4", Color: "000000"},
		Left:   &WBorder{Val: "single", Sz: "4", Color: "000000"},
		Bottom: &WBorder{Val: "single", Sz: "4", Color: "000000"},
		Right:  &WBorder{Val: "single", Sz: "4", Color: "000000"},
		InsideH: &WBorder{Val: "single", Sz: "4", Color: "000000"},
		InsideV: &WBorder{Val: "single", Sz: "4", Color: "000000"},
	}

	wtbl.Properties = props

	// 转换行
	for _, row := range table.Rows() {
		wrow := w.convertRow(row)
		wtbl.Rows = append(wtbl.Rows, wrow)
	}

	return wtbl
}

// convertRow 转换表格行
func (w *DocxWriter) convertRow(row domain.Row) WRow {
	wrow := WRow{
		Cells: []WCell{},
	}

	// 设置行属性
	height := row.Height()
	if height > 0 {
		// Word 行高单位是缇（twips），1磅 = 20缇
		props := &WRowProperties{
			Height: fmt.Sprintf("%.0f", height*20),
		}
		wrow.Properties = props
	}

	// 转换单元格
	for _, cell := range row.Cells() {
		wcell := w.convertCell(cell)
		wrow.Cells = append(wrow.Cells, wcell)
	}

	return wrow
}

// convertCell 转换单元格
func (w *DocxWriter) convertCell(cell domain.Cell) WCell {
	wcell := WCell{
		Paragraphs: []WParagraph{},
	}

	// 检查是否是水平合并的单元格（被合并的单元格不需要输出内容）
	if cell.IsMerged() {
		// 被水平合并的单元格，设置为空单元格（Word 会忽略它）
		return wcell
	}

	// 设置单元格属性
	props := &WCellProperties{}

	// 设置宽度
	width := cell.Width()
	if width > 0 {
		props.Width = fmt.Sprintf("%.0f", width*50) // 转换为宽度
	} else {
		props.Width = "0" // 自动宽度
	}

	// 设置垂直对齐
	vAlign := cell.VerticalAlignment()
	switch vAlign {
	case domain.VerticalAlignmentTop:
		props.VerticalAlignment = "top"
	case domain.VerticalAlignmentCenter:
		props.VerticalAlignment = "center"
	case domain.VerticalAlignmentBottom:
		props.VerticalAlignment = "bottom"
	}

	// 处理列跨度（水平合并）
	if cell.ColSpan() > 1 {
		props.GridSpan = fmt.Sprintf("%d", cell.ColSpan())
	}

	// 处理垂直合并
	vMerge := cell.GetVerticalMerge()
	if vMerge != "" {
		props.VMerge = vMerge // "restart" 或 "continue"
	}

	// 如果有属性，添加到单元格
	if props.Width != "0" || props.VerticalAlignment != "" || props.GridSpan != "" || props.VMerge != "" {
		wcell.Properties = props
	}

	// 转换单元格中的段落
	for _, para := range cell.Paragraphs() {
		wpara := w.convertParagraph(para)
		wcell.Paragraphs = append(wcell.Paragraphs, wpara)
	}

	return wcell
}

// buildStyles 生成样式定义
func (w *DocxWriter) buildStyles() error {
	styles := WStyles{
		DocDefaults: &WDocDefaults{
			RunDefaults: &WRunDefaults{
				Properties: &WRunProperties{},
			},
		},
		Styles: []WStyle{},
	}

	data, err := xml.Marshal(styles)
	if err != nil {
		return err
	}
	w.files["word/styles.xml"] = data
	return nil
}

// buildSettings 生成设置
func (w *DocxWriter) buildSettings() error {
	settings := WSettings{}
	data, err := xml.Marshal(settings)
	if err != nil {
		return err
	}
	w.files["word/settings.xml"] = data
	return nil
}

// loadImages 扫描文档并加载所有图片
func (w *DocxWriter) loadImages() error {
	// 扫描所有段落中的图片
	for _, para := range w.doc.Paragraphs() {
		images := para.Images()
		for _, img := range images {
			path := img.Path()
			// 如果图片还没有加载
			if _, exists := w.images[path]; !exists {
				// 读取图片文件
				data, err := os.ReadFile(path)
				if err != nil {
					return fmt.Errorf("failed to read image %s: %w", path, err)
				}

				// 添加到 maps
				imageName := filepath.Base(path)
				w.images[path] = data
				w.imagePaths[path] = imageName
			}
		}
	}

	// TODO: 扫描表格中的图片
	return nil
}

// buildHeadersFooters 生成页眉页脚
func (w *DocxWriter) buildHeadersFooters() error {
	sections := w.doc.Sections()
	if len(sections) == 0 {
		return nil
	}

	headerIndex := 1
	footerIndex := 1

	// 遍历所有节
	for sectionIdx, section := range sections {
		// 处理页眉
		headers := map[domain.HeaderType]domain.Header{
			domain.HeaderDefault: nil,
			domain.HeaderEven:    nil,
			domain.HeaderFirst:   nil,
		}

		// 获取各种类型的页眉
		for headerType := range headers {
			if header, err := section.Header(headerType); err == nil && !header.IsEmpty() {
				headers[headerType] = header
			}
		}

		// 为非空页眉生成 XML 文件
		for headerType, header := range headers {
			if header == nil || header.IsEmpty() {
				continue
			}

			// 生成页眉 XML
			hdrFtr := WHdrFtr{
				XMLName: xml.Name{Local: "w:hdr"},
			}

			// 转换段落
			for _, para := range header.Paragraphs() {
				wpara := w.convertParagraph(para)
				hdrFtr.Paragraphs = append(hdrFtr.Paragraphs, wpara)
			}

			data, err := xml.Marshal(hdrFtr)
			if err != nil {
				return fmt.Errorf("failed to marshal header: %w", err)
			}

			// Add namespace declaration
			dataStr := string(data)
			dataStr = strings.Replace(dataStr, `<w:hdr>`, `<w:hdr xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">`, 1)

			filename := fmt.Sprintf("header%d.xml", headerIndex)
			w.files["word/"+filename] = []byte(dataStr)

			// 存储文件名
			if sectionIdx < len(w.headerFiles) {
				w.headerFiles[sectionIdx][headerType] = filename
			}
			headerIndex++
		}

		// 处理页脚
		footers := map[domain.FooterType]domain.Footer{
			domain.FooterDefault: nil,
			domain.FooterEven:    nil,
			domain.FooterFirst:   nil,
		}

		// 获取各种类型的页脚
		for footerType := range footers {
			if footer, err := section.Footer(footerType); err == nil && !footer.IsEmpty() {
				footers[footerType] = footer
			}
		}

		// 为非空页脚生成 XML 文件
		for footerType, footer := range footers {
			if footer == nil || footer.IsEmpty() {
				continue
			}

			// 生成页脚 XML
			hdrFtr := WHdrFtr{
				XMLName: xml.Name{Local: "w:ftr"},
			}

			// 转换段落
			for _, para := range footer.Paragraphs() {
				wpara := w.convertParagraph(para)
				hdrFtr.Paragraphs = append(hdrFtr.Paragraphs, wpara)
			}

			data, err := xml.Marshal(hdrFtr)
			if err != nil {
				return fmt.Errorf("failed to marshal footer: %w", err)
			}

			// Add namespace declaration
			dataStr := string(data)
			dataStr = strings.Replace(dataStr, `<w:ftr>`, `<w:ftr xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">`, 1)

			filename := fmt.Sprintf("footer%d.xml", footerIndex)
			w.files["word/"+filename] = []byte(dataStr)

			// 存储文件名
			if sectionIdx < len(w.footerFiles) {
				w.footerFiles[sectionIdx][footerType] = filename
			}
			footerIndex++
		}
	}

	return nil
}

// addHeaderRelationship 添加页眉关系
func (w *DocxWriter) addHeaderRelationship(sectionIdx int, headerType domain.HeaderType, filename string, relID string) {
	if sectionIdx < len(w.headerRelIDs) {
		w.headerRelIDs[sectionIdx][headerType] = relID
	}
}

// addFooterRelationship 添加页脚关系
func (w *DocxWriter) addFooterRelationship(sectionIdx int, footerType domain.FooterType, filename string, relID string) {
	if sectionIdx < len(w.footerRelIDs) {
		w.footerRelIDs[sectionIdx][footerType] = relID
	}
}

// buildNumbering 生成编号定义
func (w *DocxWriter) buildNumbering() error {
	nums := w.doc.Numberings()
	if len(nums) == 0 {
		return nil
	}

	// 创建编号定义
	numDef := &WNumberingDef{
		XMLName:   xml.Name{Local: "w:numbering"},
		Abstracts: []WNumberingAbstract{},
		Instances:  []WNumberingInstance{},
	}

	// 为每个编号定义创建抽象和实例
	for _, num := range nums {
		abstractNumID := fmt.Sprintf("%d", num.ID())

		// 创建编号级别
		levels := make([]WNumberingLevel, 0)
		for _, lvl := range num.Levels() {
			wlvl := WNumberingLevel{
				ILvl:  lvl.Level(),
				Start: fmt.Sprintf("%d", lvl.Start()),
				Format: &WNumberingLevelFormat{
					Val: convertNumberingTypeToFormat(num.Type(), lvl.Format()),
				},
				Lvl: &WLevelJc{
					Val: "left",
				},
			}
			levels = append(levels, wlvl)
		}

		// 如果没有级别，创建默认的第0级
		if len(levels) == 0 {
			wlvl := WNumberingLevel{
				ILvl:  0,
				Start: "1",
				Format: &WNumberingLevelFormat{
					Val: convertNumberingTypeToFormat(num.Type(), "%1."),
				},
				Lvl: &WLevelJc{
					Val: "left",
				},
			}
			levels = append(levels, wlvl)
		}

		abstract := WNumberingAbstract{
			ID:     abstractNumID,
			Levels: levels,
		}
		numDef.Abstracts = append(numDef.Abstracts, abstract)

		// 创建编号实例
		instance := WNumberingInstance{
			ID:         abstractNumID,
			AbstractID: abstractNumID,
		}
		numDef.Instances = append(numDef.Instances, instance)
	}

	data, err := xml.Marshal(numDef)
	if err != nil {
		return err
	}
	w.files["word/numbering.xml"] = data
	return nil
}

// convertNumberingTypeToFormat 转换编号类型到 Word 格式字符串
func convertNumberingTypeToFormat(typ domain.NumberingType, customFormat string) string {
	// 根据类型返回默认格式（Word Open XML 格式）
	switch typ {
	case domain.NumberingTypeDecimal:
		return "decimal"
	case domain.NumberingTypeLowerRoman:
		return "lowerRoman"
	case domain.NumberingTypeUpperRoman:
		return "upperRoman"
	case domain.NumberingTypeLowerLetter:
		return "lowerLetter"
	case domain.NumberingTypeUpperLetter:
		return "upperLetter"
	case domain.NumberingTypeBullet:
		return "bullet"
	default:
		return "decimal"
	}
}

// buildDocumentRels 生成文档关系
func (w *DocxWriter) buildDocumentRels() error {
	rels := Relationships{
		XMLName: xml.Name{Local: "Relationships"},
		Relationships: []Relationship{
			{
				ID:     w.nextRelID(),
				Type:   "http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles",
				Target: "styles.xml",
			},
			{
				ID:     w.nextRelID(),
				Type:   "http://schemas.openxmlformats.org/officeDocument/2006/relationships/settings",
				Target: "settings.xml",
			},
		},
	}

	// 添加编号关系（如果有编号定义）
	if len(w.doc.Numberings()) > 0 {
		rels.Relationships = append(rels.Relationships, Relationship{
			ID:     w.nextRelID(),
			Type:   "http://schemas.openxmlformats.org/officeDocument/2006/relationships/numbering",
			Target: "numbering.xml",
		})
	}

	// 添加图片关系（使用路径顺序以保持一致性）
	for path := range w.images {
		imageName := w.imagePaths[path]
		relID := w.nextRelID()
		rels.Relationships = append(rels.Relationships, Relationship{
			ID:     relID,
			Type:   "http://schemas.openxmlformats.org/officeDocument/2006/relationships/image",
			Target: "media/" + imageName,
		})
		// 存储映射供后续使用
		w.imageRelIDs[path] = relID
	}

	// 添加页眉关系
	for sectionIdx, sectionHeaders := range w.headerFiles {
		for headerType, filename := range sectionHeaders {
			if filename != "" {
				relID := w.nextRelID()
				rels.Relationships = append(rels.Relationships, Relationship{
					ID:     relID,
					Type:   "http://schemas.openxmlformats.org/officeDocument/2006/relationships/header",
					Target: filename,
				})
				// 存储关系 ID
				if sectionIdx < len(w.headerRelIDs) {
					w.headerRelIDs[sectionIdx][headerType] = relID
				}
			}
		}
	}

	// 添加页脚关系
	for sectionIdx, sectionFooters := range w.footerFiles {
		for footerType, filename := range sectionFooters {
			if filename != "" {
				relID := w.nextRelID()
				rels.Relationships = append(rels.Relationships, Relationship{
					ID:     relID,
					Type:   "http://schemas.openxmlformats.org/officeDocument/2006/relationships/footer",
					Target: filename,
				})
				// 存储关系 ID
				if sectionIdx < len(w.footerRelIDs) {
					w.footerRelIDs[sectionIdx][footerType] = relID
				}
			}
		}
	}

	data, err := xml.Marshal(rels)
	if err != nil {
		return err
	}
	w.files["word/_rels/document.xml.rels"] = data
	return nil
}

// Save 保存文档到指定路径
func (w *DocxWriter) Save(path string) error {
	// 构建文档
	if err := w.Build(); err != nil {
		return err
	}

	// 创建 ZIP 文件
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	zipWriter := zip.NewWriter(file)
	defer zipWriter.Close()

	// 写入所有文件
	for name, data := range w.files {
		if err := w.writeFileToZip(zipWriter, name, data); err != nil {
			return err
		}
	}

	// 写入图片
	for path, data := range w.images {
		imageName := w.imagePaths[path]
		imgPath := filepath.Join("word", "media", imageName)
		if err := w.writeFileToZip(zipWriter, imgPath, data); err != nil {
			return err
		}
	}

	return nil
}

// SaveToWriter 保存到 io.Writer
func (w *DocxWriter) SaveToWriter(writer io.Writer) error {
	// 构建文档
	if err := w.Build(); err != nil {
		return err
	}

	// 创建缓冲区
	buf := &bytes.Buffer{}
	zipWriter := zip.NewWriter(buf)

	// 写入所有文件
	for name, data := range w.files {
		if err := w.writeFileToZip(zipWriter, name, data); err != nil {
			return err
		}
	}

	// 写入图片
	for path, data := range w.images {
		imageName := w.imagePaths[path]
		imgPath := filepath.Join("word", "media", imageName)
		if err := w.writeFileToZip(zipWriter, imgPath, data); err != nil {
			return err
		}
	}

	if err := zipWriter.Close(); err != nil {
		return err
	}

	_, err := writer.Write(buf.Bytes())
	return err
}

// writeFileToZip 写入文件到 ZIP
func (w *DocxWriter) writeFileToZip(zipWriter *zip.Writer, name string, data []byte) error {
	writer, err := zipWriter.Create(name)
	if err != nil {
		return fmt.Errorf("failed to create file %s: %w", name, err)
	}

	_, err = writer.Write(data)
	if err != nil {
		return fmt.Errorf("failed to write file %s: %w", name, err)
	}

	return nil
}

// XML 结构定义

type ContentTypes struct {
	XMLName  xml.Name   `xml:"Types"`
	Default  []Default  `xml:"Default"`
	Override []Override `xml:"Override"`
}

type Default struct {
	Extension   string `xml:"Extension,attr"`
	ContentType string `xml:"ContentType,attr"`
}

type Override struct {
	PartName    string `xml:"PartName,attr"`
	ContentType string `xml:"ContentType,attr"`
}

type Relationships struct {
	XMLName       xml.Name       `xml:"Relationships"`
	Relationships []Relationship `xml:"Relationship"`
}

type Relationship struct {
	ID     string `xml:"Id,attr"`
	Type   string `xml:"Type,attr"`
	Target string `xml:"Target,attr"`
}

type AppProps struct {
	XMLNamespaces string `xml:"-"`
	Application   string `xml:"Application"`
	AppVersion    string `xml:"AppVersion"`
}

type CoreProps struct {
	XMLName  xml.Name `xml:"coreProperties"`
	Created  string   `xml:"dcterms:created"`
	Modified string   `xml:"dcterms:modified"`
	Title    string   `xml:"dc:title"`
	Author   string   `xml:"dc:creator"`
	Subject  string   `xml:"dc:subject"`
	Keywords string   `xml:"cp:keywords"`
	Comments string   `xml:"dc:description"`
}

type WDocument struct {
	XMLName xml.Name `xml:"w:document"`
	Body    WBody    `xml:"w:body"`
	// 命名空间声明
	XmlnsW  string `xml:"xmlns:w,attr"`
	XmlnsWp string `xml:"xmlns:wp,attr"`
	XmlnsA  string `xml:"xmlns:a,attr"`
	XmlnsPic string `xml:"xmlns:pic,attr"`
	XmlnsR  string `xml:"xmlns:r,attr"`
}

type WBody struct {
	Paragraphs []WParagraph `xml:"w:p"`
	Tables     []WTable     `xml:"w:tbl"`
	Section    WSection     `xml:"w:sectPr"`
}

type WParagraph struct {
	Properties *WParagraphProperties `xml:"w:pPr,omitempty"`
	Runs      []WRun     `xml:"w:r"`
}

// WParagraphProperties 段落属性
type WParagraphProperties struct {
	Numbering *WNumbering `xml:"w:numPr,omitempty"`
}

type WRun struct {
	Properties *WRunProperties `xml:"w:rPr,omitempty"`
	Text       string          `xml:"w:t"`
	Break      *WBreak         `xml:"w:br,omitempty"`
	Drawing    *WDrawing       `xml:"w:drawing,omitempty"`
	Field      *WField         `xml:"w:fldSimple,omitempty"`
}

// WBreak 分隔符
type WBreak struct {
	Type string `xml:"w:type,attr,omitempty"`
}

// WField 域（用于页码等动态内容）
type WField struct {
	Instr string `xml:"w:instr,attr"`
}

// WDrawing 图片绘图元素
type WDrawing struct {
	Inline *WInline `xml:"wp:inline"`
}

// WInline 内联图片
type WInline struct {
	Extent      WExtent     `xml:"wp:extent"`
	EffectExtent WEffectExtent `xml:"wp:effectExtent"`
	DocPr       WDocPr      `xml:"wp:docPr"`
	Graphic     WGraphic    `xml:"a:graphic"`
}

// WExtent 图片尺寸
type WExtent struct {
	CX string `xml:"cx,attr"`
	CY string `xml:"cy,attr"`
}

// WEffectExtent 效果范围
type WEffectExtent struct {
	L string `xml:"l,attr"`
	T string `xml:"t,attr"`
	R string `xml:"r,attr"`
	B string `xml:"b,attr"`
}

// WDocPr 文档属性
type WDocPr struct {
	ID   int    `xml:"id,attr"`
	Name string `xml:"name,attr"`
}

// WGraphic 图形元素
type WGraphic struct {
	GraphicData WGraphicData `xml:"a:graphicData"`
}

// WGraphicData 图形数据
type WGraphicData struct {
	URI string   `xml:"uri,attr"`
	Pic WPic     `xml:"pic:pic"`
}

// WPic 图片元素
type WPic struct {
	BlipFill WBlipFill `xml:"pic:blipFill"`
	SpPr     WSpPr     `xml:"pic:spPr"`
}

// WBlipFill 图片填充
type WBlipFill struct {
	Blip WBlip `xml:"a:blip"`
}

// WBlip 图片引用
type WBlip struct {
	Embed string `xml:"r:embed,attr"`
}

// WSpPr 形状属性
type WSpPr struct {
	Xfrm WXfrm `xml:"a:xfrm"`
}

// WXfrm 变换
type WXfrm struct {
	Ext WExt `xml:"a:ext"`
}

// WExt 扩展
type WExt struct {
	CX string `xml:"cx,attr"`
	CY string `xml:"cy,attr"`
}

type WTable struct {
	Properties *WTableProperties `xml:"w:tblPr,omitempty"`
	Rows       []WRow            `xml:"w:tr"`
}

type WTableProperties struct {
	Width   string             `xml:"w:tblW"`
	Style   string             `xml:"w:tblStyle,omitempty"`
	Borders *WTableBorders     `xml:"w:tblBorders,omitempty"`
}

type WTableBorders struct {
	Top    *WBorder `xml:"w:top"`
	Left   *WBorder `xml:"w:left"`
	Bottom *WBorder `xml:"w:bottom"`
	Right  *WBorder `xml:"w:right"`
	InsideH *WBorder `xml:"w:insideH"`
	InsideV *WBorder `xml:"w:insideV"`
}

type WBorder struct {
	Val   string `xml:"w:val,attr"`
	Sz    string `xml:"w:sz,attr"`
	Color string `xml:"w:color,attr"`
}

type WRow struct {
	Properties *WRowProperties `xml:"w:trPr,omitempty"`
	Cells      []WCell         `xml:"w:tc"`
}

type WRowProperties struct {
	Height string `xml:"w:hdr"`
}

type WCell struct {
	Properties *WCellProperties `xml:"w:tcPr,omitempty"`
	Paragraphs []WParagraph    `xml:"w:p"`
}

type WCellProperties struct {
	Width             string           `xml:"w:tcW"`
	GridSpan          string           `xml:"w:gridSpan,attr,omitempty"`
	VMerge            string           `xml:"w:vMerge,attr,omitempty"`
	Background        *WCellShading    `xml:"w:shd,omitempty"`
	VerticalAlignment string           `xml:"w:vAlign,attr,omitempty"`
}

type WCellShading struct {
	Fill string `xml:"w:fill,attr"`
}

type WSection struct {
	XMLName      xml.Name              `xml:"w:sectPr"`
	Headers      []WHeaderReference    `xml:"w:headerReference,omitempty"`
	Footers      []WFooterReference    `xml:"w:footerReference,omitempty"`
	PageSize     *WPageSize            `xml:"w:pgSz,omitempty"`
	PageMargins  *WPageMargins         `xml:"w:pgMar,omitempty"`
}

// WHeaderReference 页眉引用
type WHeaderReference struct {
	Type string `xml:"w:type,attr"`
	ID   string `xml:"r:id,attr"`
}

// WFooterReference 页脚引用
type WFooterReference struct {
	Type string `xml:"w:type,attr"`
	ID   string `xml:"r:id,attr"`
}

// WPageSize 页面大小
type WPageSize struct {
	Width  string `xml:"w:w,attr"`
	Height string `xml:"w:h,attr"`
}

// WPageMargins 页边距
type WPageMargins struct {
	Top    string `xml:"w:top,attr"`
	Bottom string `xml:"w:bottom,attr"`
	Left   string `xml:"w:left,attr"`
	Right  string `xml:"w:right,attr"`
}

// WHdrFtr 页眉页脚内容
type WHdrFtr struct {
	XMLName   xml.Name    // XMLName will be set dynamically for header or footer
	Paragraphs []WParagraph `xml:"w:p"`
}

type WStyles struct {
	DocDefaults *WDocDefaults `xml:"w:docDefaults"`
	Styles      []WStyle      `xml:"w:style"`
}

type WDocDefaults struct {
	RunDefaults *WRunDefaults `xml:"w:rPrDefault"`
}

type WRunDefaults struct {
	Properties *WRunProperties `xml:"w:rPr"`
}

type WRunProperties struct {
	Bold       *WOnOff     `xml:"w:b,omitempty"`
	Italic     *WOnOff     `xml:"w:i,omitempty"`
	Underline  *WUnderline `xml:"w:u,omitempty"`
	FontSize   *WFontSize  `xml:"w:sz,omitempty"`
	FontFamily *WFontFamily `xml:"w:rFonts,omitempty"`
	Color      *WColor     `xml:"w:color,omitempty"`
}

type WOnOff struct {
	Val string `xml:"w:val,attr,omitempty"`
}

type WUnderline struct {
	Val string `xml:"w:val,attr,omitempty"`
}

type WFontSize struct {
	Val string `xml:"w:val,attr,omitempty"`
}

type WFontFamily struct {
	ASCII string `xml:"w:ascii,attr,omitempty"`
}

type WColor struct {
	Val string `xml:"w:val,attr,omitempty"`
}

type WStyle struct {
	ID   string `xml:"w:styleId,attr"`
	Type string `xml:"w:type,attr"`
}

type WSettings struct {
	// 设置
}

// WNumbering 段落编号引用
type WNumbering struct {
	ID    string `xml:"w:numId,attr"`
	Level int    `xml:"w:ilvl,attr"`
}

// WNumbering 编号定义
type WNumberingDef struct {
	XMLName xml.Name         `xml:"w:numbering"`
	Abstracts []WNumberingAbstract `xml:"w:abstractNum"`
	Instances  []WNumberingInstance  `xml:"w:num"`
}

// WNumberingAbstract 编号抽象定义
type WNumberingAbstract struct {
	ID     string              `xml:"w:abstractNumId,attr"`
	Levels []WNumberingLevel `xml:"w:lvl"`
}

// WNumberingInstance 编号实例
type WNumberingInstance struct {
	ID         string              `xml:"w:numId,attr"`
	AbstractID string             `xml:"w:abstractNumId,attr"`
}

// WNumberingLevel 编号级别
type WNumberingLevel struct {
	ILvl   int                `xml:"w:ilvl,attr"`
	Start  string             `xml:"w:start,attr"`
	Format *WNumberingLevelFormat `xml:"w:numFmt"`
	Lvl    *WLevelJc          `xml:"w:lvlJc"`
}

// WNumberingLevelFormat 编号级别格式
type WNumberingLevelFormat struct {
	Val string `xml:"w:val,attr"`
}

// WLevelJc 编号级别对齐
type WLevelJc struct {
	Val string `xml:"w:val,attr"`
}
