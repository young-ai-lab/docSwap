// Package api 提供文档处理的 Builder 模式 API。
//
// Builder 模式提供了一种流畅、链式的方式来构建文档，使代码更加清晰和易读。
//
// # 快速开始
//
//	doc, err := NewDocumentBuilder().
//	    AddParagraph().
//	        Text("Hello, World!").
//	        Bold().
//	        FontSize(16).
//	        End().
//	    AddTable(3, 2).
//	        SetStyle("TableGrid").
//	        End().
//	    Build()
//
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	doc.Save("output.docx")
package api

import (
	"fmt"

	"github.com/zhangyang/docSwap/domain"
	"github.com/zhangyang/docSwap/internal/core"
)

// DocumentBuilder 文档建造者
type DocumentBuilder struct {
	doc        domain.Document
	title      string
	author     string
	subject    string
	keywords   string
	comments   string
	lastError  error
}

// NewDocumentBuilder 创建一个新的文档建造者
func NewDocumentBuilder() *DocumentBuilder {
	return &DocumentBuilder{
		doc: core.NewDocument(),
	}
}

// WithTitle 设置文档标题
func (b *DocumentBuilder) WithTitle(title string) *DocumentBuilder {
	b.title = title
	b.doc.SetTitle(title)
	return b
}

// WithAuthor 设置文档作者
func (b *DocumentBuilder) WithAuthor(author string) *DocumentBuilder {
	b.author = author
	b.doc.SetAuthor(author)
	return b
}

// WithSubject 设置文档主题
func (b *DocumentBuilder) WithSubject(subject string) *DocumentBuilder {
	b.subject = subject
	b.doc.SetSubject(subject)
	return b
}

// WithKeywords 设置文档关键词
func (b *DocumentBuilder) WithKeywords(keywords string) *DocumentBuilder {
	b.keywords = keywords
	b.doc.SetKeywords(keywords)
	return b
}

// WithComments 设置文档注释
func (b *DocumentBuilder) WithComments(comments string) *DocumentBuilder {
	b.comments = comments
	b.doc.SetComments(comments)
	return b
}

// AddParagraph 添加一个新段落并返回段落建造者
func (b *DocumentBuilder) AddParagraph() *ParagraphBuilder {
	para, err := b.doc.AddParagraph()
	if err != nil {
		b.lastError = err
		return &ParagraphBuilder{builder: b, para: nil, err: err}
	}
	return &ParagraphBuilder{builder: b, para: para, err: nil}
}

// AddTable 添加一个新表格并返回表格建造者
func (b *DocumentBuilder) AddTable(rows, cols int) *TableBuilder {
	table, err := b.doc.AddTable(rows, cols)
	if err != nil {
		b.lastError = err
		return &TableBuilder{builder: b, table: nil, err: err}
	}
	return &TableBuilder{builder: b, table: table, err: nil}
}

// AddImage 添加一个新图片
func (b *DocumentBuilder) AddImage(path string) *DocumentBuilder {
	_, err := b.doc.AddImage(path)
	if err != nil {
		b.lastError = err
	}
	return b
}

// AddSection 添加一个新节
func (b *DocumentBuilder) AddSection() *DocumentBuilder {
	_, err := b.doc.AddSection()
	if err != nil {
		b.lastError = err
	}
	return b
}

// Build 构建文档并返回
func (b *DocumentBuilder) Build() (domain.Document, error) {
	if b.lastError != nil {
		return nil, b.lastError
	}
	return b.doc, nil
}

// BuildAndSave 构建文档并保存到指定路径
func (b *DocumentBuilder) BuildAndSave(path string) error {
	doc, err := b.Build()
	if err != nil {
		return err
	}
	return doc.Save(path)
}

// ParagraphBuilder 段落建造者
type ParagraphBuilder struct {
	builder *DocumentBuilder
	para    domain.Paragraph
	err     error
}

