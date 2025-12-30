// Package main 提供 Word 转 PDF 示例
package main

import (
	"fmt"
	"log"

	"github.com/zhangyang/docSwap/api"
)

func main() {
	fmt.Println("=== Word 转 PDF 演示 ===\n")

	// 步骤 1: 创建 Word 文档
	fmt.Println("步骤 1: 创建 Word 文档...")
	doc, err := api.NewDocumentBuilder().
		WithTitle("Word 转 PDF 示例").
		WithAuthor("docSwap").
		Build()
	if err != nil {
		log.Fatalf("创建文档失败: %v", err)
	}

	// 添加标题
	titlePara, _ := doc.AddParagraph()
	titleRun, _ := titlePara.AddRun()
	titleRun.SetText("Word 转 PDF 转换示例")
	titleRun.SetBold(true)
	titleRun.SetFontSize(24)

	doc.AddParagraph()

	// 添加内容
	contentPara, _ := doc.AddParagraph()
	contentRun, _ := contentPara.AddRun()
	contentRun.SetText("这是一个演示如何将 Word 文档转换为 PDF 的示例。")

	doc.AddParagraph()

	infoPara, _ := doc.AddParagraph()
	infoRun, _ := infoPara.AddRun()
	infoRun.SetText("注意：当前 PDF 生成功能为框架实现，需要集成 PDF 生成库（如 gopdf 或 pdfcpu）。")

	fmt.Println("✓ Word 文档已创建")

	// 步骤 2: 保存为 Word（先保存 Word 格式）
	fmt.Println("\n步骤 2: 保存 Word 文档...")
	err = doc.Save("word_to_pdf_demo.docx")
	if err != nil {
		log.Fatalf("保存 Word 文档失败: %v", err)
	}
	fmt.Println("✓ Word 文档已保存: word_to_pdf_demo.docx")

	// 步骤 3: 转换为 PDF
	fmt.Println("\n步骤 3: 转换为 PDF...")
	fmt.Println("注意: 需要集成 PDF 生成库")

	// TODO: 集成 PDF 渲染器后取消注释
	// options := &domain.PDFRenderOptions{
	// 	PageSize:  "A4",
	// 	Margin:    72.0,
	// 	EmbedFont: true,
	// 	Compress:  true,
	// 	Version:   "1.7",
	// }
	// pdfData, err := doc.ToPDFWithOptions(options)
	// if err != nil {
	// 	log.Printf("转换为 PDF 失败: %v", err)
	// } else {
	// 	// 保存 PDF
	// 	err = os.WriteFile("word_to_pdf_demo.pdf", pdfData, 0644)
	// 	if err != nil {
	// 		log.Fatalf("保存 PDF 失败: %v", err)
	// 	}
	// 	fmt.Println("✓ PDF 已保存: word_to_pdf_demo.pdf")
	// }

	// 或者直接使用 SaveAsPDF 方法
	// err = doc.SaveAsPDF("word_to_pdf_demo.pdf")
	// if err != nil {
	// 	log.Printf("保存 PDF 失败: %v", err)
	// }

	fmt.Println("\n=== 功能总结 ===")
	fmt.Println("✓ Word 文档创建")
	fmt.Println("✓ 段落和样式")
	fmt.Println("⏳ PDF 转换（需要集成库）")
	fmt.Println("\n⏳ 待完成:")
	fmt.Println("- 集成 gopdf 或 pdfcpu 库")
	fmt.Println("- 实现页面布局计算")
	fmt.Println("- 实现样式转换")
	fmt.Println("- 实现表格转换")
	fmt.Println("- 实现图片嵌入")
	fmt.Println("- 添加 PDF 加密支持")
}
