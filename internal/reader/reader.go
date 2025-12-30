// Package reader 提供文档读取功能。
//
// Word (.docx) 文件本质上是一个 ZIP 压缩包，包含多个 XML 文件。
// 这个包负责读取和解压这些文件，提供对文档内容的访问。
package reader

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"path/filepath"
	"strings"
)

// DocxReader Word 文档读取器
type DocxReader struct {
	path   string
	zip    *zip.ReadCloser
	files  map[string][]byte
}

// NewDocxReader 创建一个新的 Word 文档读取器
func NewDocxReader(path string) (*DocxReader, error) {
	// 打开 ZIP 文件
	r, err := zip.OpenReader(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open docx file: %w", err)
	}

	// 读取所有文件到内存
	files := make(map[string][]byte)
	for _, f := range r.File {
		rc, err := f.Open()
		if err != nil {
			r.Close()
			return nil, fmt.Errorf("failed to open file %s: %w", f.Name, err)
		}

		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			r.Close()
			return nil, fmt.Errorf("failed to read file %s: %w", f.Name, err)
		}

		files[f.Name] = data
	}

	return &DocxReader{
		path:  path,
		zip:   r,
		files: files,
	}, nil
}

// Close 关闭读取器并释放资源
func (r *DocxReader) Close() error {
	if r.zip != nil {
		return r.zip.Close()
	}
	return nil
}

// GetFile 获取指定路径的文件内容
func (r *DocxReader) GetFile(name string) ([]byte, error) {
	data, ok := r.files[name]
	if !ok {
		return nil, fmt.Errorf("file not found: %s", name)
	}
	return data, nil
}

// GetDocumentXML 获取主文档内容 (word/document.xml)
func (r *DocxReader) GetDocumentXML() ([]byte, error) {
	return r.GetFile("word/document.xml")
}

// GetStylesXML 获取样式定义 (word/styles.xml)
func (r *DocxReader) GetStylesXML() ([]byte, error) {
	return r.GetFile("word/styles.xml")
}

// GetNumberingXML 获取编号定义 (word/numbering.xml)
func (r *DocxReader) GetNumberingXML() ([]byte, error) {
	return r.GetFile("word/numbering.xml")
}

// GetSettingsXML 获取设置 (word/settings.xml)
func (r *DocxReader) GetSettingsXML() ([]byte, error) {
	return r.GetFile("word/settings.xml")
}

// GetHeaderXML 获取页眉内容
func (r *DocxReader) GetHeaderXML(headerName string) ([]byte, error) {
	return r.GetFile(filepath.Join("word", headerName))
}

// GetFooterXML 获取页脚内容
func (r *DocxReader) GetFooterXML(footerName string) ([]byte, error) {
	return r.GetFile(filepath.Join("word", footerName))
}

// GetHeader 获取解析后的页眉
func (r *DocxReader) GetHeader(headerName string) (*WHdrFtr, error) {
	data, err := r.GetHeaderXML(headerName)
	if err != nil {
		return nil, err
	}

	var header WHdrFtr
	if err := xml.Unmarshal(data, &header); err != nil {
		return nil, fmt.Errorf("failed to parse header: %w", err)
	}

	return &header, nil
}

// GetFooter 获取解析后的页脚
func (r *DocxReader) GetFooter(footerName string) (*WHdrFtr, error) {
	data, err := r.GetFooterXML(footerName)
	if err != nil {
		return nil, err
	}

	var footer WHdrFtr
	if err := xml.Unmarshal(data, &footer); err != nil {
		return nil, fmt.Errorf("failed to parse footer: %w", err)
	}

	return &footer, nil
}

// GetImage 获取图片内容
func (r *DocxReader) GetImage(imageName string) ([]byte, error) {
	// 图片通常在 media/ 目录下
	return r.GetFile(filepath.Join("word", "media", imageName))
}

// GetRelationships 获取关系定义
func (r *DocxReader) GetRelationships() ([]byte, error) {
	return r.GetFile("_rels/.rels")
}

// GetDocumentRelationships 获取文档关系定义
func (r *DocxReader) GetDocumentRelationships() ([]byte, error) {
	return r.GetFile("word/_rels/document.xml.rels")
}

// GetContentType 获取内容类型定义
func (r *DocxReader) GetContentType() ([]byte, error) {
	return r.GetFile("[Content_Types].xml")
}

// ListFiles 列出所有文件
func (r *DocxReader) ListFiles() []string {
	files := make([]string, 0, len(r.files))
	for name := range r.files {
		files = append(files, name)
	}
	return files
}

// ListImages 列出所有图片
func (r *DocxReader) ListImages() []string {
	images := make([]string, 0)
	for name := range r.files {
		if strings.HasPrefix(name, "word/media/") {
			// 提取图片文件名
			imageName := strings.TrimPrefix(name, "word/media/")
			images = append(images, imageName)
		}
	}
	return images
}

