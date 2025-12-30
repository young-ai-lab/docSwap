// Package word 提供 Word 文档解析功能。
//
// 使用 internal/reader 包读取 docx 文件，并将其转换为 domain.Document 模型。
package word

import (
	"fmt"
	"os"
	"strings"

	"github.com/zhangyang/docSwap/domain"
	"github.com/zhangyang/docSwap/internal/core"
	"github.com/zhangyang/docSwap/internal/reader"
)

// DocxParser Word 文档解析器
type DocxParser struct {
	path            string
	imageRelMap     map[string]string // 关系 ID 到图片路径的映射
	headerRelMap    map[string]string // 关系 ID 到页眉文件名的映射
	footerRelMap    map[string]string // 关系 ID 到页脚文件名的映射
	tempImageDir    string            // 临时图片目录
}

// NewDocxParser 创建一个新的 Word 文档解析器
func NewDocxParser(path string) *DocxParser {
	return &DocxParser{
		path:         path,
		imageRelMap:  make(map[string]string),
		headerRelMap: make(map[string]string),
		footerRelMap: make(map[string]string),
	}
}

// Parse 解析 Word 文档并返回 domain.Document
func (p *DocxParser) Parse() (domain.Document, error) {
	// 创建 reader
	r, err := reader.NewDocxReader(p.path)
	if err != nil {
		return nil, fmt.Errorf("failed to create reader: %w", err)
	}
	defer r.Close()

	// 验证文档结构
	if err := r.Validate(); err != nil {
		return nil, fmt.Errorf("invalid docx structure: %w", err)
	}

	// 解析文档 XML
	docXML, err := r.ParseDocument()
	if err != nil {
		return nil, fmt.Errorf("failed to parse document: %w", err)
	}

	// 解析编号定义
	numberingXML, err := r.ParseNumbering()
	if err != nil {
		return nil, fmt.Errorf("failed to parse numbering: %w", err)
	}

	// 解析文档关系以建立图片映射
	relsXML, err := r.ParseRelationships()
	if err != nil {
		return nil, fmt.Errorf("failed to parse relationships: %w", err)
	}

	// 建立关系 ID 到图片路径的映射
	for _, rel := range relsXML.Relationships {
		if rel.Type == "http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" {
			// 提取图片文件名
			imageFileName := rel.Target
			// rel.ID 已经是 "rId1", "rId2" 等格式
			p.imageRelMap[rel.ID] = imageFileName
		} else if rel.Type == "http://schemas.openxmlformats.org/officeDocument/2006/relationships/header" {
			// 页眉关系
			p.headerRelMap[rel.ID] = rel.Target
		} else if rel.Type == "http://schemas.openxmlformats.org/officeDocument/2006/relationships/footer" {
			// 页脚关系
			p.footerRelMap[rel.ID] = rel.Target
		}
	}

	// 创建新文档
	doc := core.NewDocument()

	// 解析编号定义并添加到文档
	if numberingXML != nil {
		if err := p.parseNumberingDefinitions(doc, numberingXML); err != nil {
			return nil, fmt.Errorf("failed to parse numbering definitions: %w", err)
		}
	}

	// 转换段落
	for _, para := range docXML.Body.Paragraphs {
		if err := p.convertParagraph(doc, para); err != nil {
			return nil, fmt.Errorf("failed to convert paragraph: %w", err)
		}
	}

	// 转换表格
	for _, table := range docXML.Body.Tables {
		if err := p.convertTable(doc, table); err != nil {
			return nil, fmt.Errorf("failed to convert table: %w", err)
		}
	}

	// 处理节属性（如果有）
	if docXML.Body.Section != nil {
		if err := p.convertSection(doc, *docXML.Body.Section); err != nil {
			// 节属性解析失败不影响其他内容，记录错误但继续
			fmt.Printf("Warning: failed to parse section: %v\n", err)
		}
	}

	// TODO: 解析元数据（标题、作者等）
	// 可以从 docProps/core.xml 读取

	return doc, nil
}

