package word

import (
	"io"

	"github.com/zhangyang/docSwap/domain"
)

// Parser Word文档解析器接口
type Parser interface {
	// Parse 解析 Word 文档
	// source 可以是文件路径、URL 或 io.Reader
	Parse(source Source) (*ParseResult, error)
}

// Source 文档来源
type Source interface {
	Reader() (io.ReadCloser, error)
	Close() error
}

// ParseResult 解析结果
type ParseResult struct {
	Document    domain.Document // 解析后的文档模型
	Metadata    Metadata        // 文档元数据
	Warnings    []string        // 警告信息
	ParseMethod string          // 使用的解析方法
}

// Metadata 文档元数据
type Metadata struct {
	Title       string
	Author      string
	Subject     string
	Created     string
	Modified    string
	LastSavedBy string
	Revision    int32
	Pages       int
}
