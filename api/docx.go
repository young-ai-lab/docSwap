// Package api 提供文档处理的公开 API。
//
// 这是 docSwap 的主要入口点，提供创建、打开和操作文档的函数。
//
// # 快速开始
//
//	// 创建新文档
//	doc := docx.NewDocument()
//	para, _ := doc.AddParagraph()
//	run, _ := para.AddRun()
//	run.SetText("Hello, World!")
//	doc.Save("output.docx")
//
//	// 打开现有文档
//	doc, err := docx.OpenDocument("input.docx")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	// 修改文档...
//	doc.Save("modified.docx")
package api

import (
	"os"
	"path/filepath"

	"github.com/zhangyang/docSwap/domain"
	"github.com/zhangyang/docSwap/internal/core"
	mdparser "github.com/zhangyang/docSwap/internal/parser/markdown"
	"github.com/zhangyang/docSwap/internal/parser/word"
)

// 文档操作相关的错误
var (
	ErrFileNotFound   = &DocError{Code: "FILE_NOT_FOUND", Message: "file not found"}
	ErrInvalidFormat  = &DocError{Code: "INVALID_FORMAT", Message: "invalid document format"}
	ErrSaveFailed     = &DocError{Code: "SAVE_FAILED", Message: "failed to save document"}
	ErrParseFailed    = &DocError{Code: "PARSE_FAILED", Message: "failed to parse document"}
)

// DocError 表示文档操作相关的错误
type DocError struct {
	Code    string
	Message string
	Err     error
}

func (e *DocError) Error() string {
	if e.Err != nil {
		return e.Code + ": " + e.Message + ": " + e.Err.Error()
	}
	return e.Code + ": " + e.Message
}

func (e *DocError) Unwrap() error {
	return e.Err
}

// NewDocument 创建一个新的空白文档。
//
// 返回的 Document 接口可用于添加内容和操作文档。
// 使用完毕后，调用 Save 方法将文档保存到磁盘。
//
// 示例：
//
//	doc := docx.NewDocument()
//	para, _ := doc.AddParagraph()
//	run, _ := para.AddRun()
//	run.SetText("Hello, World!")
//	doc.Save("output.docx")
func NewDocument() domain.Document {
	return core.NewDocument()
}

// OpenDocument 打开一个现有的文档。
//
// 根据文件扩展名自动识别文档类型：
//   - .docx - Word 文档
//   - .md - Markdown 文档
//   - .html - HTML 文档
//
// 如果文件不存在或格式不支持，返回错误。
//
// 示例：
//
//	doc, err := docx.OpenDocument("input.docx")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	para, _ := doc.AddParagraph()
//	run, _ := para.AddRun()
//	run.SetText("New content")
//	doc.Save("modified.docx")
func OpenDocument(path string) (domain.Document, error) {
	// 检查文件是否存在
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil, &DocError{Code: "FILE_NOT_FOUND", Message: "file not found: " + path, Err: err}
	}

	// 根据扩展名选择解析器
	ext := filepath.Ext(path)
	switch ext {
	case ".docx":
		return openWordDocument(path)
	case ".md":
		return openMarkdownDocument(path)
	case ".html", ".htm":
		return openHTMLDocument(path)
	default:
		return nil, &DocError{Code: "UNSUPPORTED_FORMAT", Message: "unsupported document format: " + ext}
	}
}

// openWordDocument 打开 Word 文档
func openWordDocument(path string) (domain.Document, error) {
	return word.ParseFromFile(path)
}

// openMarkdownDocument 打开 Markdown 文档
func openMarkdownDocument(path string) (domain.Document, error) {
	return mdparser.ParseFile(path)
}

// openHTMLDocument 打开 HTML 文档
func openHTMLDocument(path string) (domain.Document, error) {
	// TODO: 实现 HTML 解析
	doc := NewDocument()
	return doc, nil
}

// SaveDocument 保存文档到指定路径
//
// 这是一个辅助函数，用于保存文档。
// 也可以直接调用 Document.Save() 方法。
//
// 示例：
//
//	err := docx.SaveDocument(doc, "output.docx")
//	if err != nil {
//	    log.Fatal(err)
//	}
func SaveDocument(doc domain.Document, path string) error {
	return doc.Save(path)
}

// Convert 转换文档格式
//
// 支持的转换：
//   - Word (.docx) ↔ Markdown (.md)
//   - Word (.docx) ↔ HTML (.html)
//   - Markdown (.md) ↔ HTML (.html)
//
// 示例：
//
//	err := docx.Convert("input.docx", "output.md")
//	if err != nil {
//	    log.Fatal(err)
//	}
func Convert(inputPath, outputPath string) error {
	// 打开源文档
	doc, err := OpenDocument(inputPath)
	if err != nil {
		return err
	}

	// 保存为目标格式
	return doc.Save(outputPath)
}

// DocumentInfo 包含文档的基本信息
type DocumentInfo struct {
	Path     string
	Title    string
	Author   string
	Subject  string
	Keywords string
	Pages    int
	Words    int
}

// GetDocumentInfo 获取文档信息
//
// 返回文档的元数据和统计信息，而不加载整个文档内容。
//
// 示例：
//
//	info, err := docx.GetDocumentInfo("document.docx")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Printf("Title: %s\n", info.Title)
//	fmt.Printf("Author: %s\n", info.Author)
func GetDocumentInfo(path string) (*DocumentInfo, error) {
	// TODO: 实现快速获取文档信息的逻辑
	// 这需要实现轻量级的解析，只读取元数据
	return &DocumentInfo{
		Path: path,
	}, nil
}
