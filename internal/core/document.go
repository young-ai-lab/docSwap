// Package core 提供文档模型的内部实现。
//
// 这个包对 domain 定义的所有接口进行具体实现。
// 实现细节对外隐藏，确保依赖倒置原则。
package core

import (
	"fmt"
	"io"
	"path/filepath"
	"sync"

	"github.com/zhangyang/docSwap/domain"
	htmlrenderer "github.com/zhangyang/docSwap/internal/renderer/html"
	"github.com/zhangyang/docSwap/internal/renderer/markdown"
	"github.com/zhangyang/docSwap/internal/renderer/word"
)

// document 是 Document 接口的内部实现。
type document struct {
	mu          sync.RWMutex
	title       string
	author      string
	subject     string
	keywords    string
	comments    string
	paragraphs  []domain.Paragraph
	tables      []domain.Table
	images      []domain.Image
	sections    []domain.Section
	numberings  []domain.Numbering
	nextNumID   int // 下一个编号定义的 ID
	templateProcessor domain.TemplateProcessor // 模板处理器
}

// NewDocument 创建一个新的文档实例。
func NewDocument() domain.Document {
	return &document{
		paragraphs:       make([]domain.Paragraph, 0),
		tables:           make([]domain.Table, 0),
		images:           make([]domain.Image, 0),
		sections:         make([]domain.Section, 0),
		numberings:       make([]domain.Numbering, 0),
		nextNumID:        1,
		templateProcessor: NewTemplateProcessor(),
	}
}

// AddParagraph 向文档添加一个新段落。
func (d *document) AddParagraph() (domain.Paragraph, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	para := NewParagraph()
	d.paragraphs = append(d.paragraphs, para)
	return para, nil
}

// AddTable 向文档添加一个新表格。
func (d *document) AddTable(rows, cols int) (domain.Table, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if rows <= 0 || cols <= 0 {
		return nil, fmt.Errorf("invalid table dimensions: rows=%d, cols=%d", rows, cols)
	}

	table := NewTable(rows, cols)
	d.tables = append(d.tables, table)
	return table, nil
}

// AddImage 向文档添加一个图片。
func (d *document) AddImage(path string) (domain.Image, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	img := NewImage(path)
	d.images = append(d.images, img)
	return img, nil
}

// AddSection 向文档添加一个新节。
func (d *document) AddSection() (domain.Section, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	section := NewSection()
	d.sections = append(d.sections, section)
	return section, nil
}

// AddNumbering 向文档添加一个新的编号定义。
func (d *document) AddNumbering() (domain.Numbering, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	num := NewNumbering(d.nextNumID)
	d.numberings = append(d.numberings, num)
	d.nextNumID++
	return num, nil
}

// Numberings 返回文档中的所有编号定义。
func (d *document) Numberings() []domain.Numbering {
	d.mu.RLock()
	defer d.mu.RUnlock()

	result := make([]domain.Numbering, len(d.numberings))
	copy(result, d.numberings)
	return result
}

// Paragraphs 返回文档中的所有段落。
func (d *document) Paragraphs() []domain.Paragraph {
	d.mu.RLock()
	defer d.mu.RUnlock()

	// 返回副本，避免外部修改
	result := make([]domain.Paragraph, len(d.paragraphs))
	copy(result, d.paragraphs)
	return result
}

// Tables 返回文档中的所有表格。
func (d *document) Tables() []domain.Table {
	d.mu.RLock()
	defer d.mu.RUnlock()

	result := make([]domain.Table, len(d.tables))
	copy(result, d.tables)
	return result
}

// Images 返回文档中的所有图片。
func (d *document) Images() []domain.Image {
	d.mu.RLock()
	defer d.mu.RUnlock()

	result := make([]domain.Image, len(d.images))
	copy(result, d.images)
	return result
}

// Sections 返回文档中的所有节。
func (d *document) Sections() []domain.Section {
	d.mu.RLock()
	defer d.mu.RUnlock()

	result := make([]domain.Section, len(d.sections))
	copy(result, d.sections)
	return result
}