// ParseDocument 解析文档 XML 结构
func (r *DocxReader) ParseDocument() (*Document, error) {
	data, err := r.GetDocumentXML()
	if err != nil {
		return nil, err
	}

	var doc Document
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("failed to parse document.xml: %w", err)
	}

	return &doc, nil
}

// ParseStyles 解析样式 XML 结构
func (r *DocxReader) ParseStyles() (*Styles, error) {
	data, err := r.GetStylesXML()
	if err != nil {
		// 样式文件可能不存在
		return nil, nil
	}

	var styles Styles
	if err := xml.Unmarshal(data, &styles); err != nil {
		return nil, fmt.Errorf("failed to parse styles.xml: %w", err)
	}

	return &styles, nil
}

// ParseRelationships 解析关系定义
func (r *DocxReader) ParseRelationships() (*Relationships, error) {
	data, err := r.GetDocumentRelationships()
	if err != nil {
		return nil, err
	}

	var rels Relationships
	if err := xml.Unmarshal(data, &rels); err != nil {
		return nil, fmt.Errorf("failed to parse relationships: %w", err)
	}

	return &rels, nil
}

// ParseNumbering 解析编号定义
func (r *DocxReader) ParseNumbering() (*Numbering, error) {
	data, err := r.GetNumberingXML()
	if err != nil {
		// 编号文件可能不存在
		return nil, nil
	}

	var numbering Numbering
	if err := xml.Unmarshal(data, &numbering); err != nil {
		return nil, fmt.Errorf("failed to parse numbering.xml: %w", err)
	}

	return &numbering, nil
}

// Document XML 文档结构
type Document struct {
	XMLName   xml.Name   `xml:"document"`
	Body      Body       `xml:"body"`
	Sections  []Section  `xml:"sectPr"`
}

// Body 文档主体
type Body struct {
	Paragraphs []Paragraph       `xml:"p"`
	Tables     []Table           `xml:"tbl"`
	Section    *SectionProperty  `xml:"sectPr"`
}

// Paragraph 段落
type Paragraph struct {
	XMLName  xml.Name         `xml:"p"`
	Props    *ParagraphProperties `xml:"pPr"`
	Runs     []Run            `xml:"r"`
	Section  *SectionProperty `xml:"sectPr"`
}

// ParagraphProperties 段落属性
type ParagraphProperties struct {
	Alignment  string `xml:"jc,attr"`
	Style      string `xml:"pStyle,attr"`
	Spacing    *Spacing `xml:"spacing"`
	Indent     *Indent  `xml:"ind"`
	NumPr      *NumberingProperty `xml:"numPr"`
}

// Spacing 间距
type Spacing struct {
	Before   string `xml:"before,attr"`
	After    string `xml:"after,attr"`
	Line     string `xml:"line,attr"`
	LineRule string `xml:"lineRule,attr"`
}

// Indent 缩进
type Indent struct {
	Left      string `xml:"left,attr"`
	Right     string `xml:"right,attr"`
	FirstLine string `xml:"firstLine,attr"`
}

// NumberingProperty 编号属性
type NumberingProperty struct {
	ILvl  string `xml:"ilvl,attr"`
	NumID string `xml:"numId,attr"`
}

// Run 文本运行
type Run struct {
	XMLName xml.Name  `xml:"r"`
	Props   *RunProperties `xml:"rPr"`
	Text    string        `xml:"http://schemas.openxmlformats.org/wordprocessingml/2006/main t"`
	Break   *ReaderBreak  `xml:"http://schemas.openxmlformats.org/wordprocessingml/2006/main br"`
	Drawing *ReaderDrawing `xml:"http://schemas.openxmlformats.org/wordprocessingml/2006/main drawing"`
}

// ReaderBreak 分隔符
type ReaderBreak struct {
	Type string `xml:"w:type,attr,omitempty"`
}

// RunProperties 文本运行属性
type RunProperties struct {
	Bold      *ReaderOnOff     `xml:"b"`
	Italic    *ReaderOnOff     `xml:"i"`
	Underline *ReaderUnderline `xml:"u"`
	FontSize  *ReaderFontSize  `xml:"sz"`
	Font      *ReaderFont      `xml:"rFonts"`
	Color     *ReaderColor     `xml:"color"`
	Highlight *ReaderColor     `xml:"highlight"`
}

// ReaderOnOff 开关类型（用于粗体、斜体等）
type ReaderOnOff struct {
	Val string `xml:"val,attr"`
}

// ReaderUnderline 下划线
type ReaderUnderline struct {
	Val string `xml:"val,attr"`
}

// ReaderFontSize 字体大小
type ReaderFontSize struct {
	Val string `xml:"val,attr"`
}

