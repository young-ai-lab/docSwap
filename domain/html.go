package domain

import (
	"io"
)

// HTMLDocument HTML 文档接口
//
// 提供了 HTML 与内部文档模型之间的转换功能
type HTMLDocument interface {
	// ParseFromHTML 从 HTML 字符串解析文档
	ParseFromHTML(html string) error

	// ParseFromHTMLReader 从 io.Reader 解析 HTML
	ParseFromHTMLReader(r io.Reader) error

	// ToHTML 将文档转换为 HTML 字符串
	ToHTML() (string, error)

	// ToHTMLWithOptions 将文档转换为 HTML，使用指定选项
	ToHTMLWithOptions(options *HTMLOptions) (string, error)

	// SaveAsHTML 将文档保存为 HTML 文件
	SaveAsHTML(path string) error
}

// HTMLOptions HTML 转换选项
type HTMLOptions struct {
	// Indent 是否格式化 HTML（添加缩进）
	Indent bool

	// InlineCSS 是否内联 CSS（而非使用 <style> 标签）
	InlineCSS bool

	// IncludeStyles 是否包含样式信息
	IncludeStyles bool

	// IncludeImages 是否包含图片（base64 编码）
	IncludeImages bool

	// Title 文档标题（用于 <title> 标签）
	Title string

	// Encoding 字符编码，默认为 "utf-8"
	Encoding string
}

// DefaultHTMLOptions 返回默认的 HTML 转换选项
func DefaultHTMLOptions() *HTMLOptions {
	return &HTMLOptions{
		Indent:         true,
		InlineCSS:      false,
		IncludeStyles:  true,
		IncludeImages:  false,
		Title:          "",
		Encoding:       "utf-8",
	}
}

// HTMLParser HTML 解析器接口
type HTMLParser interface {
	// Parse 解析 HTML 字符串，返回 Document
	Parse(html string) (Document, error)

	// ParseReader 从 io.Reader 解析 HTML
	ParseReader(r io.Reader) (Document, error)

	// ParseFile 从文件解析 HTML
	ParseFile(path string) (Document, error)
}

// HTMLRenderer HTML 渲染器接口
type HTMLRenderer interface {
	// Render 将 Document 渲染为 HTML 字符串
	Render(doc Document) (string, error)

	// RenderWithOptions 使用选项渲染 Document
	RenderWithOptions(doc Document, options *HTMLOptions) (string, error)

	// RenderToFile 将 Document 渲染并保存到文件
	RenderToFile(doc Document, path string, options *HTMLOptions) error
}
