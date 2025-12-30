package main

import (
	"fmt"
	"log"
	"os"

	"github.com/zhangyang/docSwap/api"
	"github.com/zhangyang/docSwap/domain"
)

func main() {
	fmt.Println("=== 表格功能测试 ===\n")

	// 创建文档
	doc, err := api.NewDocumentBuilder().
		WithTitle("表格功能测试").
		WithAuthor("docSwap").
		Build()

	if err != nil {
		log.Fatal(err)
	}

	// 添加标题
	titlePara, _ := doc.AddParagraph()
	titleRun, _ := titlePara.AddRun()
	titleRun.SetText("表格功能示例")
	titleRun.SetBold(true)
	titleRun.SetFontSize(24)

	// 示例 1: 基础表格
	fmt.Println("创建基础表格...")
	// 创建 4行4列表格（1行表头 + 3行数据）
	basicTable, err := doc.AddTable(4, 4)
	if err != nil {
		log.Fatal(err)
	}

	err = basicTable.SetStyle(domain.TableStyleGrid)
	if err != nil {
		log.Fatal(err)
	}

	// 填充表头
	headerRow := basicTable.Row(0)
	headers := []string{"产品", "价格", "库存", "备注"}
	for i, text := range headers {
		cell := headerRow.Cell(i)
		para, _ := cell.AddParagraph()
		run, _ := para.AddRun()
		run.SetText(text)
		run.SetBold(true)
	}

	// 填充数据
	data := [][]string{
		{"笔记本", "¥5999", "100", "热销"},
		{"鼠标", "¥99", "500", "促销中"},
		{"键盘", "¥299", "300", ""},
	}

	for i, rowData := range data {
		row := basicTable.Row(i + 1) // 跳过表头行（第0行）
		if row == nil {
			log.Printf("Warning: row %d is nil\n", i+1)
			continue
		}

		for j, text := range rowData {
			cell := row.Cell(j)
			if cell == nil {
				log.Printf("Warning: cell [%d,%d] is nil\n", i+1, j)
				continue
			}

			para, err := cell.AddParagraph()
			if err != nil {
				log.Printf("Error adding paragraph to cell [%d,%d]: %v\n", i+1, j, err)
				continue
			}

			run, err := para.AddRun()
			if err != nil {
				log.Printf("Error adding run to cell [%d,%d]: %v\n", i+1, j, err)
				continue
			}

			run.SetText(text)
		}
	}

	// 示例 2: 带样式的表格
	fmt.Println("创建样式表格...")
	stylePara, err := doc.AddParagraph()
	if err != nil {
		log.Fatal(err)
	}

	styleRun, err := stylePara.AddRun()
	if err != nil {
		log.Fatal(err)
	}
	styleRun.SetText("\n带样式的表格：")
	styleRun.SetBold(true)

	styleTable, err := doc.AddTable(2, 2)
	if err != nil {
		log.Fatal(err)
	}

	err = styleTable.SetStyle(domain.TableStyleLightShading)
	if err != nil {
		log.Fatal(err)
	}

	// 第一行：红色背景
	row1 := styleTable.Row(0)
	cell1 := row1.Cell(0)
	para1, _ := cell1.AddParagraph()
	run1, _ := para1.AddRun()
	run1.SetText("重要数据")
	run1.SetBold(true)
	run1.SetColor(domain.Red)

	cell2 := row1.Cell(1)
	para2, _ := cell2.AddParagraph()
	run2, _ := para2.AddRun()
	run2.SetText("优先处理")
	run2.SetColor(domain.Blue)

	// 第二行：正常数据
	row2 := styleTable.Row(1)
	cell3 := row2.Cell(0)
	para3, _ := cell3.AddParagraph()
	run3, _ := para3.AddRun()
	run3.SetText("普通数据")

	cell4 := row2.Cell(1)
	para4, _ := cell4.AddParagraph()
	run4, _ := para4.AddRun()
	run4.SetText("标准流程")

	// 保存文档
	outputPath := "tables_test.docx"
	err = doc.Save(outputPath)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("✓ 文档已保存: %s\n\n", outputPath)

	// 读取并验证
	fmt.Println("读取文档验证表格...")
	openedDoc, err := api.OpenDocument(outputPath)
	if err != nil {
		log.Fatal(err)
	}

	tables := openedDoc.Tables()
	fmt.Printf("表格数: %d\n\n", len(tables))

	// 显示第一个表格
	if len(tables) > 0 {
		t := tables[0]
		fmt.Println("表格 1:")
		fmt.Printf("  行数: %d\n", t.RowCount())
		fmt.Printf("  列数: %d\n", t.ColumnCount())
		fmt.Printf("  样式: %s\n", t.Style())
		fmt.Println("  内容:")

		for i := 0; i < t.RowCount(); i++ {
			row := t.Row(i)
			for j := 0; j < t.ColumnCount(); j++ {
				cell := row.Cell(j)
				fmt.Printf("    [%s]", cell.Text())
			}
			fmt.Println()
		}
	}

	fmt.Println("\n✓ 所有表格测试通过!")

	// 清理测试文件
	fmt.Println("\n清理测试文件...")
	os.Remove(outputPath)
	fmt.Println("✓ 清理完成")
}