// convertParagraph 转换段落
func (p *DocxParser) convertParagraph(doc domain.Document, para reader.Paragraph) error {
	dpara, err := doc.AddParagraph()
	if err != nil {
		return err
	}

	// 转换编号引用（如果有）
	if para.Props != nil && para.Props.NumPr != nil {
		// 解析编号 ID 和级别
		var numID, level int
		if para.Props.NumPr.NumID != "" {
			if _, err := fmt.Sscanf(para.Props.NumPr.NumID, "%d", &numID); err == nil {
				if para.Props.NumPr.ILvl != "" {
					if _, err := fmt.Sscanf(para.Props.NumPr.ILvl, "%d", &level); err == nil {
						// 应用编号引用
						dpara.SetNumbering(domain.NumberingReference{
							ID:    numID,
							Level: level,
						})
					}
				}
			}
		}
	}

	// 转换文本运行
	for _, run := range para.Runs {
		if err := p.convertRun(dpara, run); err != nil {
			return err
		}

		// 检查是否有分页符
		if run.Break != nil {
			breakType := domain.BreakType(run.Break.Type)
			if breakType == "" {
				// 如果没有指定类型，默认为分页符
				breakType = domain.BreakTypePage
			}
			dpara.AddBreak(breakType)
		}

		// 检查是否有图片
		if run.Drawing != nil {
			// 处理内联图片
			if run.Drawing.Inline != nil {
				if err := p.convertImage(dpara, run.Drawing.Inline); err != nil {
					// 图片解析失败不影响其他内容，记录错误但继续
					fmt.Printf("Warning: failed to parse inline image: %v\n", err)
				}
			}
			// 处理浮动图片
			if run.Drawing.Anchor != nil {
				if err := p.convertAnchorImage(dpara, run.Drawing.Anchor); err != nil {
					// 图片解析失败不影响其他内容，记录错误但继续
					fmt.Printf("Warning: failed to parse anchor image: %v\n", err)
				}
			}
		}
	}

	return nil
}

// convertRun 转换文本运行
func (p *DocxParser) convertRun(dpara domain.Paragraph, run reader.Run) error {
	drun, err := dpara.AddRun()
	if err != nil {
		return err
	}

	// 设置文本
	drun.SetText(run.Text)

	// 设置样式属性
	if run.Props != nil {
		// 粗体
		if run.Props.Bold != nil && run.Props.Bold.Val != "" {
			drun.SetBold(true)
		}

		// 斜体
		if run.Props.Italic != nil && run.Props.Italic.Val != "" {
			drun.SetItalic(true)
		}

		// 下划线
		if run.Props.Underline != nil && run.Props.Underline.Val != "" {
			// TODO: 解析下划线样式
		}

		// 字体大小
		if run.Props.FontSize != nil && run.Props.FontSize.Val != "" {
			// Word 字体单位是半点（half-points），需要除以 2
			var fontSize float64
			if _, err := fmt.Sscanf(run.Props.FontSize.Val, "%f", &fontSize); err == nil {
				drun.SetFontSize(fontSize / 2.0)
			}
		}

		// 字体名称
		if run.Props.Font != nil && run.Props.Font.ASCII != "" {
			drun.SetFont(run.Props.Font.ASCII)
		}

		// 颜色
		if run.Props.Color != nil && run.Props.Color.Val != "" {
			// 将十六进制颜色字符串转换为 uint64
			var color uint64
			if _, err := fmt.Sscanf(run.Props.Color.Val, "%x", &color); err == nil {
				drun.SetColor(color)
			}
		}

		// 高亮
		if run.Props.Highlight != nil && run.Props.Highlight.Val != "" {
			// TODO: 解析高亮颜色
		}
	}

	return nil
}

