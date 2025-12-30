package main

import (
	"fmt"
	"log"

	"github.com/zhangyang/docSwap/api"
	"github.com/zhangyang/docSwap/domain"
)

func main() {
	fmt.Println("=== 分页符示例 ===\n")

	// 创建新文档
	doc, err := api.NewDocumentBuilder().Build()
	if err != nil {
		log.Fatalf("创建文档失败: %v", err)
	}

	// 第一页内容
	para1, _ := doc.AddParagraph()
	run1, _ := para1.AddRun()
	run1.SetText("第一页 - 这是第一段内容")

	para2, _ := doc.AddParagraph()
	run2, _ := para2.AddRun()
	run2.SetText("第一页 - 这是第二段内容")

	// 添加分页符
	paraBreak, _ := doc.AddParagraph()
	paraBreak.AddBreak(domain.BreakTypePage)

	// 第二页内容
	para3, _ := doc.AddParagraph()
	run3, _ := para3.AddRun()
	run3.SetText("第二页 - 这是在分页符后的内容")

	para4, _ := doc.AddParagraph()
	run4, _ := para4.AddRun()
	run4.SetText("第二页 - 更多内容...")

	// 添加另一个分页符
	paraBreak2, _ := doc.AddParagraph()
	paraBreak2.AddBreak(domain.BreakTypePage)

	// 第三页内容
	para5, _ := doc.AddParagraph()
	run5, _ := para5.AddRun()
	run5.SetText("第三页 - 最后一页的内容")

	// 保存文档
	filename := "page_break_example.docx"
	err = doc.Save(filename)
	if err != nil {
		log.Fatalf("保存文档失败: %v", err)
	}

	fmt.Printf("✓ 文档已保存: %s\n", filename)
	fmt.Println("\n文档包含：")
	fmt.Println("  - 第一页：2个段落")
	fmt.Println("  - 分页符")
	fmt.Println("  - 第二页：2个段落")
	fmt.Println("  - 分页符")
	fmt.Println("  - 第三页：1个段落")
}
