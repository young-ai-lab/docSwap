// Package markdown 提供 Markdown 文档渲染功能。
//
// 将 domain.Document 转换为 Markdown 格式。
package markdown

import (
	"io"
	"os"
	"strings"

	"github.com/zhangyang/docSwap/domain"
)

// Renderer Markdown 渲染器
type Renderer struct {
	doc domain.Document
}

// NewRenderer 创建一个新的 Markdown 渲染器
func NewRenderer(doc domain.Document) *Renderer {
	return &Renderer{doc: doc}
}

// Render 渲染文档为 Markdown 字符串
func (r *Renderer) Render() (string, error) {
	var buf strings.Builder

	// 渲染所有段落
	for _, para := range r.doc.Paragraphs() {
		if err := r.renderParagraph(&buf, para); err != nil {
			return "", err
		}
		buf.WriteString("\n\n")
	}

	// TODO: 渲染表格
	// for _, table := range r.doc.Tables() {
	//     if err := r.renderTable(&buf, table); err != nil {
	//         return "", err
	//     }
	//     buf.WriteString("\n\n")
	// }

	return strings.TrimSpace(buf.String()), nil
}

// RenderToWriter 渲染文档到 io.Writer
func (r *Renderer) RenderToWriter(w io.Writer) error {
	md, err := r.Render()
	if err != nil {
		return err
	}

	_, err = w.Write([]byte(md))
	return err
}

// RenderFile 渲染文档到文件
func (r *Renderer) RenderFile(path string) error {
	md, err := r.Render()
	if err != nil {
		return err
	}

	// 写入文件
	return os.WriteFile(path, []byte(md), 0644)
}

// renderParagraph 渲染段落
func (r *Renderer) renderParagraph(buf *strings.Builder, para domain.Paragraph) error {
	// 提取文本
	text := r.extractParagraphText(para)

	if text == "" {
		return nil
	}

	// TODO: 检测标题级别
	// 现在简单地将所有文本作为普通段落
	buf.WriteString(text)

	return nil
}

// renderTable 渲染表格
func (r *Renderer) renderTable(buf *strings.Builder, table domain.Table) error {
	// TODO: 实现表格渲染
	// Markdown 表格格式：
	// | Header 1 | Header 2 |
	// |----------|----------|
	// | Cell 1   | Cell 2   |
	return nil
}

// extractParagraphText 提取段落文本
func (r *Renderer) extractParagraphText(para domain.Paragraph) string {
	var text strings.Builder

	for _, run := range para.Runs() {
		text.WriteString(run.Text())
	}

	return text.String()
}

// RenderToFile 便捷函数：渲染文档到文件
func RenderToFile(doc domain.Document, path string) error {
	renderer := NewRenderer(doc)
	return renderer.RenderFile(path)
}

// RenderToString 便捷函数：渲染文档为字符串
func RenderToString(doc domain.Document) (string, error) {
	renderer := NewRenderer(doc)
	return renderer.Render()
}

// RenderToWriter 便捷函数：渲染文档到 io.Writer
func RenderToWriter(doc domain.Document, w io.Writer) error {
	renderer := NewRenderer(doc)
	return renderer.RenderToWriter(w)
}