// Text 添加文本
func (p *ParagraphBuilder) Text(text string) *ParagraphBuilder {
	if p.err != nil || p.para == nil {
		return p
	}

	run, err := p.para.AddRun()
	if err != nil {
		p.err = err
		return p
	}

	run.SetText(text)
	return p
}

// AddRun 添加一个新的文本运行并返回运行建造者
func (p *ParagraphBuilder) AddRun() *RunBuilder {
	if p.err != nil || p.para == nil {
		return &RunBuilder{paraBuilder: p, run: nil, err: p.err}
	}

	run, err := p.para.AddRun()
	if err != nil {
		p.err = err
		return &RunBuilder{paraBuilder: p, run: nil, err: err}
	}

	return &RunBuilder{paraBuilder: p, run: run, err: nil}
}

// End 结束段落构建，返回文档建造者
func (p *ParagraphBuilder) End() *DocumentBuilder {
	return p.builder
}

// Error 返回构建过程中的错误
func (p *ParagraphBuilder) Error() error {
	return p.err
}

// RunBuilder 文本运行建造者
type RunBuilder struct {
	paraBuilder *ParagraphBuilder
	run         domain.Run
	err         error
}

// Text 设置文本内容
func (r *RunBuilder) Text(text string) *RunBuilder {
	if r.err != nil || r.run == nil {
		return r
	}

	r.run.SetText(text)
	return r
}

// AddText 追加文本
func (r *RunBuilder) AddText(text string) *RunBuilder {
	if r.err != nil || r.run == nil {
		return r
	}

	r.run.AddText(text)
	return r
}

// Bold 设置粗体
func (r *RunBuilder) Bold() *RunBuilder {
	if r.err != nil || r.run == nil {
		return r
	}

	r.run.SetBold(true)
	return r
}

// Italic 设置斜体
func (r *RunBuilder) Italic() *RunBuilder {
	if r.err != nil || r.run == nil {
		return r
	}

	r.run.SetItalic(true)
	return r
}

// Underline 设置下划线
func (r *RunBuilder) Underline() *RunBuilder {
	if r.err != nil || r.run == nil {
		return r
	}

	// TODO: 需要在 domain.Run 接口中添加 SetUnderline 方法
	// r.run.SetUnderline(domain.UnderlineSingle)
	return r
}

// FontSize 设置字体大小
func (r *RunBuilder) FontSize(size float64) *RunBuilder {
	if r.err != nil || r.run == nil {
		return r
	}

	r.run.SetFontSize(size)
	return r
}

// Font 设置字体
func (r *RunBuilder) Font(name string) *RunBuilder {
	if r.err != nil || r.run == nil {
		return r
	}

	r.run.SetFont(name)
	return r
}

// Color 设置颜色
func (r *RunBuilder) Color(color uint64) *RunBuilder {
	if r.err != nil || r.run == nil {
		return r
	}

	r.run.SetColor(color)
	return r
}

// Highlight 设置高亮颜色
func (r *RunBuilder) Highlight(color uint64) *RunBuilder {
	if r.err != nil || r.run == nil {
		return r
	}

	r.run.SetHighlight(color)
	return r
}

// End 结束运行构建，返回段落建造者
func (r *RunBuilder) End() *ParagraphBuilder {
	return r.paraBuilder
}

// Error 返回构建过程中的错误
func (r *RunBuilder) Error() error {
	return r.err
}

// TableBuilder 表格建造者
type TableBuilder struct {
	builder *DocumentBuilder
	table   domain.Table
	err     error
}

// SetStyle 设置表格样式
func (t *TableBuilder) SetStyle(style string) *TableBuilder {
	if t.err != nil || t.table == nil {
		return t
	}

	// TODO: 需要在 domain.Table 接口中添加 SetStyle 方法
	// t.table.SetStyle(style)
	return t
}

// SetBorders 设置表格边框
func (t *TableBuilder) SetBorders(style string) *TableBuilder {
	if t.err != nil || t.table == nil {
		return t
	}

	// TODO: 需要在 domain.Table 接口中添加 SetBorders 方法
	// t.table.SetBorders(style)
	return t
}

