package main

import (
	"fmt"
	"log"

	"github.com/zhangyang/docSwap/api"
	"github.com/zhangyang/docSwap/domain"
)

func main() {
	fmt.Println("=== docSwap 综合功能演示 ===\n")

	// 创建文档
	fmt.Println("步骤 1: 创建文档...")
	doc, err := api.NewDocumentBuilder().
		WithTitle("docSwap 功能演示").
		WithAuthor("docSwap Team").
		Build()
	if err != nil {
		log.Fatalf("创建文档失败: %v", err)
	}

	// 添加标题
	titlePara, _ := doc.AddParagraph()
	titleRun, _ := titlePara.AddRun()
	titleRun.SetText("docSwap - Go 文档处理库")
	titleRun.SetBold(true)
	titleRun.SetFontSize(32)
	titleRun.SetColor(0x2E75B6) // 蓝色
	titlePara.SetAlignment(domain.AlignmentCenter)

	doc.AddParagraph()

	// 添加副标题
	subtitlePara, _ := doc.AddParagraph()
	subtitleRun, _ := subtitlePara.AddRun()
	subtitleRun.SetText("完整的功能展示")
	subtitleRun.SetFontSize(18)
	subtitlePara.SetAlignment(domain.AlignmentCenter)

	doc.AddParagraph()

	// 添加简介
	fmt.Println("步骤 2: 添加段落...")
	introPara, _ := doc.AddParagraph()
	introRun, _ := introPara.AddRun()
	introRun.SetText("docSwap 是一个功能强大的 Go 文档处理库，支持多种格式的文档创建和转换。")

	// 添加特性列表
	fmt.Println("步骤 3: 添加特性列表...")
	featuresPara, _ := doc.AddParagraph()
	featuresRun1, _ := featuresPara.AddRun()
	featuresRun1.SetText("核心特性：")
	featuresRun1.SetBold(true)

	features := []string{
		"✓ Word 文档 (.docx) 创建和读取",
		"✓ Markdown (.md) 导入导出",
		"✓ HTML (.html) 双向转换",
		"✓ 表格支持（包括单元格合并）",
		"✓ 模板变量替换",
		"✓ 丰富的文本样式",
		"✓ 图片插入",
		"✓ 页眉页脚和页码",
	}

	for _, feature := range features {
		fPara, _ := doc.AddParagraph()
		fRun, _ := fPara.AddRun()
		fRun.SetText(feature)
	}

	doc.AddParagraph()

	// 添加表格
	fmt.Println("步骤 4: 添加表格...")
	table, _ := doc.AddTable(3, 3)
	table.SetStyle(domain.TableStyleGrid)

	// 表头
	headerRow := table.Row(0)
	headers := []string{"功能", "状态", "说明"}
	for i, text := range headers {
		cell := headerRow.Cell(i)
		para, _ := cell.AddParagraph()
		run, _ := para.AddRun()
		run.SetText(text)
		run.SetBold(true)
		cell.SetBackground(0x4472C4) // 深蓝色
	}

	// 数据行 - 第一行
	row1 := table.Row(1)
	row1Cell0 := row1.Cell(0)
	para1_0, _ := row1Cell0.AddParagraph()
	run1_0, _ := para1_0.AddRun()
	run1_0.SetText("Word 读写")

	row1Cell1 := row1.Cell(1)
	para1_1, _ := row1Cell1.AddParagraph()
	run1_1, _ := para1_1.AddRun()
	run1_1.SetText("✓ 完成")

	row1Cell2 := row1.Cell(2)
	para1_2, _ := row1Cell2.AddParagraph()
	run1_2, _ := para1_2.AddRun()
	run1_2.SetText("完整的 Word 文档支持")

	// 数据行 - 第二行
	row2 := table.Row(2)
	row2Cell0 := row2.Cell(0)
	para2_0, _ := row2Cell0.AddParagraph()
	run2_0, _ := para2_0.AddRun()
	run2_0.SetText("表格支持")

	row2Cell1 := row2.Cell(1)
	para2_1, _ := row2Cell1.AddParagraph()
	run2_1, _ := para2_1.AddRun()
	run2_1.SetText("✓ 完成")

	row2Cell2 := row2.Cell(2)
	para2_2, _ := row2Cell2.AddParagraph()
	run2_2, _ := para2_2.AddRun()
	run2_2.SetText("包括合并单元格")

	doc.AddParagraph()

	// 添加使用示例
	fmt.Println("步骤 5: 添加代码示例...")
	examplePara, _ := doc.AddParagraph()
	exampleRun, _ := examplePara.AddRun()
	exampleRun.SetText("使用示例：")
	exampleRun.SetBold(true)

	doc.AddParagraph()

	codeExample := `// 创建文档
doc, _ := api.NewDocumentBuilder().Build()

// 添加段落
para, _ := doc.AddParagraph()
run, _ := para.AddRun()
run.SetText("Hello, World!")

// 保存文档
doc.Save("output.docx")`

	codePara, _ := doc.AddParagraph()
	codeRun, _ := codePara.AddRun()
	codeRun.SetText(codeExample)
	codeRun.SetFont("Courier New")

	// 转换为 HTML
	fmt.Println("步骤 6: 转换为 HTML...")
	html, err := doc.ToHTML()
	if err != nil {
		log.Printf("转换为 HTML 失败: %v", err)
	} else {
		fmt.Println("✓ HTML 生成成功")
		fmt.Printf("  HTML 长度: %d 字符\n", len(html))
	}

	// 保存文档
	fmt.Println("\n步骤 7: 保存文档...")

	// 保存为 Word
	err = doc.Save("comprehensive_demo.docx")
	if err != nil {
		log.Fatalf("保存 Word 文档失败: %v", err)
	}
	fmt.Println("✓ Word 文档已保存: comprehensive_demo.docx")

	// 保存为 Markdown
	err = doc.Save("comprehensive_demo.md")
	if err != nil {
		log.Printf("保存 Markdown 失败: %v", err)
	} else {
		fmt.Println("✓ Markdown 文档已保存: comprehensive_demo.md")
	}

	// 显示文档统计信息
	fmt.Println("\n步骤 8: 文档统计信息...")
	fmt.Printf("  段落数: %d\n", len(doc.Paragraphs()))
	fmt.Printf("  表格数: %d\n", len(doc.Tables()))

	// 显示表格详情
	for i, table := range doc.Tables() {
		row := table.Row(0)
		fmt.Printf("  表格 %d: %d 列\n", i+1, len(row.Cells()))
	}

	fmt.Println("\n=== 功能总结 ===")
	fmt.Println("✓ 文档创建")
	fmt.Println("✓ 段落和文本样式")
	fmt.Println("✓ 表格支持")
	fmt.Println("✓ Word 文档保存")
	fmt.Println("✓ Markdown 导出")
	fmt.Println("✓ HTML 转换")
	fmt.Println("\n文档已成功生成！请查看生成的文件。")
}
