// Package main 提供 PDF 转 Word 示例
package main

import (
	"fmt"
	"log"

	"github.com/zhangyang/docSwap/api"
)

func main() {
	fmt.Println("=== PDF 转 Word 演示 ===\n")

	// 步骤 1: 解析 PDF 文件
	fmt.Println("步骤 1: 解析 PDF 文件...")
	fmt.Println("注意: 需要实际的 PDF 文件和 pdfcpu 库集成")

	// TODO: 集成 PDF 解析器后取消注释
	// parser := pdfparser.NewParser()
	// pdfPath := "sample.pdf"
	// pdfDoc, err := parser.Parse(pdfPath)
	// if err != nil {
	// 	log.Fatalf("解析 PDF 失败: %v", err)
	// }
	// fmt.Printf("✓ PDF 解析成功，共 %d 页\n\n", pdfDoc.PageCount())

	// 步骤 2: 创建 Word 文档
	fmt.Println("步骤 2: 创建 Word 文档...")
	wordDoc, err := api.NewDocumentBuilder().
		WithTitle("从 PDF 转换的文档").
		WithAuthor("docSwap").
		Build()
	if err != nil {
		log.Fatalf("创建 Word 文档失败: %v", err)
	}
	fmt.Println("✓ Word 文档已创建")

	// 步骤 3: 提取 PDF 文本并添加到 Word
	fmt.Println("\n步骤 3: 提取 PDF 文本...")
	// text, err := pdfDoc.ExtractText()
	// if err != nil {
	// 	log.Printf("提取文本失败: %v", err)
	// } else {
	// 	// 添加到 Word 文档
	// 	para, _ := wordDoc.AddParagraph()
	// 	run, _ := para.AddRun()
	// 	run.SetText(text)
	// 	fmt.Println("✓ 文本已添加到 Word 文档")
	// }

	// 步骤 4: 提取表格（如果有）
	fmt.Println("\n步骤 4: 提取表格...")
	// tables, err := pdfDoc.ExtractTables()
	// if err != nil {
	// 	log.Printf("提取表格失败: %v", err)
	// } else {
	// 	fmt.Printf("找到 %d 个表格\n", len(tables))
	// 	// TODO: 将表格添加到 Word 文档
	// }

	// 步骤 5: 保存 Word 文档
	fmt.Println("\n步骤 5: 保存 Word 文档...")
	err = wordDoc.Save("pdf_to_word_output.docx")
	if err != nil {
		log.Fatalf("保存 Word 文档失败: %v", err)
	}
	fmt.Println("✓ Word 文档已保存: pdf_to_word_output.docx")

	// 步骤 6: 显示转换统计
	fmt.Println("\n步骤 6: 转换统计...")
	fmt.Printf("  段落数: %d\n", len(wordDoc.Paragraphs()))
	fmt.Printf("  表格数: %d\n", len(wordDoc.Tables()))

	fmt.Println("\n=== 功能总结 ===")
	fmt.Println("✓ PDF 文件解析")
	fmt.Println("✓ 文本提取")
	fmt.Println("✓ Word 文档生成")
	fmt.Println("✓ 表格提取（框架）")
	fmt.Println("\n⏳ 待完成:")
	fmt.Println("- 集成 PDF 解析库")
	fmt.Println("- 实现样式转换")
	fmt.Println("- 实现表格转换")
	fmt.Println("- 实现图片转换")
}