// ReaderFont 字体
type ReaderFont struct {
	ASCII string `xml:"ascii,attr"`
}

// ReaderColor 颜色
type ReaderColor struct {
	Val string `xml:"val,attr"`
}

// Table 表格
type Table struct {
	XMLName xml.Name `xml:"tbl"`
	Props   *TableProperties `xml:"tblPr"`
	Rows    []Row    `xml:"tr"`
}

// TableProperties 表格属性
type TableProperties struct {
	Width    string `xml:"tblW"`
	Style    string `xml:"tblStyle,attr"`
	Borders  *TblBorders `xml:"tblBorders"`
}

// TblBorders 表格边框
type TblBorders struct {
	Top    *Border `xml:"top"`
	Left   *Border `xml:"left"`
	Bottom *Border `xml:"bottom"`
	Right  *Border `xml:"right"`
	InsideH *Border `xml:"insideH"`
	InsideV *Border `xml:"insideV"`
}

// Border 边框
type Border struct {
	Val   string `xml:"val,attr"`
	Sz    string `xml:"sz,attr"`
	Color string `xml:"color,attr"`
}

// Row 表格行
type Row struct {
	XMLName xml.Name       `xml:"tr"`
	Props   *RowProperties `xml:"trPr"`
	Cells   []Cell         `xml:"tc"`
}

// RowProperties 行属性
type RowProperties struct {
	Height string `xml:"hdr"`
}

// Cell 单元格
type Cell struct {
	XMLName    xml.Name   `xml:"tc"`
	Props      *CellProperties `xml:"tcPr"`
	Paragraphs []Paragraph `xml:"p"`
}

// CellProperties 单元格属性
type CellProperties struct {
	Width             string `xml:"tcW"`
	GridSpan          string `xml:"gridSpan,attr"`
	VMerge            string `xml:"vMerge,attr"`
	Background        string `xml:"shd,attr"`
	VerticalAlignment string `xml:"vAlign,attr"`
}

// Section 节
type Section struct {
	XMLName xml.Name `xml:"sectPr"`
}

// Styles 样式定义
type Styles struct {
	XMLName xml.Name `xml:"styles"`
	DocDefaults *DocDefaults `xml:"docDefaults"`
	Styles []Style `xml:"style"`
}

// DocDefaults 默认样式
type DocDefaults struct {
	RunDefaults *RunDefaults `xml:"rPrDefault"`
}

// RunDefaults 文本运行默认样式
type RunDefaults struct {
	Props *RunProperties `xml:"rPr"`
}

// Style 样式
type Style struct {
	ID   string `xml:"styleId,attr"`
	Type string `xml:"type,attr"`
	Name string `xml:"name,attr"`
}

// Relationships 关系定义
type Relationships struct {
	XMLName xml.Name `xml:"Relationships"`
	Relationships []Relationship `xml:"Relationship"`
}

// Relationship 关系
type Relationship struct {
	ID   string `xml:"Id,attr"`
	Type string `xml:"Type,attr"`
	Target string `xml:"Target,attr"`
}

// Numbering 编号定义
type Numbering struct {
	XMLName   xml.Name             `xml:"numbering"`
	Abstracts []NumberingAbstract  `xml:"abstractNum"`
	Instances []NumberingInstance  `xml:"num"`
}

// NumberingAbstract 编号抽象定义
type NumberingAbstract struct {
	ID     int                `xml:"abstractNumId,attr"`
	Levels []NumberingLevel   `xml:"lvl"`
}

// NumberingInstance 编号实例
type NumberingInstance struct {
	ID         int    `xml:"numId,attr"`
	AbstractID int    `xml:"abstractNumId,attr"`
}

// NumberingLevel 编号级别
type NumberingLevel struct {
	ILvl   int                   `xml:"ilvl,attr"`
	Start  string                `xml:"start,attr"`
	Format *NumberingLevelFormat `xml:"numFmt"`
	Text   string                `xml:"lvlText"`
	Jc     *LevelJc              `xml:"lvlJc"`
}

// NumberingLevelFormat 编号级别格式
type NumberingLevelFormat struct {
	Val string `xml:"val,attr"`
}

// LevelJc 编号级别对齐
type LevelJc struct {
	Val string `xml:"val,attr"`
}

// ReadFileFromPath 从路径读取文件并创建 Reader
func ReadFileFromPath(path string) (*DocxReader, error) {
	return NewDocxReader(path)
}

// ReadFileFromBytes 从字节读取文件
func ReadFileFromBytes(data []byte) (*DocxReader, error) {
	// 从内存中的 ZIP 数据创建读取器
	reader := bytes.NewReader(data)
	zipReader, err := zip.NewReader(reader, reader.Size())
	if err != nil {
		return nil, fmt.Errorf("failed to create zip reader: %w", err)
	}

	// 读取所有文件
	files := make(map[string][]byte)
	for _, f := range zipReader.File {
		rc, err := f.Open()
		if err != nil {
			return nil, fmt.Errorf("failed to open file %s: %w", f.Name, err)
		}

		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return nil, fmt.Errorf("failed to read file %s: %w", f.Name, err)
		}

		files[f.Name] = data
	}

	return &DocxReader{
		path:  "",
		zip:   nil,
		files: files,
	}, nil
}

