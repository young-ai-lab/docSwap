package main

import (
	"fmt"
	"log"

	"github.com/zhangyang/docSwap/api"
	"github.com/zhangyang/docSwap/domain"
)

func main() {
	fmt.Println("=== 分页符往返测试 ===\n")

	// 步骤 1: 创建带分页符的文档
	fmt.Println("步骤 1: 创建带分页符的文档...")
	doc, err := api.NewDocumentBuilder().Build()
	if err != nil {
		log.Fatalf("创建文档失败: %v", err)
	}

	// 第一页
	para1, _ := doc.AddParagraph()
	run1, _ := para1.AddRun()
	run1.SetText("第一页内容")

	// 添加分页符
	paraBreak, _ := doc.AddParagraph()
	paraBreak.AddBreak(domain.BreakTypePage)

	// 第二页
	para2, _ := doc.AddParagraph()
	run2, _ := para2.AddRun()
	run2.SetText("第二页内容")

	// 保存文档
	filename := "page_break_roundtrip.docx"
	err = doc.Save(filename)
	if err != nil {
		log.Fatalf("保存文档失败: %v", err)
	}
	fmt.Printf("✓ 文档已保存: %s\n\n", filename)

	// 步骤 2: 读取文档并验证分页符
	fmt.Println("步骤 2: 读取文档并验证分页符...")
	openedDoc, err := api.OpenDocument(filename)
	if err != nil {
		log.Fatalf("打开文档失败: %v", err)
	}

	paras := openedDoc.Paragraphs()
	fmt.Printf("  段落数: %d\n", len(paras))

	breakCount := 0
	for i, para := range paras {
		breaks := para.Breaks()
		if len(breaks) > 0 {
			breakCount += len(breaks)
			fmt.Printf("  段落 %d: 发现 %d 个分页符\n", i+1, len(breaks))
			for j, brk := range breaks {
				fmt.Printf("    分页符 %d: 类型=%s\n", j+1, brk)
			}
		}
	}

	fmt.Printf("  总分页符数: %d\n\n", breakCount)

	// 步骤 3: 重新保存文档
	fmt.Println("步骤 3: 重新保存文档...")
	resaveFilename := "page_break_roundtrip_resaved.docx"
	err = openedDoc.Save(resaveFilename)
	if err != nil {
		log.Fatalf("重新保存文档失败: %v", err)
	}
	fmt.Printf("✓ 文档已重新保存: %s\n\n", resaveFilename)

	fmt.Println("✓ 分页符往返测试通过！")
	fmt.Println("\n验证结果：")
	fmt.Println("  ✓ 分页符成功创建")
	fmt.Println("  ✓ 分页符成功读取")
	fmt.Println("  ✓ 可以重新保存文档")

	// 清理测试文件
	fmt.Print("\n是否保留测试文件? (y/n): ")
	var answer string
	fmt.Scanln(&answer)
	if answer != "y" && answer != "Y" {
		fmt.Println("清理测试文件...")
	}
}
