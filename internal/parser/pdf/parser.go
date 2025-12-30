// Package pdf 提供 PDF 文档解析功能。
//
// 支持从 PDF 文件中提取文本、表格、图片等内容。
// 使用 pdfcpu 库作为底层解析引擎。
package pdf

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/zhangyang/docSwap/domain"
)

// Parser PDF 解析器实现。
// 现在使用 pdfcpu 作为底层解析引擎。
type Parser struct {
	// 使用 pdfcpu 解析器
	pdfcpuParser *PDFCPUParser
	// 配置选项
	preserveLayout bool
	extractImages  bool
}

// NewParser 创建新的 PDF 解析器。
func NewParser() *Parser {
	return &Parser{
		pdfcpuParser:  NewPDFCPUParser(),
		preserveLayout: true,
		extractImages:  true,
	}
}

// Parse 解析 PDF 文件。
func (p *Parser) Parse(path string) (domain.PDFDocument, error) {
	// 验证文件存在
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil, fmt.Errorf("PDF 文件不存在: %s", path)
	}

	// 验证文件扩展名
	ext := filepath.Ext(path)
	if ext != ".pdf" {
		return nil, fmt.Errorf("不支持的文件格式: %s，期望 .pdf", ext)
	}

	// 使用 pdfcpu 解析器
	return p.pdfcpuParser.Parse(path)
}

// ParseFromBytes 从字节数组解析 PDF。
func (p *Parser) ParseFromBytes(data []byte) (domain.PDFDocument, error) {
	// 验证数据不为空
	if len(data) == 0 {
		return nil, fmt.Errorf("PDF 数据为空")
	}

	// 验证 PDF 文件头
	if len(data) < 5 || string(data[:5]) != "%PDF-" {
		return nil, fmt.Errorf("无效的 PDF 文件格式")
	}

	// 使用 pdfcpu 解析器
	return p.pdfcpuParser.ParseFromBytes(data)
}

// ParseFromReader 从 io.Reader 解析 PDF。
func (p *Parser) ParseFromReader(reader interface{}) (domain.PDFDocument, error) {
	var r io.Reader

	switch v := reader.(type) {
	case io.Reader:
		r = v
	case *os.File:
		r = v
	default:
		return nil, fmt.Errorf("不支持的 reader 类型: %T", reader)
	}

	// 读取所有数据
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("读取 PDF 数据失败: %w", err)
	}

	return p.ParseFromBytes(data)
}

// Validate 验证 PDF 文件是否有效。
func (p *Parser) Validate(path string) error {
	// 检查文件是否存在
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return fmt.Errorf("PDF 文件不存在: %s", path)
	}

	// 检查文件扩展名
	ext := filepath.Ext(path)
	if ext != ".pdf" {
		return fmt.Errorf("不支持的文件格式: %s", ext)
	}

	// 检查文件大小
	info, _ := os.Stat(path)
	if info.Size() == 0 {
		return fmt.Errorf("PDF 文件为空: %s", path)
	}

	// 使用 pdfcpu 验证
	return p.pdfcpuParser.Validate(path)
}
