package main

import (
	"fmt"
	"log"

	"github.com/zhangyang/docSwap/api"
	"github.com/zhangyang/docSwap/domain"
)

func main() {
	fmt.Println("=== 单元格合并示例 ===\n")

	// 创建新文档
	doc, err := api.NewDocumentBuilder().Build()
	if err != nil {
		log.Fatalf("创建文档失败: %v", err)
	}

	// 添加表格
	table, err := doc.AddTable(3, 4)
	if err != nil {
		log.Fatalf("添加表格失败: %v", err)
	}

	// 设置表格样式
	table.SetStyle(domain.TableStyleGrid)

	// 添加表头
	headerRow := table.Row(0)
	headers := []string{"产品", "Q1 销售额", "Q2 销售额", "Q3 销售额"}
	for i, text := range headers {
		cell := headerRow.Cell(i)
		para, _ := cell.AddParagraph()
		run, _ := para.AddRun()
		run.SetText(text)
		run.SetBold(true)
		cell.SetBackground(0xD9D9D9) // 浅灰色背景
	}

	// 第一行数据
	dataRow1 := table.Row(1)
	products := []string{"产品 A", "¥100,000", "¥120,000", "¥150,000"}
	for i, text := range products {
		cell := dataRow1.Cell(i)
		para, _ := cell.AddParagraph()
		run, _ := para.AddRun()
		run.SetText(text)
	}

	// 第二行数据 - 演示水平合并
	dataRow2 := table.Row(2)
	cell0 := dataRow2.Cell(0)
	para0, _ := cell0.AddParagraph()
	run0, _ := para0.AddRun()
	run0.SetText("产品 B")
	run0.SetBold(true)

	// 合并后三个单元格（Q1, Q2, Q3）
	cell1 := dataRow2.Cell(1)
	cell2 := dataRow2.Cell(2)
	cell3 := dataRow2.Cell(3)

	cell1.MergeWith(cell2)
	cell1.MergeWith(cell3)

	// 在合并后的单元格中添加总销售额
	para, _ := cell1.AddParagraph()
	run, _ := para.AddRun()
	run.SetText("总销售额: ¥370,000")
	run.SetBold(true)
	run.SetColor(0xFF0000) // 红色

	// 保存文档
	filename := "cell_merge_example.docx"
	err = doc.Save(filename)
	if err != nil {
		log.Fatalf("保存文档失败: %v", err)
	}

	fmt.Printf("✓ 文档已保存: %s\n", filename)
	fmt.Println("\n表格结构：")
	fmt.Println("  ┌──────────┬───────────┬───────────┬───────────┐")
	fmt.Println("  │ 产品     │ Q1 销售额 │ Q2 销售额 │ Q3 销售额 │")
	fmt.Println("  ├──────────┼───────────┼───────────┼───────────┤")
	fmt.Println("  │ 产品 A   │ ¥100,000  │ ¥120,000  │ ¥150,000  │")
	fmt.Println("  ├──────────┴───────────┴───────────┴───────────┤")
	fmt.Println("  │ 产品 B                                                 │")
	fmt.Println("  │        总销售额: ¥370,000                            │")
	fmt.Println("  └─────────────────────────────────────────────────────┘")
	fmt.Println("\n功能说明：")
	fmt.Println("  ✓ 第一行：表头（4个独立单元格）")
	fmt.Println("  ✓ 第二行：产品 A 的数据（4个独立单元格）")
	fmt.Println("  ✓ 第三行：产品 B 的标签 + 合并的3个单元格显示总销售额")
}
