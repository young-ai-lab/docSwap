package main

import (
	"fmt"
	"log"
	"os"

	"github.com/zhangyang/docSwap/api"
	wordparser "github.com/zhangyang/docSwap/internal/parser/word"
)

func main() {
	fmt.Println("=== 单元格合并往返测试 ===\n")

	// 第1步：创建文档并添加合并的单元格
	fmt.Println("步骤1: 创建文档并添加合并的单元格...")
	doc1, err := api.NewDocumentBuilder().Build()
	if err != nil {
		log.Fatalf("创建文档失败: %v", err)
	}

	table1, err := doc1.AddTable(3, 4)
	if err != nil {
		log.Fatalf("添加表格失败: %v", err)
	}

	// 填充第一行
	row0 := table1.Row(0)
	for i := 0; i < 4; i++ {
		cell := row0.Cell(i)
		para, _ := cell.AddParagraph()
		run, _ := para.AddRun()
		run.SetText(fmt.Sprintf("单元格 %d", i+1))
	}

	// 第二行：合并单元格1和2
	row1 := table1.Row(1)
	cell10 := row1.Cell(0)
	para10, _ := cell10.AddParagraph()
	run10, _ := para10.AddRun()
	run10.SetText("标签")

	cell11 := row1.Cell(1)
	cell12 := row1.Cell(2)
	cell11.MergeWith(cell12)

	para11, _ := cell11.AddParagraph()
	run11, _ := para11.AddRun()
	run11.SetText("合并的单元格（1+2）")

	cell13 := row1.Cell(3)
	para13, _ := cell13.AddParagraph()
	run13, _ := para13.AddRun()
	run13.SetText("单元格4")

	// 第三行：普通行
	row2 := table1.Row(2)
	for i := 0; i < 4; i++ {
		cell := row2.Cell(i)
		para, _ := cell.AddParagraph()
		run, _ := para.AddRun()
		run.SetText(fmt.Sprintf("行3-%d", i+1))
	}

	// 保存原始文档
	originalFile := "cell_merge_original.docx"
	err = doc1.Save(originalFile)
	if err != nil {
		log.Fatalf("保存文档失败: %v", err)
	}
	fmt.Printf("✓ 原始文档已保存: %s\n", originalFile)

	// 显示原始文档信息
	fmt.Println("\n原始文档信息：")
	for i := 0; i < table1.RowCount(); i++ {
		row := table1.Row(i)
		fmt.Printf("  行 %d: ", i)
		for j := 0; j < len(row.Cells()); j++ {
			cell := row.Cells()[j]
			colSpan := cell.ColSpan()
			isMerged := cell.IsMerged()
			vMerge := cell.GetVerticalMerge()
			text := cell.Text()
			if text == "" {
				text = "(空)"
			}
			fmt.Printf("[C%d:ColSpan=%d,Merged=%v,VMerge='%s' Text='%s'] ",
				j, colSpan, isMerged, vMerge, text)
		}
		fmt.Println()
	}

	// 第2步：读取文档
	fmt.Println("\n步骤2: 读取文档...")
	doc2, err := wordparser.ParseFromFile(originalFile)
	if err != nil {
		log.Fatalf("读取文档失败: %v", err)
	}
	fmt.Println("✓ 文档读取成功")

	// 检查读取的表格
	tables2 := doc2.Tables()
	if len(tables2) == 0 {
		log.Fatal("读取的文档中没有表格")
	}
	table2 := tables2[0]

	fmt.Println("\n读取的文档信息：")
	for i := 0; i < table2.RowCount(); i++ {
		row := table2.Row(i)
		fmt.Printf("  行 %d: ", i)
		for j := 0; j < len(row.Cells()); j++ {
			cell := row.Cells()[j]
			colSpan := cell.ColSpan()
			isMerged := cell.IsMerged()
			vMerge := cell.GetVerticalMerge()
			text := cell.Text()
			if text == "" {
				text = "(空)"
			}
			fmt.Printf("[C%d:ColSpan=%d,Merged=%v,VMerge='%s' Text='%s'] ",
				j, colSpan, isMerged, vMerge, text)
		}
		fmt.Println()
	}

	// 验证合并信息
	fmt.Println("\n验证合并信息：")
	row1Read := table2.Row(1)
	cell11Read := row1Read.Cell(1)
	cell12Read := row1Read.Cell(2)

	fmt.Printf("  单元格 (1,1): ColSpan=%d, IsMerged=%v, Text='%s'\n",
		cell11Read.ColSpan(), cell11Read.IsMerged(), cell11Read.Text())
	fmt.Printf("  单元格 (1,2): ColSpan=%d, IsMerged=%v, Text='%s'\n",
		cell12Read.ColSpan(), cell12Read.IsMerged(), cell12Read.Text())

	// 第3步：保存读取的文档
	roundtripFile := "cell_merge_roundtrip.docx"
	err = doc2.Save(roundtripFile)
	if err != nil {
		log.Fatalf("保存往返文档失败: %v", err)
	}
	fmt.Printf("\n✓ 往返文档已保存: %s\n", roundtripFile)

	// 第4步：再次读取往返文档验证
	fmt.Println("\n步骤3: 再次读取往返文档以验证...")
	doc3, err := wordparser.ParseFromFile(roundtripFile)
	if err != nil {
		log.Fatalf("读取往返文档失败: %v", err)
	}

	table3 := doc3.Tables()[0]
	row3Read := table3.Row(1)
	cell11Read3 := row3Read.Cell(1)

	fmt.Printf("  往返后单元格 (1,1): ColSpan=%d, Text='%s'\n",
		cell11Read3.ColSpan(), cell11Read3.Text())

	// 验证合并是否保持
	if cell11Read3.ColSpan() == cell11.ColSpan() &&
		cell11Read3.Text() == cell11.Text() {
		fmt.Println("\n✓ 单元格合并信息在往返过程中得到正确保留！")
	} else {
		fmt.Println("\n✗ 警告：合并信息在往返过程中可能发生变化")
	}

	// 清理临时文件
	fmt.Println("\n清理临时文件...")
	os.Remove(originalFile)
	os.Remove(roundtripFile)
	fmt.Println("✓ 完成")
}
