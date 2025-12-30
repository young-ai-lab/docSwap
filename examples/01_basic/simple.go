// Package main 提供一个简单的使用示例
package main

import (
	"fmt"
	"log"

	core "github.com/zhangyang/docSwap/internal/core"
	"github.com/zhangyang/docSwap/domain"
)

func main() {
	fmt.Println("=== docSwap 示例程序 ===")
	fmt.Println()

	// 1. 创建文档
	fmt.Println("1. 创建文档...")
	doc := core.NewDocument()

	// 2. 设置文档属性
	fmt.Println("2. 设置文档属性...")
	doc.SetTitle("示例文档")
	doc.SetAuthor("Zhang Yang")
	doc.SetSubject("docSwap 示例")

	// 3. 添加标题段落
	fmt.Println("3. 添加标题段落...")
	titlePara, err := doc.AddParagraph()
	if err != nil {
		log.Fatal(err)
	}

	titleRun, err := titlePara.AddRun()
	if err != nil {
		log.Fatal(err)
	}

	titleRun.SetText("Hello, docSwap!")
	titleRun.SetBold(true)
	titleRun.SetFontSize(32)
	titleRun.SetColor(domain.Blue)

	titlePara.SetAlignment(domain.AlignmentCenter)

	// 4. 添加正文段落
	fmt.Println("4. 添加正文段落...")
	bodyPara, err := doc.AddParagraph()
	if err != nil {
		log.Fatal(err)
	}

	_, _ = bodyPara.AddText("这是一个使用 ")
	bodyRun2, _ := bodyPara.AddText("docSwap")
	bodyRun2.SetBold(true)
	bodyRun2.SetColor(domain.Red)
	_, _ = bodyPara.AddText(" 库创建的示例文档。")

	bodyPara.SetSpacing(12, 12)

	// 5. 添加表格
	fmt.Println("5. 添加表格...")
	table, err := doc.AddTable(3, 2)
	if err != nil {
		log.Fatal(err)
	}

	// 填充表头
	headerCell := table.Row(0).Cell(0)
	headerPara, _ := headerCell.AddParagraph()
	headerRun, _ := headerPara.AddRun()
	headerRun.SetText("姓名")
	headerRun.SetBold(true)

	headerCell2 := table.Row(0).Cell(1)
	headerPara2, _ := headerCell2.AddParagraph()
	headerRun2, _ := headerPara2.AddRun()
	headerRun2.SetText("年龄")
	headerRun2.SetBold(true)

	// 填充数据行
	row1Cell1 := table.Row(1).Cell(0)
	row1Para1, _ := row1Cell1.AddParagraph()
	row1Run1, _ := row1Para1.AddRun()
	row1Run1.SetText("张三")

	row1Cell2 := table.Row(1).Cell(1)
	row1Para2, _ := row1Cell2.AddParagraph()
	row1Run2, _ := row1Para2.AddRun()
	row1Run2.SetText("25")

	row2Cell1 := table.Row(2).Cell(0)
	row2Para1, _ := row2Cell1.AddParagraph()
	row2Run1, _ := row2Para1.AddRun()
	row2Run1.SetText("李四")

	row2Cell2 := table.Row(2).Cell(1)
	row2Para2, _ := row2Cell2.AddParagraph()
	row2Run2, _ := row2Para2.AddRun()
	row2Run2.SetText("30")

	// 6. 添加节
	fmt.Println("6. 添加节...")
	section, err := doc.AddSection()
	if err != nil {
		log.Fatal(err)
	}
	section.SetPageSize(domain.PageSizeA4)
	section.SetMargins(domain.NormalMargins)

	// 7. 统计信息
	fmt.Println()
	fmt.Println("=== 文档统计 ===")
	fmt.Printf("段落数: %d\n", len(doc.Paragraphs()))
	fmt.Printf("表格数: %d\n", len(doc.Tables()))
	fmt.Printf("节数: %d\n", len(doc.Sections()))

	// 8. 显示内容
	fmt.Println()
	fmt.Println("=== 文档内容 ===")
	for i, para := range doc.Paragraphs() {
		fmt.Printf("段落 %d: %s\n", i+1, para.Text())
	}

	fmt.Println()
	fmt.Println("示例程序运行完成!")
	fmt.Println("注意：实际的 Word 文档生成功能将在后续实现。")
}
