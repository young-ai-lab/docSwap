// Package markdown 提供 Markdown 文档解析功能。
//
// 使用 goldmark 库解析 Markdown 文件，并将其转换为 domain.Document 模型。
package markdown

import (
	"fmt"
	"os"
	"strings"

	"github.com/zhangyang/docSwap/domain"
	"github.com/zhangyang/docSwap/internal/core"
)

// Parser Markdown 文档解析器
type Parser struct{}

// NewParser 创建一个新的 Markdown 解析器
func NewParser() *Parser {
	return &Parser{}
}

// ParseFile 从文件解析 Markdown 文档
func (p *Parser) ParseFile(path string) (domain.Document, error) {
	// 读取文件内容
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	return p.ParseBytes(data)
}

// ParseBytes 从字节数组解析 Markdown 文档
func (p *Parser) ParseBytes(data []byte) (domain.Document, error) {
	// 创建新文档
	doc := core.NewDocument()

	// 按行分割并解析
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)

		// 跳过空行
		if line == "" {
			continue
		}

		// 简单解析：将每行作为一个段落
		para, err := doc.AddParagraph()
		if err != nil {
			return nil, err
		}

		run, err := para.AddRun()
		if err != nil {
			return nil, err
		}

		// 移除 Markdown 特殊字符
		text := line
		if strings.HasPrefix(text, "#") {
			// 移除标题标记
			text = strings.TrimLeft(text, "#")
			text = strings.TrimSpace(text)
		}

		run.SetText(text)
	}

	return doc, nil
}

// ParseString 从字符串解析 Markdown 文档
func (p *Parser) ParseString(s string) (domain.Document, error) {
	return p.ParseBytes([]byte(s))
}

// ParseFile 便捷函数：从文件解析 Markdown
func ParseFile(path string) (domain.Document, error) {
	parser := NewParser()
	return parser.ParseFile(path)
}

// ParseBytes 便捷函数：从字节数组解析 Markdown
func ParseBytes(data []byte) (domain.Document, error) {
	parser := NewParser()
	return parser.ParseBytes(data)
}

// ParseString 便捷函数：从字符串解析 Markdown
func ParseString(s string) (domain.Document, error) {
	return ParseBytes([]byte(s))
}