// convertTable 转换表格
func (p *DocxParser) convertTable(doc domain.Document, table reader.Table) error {
	// 计算行数和列数
	rows := len(table.Rows)
	cols := 0
	if len(table.Rows) > 0 {
		cols = len(table.Rows[0].Cells)
	}

	// 创建表格
	dtbl, err := doc.AddTable(rows, cols)
	if err != nil {
		return err
	}

	// 设置表格样式（如果有的话）
	if table.Props != nil && table.Props.Style != "" {
		dtbl.SetStyle(domain.TableStyle(table.Props.Style))
	}

	// 转换行和单元格
	for i, row := range table.Rows {
		if i >= dtbl.RowCount() {
			break
		}

		drow := dtbl.Row(i)

		// 设置行高（如果有）
		if row.Props != nil && row.Props.Height != "" {
			// Word 行高单位是缇，需要转换为磅
			var height float64
			if _, err := fmt.Sscanf(row.Props.Height, "%f", &height); err == nil {
				drow.SetHeight(height/20.0, "atLeast") // 转换为磅
			}
		}

		// 转换单元格
		cellsProcessed := 0
		for _, cell := range row.Cells {
			// 计算实际单元格位置（考虑 gridSpan）
			colIndex := cellsProcessed
			if colIndex >= len(drow.Cells()) {
				break
			}

			dcell := drow.Cell(colIndex)

			// 设置单元格属性
			if cell.Props != nil {
				// 设置垂直对齐
				if cell.Props.VerticalAlignment != "" {
					switch cell.Props.VerticalAlignment {
					case "top":
						dcell.SetVerticalAlignment(domain.VerticalAlignmentTop)
					case "center":
						dcell.SetVerticalAlignment(domain.VerticalAlignmentCenter)
					case "bottom":
						dcell.SetVerticalAlignment(domain.VerticalAlignmentBottom)
					}
				}

				// 处理列跨度（水平合并）
				if cell.Props.GridSpan != "" {
					var span int
					if _, err := fmt.Sscanf(cell.Props.GridSpan, "%d", &span); err == nil && span > 1 {
						// 设置列跨度
						dcell.SetColSpan(span)
					}
				}

				// 处理垂直合并
				if cell.Props.VMerge != "" {
					dcell.SetVerticalMerge(cell.Props.VMerge) // "restart" 或 "continue"
				}

				// TODO: 设置背景色、宽度等属性
			}

			// 转换单元格中的段落
			for _, para := range cell.Paragraphs {
				if err := p.convertParagraphToCell(dcell, para); err != nil {
					return err
				}
			}

			// 更新已处理的单元格数
			cellsProcessed++
			if cell.Props != nil && cell.Props.GridSpan != "" {
				var span int
				if _, err := fmt.Sscanf(cell.Props.GridSpan, "%d", &span); err == nil && span > 1 {
					cellsProcessed += span - 1
				}
			}
		}
	}

	return nil
}

// convertParagraphToCell 转换段落到单元格
func (p *DocxParser) convertParagraphToCell(dcell domain.Cell, para reader.Paragraph) error {
	// 直接使用单元格的段落，不需要创建新的
	// 但是我们需要添加 runs 到单元格的现有段落
	if len(dcell.Paragraphs()) == 0 {
		_, err := dcell.AddParagraph()
		if err != nil {
			return err
		}
	}

	dpara := dcell.Paragraphs()[0]

	// 转换文本运行
	for _, run := range para.Runs {
		if err := p.convertRun(dpara, run); err != nil {
			return err
		}

		// 检查是否有分页符
		if run.Break != nil {
			breakType := domain.BreakType(run.Break.Type)
			if breakType == "" {
				// 如果没有指定类型，默认为分页符
				breakType = domain.BreakTypePage
			}
			dpara.AddBreak(breakType)
		}

		// 检查是否有图片
		if run.Drawing != nil {
			// 处理内联图片
			if run.Drawing.Inline != nil {
				if err := p.convertImage(dpara, run.Drawing.Inline); err != nil {
					// 图片解析失败不影响其他内容，记录错误但继续
					fmt.Printf("Warning: failed to parse inline image: %v\n", err)
				}
			}
			// 处理浮动图片
			if run.Drawing.Anchor != nil {
				if err := p.convertAnchorImage(dpara, run.Drawing.Anchor); err != nil {
					// 图片解析失败不影响其他内容，记录错误但继续
					fmt.Printf("Warning: failed to parse anchor image: %v\n", err)
				}
			}
		}
	}

	return nil
}

// ParseFromFile 从文件路径解析 Word 文档
func ParseFromFile(path string) (domain.Document, error) {
	parser := NewDocxParser(path)
	return parser.Parse()
}

