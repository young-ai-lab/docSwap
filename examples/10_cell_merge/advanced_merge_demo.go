package main

import (
	"fmt"
	"log"

	"github.com/zhangyang/docSwap/api"
	"github.com/zhangyang/docSwap/domain"
)

func main() {
	fmt.Println("=== 高级单元格合并示例 ===\n")

	// 创建新文档
	doc, err := api.NewDocumentBuilder().Build()
	if err != nil {
		log.Fatalf("创建文档失败: %v", err)
	}

	// 添加表格
	table, err := doc.AddTable(5, 5)
	if err != nil {
		log.Fatalf("添加表格失败: %v", err)
	}

	// 设置表格样式
	table.SetStyle(domain.TableStyleGrid)

	// === 第1行：表头 ===
	headerRow := table.Row(0)
	headers := []string{"部门", "员工", "1月", "2月", "总计"}
	for i, text := range headers {
		cell := headerRow.Cell(i)
		para, _ := cell.AddParagraph()
		run, _ := para.AddRun()
		run.SetText(text)
		run.SetBold(true)
		run.SetColor(0xFFFFFF) // 白色文字
		cell.SetBackground(0x4472C4) // 深蓝色背景
	}

	// === 第2行：销售部 ===
	row1 := table.Row(1)

	// 合并"部门"列（垂直合并2行）
	deptCell := row1.Cell(0)
	para1, _ := deptCell.AddParagraph()
	run1, _ := para1.AddRun()
	run1.SetText("销售部")
	run1.SetBold(true)
	deptCell.SetBackground(0xE7E6E6)
	deptCell.SetVerticalAlignment(domain.VerticalAlignmentCenter)

	// 员工1
	empCell1 := row1.Cell(1)
	para2, _ := empCell1.AddParagraph()
	run2, _ := para2.AddRun()
	run2.SetText("张三")

	janCell1 := row1.Cell(2)
	para3, _ := janCell1.AddParagraph()
	run3, _ := para3.AddRun()
	run3.SetText("¥50,000")

	febCell1 := row1.Cell(3)
	para4, _ := febCell1.AddParagraph()
	run4, _ := para4.AddRun()
	run4.SetText("¥60,000")

	totalCell1 := row1.Cell(4)
	para5, _ := totalCell1.AddParagraph()
	run5, _ := para5.AddRun()
	run5.SetText("¥110,000")
	run5.SetBold(true)

	// === 第3行：销售部（续） ===
	row2 := table.Row(2)

	// 部门列被垂直合并（需要设置 vMerge）
	deptCell2 := row2.Cell(0)
	deptCell2.SetVerticalMerge("continue") // 标记为继续合并
	deptCell2.SetBackground(0xE7E6E6)

	// 员工2
	empCell2 := row2.Cell(1)
	para6, _ := empCell2.AddParagraph()
	run6, _ := para6.AddRun()
	run6.SetText("李四")

	janCell2 := row2.Cell(2)
	para7, _ := janCell2.AddParagraph()
	run7, _ := para7.AddRun()
	run7.SetText("¥45,000")

	febCell2 := row2.Cell(3)
	para8, _ := febCell2.AddParagraph()
	run8, _ := para8.AddRun()
	run8.SetText("¥55,000")

	totalCell2 := row2.Cell(4)
	para9, _ := totalCell2.AddParagraph()
	run9, _ := para9.AddRun()
	run9.SetText("¥100,000")
	run9.SetBold(true)

	// === 第4行：技术部 ===
	row3 := table.Row(3)

	// 合并"部门"列（垂直合并2行）
	techDeptCell := row3.Cell(0)
	para10, _ := techDeptCell.AddParagraph()
	run10, _ := para10.AddRun()
	run10.SetText("技术部")
	run10.SetBold(true)
	techDeptCell.SetBackground(0xD9E2F3)
	techDeptCell.SetVerticalAlignment(domain.VerticalAlignmentCenter)

	// 水平合并后面的单元格（显示部门总计）
	cell1 := row3.Cell(1)
	cell2 := row3.Cell(2)
	cell3 := row3.Cell(3)
	cell1.MergeWith(cell2)
	cell1.MergeWith(cell3)

	para11, _ := cell1.AddParagraph()
	run11, _ := para11.AddRun()
	run11.SetText("部门小计（未包含在绩效考核中）")
	run11.SetItalic(true)

	totalCell3 := row3.Cell(4)
	para12, _ := totalCell3.AddParagraph()
	run12, _ := para12.AddRun()
	run12.SetText("-")
	run12.SetColor(0x999999)

	// === 第5行：总计行（水平合并） ===
	row4 := table.Row(4)

	// 合并所有列
	totalRowCell := row4.Cell(0)
	for i := 1; i < 5; i++ {
		totalRowCell.MergeWith(row4.Cell(i))
	}

	para13, _ := totalRowCell.AddParagraph()
	run13, _ := para13.AddRun()
	run13.SetText("总计销售额: ¥210,000")
	run13.SetBold(true)
	run13.SetFontSize(28) // 14pt
	totalRowCell.SetBackground(0xFFC000) // 金色背景
	totalRowCell.SetVerticalAlignment(domain.VerticalAlignmentCenter)

	// 保存文档
	filename := "cell_merge_advanced_example.docx"
	err = doc.Save(filename)
	if err != nil {
		log.Fatalf("保存文档失败: %v", err)
	}

	fmt.Printf("✓ 文档已保存: %s\n", filename)
	fmt.Println("\n表格结构：")
	fmt.Println("  ┌──────────┬──────────┬──────────┬──────────┬──────────┐")
	fmt.Println("  │ 部门     │ 员工     │ 1月      │ 2月      │ 总计     │")
	fmt.Println("  ├──────────┼──────────┼──────────┼──────────┼──────────┤")
	fmt.Println("  │          │ 张三     │ ¥50,000  │ ¥60,000  │ ¥110,000 │")
	fmt.Println("  │ 销售部   ├──────────┼──────────┼──────────┼──────────┤")
	fmt.Println("  │          │ 李四     │ ¥45,000  │ ¥55,000  │ ¥100,000 │")
	fmt.Println("  ├──────────┴──────────┴──────────┴──────────┼──────────┤")
	fmt.Println("  │ 技术部   （部门小计...）                   │    -     │")
	fmt.Println("  ├────────────────────────────────────────────┴──────────┤")
	fmt.Println("  │         总计销售额: ¥210,000                        │")
	fmt.Println("  └──────────────────────────────────────────────────────┘")
	fmt.Println("\n功能说明：")
	fmt.Println("  ✓ 垂直合并：销售部和技术部的部门列合并2行")
	fmt.Println("  ✓ 水平合并：技术部的员工/月份列合并，总计行所有列合并")
	fmt.Println("  ✓ 样式设置：不同背景色、字体样式、对齐方式")
}