// Save 将文档保存到指定路径。
func (d *document) Save(path string) error {
	// 根据扩展名选择渲染器
	ext := filepath.Ext(path)
	switch ext {
	case ".md":
		return d.saveAsMarkdown(path)
	case ".docx":
		return d.saveAsWord(path)
	default:
		return fmt.Errorf("unsupported output format: %s", ext)
	}
}

// saveAsWord 保存为 Word 文档
func (d *document) saveAsWord(path string) error {
	renderer := word.NewRenderer(d)
	return renderer.Render(path)
}

// saveAsMarkdown 保存为 Markdown 文档
func (d *document) saveAsMarkdown(path string) error {
	renderer := markdown.NewRenderer(d)
	return renderer.RenderFile(path)
}

// SaveToWriter 将文档写入 io.Writer。
func (d *document) SaveToWriter(w io.Writer) error {
	renderer := word.NewRenderer(d)
	return renderer.RenderToWriter(w)
}

// Title 返回文档标题。
func (d *document) Title() string {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.title
}

// SetTitle 设置文档标题。
func (d *document) SetTitle(title string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.title = title
	return nil
}

// Author 返回文档作者。
func (d *document) Author() string {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.author
}

// SetAuthor 设置文档作者。
func (d *document) SetAuthor(author string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.author = author
	return nil
}

// Subject 返回文档主题。
func (d *document) Subject() string {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.subject
}

// SetSubject 设置文档主题。
func (d *document) SetSubject(subject string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.subject = subject
	return nil
}

// Keywords 返回文档关键词。
func (d *document) Keywords() string {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.keywords
}

// SetKeywords 设置文档关键词。
func (d *document) SetKeywords(keywords string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.keywords = keywords
	return nil
}

// Comments 返回文档注释。
func (d *document) Comments() string {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.comments
}

// SetComments 设置文档注释。
func (d *document) SetComments(comments string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.comments = comments
	return nil
}

// ========== 模板相关方法实现 ==========

// ReplaceVars 替换文档中的所有变量
func (d *document) ReplaceVars(vars map[string]string) error {
	options := domain.DefaultReplaceOptions()
	return d.ReplaceVarsWithOptions(vars, options)
}

// ReplaceVarsWithOptions 使用选项替换文档中的所有变量
func (d *document) ReplaceVarsWithOptions(vars map[string]string, options *domain.ReplaceOptions) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	// 遍历所有段落，替换变量
	for _, para := range d.paragraphs {
		if err := d.replaceVarsInParagraph(para, vars, options); err != nil {
			return err
		}
	}

	// 遍历所有表格，替换单元格中的变量
	for _, table := range d.tables {
		if err := d.replaceVarsInTable(table, vars, options); err != nil {
			return err
		}
	}

	// TODO: 处理页眉页脚中的变量（需要从 Section 中访问）

	return nil
}

// replaceVarsInParagraph 在段落中替换变量
func (d *document) replaceVarsInParagraph(para domain.Paragraph, vars map[string]string, options *domain.ReplaceOptions) error {
	// 遍历段落中的所有 Run
	for _, run := range para.Runs() {
		originalText := run.Text()

		// 使用模板处理器替换变量
		newText, replaced := d.templateProcessor.ReplaceInText(originalText, vars, options)

		// 只有在发生替换时才更新文本
		if replaced {
			if err := run.SetText(newText); err != nil {
				return err
			}
		}
	}

	return nil
}

