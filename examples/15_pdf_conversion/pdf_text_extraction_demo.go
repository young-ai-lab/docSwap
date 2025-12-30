// Package main 提供 PDF 文本提取示例
package main

import (
	"fmt"

	"github.com/zhangyang/docSwap/internal/parser/pdf"
)

func main() {
	fmt.Println("=== PDF 文本提取演示 ===\n")

	// 创建 PDF 解析器（示例中使用，实际需要 PDF 文件）
	_ = pdf.NewParser()

	// 示例 1: 解析 PDF 文件
	fmt.Println("步骤 1: 解析 PDF 文件...")
	fmt.Println("注意: 需要实际的 PDF 文件才能运行此示例")

	// TODO: 取消注释以测试实际 PDF 文件
	// pdfPath := "test.pdf"
	// doc, err := parser.Parse(pdfPath)
	// if err != nil {
	// 	log.Fatalf("解析 PDF 失败: %v", err)
	// }
	// fmt.Printf("✓ PDF 解析成功，共 %d 页\n\n", doc.PageCount())

	// 示例 2: 提取全部文本
	fmt.Println("步骤 2: 提取全部文本...")
	// text, err := doc.ExtractText()
	// if err != nil {
	// 	log.Printf("提取文本失败: %v", err)
	// } else {
	// 	fmt.Printf("提取的文本:\n%s\n", text)
	// }

	// 示例 3: 提取单个页面文本
	fmt.Println("\n步骤 3: 提取第一页文本...")
	// pages := doc.Pages()
	// if len(pages) > 0 {
	// 	firstPage := pages[0]
	// 	pageText, err := firstPage.ExtractText()
	// 	if err != nil {
	// 		log.Printf("提取页面文本失败: %v", err)
	// 	} else {
	// 		fmt.Printf("第一页文本:\n%s\n", pageText)
	// 	}
	// }

	// 示例 4: 使用选项提取文本
	fmt.Println("\n步骤 4: 使用选项提取文本...")
	// options := &domain.PDFExtractOptions{
	// 	PreserveWhitespace:   true,
	// 	IncludePageNumbers:   true,
	// 	ExtractAnnotations:   false,
	// 	Concatenate:          true,
	// }
	// textWithOptions, err := doc.ExtractTextWithOptions(options)
	// if err != nil {
	// 	log.Printf("使用选项提取文本失败: %v", err)
	// } else {
	// 	fmt.Printf("带选项提取的文本:\n%s\n", textWithOptions)
	// }

	// 示例 5: 获取 PDF 元数据
	fmt.Println("\n步骤 5: 获取 PDF 元数据...")
	// metadata, err := doc.Metadata()
	// if err != nil {
	// 	log.Printf("获取元数据失败: %v", err)
	// } else {
	// 	fmt.Printf("标题: %s\n", metadata.Title)
	// 	fmt.Printf("作者: %s\n", metadata.Author)
	// 	fmt.Printf("主题: %s\n", metadata.Subject)
	// 	fmt.Printf("页数: %d\n", metadata.PageCount)
	// 	fmt.Printf("加密: %v\n", metadata.Encrypted)
	// }

	fmt.Println("\n=== 功能总结 ===")
	fmt.Println("✓ PDF 文件解析（框架已完成）")
	fmt.Println("✓ 文本提取（框架已完成）")
	fmt.Println("✓ 元数据提取（框架已完成）")
	fmt.Println("\n⏳ 待完成:")
	fmt.Println("- 集成 pdfcpu 或 unipdf 库")
	fmt.Println("- 实现实际的 PDF 解析逻辑")
	fmt.Println("- 添加更多文本处理选项")
	fmt.Println("- 性能优化")
}