// Validate 验证文档结构
func (r *DocxReader) Validate() error {
	// 检查必需的文件
	requiredFiles := []string{
		"word/document.xml",
		"[Content_Types].xml",
		"_rels/.rels",
	}

	for _, file := range requiredFiles {
		if _, err := r.GetFile(file); err != nil {
			return fmt.Errorf("required file missing: %s", file)
		}
	}

	return nil
}

// ExtractText 提取文档中的纯文本
func (r *DocxReader) ExtractText() (string, error) {
	doc, err := r.ParseDocument()
	if err != nil {
		return "", err
	}

	var text strings.Builder
	for _, para := range doc.Body.Paragraphs {
		for _, run := range para.Runs {
			text.WriteString(run.Text)
		}
		text.WriteString("\n")
	}

	return text.String(), nil
}

// ReaderDrawing 图片绘图元素
type ReaderDrawing struct {
	Inline *ReaderInline `xml:"http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing inline"`
	Anchor *ReaderAnchor `xml:"http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing anchor"`
}

// ReaderInline 内联图片
type ReaderInline struct {
	Extent  ReaderExtent  `xml:"http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing extent"`
	DocPr   ReaderDocPr   `xml:"http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing docPr"`
	Graphic ReaderGraphic `xml:"http://schemas.openxmlformats.org/drawingml/2006/main graphic"`
}

// ReaderAnchor 浮动图片（绝对定位图片）
type ReaderAnchor struct {
	Extent  ReaderExtent  `xml:"http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing extent"`
	DocPr   ReaderDocPr   `xml:"http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing docPr"`
	Graphic ReaderGraphic `xml:"http://schemas.openxmlformats.org/drawingml/2006/main graphic"`
}

// ReaderExtent 图片尺寸
type ReaderExtent struct {
	CX string `xml:"cx,attr"`
	CY string `xml:"cy,attr"`
}

// ReaderDocPr 文档属性
type ReaderDocPr struct {
	ID   int    `xml:"id,attr"`
	Name string `xml:"name,attr"`
}

// ReaderGraphic 图形元素
type ReaderGraphic struct {
	GraphicData ReaderGraphicData `xml:"http://schemas.openxmlformats.org/drawingml/2006/main graphicData"`
}

// ReaderGraphicData 图形数据
type ReaderGraphicData struct {
	URI string        `xml:"uri,attr"`
	Pic ReaderPic     `xml:"http://schemas.openxmlformats.org/drawingml/2006/picture pic"`
}

// ReaderPic 图片元素
type ReaderPic struct {
	BlipFill ReaderBlipFill `xml:"http://schemas.openxmlformats.org/drawingml/2006/picture blipFill"`
}

// ReaderBlipFill 图片填充
type ReaderBlipFill struct {
	Blip ReaderBlip `xml:"http://schemas.openxmlformats.org/drawingml/2006/main blip"`
}

// ReaderBlip 图片引用
type ReaderBlip struct {
	Embed string `xml:"http://schemas.openxmlformats.org/officeDocument/2006/relationships embed,attr"`
}

// SectionProperty 节属性
type SectionProperty struct {
	XMLName        xml.Name              `xml:"sectPr"`
	HeaderRefs     []HeaderReference    `xml:"headerReference"`
	FooterRefs     []FooterReference    `xml:"footerReference"`
	PageSize       *ReaderPageSize       `xml:"pgSz"`
	PageMargins    *ReaderPageMargins    `xml:"pgMar"`
}

// HeaderReference 页眉引用
type HeaderReference struct {
	ID   string `xml:"id,attr"`
	Type string `xml:"type,attr"`
}

// FooterReference 页脚引用
type FooterReference struct {
	ID   string `xml:"id,attr"`
	Type string `xml:"type,attr"`
}

// ReaderPageSize 页面大小
type ReaderPageSize struct {
	Width  string `xml:"w:w,attr"`
	Height string `xml:"w:h,attr"`
}

// ReaderPageMargins 页边距
type ReaderPageMargins struct {
	Top    string `xml:"top,attr"`
	Bottom string `xml:"bottom,attr"`
	Left   string `xml:"left,attr"`
	Right  string `xml:"right,attr"`
}


// WHdrFtr 页眉页脚内容（用于读取）
type WHdrFtr struct {
	XMLName   xml.Name    // Will be "hdr" or "ftr"
	Paragraphs []Paragraph `xml:"p"`
}