// replaceVarsInTable 在表格中替换变量
func (d *document) replaceVarsInTable(table domain.Table, vars map[string]string, options *domain.ReplaceOptions) error {
	for i := 0; i < table.RowCount(); i++ {
		row := table.Row(i)
		for j := 0; j < len(row.Cells()); j++ {
			cell := row.Cells()[j]
			// 遍历单元格中的所有段落
			for _, para := range cell.Paragraphs() {
				if err := d.replaceVarsInParagraph(para, vars, options); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// FindVars 查找文档中的所有变量
func (d *document) FindVars() ([]string, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	// 使用 map 去重
	varMap := make(map[string]bool)

	// 遍历所有段落查找变量
	for _, para := range d.paragraphs {
		for _, run := range para.Runs() {
			text := run.Text()
			vars := d.templateProcessor.FindInText(text)
			for _, v := range vars {
				varMap[v] = true
			}
		}
	}

	// 遍历所有表格查找变量
	for _, table := range d.tables {
		for i := 0; i < table.RowCount(); i++ {
			row := table.Row(i)
			for j := 0; j < len(row.Cells()); j++ {
				cell := row.Cells()[j]
				for _, para := range cell.Paragraphs() {
					for _, run := range para.Runs() {
						text := run.Text()
						vars := d.templateProcessor.FindInText(text)
						for _, v := range vars {
							varMap[v] = true
						}
					}
				}
			}
		}
	}

	// 转换为切片
	result := make([]string, 0, len(varMap))
	for varName := range varMap {
		result = append(result, varName)
	}

	return result, nil
}

// SetVarFormat 设置变量占位符格式
func (d *document) SetVarFormat(prefix, suffix string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	// 类型断言以访问内部方法
	if tp, ok := d.templateProcessor.(*templateProcessor); ok {
		tp.SetVarFormat(prefix, suffix)
		return nil
	}

	return fmt.Errorf("failed to set variable format: processor type mismatch")
}

// ========== HTML 相关方法实现 ==========

// ToHTML 将文档转换为 HTML 字符串
func (d *document) ToHTML() (string, error) {
	options := domain.DefaultHTMLOptions()
	return d.ToHTMLWithOptions(options)
}

// ToHTMLWithOptions 将文档转换为 HTML，使用指定选项
func (d *document) ToHTMLWithOptions(options *domain.HTMLOptions) (string, error) {
	renderer := htmlrenderer.NewRenderer()
	return renderer.RenderWithOptions(d, options)
}

// SaveAsHTML 将文档保存为 HTML 文件
func (d *document) SaveAsHTML(path string) error {
	d.mu.RLock()
	defer d.mu.RUnlock()

	options := domain.DefaultHTMLOptions()
	renderer := htmlrenderer.NewRenderer()
	return renderer.RenderToFile(d, path, options)
}

// ParseFromHTML 从 HTML 字符串解析文档
// 注意：由于循环依赖问题，此方法的实现移到了 api 层
func (d *document) ParseFromHTML(htmlStr string) error {
	return fmt.Errorf("ParseFromHTML should be called from api layer to avoid circular import")
}

// ========== PDF 相关方法实现 ==========

// ToPDF 将文档转换为 PDF 字节数组
func (d *document) ToPDF() ([]byte, error) {
	options := domain.DefaultPDFRenderOptions()
	return d.ToPDFWithOptions(options)
}

// ToPDFWithOptions 将文档转换为 PDF，使用指定选项
func (d *document) ToPDFWithOptions(options *domain.PDFRenderOptions) ([]byte, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	// TODO: 集成实际的 PDF 渲染器
	// 需要导入 pdfrenderer 包
	// renderer := pdfrenderer.NewRenderer()
	// return renderer.Render(d, options)

	return nil, fmt.Errorf("PDF 渲染功能需要集成 PDF 生成库（如 gopdf 或 pdfcpu）")
}

// SaveAsPDF 将文档保存为 PDF 文件
func (d *document) SaveAsPDF(path string) error {
	d.mu.RLock()
	defer d.mu.RUnlock()

	// TODO: 集成实际的 PDF 渲染器
	// renderer := pdfrenderer.NewRenderer()
	// return renderer.RenderToFile(d, path, domain.DefaultPDFRenderOptions())

	return fmt.Errorf("PDF 文件保存功能需要集成 PDF 生成库（如 gopdf 或 pdfcpu）")
}

// ParseFromPDF 从 PDF 文件解析文档
// 注意：由于避免循环依赖，此方法需要从 api 层调用
func (d *document) ParseFromPDF(path string) error {
	return fmt.Errorf("ParseFromPDF should be called from api layer to avoid circular import")
}

// ParseFromPDFReader 从 io.Reader 解析 PDF 文档
// 注意：由于避免循环依赖，此方法需要从 api 层调用
func (d *document) ParseFromPDFReader(reader interface{}) error {
	return fmt.Errorf("ParseFromPDFReader should be called from api layer to avoid circular import")
}