// parseNumberingDefinitions 解析编号定义
func (p *DocxParser) parseNumberingDefinitions(doc domain.Document, numberingXML *reader.Numbering) error {
	// 创建一个映射，用于将 abstractNumId 映射到实际的编号 ID
	abstractToInstance := make(map[int]int)

	// 首先处理实例，建立 abstractNumId 到 numId 的映射
	for _, instance := range numberingXML.Instances {
		abstractToInstance[instance.AbstractID] = instance.ID
	}

	// 然后处理抽象定义
	for _, abstract := range numberingXML.Abstracts {
		// 查找对应的实例 ID
		instanceID, ok := abstractToInstance[abstract.ID]
		if !ok {
			// 如果没有实例，跳过
			continue
		}

		// 创建编号定义
		num, err := doc.AddNumbering()
		if err != nil {
			return err
		}

		// 设置 ID（使用实例 ID）
		num.SetID(instanceID)

		// 根据格式推断编号类型
		if len(abstract.Levels) > 0 {
			firstLevel := abstract.Levels[0]
			if firstLevel.Format != nil {
				numType := p.convertFormatToNumberingType(firstLevel.Format.Val)
				num.SetType(numType)
			}
		}

		// 添加级别
		for _, lvl := range abstract.Levels {
			dlvl, err := num.AddLevel(lvl.ILvl)
			if err != nil {
				return err
			}

			// 设置格式
			if lvl.Format != nil {
				dlvl.SetFormat(lvl.Format.Val)
			}

			// 设置起始值
			if lvl.Start != "" {
				var start int
				if _, err := fmt.Sscanf(lvl.Start, "%d", &start); err == nil {
					dlvl.SetStart(start)
				}
			}

			// 设置对齐方式
			if lvl.Jc != nil {
				alignment := p.convertAlignment(lvl.Jc.Val)
				dlvl.SetAlignment(alignment)
			}
		}
	}

	return nil
}

// convertFormatToNumberingType 将格式字符串转换为编号类型
func (p *DocxParser) convertFormatToNumberingType(format string) domain.NumberingType {
	switch format {
	case "decimal":
		return domain.NumberingTypeDecimal
	case "lowerRoman":
		return domain.NumberingTypeLowerRoman
	case "upperRoman":
		return domain.NumberingTypeUpperRoman
	case "lowerLetter":
		return domain.NumberingTypeLowerLetter
	case "upperLetter":
		return domain.NumberingTypeUpperLetter
	case "bullet":
		return domain.NumberingTypeBullet
	default:
		return domain.NumberingTypeDecimal
	}
}

// convertAlignment 转换对齐方式
func (p *DocxParser) convertAlignment(align string) domain.Alignment {
	switch align {
	case "left":
		return domain.AlignmentLeft
	case "center":
		return domain.AlignmentCenter
	case "right":
		return domain.AlignmentRight
	case "both":
		return domain.AlignmentJustify
	default:
		return domain.AlignmentLeft
	}
}

// convertImage 转换图片
func (p *DocxParser) convertImage(dpara domain.Paragraph, inline *reader.ReaderInline) error {
	// 从关系 ID 获取图片路径
	relID := inline.Graphic.GraphicData.Pic.BlipFill.Blip.Embed
	imagePath, ok := p.imageRelMap[relID]
	if !ok {
		return fmt.Errorf("image relationship not found: %s", relID)
	}

	// 从 ZIP 文件中提取图片到临时文件
	r, err := reader.NewDocxReader(p.path)
	if err != nil {
		return fmt.Errorf("failed to open reader: %w", err)
	}
	defer r.Close()

	// 读取图片数据（imagePath 已经包含 "media/" 前缀）
	mediaPath := "word/" + imagePath
	imageData, err := r.GetFile(mediaPath)
	if err != nil {
		return fmt.Errorf("failed to read image: %w", err)
	}

	// 创建临时图片文件
	if p.tempImageDir == "" {
		p.tempImageDir = "/tmp/docswap_images"
		os.MkdirAll(p.tempImageDir, 0755)
	}

	// 提取文件名（去掉 "media/" 前缀）
	imageFileName := imagePath
	if strings.HasPrefix(imagePath, "media/") {
		imageFileName = strings.TrimPrefix(imagePath, "media/")
	}

	tempImagePath := fmt.Sprintf("%s/%s", p.tempImageDir, imageFileName)
	if err := os.WriteFile(tempImagePath, imageData, 0644); err != nil {
		return fmt.Errorf("failed to write temp image: %w", err)
	}

	// 添加图片到段落
	img, err := dpara.AddImage(tempImagePath)
	if err != nil {
		return err
	}

	// 将图片数据保存到 Image 对象（用于解析场景）
	core.SetImageData(img, imageData)

	// 解析并设置图片尺寸（从 EMU 转换为英寸）
	var cx, cy int
	if _, err := fmt.Sscanf(inline.Extent.CX, "%d", &cx); err == nil {
		if _, err := fmt.Sscanf(inline.Extent.CY, "%d", &cy); err == nil {
			// EMU (English Metric Units) 转换为英寸: 1 inch = 914400 EMU
			widthInches := float64(cx) / 914400.0
			heightInches := float64(cy) / 914400.0
			img.SetSize(domain.NewImageSizeInches(widthInches, heightInches))
		}
	}

	return nil
}

