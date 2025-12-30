package htmlparser

import (
	"fmt"
	"io"
	"regexp"
	"strings"

	"github.com/zhangyang/docSwap/domain"
	"github.com/zhangyang/docSwap/internal/core"
)

// Parser HTML 解析器实现
type Parser struct{}

// NewParser 创建新的 HTML 解析器
func NewParser() domain.HTMLParser {
	return &Parser{}
}

// Parse 解析 HTML 字符串，返回 Document
func (p *Parser) Parse(html string) (domain.Document, error) {
	doc := core.NewDocument()

	// 简单解析：提取文本内容
	lines := p.splitIntoLines(html)

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// 跳过 HTML 标签行
		if p.isHTMLTag(line) {
			continue
		}

		// 提取文本内容
		text := p.extractText(line)
		if text == "" {
			continue
		}

		// 添加到文档
		para, err := doc.AddParagraph()
		if err != nil {
			return nil, err
		}

		run, err := para.AddRun()
		if err != nil {
			return nil, err
		}

		run.SetText(text)
	}

	return doc, nil
}

// ParseReader 从 io.Reader 解析 HTML
func (p *Parser) ParseReader(r io.Reader) (domain.Document, error) {
	// TODO: 实现
	return nil, fmt.Errorf("ParseReader not implemented")
}

// ParseFile 从文件解析 HTML
func (p *Parser) ParseFile(path string) (domain.Document, error) {
	// TODO: 实现
	return nil, fmt.Errorf("ParseFile not implemented")
}

// splitIntoLines 将 HTML 分割成行
func (p *Parser) splitIntoLines(html string) []string {
	return strings.Split(html, "\n")
}

// isHTMLTag 检查是否是 HTML 标签行
func (p *Parser) isHTMLTag(line string) bool {
	trimmed := strings.TrimSpace(line)
	if len(trimmed) == 0 {
		return false
	}

	// 检查是否以 < 开头且不包含文本内容
	if strings.HasPrefix(trimmed, "<") && !strings.Contains(trimmed, ">") {
		return true
	}

	// 检查常见的 HTML 标签
	htmlTags := []string{
		"<!DOCTYPE", "<html", "<head", "</head", "<body", "</body",
		"<meta", "<title", "</title", "<style", "</style",
		"<link", "<script", "</script",
	}

	for _, tag := range htmlTags {
		if strings.HasPrefix(trimmed, tag) {
			return true
		}
	}

	return false
}

// extractText 从 HTML 行中提取文本
func (p *Parser) extractText(line string) string {
	// 移除 HTML 标签
	re := regexp.MustCompile(`<[^>]*>`)
	text := re.ReplaceAllString(line, "")

	// 清理文本
	text = strings.TrimSpace(text)
	text = strings.ReplaceAll(text, "&nbsp;", " ")
	text = strings.ReplaceAll(text, "&lt;", "<")
	text = strings.ReplaceAll(text, "&gt;", ">")
	text = strings.ReplaceAll(text, "&amp;", "&")
	text = strings.ReplaceAll(text, "&quot;", "\"")

	return text
}
