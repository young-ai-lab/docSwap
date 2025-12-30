// Package pdf 提供 PDF 文本提取功能。
package pdf

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/zhangyang/docSwap/domain"
)

// TextExtractor PDF 文本提取器。
type TextExtractor struct {
	preserveWhitespace bool
	includePageNumbers bool
	cleanText          bool
}

// NewTextExtractor 创建新的文本提取器。
func NewTextExtractor() *TextExtractor {
	return &TextExtractor{
		preserveWhitespace: true,
		includePageNumbers: false,
		cleanText:          true,
	}
}

// ExtractFromDocument 从整个文档提取文本。
func (e *TextExtractor) ExtractFromDocument(doc domain.PDFDocument, options *domain.PDFExtractOptions) (string, error) {
	var result strings.Builder

	pages := doc.Pages()
	pageCount := len(pages)

	for i, page := range pages {
		// 提取页面文本
		text, err := e.extractFromPage(page)
		if err != nil {
			return "", err
		}

		// 添加页码
		if options != nil && options.IncludePageNumbers {
			result.WriteString(fmt.Sprintf("--- 第 %d 页 ---\n", i+1))
		}

		// 添加文本
		result.WriteString(text)

		// 页面之间添加换行
		if i < pageCount-1 && options != nil && options.Concatenate {
			result.WriteString("\n\n")
		}
	}

	return result.String(), nil
}

// ExtractFromPage 从单个页面提取文本。
func (e *TextExtractor) ExtractFromPage(page domain.PDFPage) (string, error) {
	return e.extractFromPage(page)
}

// extractFromPage 内部方法：从页面提取文本。
func (e *TextExtractor) extractFromPage(page domain.PDFPage) (string, error) {
	text := page.Text()

	if e.cleanText {
		text = e.cleanTextContent(text)
	}

	if !e.preserveWhitespace {
		text = e.normalizeWhitespace(text)
	}

	return text, nil
}

// cleanTextContent 清理文本内容。
func (e *TextExtractor) cleanTextContent(text string) string {
	// 移除控制字符（除了换行和制表符）
	text = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' || r == '\r' {
			return r
		}
		if unicode.IsControl(r) {
			return -1
		}
		if unicode.IsSpace(r) && r != ' ' {
			return ' '
		}
		return r
	}, text)

	return text
}

// normalizeWhitespace 标准化空白字符。
func (e *TextExtractor) normalizeWhitespace(text string) string {
	// 替换多个空格为单个空格
	space := regexp.MustCompile(`\s+`)
	text = space.ReplaceAllString(text, " ")

	// 去除首尾空白
	text = strings.TrimSpace(text)

	return text
}

// ExtractTextBlocks 提取文本块（段落）。
func (e *TextExtractor) ExtractTextBlocks(page domain.PDFPage) ([]string, error) {
	text, err := e.extractFromPage(page)
	if err != nil {
		return nil, err
	}

	// 按双换行符分割段落
	blocks := strings.Split(text, "\n\n")

	var result []string
	for _, block := range blocks {
		block = strings.TrimSpace(block)
		if block != "" {
			result = append(result, block)
		}
	}

	return result, nil
}

// ExtractLines 提取文本行。
func (e *TextExtractor) ExtractLines(page domain.PDFPage) ([]string, error) {
	text, err := e.extractFromPage(page)
	if err != nil {
		return nil, err
	}

	// 按换行符分割
	lines := strings.Split(text, "\n")

	var result []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			result = append(result, line)
		}
	}

	return result, nil
}
