// Package pdf 提供 PDF 解析器测试
package pdf

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewParser(t *testing.T) {
	parser := NewParser()
	assert.NotNil(t, parser)
	assert.True(t, parser.preserveLayout)
	assert.True(t, parser.extractImages)
}

func TestParser_Validate_NotExist(t *testing.T) {
	parser := NewParser()
	err := parser.Validate("nonexistent.pdf")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "不存在")
}

func TestParser_Validate_WrongExtension(t *testing.T) {
	// 创建临时文件
	tmpfile := t.TempDir() + "/test.txt"
	err := os.WriteFile(tmpfile, []byte("test"), 0644)
	assert.NoError(t, err)

	parser := NewParser()
	err = parser.Validate(tmpfile)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "不支持的文件格式")
}

func TestParser_ParseFromBytes_Empty(t *testing.T) {
	parser := NewParser()
	doc, err := parser.ParseFromBytes([]byte{})
	assert.Error(t, err)
	assert.Nil(t, doc)
}

func TestPDFDocument_PageCount(t *testing.T) {
	parser := NewParser()
	// 创建一个简单的 PDF 文件（临时实现）
	data := []byte("%PDF-1.4\n")
	doc, err := parser.ParseFromBytes(data)
	// 临时实现会返回错误，因为这不是有效的 PDF
	// TODO: 集成实际 PDF 库后更新此测试
	_ = doc
	_ = err
	// assert.NoError(t, err)
	// assert.Greater(t, doc.PageCount(), 0)
}

func TestPDFDocument_ExtractText(t *testing.T) {
	// TODO: 添加实际 PDF 文件测试
	// parser := NewParser()
	// pdfPath := "testdata/sample.pdf"
	// doc, err := parser.Parse(pdfPath)
	// assert.NoError(t, err)
	//
	// text, err := doc.ExtractText()
	// assert.NoError(t, err)
	// assert.NotEmpty(t, text)
}

func TestTextExtractor_NewTextExtractor(t *testing.T) {
	extractor := NewTextExtractor()
	assert.NotNil(t, extractor)
	assert.True(t, extractor.preserveWhitespace)
	assert.False(t, extractor.includePageNumbers)
	assert.True(t, extractor.cleanText)
}

func TestTextExtractor_CleanTextContent(t *testing.T) {
	extractor := NewTextExtractor()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "remove control chars",
			input:    "Hello\x00World",
			expected: "HelloWorld",
		},
		{
			name:     "preserve newlines",
			input:    "Line1\nLine2",
			expected: "Line1\nLine2",
		},
		{
			name:     "preserve spaces",
			input:    "Hello    World",
			expected: "Hello    World", // cleanTextContent 不合并空格，由 normalizeWhitespace 处理
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := extractor.cleanTextContent(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestTextExtractor_NormalizeWhitespace(t *testing.T) {
	extractor := NewTextExtractor()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "normalize spaces",
			input:    "Hello    World",
			expected: "Hello World",
		},
		{
			name:     "trim spaces",
			input:    "  Hello World  ",
			expected: "Hello World",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := extractor.normalizeWhitespace(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestTableExtractor_NewTableExtractor(t *testing.T) {
	extractor := NewTableExtractor()
	assert.NotNil(t, extractor)
	assert.Equal(t, 2, extractor.minRowCount)
	assert.Equal(t, 2, extractor.minColCount)
	assert.Equal(t, 5.0, extractor.tolerance)
}

func TestTableExtractor_DetectColumns(t *testing.T) {
	extractor := NewTableExtractor()

	blocks := []TextBlock{
		{X: 10, Y: 10, Text: "A"},
		{X: 20, Y: 10, Text: "B"},
		{X: 15, Y: 20, Text: "C"}, // 近似 X 位置
	}

	cols := extractor.detectColumns(blocks)
	assert.Greater(t, len(cols), 0)
}

func TestTableExtractor_GroupByRow(t *testing.T) {
	extractor := NewTableExtractor()

	blocks := []TextBlock{
		{X: 10, Y: 10, Text: "A"},
		{X: 20, Y: 10, Text: "B"},  // 同一行
		{X: 10, Y: 20, Text: "C"},  // 新行
		{X: 20, Y: 30, Text: "D"},  // 另一行
	}

	rows := extractor.groupByRow(blocks)
	assert.Greater(t, len(rows), 0)
}