// AddRow 添加一行并返回行建造者
func (t *TableBuilder) AddRow() *RowBuilder {
	if t.err != nil || t.table == nil {
		return &RowBuilder{tableBuilder: t, row: nil, err: t.err}
	}

	// TODO: 需要在 domain.Table 接口中添加 AddRow 方法
	// row, err := t.table.AddRow()
	// if err != nil {
	//     t.err = err
	//     return &RowBuilder{tableBuilder: t, row: nil, err: err}
	// }
	// return &RowBuilder{tableBuilder: t, row: row, err: nil}

	return &RowBuilder{tableBuilder: t, row: nil, err: fmt.Errorf("not implemented")}
}

// End 结束表格构建，返回文档建造者
func (t *TableBuilder) End() *DocumentBuilder {
	return t.builder
}

// Error 返回构建过程中的错误
func (t *TableBuilder) Error() error {
	return t.err
}

// RowBuilder 表格行建造者
type RowBuilder struct {
	tableBuilder *TableBuilder
	row          domain.Row
	err          error
}

// AddCell 添加一个单元格并返回单元格建造者
func (r *RowBuilder) AddCell() *CellBuilder {
	if r.err != nil || r.row == nil {
		return &CellBuilder{rowBuilder: r, cell: nil, err: r.err}
	}

	// TODO: 需要在 domain.Row 接口中添加 AddCell 方法
	// cell, err := r.row.AddCell()
	// if err != nil {
	//     r.err = err
	//     return &CellBuilder{rowBuilder: r, cell: nil, err: err}
	// }
	// return &CellBuilder{rowBuilder: r, cell: cell, err: nil}

	return &CellBuilder{rowBuilder: r, cell: nil, err: fmt.Errorf("not implemented")}
}

// End 结束行构建，返回表格建造者
func (r *RowBuilder) End() *TableBuilder {
	return r.tableBuilder
}

// Error 返回构建过程中的错误
func (r *RowBuilder) Error() error {
	return r.err
}

// CellBuilder 单元格建造者
type CellBuilder struct {
	rowBuilder *RowBuilder
	cell       domain.Cell
	err        error
}

// AddParagraph 添加一个段落并返回段落建造者
func (c *CellBuilder) AddParagraph() *ParagraphBuilder {
	if c.err != nil || c.cell == nil {
		return &ParagraphBuilder{builder: nil, para: nil, err: c.err}
	}

	para, err := c.cell.AddParagraph()
	if err != nil {
		c.err = err
		return &ParagraphBuilder{builder: nil, para: nil, err: err}
	}

	return &ParagraphBuilder{builder: nil, para: para, err: nil}
}

// SetBackground 设置背景颜色
func (c *CellBuilder) SetBackground(color uint64) *CellBuilder {
	if c.err != nil || c.cell == nil {
		return c
	}

	c.cell.SetBackground(color)
	return c
}

// SetWidth 设置宽度
func (c *CellBuilder) SetWidth(width float64, unit string) *CellBuilder {
	if c.err != nil || c.cell == nil {
		return c
	}

	c.cell.SetWidth(width, unit)
	return c
}

// End 结束单元格构建，返回行建造者
func (c *CellBuilder) End() *RowBuilder {
	return c.rowBuilder
}

// Error 返回构建过程中的错误
func (c *CellBuilder) Error() error {
	return c.err
}

// 便捷函数

// CreateDocument 快速创建简单文档
func CreateDocument(fn func(*DocumentBuilder)) (domain.Document, error) {
	builder := NewDocumentBuilder()
	fn(builder)
	return builder.Build()
}

// CreateAndSaveDocument 创建并保存文档
func CreateAndSaveDocument(path string, fn func(*DocumentBuilder)) error {
	doc, err := CreateDocument(fn)
	if err != nil {
		return err
	}
	return doc.Save(path)
}
