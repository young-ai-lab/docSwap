package html

import (
	"fmt"
	"strings"

	"github.com/zhangyang/docSwap/domain"
)

// Renderer HTML 渲染器实现
type Renderer struct {
	indent string
}

// NewRenderer 创建新的 HTML 渲染器
func NewRenderer() domain.HTMLRenderer {
	return &Renderer{
		indent: "  ",
	}
}

// Render 将 Document 渲染为 HTML 字符串
func (r *Renderer) Render(doc domain.Document) (string, error) {
	options := domain.DefaultHTMLOptions()
	return r.RenderWithOptions(doc, options)
}

// RenderWithOptions 使用选项渲染 Document
func (r *Renderer) RenderWithOptions(doc domain.Document, options *domain.HTMLOptions) (string, error) {
	var sb strings.Builder

	// HTML 头部
	sb.WriteString("<!DOCTYPE html>\n")
	sb.WriteString("<html lang=\"zh-CN\">\n")
	sb.WriteString("<head>\n")
	sb.WriteString(r.indent + `<meta charset="utf-8">` + "\n")
	sb.WriteString(r.indent + `<meta name="viewport" content="width=device-width, initial-scale=1.0">` + "\n")

	// 标题
	title := options.Title
	if title == "" {
		title = doc.Title()
		if title == "" {
			title = "Document"
		}
	}
	sb.WriteString(r.indent + fmt.Sprintf("<title>%s</title>\n", title))

	// 样式
	if options.IncludeStyles {
		sb.WriteString(r.indent + "<style>\n")
		sb.WriteString(r.getStyles())
		sb.WriteString(r.indent + "</style>\n")
	}

	sb.WriteString("</head>\n")
	sb.WriteString("<body>\n\n")

	// 文档内容
	r.renderDocumentContent(doc, &sb, options)

	sb.WriteString("\n</body>\n")
	sb.WriteString("</html>\n")

	return sb.String(), nil
}

// RenderToFile 将 Document 渲染并保存到文件
func (r *Renderer) RenderToFile(doc domain.Document, path string, options *domain.HTMLOptions) error {
	_, err := r.RenderWithOptions(doc, options)
	if err != nil {
		return err
	}

	// 写入文件
	// TODO: 实现 HTML 文件保存
	return fmt.Errorf("save to file not implemented")
}

// renderDocumentContent 渲染文档内容
func (r *Renderer) renderDocumentContent(doc domain.Document, sb *strings.Builder, options *domain.HTMLOptions) {
	// 渲染所有段落
	for _, para := range doc.Paragraphs() {
		r.renderParagraph(para, sb, 1)
	}

	// 渲染所有表格
	for _, table := range doc.Tables() {
		r.renderTable(table, sb, 1)
	}

	// TODO: 渲染图片
}

// renderParagraph 渲染段落
func (r *Renderer) renderParagraph(para domain.Paragraph, sb *strings.Builder, level int) {
	indent := strings.Repeat(r.indent, level)

	// 获取对齐方式
	align := r.getAlignment(para)

	// 获取段落文本
	text := para.Text()
	if text == "" {
		sb.WriteString(fmt.Sprintf("%s<p%s></p>\n", indent, align))
		return
	}

	// 检查是否是标题
	if r.isHeading(para) {
		level := r.getHeadingLevel(para)
		sb.WriteString(fmt.Sprintf("%s<h%d>%s</h%d>\n", indent, level, text, level))
		return
	}

	// 普通段落
	sb.WriteString(fmt.Sprintf("%s<p%s>%s</p>\n", indent, align, text))
}

// renderTable 渲染表格
func (r *Renderer) renderTable(table domain.Table, sb *strings.Builder, level int) {
	indent := strings.Repeat(r.indent, level)

	sb.WriteString(fmt.Sprintf("%s<table>\n", indent))

	// 渲染表格行
	for i := 0; i < table.RowCount(); i++ {
		row := table.Row(i)
		r.renderTableRow(row, sb, level+1, i == 0)
	}

	sb.WriteString(fmt.Sprintf("%s</table>\n", indent))
}

// renderTableRow 渲染表格行
func (r *Renderer) renderTableRow(row domain.Row, sb *strings.Builder, level int, isHeader bool) {
	indent := strings.Repeat(r.indent, level)
	tag := "tr"
	if isHeader {
		tag = "thead"
	}

	sb.WriteString(fmt.Sprintf("%s<%s>\n", indent, tag))

	for j := 0; j < len(row.Cells()); j++ {
		cell := row.Cells()[j]
		cellIndent := strings.Repeat(r.indent, level+1)

		if isHeader {
			sb.WriteString(fmt.Sprintf("%s<th>%s</th>\n", cellIndent, cell.Text()))
		} else {
			sb.WriteString(fmt.Sprintf("%s<td>%s</td>\n", cellIndent, cell.Text()))
		}
	}

	sb.WriteString(fmt.Sprintf("%s</%s>\n", indent, tag))
}

// getAlignment 获取对齐方式
func (r *Renderer) getAlignment(para domain.Paragraph) string {
	// TODO: 从段落获取对齐方式
	// 目前默认为左对齐
	return ""
}

// isHeading 检查是否是标题
func (r *Renderer) isHeading(para domain.Paragraph) bool {
	// TODO: 检查段落样式或字体大小来判断是否是标题
	// 目前简单判断：粗体且单独一行
	runs := para.Runs()
	if len(runs) > 0 {
		return runs[0].IsBold() && len(runs) == 1
	}
	return false
}

// getHeadingLevel 获取标题级别
func (r *Renderer) getHeadingLevel(para domain.Paragraph) int {
	// TODO: 根据字体大小判断标题级别
	// 目前默认为 1
	return 1
}

// getStyles 获取 CSS 样式
func (r *Renderer) getStyles() string {
	return `    body {
      font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif;
      line-height: 1.6;
      max-width: 800px;
      margin: 0 auto;
      padding: 20px;
      color: #333;
    }

    p {
      margin-bottom: 1em;
    }

    h1, h2, h3, h4, h5, h6 {
      margin-top: 1.5em;
      margin-bottom: 0.5em;
      font-weight: bold;
    }

    h1 {
      font-size: 2em;
      border-bottom: 2px solid #eee;
      padding-bottom: 0.3em;
    }

    h2 {
      font-size: 1.5em;
      border-bottom: 1px solid #eee;
      padding-bottom: 0.3em;
    }

    h3 {
      font-size: 1.25em;
    }

    table {
      border-collapse: collapse;
      width: 100%;
      margin-bottom: 1.5em;
    }

    thead {
      background-color: #f2f2f2;
    }

    th, td {
      border: 1px solid #ddd;
      padding: 8px;
      text-align: left;
    }

    th {
      font-weight: bold;
    }

    tr:nth-child(even) {
      background-color: #f9f9f9;
    }

    img {
      max-width: 100%;
      height: auto;
    }

    code {
      background-color: #f4f4f4;
      padding: 2px 4px;
      border-radius: 3px;
      font-family: "Courier New", monospace;
    }

    pre {
      background-color: #f4f4f4;
      padding: 1em;
      border-radius: 5px;
      overflow-x: auto;
    }

    pre code {
      background-color: transparent;
      padding: 0;
    }
`
}