// convertAnchorImage 转换浮动图片（绝对定位图片）
func (p *DocxParser) convertAnchorImage(dpara domain.Paragraph, anchor *reader.ReaderAnchor) error {
	// 从关系 ID 获取图片路径
	relID := anchor.Graphic.GraphicData.Pic.BlipFill.Blip.Embed
	imagePath, ok := p.imageRelMap[relID]
	if !ok {
		return fmt.Errorf("image relationship not found: %s", relID)
	}

	// 从 ZIP 文件中提取图片到临时文件
	r, err := reader.NewDocxReader(p.path)
	if err != nil {
		return fmt.Errorf("failed to open reader: %w", err)
	}
	defer r.Close()

	// 读取图片数据（imagePath 已经包含 "media/" 前缀）
	mediaPath := "word/" + imagePath
	imageData, err := r.GetFile(mediaPath)
	if err != nil {
		return fmt.Errorf("failed to read image: %w", err)
	}

	// 创建临时图片文件
	if p.tempImageDir == "" {
		p.tempImageDir = "/tmp/docswap_images"
		os.MkdirAll(p.tempImageDir, 0755)
	}

	// 提取文件名（去掉 "media/" 前缀）
	imageFileName := imagePath
	if strings.HasPrefix(imagePath, "media/") {
		imageFileName = strings.TrimPrefix(imagePath, "media/")
	}

	tempImagePath := fmt.Sprintf("%s/%s", p.tempImageDir, imageFileName)
	if err := os.WriteFile(tempImagePath, imageData, 0644); err != nil {
		return fmt.Errorf("failed to write temp image: %w", err)
	}

	// 添加图片到段落
	img, err := dpara.AddImage(tempImagePath)
	if err != nil {
		return err
	}

	// 将图片数据保存到 Image 对象（用于解析场景）
	core.SetImageData(img, imageData)

	// 解析并设置图片尺寸（从 EMU 转换为英寸）
	var cx, cy int
	if _, err := fmt.Sscanf(anchor.Extent.CX, "%d", &cx); err == nil {
		if _, err := fmt.Sscanf(anchor.Extent.CY, "%d", &cy); err == nil {
			// EMU (English Metric Units) 转换为英寸: 1 inch = 914400 EMU
			widthInches := float64(cx) / 914400.0
			heightInches := float64(cy) / 914400.0
			img.SetSize(domain.NewImageSizeInches(widthInches, heightInches))
		}
	}

	return nil
}


// convertSection 转换节属性（包括页眉页脚）
func (p *DocxParser) convertSection(doc domain.Document, sectProp reader.SectionProperty) error {
	// 获取或创建节
	sections := doc.Sections()
	var section domain.Section
	if len(sections) == 0 {
		// 如果没有节，创建一个新节
		newSection, err := doc.AddSection()
		if err != nil {
			return err
		}
		section = newSection
	} else {
		// 使用最后一个节
		section = sections[len(sections)-1]
	}

	// 设置页面大小
	if sectProp.PageSize != nil {
		var width, height float64
		if _, err := fmt.Sscanf(sectProp.PageSize.Width, "%d", &width); err == nil {
			if _, err := fmt.Sscanf(sectProp.PageSize.Height, "%d", &height); err == nil {
				// 缇转换为英寸：1 英寸 = 1440 缇
				widthInches := width / 1440.0
				heightInches := height / 1440.0
				section.SetPageSize(domain.PageSize{
					Width:  widthInches,
					Height: heightInches,
				})
			}
		}
	}

	// 设置页边距
	if sectProp.PageMargins != nil {
		var top, bottom, left, right float64
		if _, err := fmt.Sscanf(sectProp.PageMargins.Top, "%d", &top); err == nil {
			if _, err := fmt.Sscanf(sectProp.PageMargins.Bottom, "%d", &bottom); err == nil {
				if _, err := fmt.Sscanf(sectProp.PageMargins.Left, "%d", &left); err == nil {
					if _, err := fmt.Sscanf(sectProp.PageMargins.Right, "%d", &right); err == nil {
						// 缇转换为英寸
						section.SetMargins(domain.PageMargins{
							Top:    top / 1440.0,
							Bottom: bottom / 1440.0,
							Left:   left / 1440.0,
							Right:  right / 1440.0,
						})
					}
				}
			}
		}
	}

	// 处理页眉引用
	for _, headerRef := range sectProp.HeaderRefs {
		if filename, exists := p.headerRelMap[headerRef.ID]; exists {
			if err := p.convertHeader(section, headerRef.Type, filename); err != nil {
				fmt.Printf("Warning: failed to parse header: %v\n", err)
			}
		}
	}

	// 处理页脚引用
	for _, footerRef := range sectProp.FooterRefs {
		if filename, exists := p.footerRelMap[footerRef.ID]; exists {
			if err := p.convertFooter(section, footerRef.Type, filename); err != nil {
				fmt.Printf("Warning: failed to parse footer: %v\n", err)
			}
		}
	}

	return nil
}

