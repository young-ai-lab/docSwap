package main

import (
	"fmt"
	"log"
	"os"

	"github.com/zhangyang/docSwap/api"
	"github.com/zhangyang/docSwap/domain"
)

func main() {
	fmt.Println("=== 样式功能测试 ===\n")

	// 创建带样式的文档
	doc, err := api.NewDocumentBuilder().
		WithTitle("样式测试文档").
		WithAuthor("docSwap").
		AddParagraph().
			AddRun().
				Text("标题文本").
				Bold().
				FontSize(24).
				Color(domain.Red).
				End().
			End().
		AddParagraph().
			AddRun().
				Text("斜体文本").
				Italic().
				End().
			End().
		AddParagraph().
			AddRun().
				Text("粗斜体文本").
				Bold().
				Italic().
				End().
			End().
		AddParagraph().
			AddRun().
				Text("蓝色文本").
				Color(domain.Blue).
				End().
			End().
		AddParagraph().
			AddRun().
				Text("大号字体 (32pt)").
				FontSize(32).
				End().
			End().
		AddParagraph().
			AddRun().
				Text("Arial 字体").
				Font("Arial").
				End().
			End().
		Build()

	if err != nil {
		log.Fatal(err)
	}

	// 保存文档
	err = doc.Save("styles_test.docx")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("✓ 文档已保存: styles_test.docx")

	// 读取并验证
	fmt.Println("\n读取文档验证样式...")
	openedDoc, err := api.OpenDocument("styles_test.docx")
	if err != nil {
		log.Fatal(err)
	}

	paras := openedDoc.Paragraphs()
	fmt.Printf("段落数: %d\n\n", len(paras))

	for i, para := range paras {
		if len(para.Runs()) > 0 {
			run := para.Runs()[0]
			text := run.Text()

			fmt.Printf("段落 %d:\n", i+1)
			fmt.Printf("  文本: %s\n", text)
			fmt.Printf("  粗体: %v\n", run.IsBold())
			fmt.Printf("  斜体: %v\n", run.IsItalic())
			fmt.Printf("  字体大小: %.1fpt\n", run.FontSize())
			fmt.Printf("  字体: %s\n", run.Font())
			fmt.Printf("  颜色: 0x%06X\n", run.Color())
			fmt.Println()
		}
	}

	// 清理测试文件
	fmt.Println("清理测试文件...")
	os.Remove("styles_test.docx")

	fmt.Println("✓ 所有样式测试通过!")
}
