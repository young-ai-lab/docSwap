// Package word 提供 Word 文档渲染功能。
//
// 负责将文档模型转换为 Word XML 格式，并使用 writer 包保存为 .docx 文件。
package word

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strings"

	"github.com/zhangyang/docSwap/domain"
	"github.com/zhangyang/docSwap/internal/writer"
)

// Renderer Word 文档渲染器
type Renderer struct {
	doc        domain.Document
	writer     *writer.DocxWriter
	stylesheet *StyleSheet
}

// NewRenderer 创建一个新的 Word 渲染器
func NewRenderer(doc domain.Document) *Renderer {
	return &Renderer{
		doc:        doc,
		writer:     writer.NewDocxWriter(doc),
		stylesheet: NewStyleSheet(),
	}
}

// Render 渲染文档到指定路径
func (r *Renderer) Render(path string) error {
	// 构建文档内容
	if err := r.buildDocument(); err != nil {
		return err
	}

	// 保存文档
	return r.writer.Save(path)
}

// RenderToWriter 渲染文档到 io.Writer
func (r *Renderer) RenderToWriter(w io.Writer) error {
	// 构建文档内容
	if err := r.buildDocument(); err != nil {
		return err
	}

	// 保存到 writer
	return r.writer.SaveToWriter(w)
}

// buildDocument 构建文档内容
func (r *Renderer) buildDocument() error {
	// 生成文档 XML
	docXML, err := r.generateDocumentXML()
	if err != nil {
		return err
	}
	r.writer.AddFile("word/document.xml", docXML)

	// 生成样式 XML
	stylesXML, err := r.generateStylesXML()
	if err != nil {
		return err
	}
	r.writer.AddFile("word/styles.xml", stylesXML)

	// 生成设置 XML
	settingsXML, err := r.generateSettingsXML()
	if err != nil {
		return err
	}
	r.writer.AddFile("word/settings.xml", settingsXML)

	// 生成关系 XML
	relsXML, err := r.generateRelsXML()
	if err != nil {
		return err
	}
	r.writer.AddFile("word/_rels/document.xml.rels", relsXML)

	return nil
}

// generateDocumentXML 生成主文档 XML
func (r *Renderer) generateDocumentXML() ([]byte, error) {
	doc := &WDocument{
		XMLName: xml.Name{Local: "w:document"},
		Body: &WBody{
			Paragraphs: []WParagraph{},
			Tables:     []WTable{},
		},
	}

	// 添加段落
	for _, para := range r.doc.Paragraphs() {
		wpara, err := r.renderParagraph(para)
		if err != nil {
			return nil, err
		}
		doc.Body.Paragraphs = append(doc.Body.Paragraphs, *wpara)
	}

	// 添加表格
	for _, table := range r.doc.Tables() {
		wtbl, err := r.renderTable(table)
		if err != nil {
			return nil, err
		}
		doc.Body.Tables = append(doc.Body.Tables, *wtbl)
	}

	// 添加节属性
	doc.Body.Section = r.renderSection()

	// 添加 XML 声明和命名空间
	return r.marshalXML(doc)
}

// renderParagraph 渲染段落
func (r *Renderer) renderParagraph(para domain.Paragraph) (*WParagraph, error) {
	wpara := &WParagraph{
		Properties: &WParagraphProperties{},
		Runs:       []*WRun{},
	}

	// 渲染段落属性
	if props := r.renderParagraphProperties(para); props != nil {
		wpara.Properties = props
	}

	// 渲染文本运行
	for _, run := range para.Runs() {
		wrun, err := r.renderRun(run)
		if err != nil {
			return nil, err
		}
		wpara.Runs = append(wpara.Runs, wrun)
	}

	return wpara, nil
}

// renderParagraphProperties 渲染段落属性
func (r *Renderer) renderParagraphProperties(para domain.Paragraph) *WParagraphProperties {
	props := &WParagraphProperties{}

	// TODO: 从 paragraph 接口获取对齐方式、间距等属性
	// 这里需要扩展 domain.Paragraph 接口以支持这些属性

	return props
}

// renderRun 渲染文本运行
func (r *Renderer) renderRun(run domain.Run) (*WRun, error) {
	wrun := &WRun{
		Text: run.Text(),
	}

	// 渲染样式属性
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
		props.FontSize = &WFontSize{Val: fmt.Sprintf("%.0f", fontSize*2)} // 转换为半磅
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
		props.Color = &WColor{Val: r.formatColor(color)}
		hasStyle = true
	}

	// 如果有样式属性，添加到运行
	if hasStyle {
		wrun.Properties = props
	}

	return wrun, nil
}

