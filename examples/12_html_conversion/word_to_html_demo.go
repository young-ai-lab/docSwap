package main

import (
	"fmt"
	"log"

	"github.com/zhangyang/docSwap/api"
)

func main() {
	fmt.Println("=== Word 转 HTML 示例 ===\n")

	// 1. 创建 Word 文档
	fmt.Println("步骤 1: 创建 Word 文档...")
	doc, err := api.NewDocumentBuilder().Build()
	if err != nil {
		log.Fatalf("创建文档失败: %v", err)
	}

	// 添加标题
	titlePara, _ := doc.AddParagraph()
	titleRun, _ := titlePara.AddRun()
	titleRun.SetText("产品介绍")
	titleRun.SetBold(true)
	titleRun.SetFontSize(32)

	// 添加段落
	doc.AddParagraph()

	para1, _ := doc.AddParagraph()
	run1, _ := para1.AddRun()
	run1.SetText("这是一个功能强大的文档处理库，支持多种格式的转换。")

	para2, _ := doc.AddParagraph()
	run2, _ := para2.AddRun()
	run2.SetText("主要特性：")

	// 添加表格
	table, _ := doc.AddTable(3, 2)
	table.SetStyle("TableGrid")

	row0 := table.Row(0)
	cell0_0, _ := row0.Cell(0).AddParagraph()
	run0_0, _ := cell0_0.AddRun()
	run0_0.SetText("特性")
	run0_0.SetBold(true)
	cell0_1, _ := row0.Cell(1).AddParagraph()
	run0_1, _ := cell0_1.AddRun()
	run0_1.SetText("说明")
	run0_1.SetBold(true)

	row1 := table.Row(1)
	cell1_0, _ := row1.Cell(0).AddParagraph()
	run1_0, _ := cell1_0.AddRun()
	run1_0.SetText("Word 支持")
	cell1_1, _ := row1.Cell(1).AddParagraph()
	run1_1, _ := cell1_1.AddRun()
	run1_1.SetText("完整的 Word 文档读写功能")

	row2 := table.Row(2)
	cell2_0, _ := row2.Cell(0).AddParagraph()
	run2_0, _ := cell2_0.AddRun()
	run2_0.SetText("HTML 支持")
	cell2_1, _ := row2.Cell(1).AddParagraph()
	run2_1, _ := cell2_1.AddRun()
	run2_1.SetText("与 HTML 格式的双向转换")

	// 2. 转换为 HTML
	fmt.Println("步骤 2: 转换为 HTML...")
	htmlContent, err := doc.ToHTML()
	if err != nil {
		log.Fatalf("转换失败: %v", err)
	}

	fmt.Println("✓ 转换成功\n")

	// 3. 显示 HTML 内容
	fmt.Println("=== 生成的 HTML 内容 ===")
	fmt.Println(htmlContent)

	// 4. 保存 HTML 文件
	fmt.Println("=== 保存 HTML 文件 ===")
	err = doc.SaveAsHTML("output.html")
	if err != nil {
		log.Printf("保存 HTML 文件失败: %v", err)
		fmt.Println("\n注意: SaveAsHTML 功能尚未完全实现")
	} else {
		fmt.Println("✓ HTML 文件已保存: output.html")
	}

	// 5. 保存 Word 文档作为对比
	fmt.Println("\n=== 保存 Word 文档 ===")
	err = doc.Save("document.docx")
	if err != nil {
		log.Fatalf("保存 Word 文档失败: %v", err)
	}
	fmt.Println("✓ Word 文档已保存: document.docx")

	fmt.Println("\n=== 功能说明 ===")
	fmt.Println("  ✓ Word 文档转换为 HTML")
	fmt.Println("  ✓ 保留段落结构")
	fmt.Println("  ✓ 保留表格结构")
	fmt.Println("  ✓ 自动生成 CSS 样式")
}