// convertHeader 转换页眉
func (p *DocxParser) convertHeader(section domain.Section, headerType string, filename string) error {
	// 确定页眉类型
	var hType domain.HeaderType
	switch headerType {
	case "even":
		hType = domain.HeaderEven
	case "first":
		hType = domain.HeaderFirst
	default:
		hType = domain.HeaderDefault
	}

	// 读取页眉文件
	r, err := reader.NewDocxReader(p.path)
	if err != nil {
		return fmt.Errorf("failed to open reader: %w", err)
	}
	defer r.Close()

	hdr, err := r.GetHeader(filename)
	if err != nil {
		return fmt.Errorf("failed to read header: %w", err)
	}

	// 获取或创建页眉
	header, err := section.Header(hType)
	if err != nil {
		return err
	}

	// 转换页眉中的段落
	for _, para := range hdr.Paragraphs {
		if err := p.convertParagraphToHeaderFooter(header, para); err != nil {
			return err
		}
	}

	return nil
}

// convertFooter 转换页脚
func (p *DocxParser) convertFooter(section domain.Section, footerType string, filename string) error {
	// 确定页脚类型
	var fType domain.FooterType
	switch footerType {
	case "even":
		fType = domain.FooterEven
	case "first":
		fType = domain.FooterFirst
	default:
		fType = domain.FooterDefault
	}

	// 读取页脚文件
	r, err := reader.NewDocxReader(p.path)
	if err != nil {
		return fmt.Errorf("failed to open reader: %w", err)
	}
	defer r.Close()

	ftr, err := r.GetFooter(filename)
	if err != nil {
		return fmt.Errorf("failed to read footer: %w", err)
	}

	// 获取或创建页脚
	footer, err := section.Footer(fType)
	if err != nil {
		return err
	}

	// 转换页脚中的段落
	for _, para := range ftr.Paragraphs {
		if err := p.convertParagraphToHeaderFooter(footer, para); err != nil {
			return err
		}
	}

	return nil
}

// convertParagraphToHeaderFooter 转换段落到页眉或页脚
func (p *DocxParser) convertParagraphToHeaderFooter(headerFooter domain.HeaderFooter, para reader.Paragraph) error {
	hfPara, err := headerFooter.AddParagraph()
	if err != nil {
		return err
	}

	// 转换对齐方式
	if para.Props != nil && para.Props.Alignment != "" {
		var alignment domain.Alignment
		switch para.Props.Alignment {
		case "left":
			alignment = domain.AlignmentLeft
		case "center":
			alignment = domain.AlignmentCenter
		case "right":
			alignment = domain.AlignmentRight
		case "both":
			alignment = domain.AlignmentJustify
		default:
			alignment = domain.AlignmentLeft
		}
		hfPara.SetAlignment(alignment)
	}

	// 转换文本运行
	for _, run := range para.Runs {
		if err := p.convertRun(hfPara, run); err != nil {
			return err
		}

		// 检查是否有分页符
		if run.Break != nil {
			breakType := domain.BreakType(run.Break.Type)
			if breakType == "" {
				// 如果没有指定类型，默认为分页符
				breakType = domain.BreakTypePage
			}
			hfPara.AddBreak(breakType)
		}

		// 检查是否有图片
		if run.Drawing != nil {
			// 处理内联图片
			if run.Drawing.Inline != nil {
				if err := p.convertImage(hfPara, run.Drawing.Inline); err != nil {
					// 图片解析失败不影响其他内容，记录错误但继续
					fmt.Printf("Warning: failed to parse inline image: %v\n", err)
				}
			}
			// 处理浮动图片
			if run.Drawing.Anchor != nil {
				if err := p.convertAnchorImage(hfPara, run.Drawing.Anchor); err != nil {
					// 图片解析失败不影响其他内容，记录错误但继续
					fmt.Printf("Warning: failed to parse anchor image: %v\n", err)
				}
			}
		}
	}

	return nil
}