// formatColor 格式化颜色值为 Word XML 格式
func (r *Renderer) formatColor(color uint64) string {
	// 转换为十六进制字符串（RRGGBB）
	return fmt.Sprintf("%06X", color)
}

// renderTable 渲染表格
func (r *Renderer) renderTable(table domain.Table) (*WTable, error) {
	wtbl := &WTable{
		Properties: &WTableProperties{},
		Rows:       []WRow{},
	}

	// TODO: 渲染表格属性
	// TODO: 遍历表格行并渲染

	return wtbl, nil
}

// renderSection 渲染节属性
func (r *Renderer) renderSection() WSection {
	return WSection{}
}

// generateStylesXML 生成样式 XML
func (r *Renderer) generateStylesXML() ([]byte, error) {
	styles := &WStyles{
		DocDefaults: &WDocDefaults{
			RunDefaults: &WRunDefaults{
				Properties: &WRunProperties{
					FontSize:   &WFontSize{Val: "22"},
					FontFamily: &WFontFamily{ASCII: "Calibri"},
				},
			},
		},
		Styles: []WStyle{},
	}

	return r.marshalXML(styles)
}

// generateSettingsXML 生成设置 XML
func (r *Renderer) generateSettingsXML() ([]byte, error) {
	settings := &WSettings{}
	return r.marshalXML(settings)
}

// generateRelsXML 生成关系 XML
func (r *Renderer) generateRelsXML() ([]byte, error) {
	rels := &WRelationships{
		Relationships: []WRelationship{
			{
				ID:     "rId1",
				Type:   "http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles",
				Target: "styles.xml",
			},
			{
				ID:     "rId2",
				Type:   "http://schemas.openxmlformats.org/officeDocument/2006/relationships/settings",
				Target: "settings.xml",
			},
		},
	}

	return r.marshalXML(rels)
}

// marshalXML 序列化为 XML 并添加命名空间
func (r *Renderer) marshalXML(v interface{}) ([]byte, error) {
	// 添加 XML 声明
	buf := &bytes.Buffer{}

	// 序列化为 XML
	data, err := xml.Marshal(v)
	if err != nil {
		return nil, err
	}

	// 写入 XML 声明
	buf.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	buf.Write(data)

	return buf.Bytes(), nil
}

// StyleSheet 样式表管理
type StyleSheet struct {
	styles map[string]*WStyle
}

// NewStyleSheet 创建新样式表
func NewStyleSheet() *StyleSheet {
	return &StyleSheet{
		styles: make(map[string]*WStyle),
	}
}

// AddStyle 添加样式
func (s *StyleSheet) AddStyle(style *WStyle) {
	s.styles[style.ID] = style
}

// GetStyle 获取样式
func (s *StyleSheet) GetStyle(id string) (*WStyle, bool) {
	style, ok := s.styles[id]
	return style, ok
}

// Word XML 结构定义

// WDocument Word 文档
type WDocument struct {
	XMLName xml.Name `xml:"document"`
	Body    *WBody   `xml:"body"`
}

// WBody 文档主体
type WBody struct {
	Paragraphs []WParagraph `xml:"p"`
	Tables     []WTable     `xml:"tbl"`
	Section    WSection     `xml:"sectPr"`
}

// WParagraph 段落
type WParagraph struct {
	Properties *WParagraphProperties `xml:"pPr,omitempty"`
	Runs       []*WRun               `xml:"r"`
}

// WParagraphProperties 段落属性
type WParagraphProperties struct {
	Alignment *string `xml:"jc,omitempty"`
	Style     *string `xml:"pStyle,omitempty"`
	Spacing   *WSpacing `xml:"spacing,omitempty"`
	Indent    *WIndent `xml:"ind,omitempty"`
}

// WSpacing 间距
type WSpacing struct {
	Before   string `xml:"before,attr,omitempty"`
	After    string `xml:"after,attr,omitempty"`
	Line     string `xml:"line,attr,omitempty"`
	LineRule string `xml:"lineRule,attr,omitempty"`
}

// WIndent 缩进
type WIndent struct {
	Left      string `xml:"left,attr,omitempty"`
	Right     string `xml:"right,attr,omitempty"`
	FirstLine string `xml:"firstLine,attr,omitempty"`
}

// WRun 文本运行
type WRun struct {
	Properties *WRunProperties `xml:"rPr,omitempty"`
	Text       string          `xml:"t"`
}

// WRunProperties 文本运行属性
type WRunProperties struct {
	Bold       *WOnOff       `xml:"b,omitempty"`
	Italic     *WOnOff       `xml:"i,omitempty"`
	Underline  *WUnderline    `xml:"u,omitempty"`
	FontSize   *WFontSize     `xml:"sz,omitempty"`
	FontFamily *WFontFamily   `xml:"rFonts,omitempty"`
	Color      *WColor        `xml:"color,omitempty"`
}

// WOnOff 开关类型（用于粗体、斜体等）
type WOnOff struct {
	Val string `xml:"val,attr,omitempty"`
}

// WUnderline 下划线
type WUnderline struct {
	Val string `xml:"val,attr,omitempty"`
}

// WFontSize 字体大小
type WFontSize struct {
	Val string `xml:"val,attr,omitempty"`
}

// WFontFamily 字体家族
type WFontFamily struct {
	ASCII string `xml:"ascii,attr,omitempty"`
}

// WColor 颜色
type WColor struct {
	Val string `xml:"val,attr,omitempty"`
}

// WTable 表格
type WTable struct {
	Properties *WTableProperties `xml:"tblPr,omitempty"`
	Rows       []WRow            `xml:"tr"`
}

// WTableProperties 表格属性
type WTableProperties struct {
	Width   string `xml:"tblW"`
	Style   string `xml:"tblStyle,omitempty"`
	Borders *WTableBorders `xml:"tblBorders,omitempty"`
}

// WTableBorders 表格边框
type WTableBorders struct {
	Top    *WBorder `xml:"top"`
	Left   *WBorder `xml:"left"`
	Bottom *WBorder `xml:"bottom"`
	Right  *WBorder `xml:"right"`
}

// WBorder 边框
type WBorder struct {
	Val   string `xml:"val,attr"`
	Sz    string `xml:"sz,attr"`
	Color string `xml:"color,attr"`
}

// WRow 表格行
type WRow struct {
	Cells []WCell `xml:"tc"`
}

// WCell 单元格
type WCell struct {
	Properties *WCellProperties `xml:"tcPr,omitempty"`
	Paragraphs []WParagraph    `xml:"p"`
}

// WCellProperties 单元格属性
type WCellProperties struct {
	Width      string `xml:"tcW"`
	GridSpan   string `xml:"gridSpan,attr,omitempty"`
	VMerge     string `xml:"vMerge,attr,omitempty"`
	Background string `xml:"shd,omitempty"`
}

// WSection 节
type WSection struct {
	// 节属性
}

// WStyles 样式定义
type WStyles struct {
	DocDefaults *WDocDefaults `xml:"docDefaults"`
	Styles      []WStyle      `xml:"style"`
}

// WDocDefaults 默认样式
type WDocDefaults struct {
	RunDefaults *WRunDefaults `xml:"rPrDefault"`
}

// WRunDefaults 文本运行默认样式
type WRunDefaults struct {
	Properties *WRunProperties `xml:"rPr"`
}

// WStyle 样式
type WStyle struct {
	ID   string `xml:"styleId,attr"`
	Type string `xml:"type,attr"`
	Name string `xml:"name,attr"`
}

// WSettings 设置
type WSettings struct {
	// 设置
}

// WRelationships 关系定义
type WRelationships struct {
	Relationships []WRelationship `xml:"Relationship"`
}

// WRelationship 关系
type WRelationship struct {
	ID     string `xml:"Id,attr"`
	Type   string `xml:"Type,attr"`
	Target string `xml:"Target,attr"`
}

// RenderToFile 渲染文档到文件的便捷函数
func RenderToFile(doc domain.Document, path string) error {
	renderer := NewRenderer(doc)
	return renderer.Render(path)
}

// RenderToWriter 渲染文档到 io.Writer 的便捷函数
func RenderToWriter(doc domain.Document, w io.Writer) error {
	renderer := NewRenderer(doc)
	return renderer.RenderToWriter(w)
}

// RenderToBytes 渲染文档到字节的便捷函数
func RenderToBytes(doc domain.Document) ([]byte, error) {
	buf := &bytes.Buffer{}
	err := RenderToWriter(doc, buf)
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// 辅助函数

// StringPtr 返回字符串指针
func StringPtr(s string) *string {
	return &s
}

// JoinNamespaces 连接命名空间
func JoinNamespaces(namespaces ...string) string {
	return strings.Join(namespaces, " ")
}
