package main

import (
	"fmt"
	"log"
	"os"

	"github.com/zhangyang/docSwap/api"
	"github.com/zhangyang/docSwap/domain"
)

func main() {
	fmt.Println("=== 编号/列表功能测试 ===\n")

	// 创建文档
	doc, err := api.NewDocumentBuilder().
		WithTitle("编号功能测试").
		WithAuthor("docSwap").
		Build()

	if err != nil {
		log.Fatal(err)
	}

	// 添加标题
	titlePara, _ := doc.AddParagraph()
	titleRun, _ := titlePara.AddRun()
	titleRun.SetText("编号和列表功能示例")
	titleRun.SetBold(true)
	titleRun.SetFontSize(24)

	// 示例 1: 数字编号列表
	fmt.Println("创建数字编号列表...")
	title1, _ := doc.AddParagraph()
	run1, _ := title1.AddRun()
	run1.SetText("\n1. 数字编号列表:")
	run1.SetBold(true)

	// 创建数字编号定义
	decimalNum, err := doc.AddNumbering()
	if err != nil {
		log.Fatal(err)
	}
	decimalNum.SetType(domain.NumberingTypeDecimal)

	// 添加第0级
	level0, _ := decimalNum.AddLevel(0)
	level0.SetFormat("%1.")

	// 添加第1级
	level1, _ := decimalNum.AddLevel(1)
	level1.SetFormat("%1.%2.")

	// 添加带编号的段落
	for i := 1; i <= 3; i++ {
		para, _ := doc.AddParagraph()
		para.AddText(fmt.Sprintf("第 %d 项主内容", i))

		// 应用第0级编号
		para.SetNumbering(domain.NumberingReference{
			ID:    decimalNum.ID(),
			Level: 0,
		})

		// 添加子项
		for j := 1; j <= 2; j++ {
			subPara, _ := doc.AddParagraph()
			subPara.AddText(fmt.Sprintf("  子项 %d.%d", i, j))

			// 应用第1级编号
			subPara.SetNumbering(domain.NumberingReference{
				ID:    decimalNum.ID(),
				Level: 1,
			})
		}
	}

	// 示例 2: 项目符号列表
	fmt.Println("创建项目符号列表...")
	title2, _ := doc.AddParagraph()
	run2, _ := title2.AddRun()
	run2.SetText("\n2. 项目符号列表:")
	run2.SetBold(true)

	// 创建项目符号编号定义
	bulletNum, err := doc.AddNumbering()
	if err != nil {
		log.Fatal(err)
	}
	bulletNum.SetType(domain.NumberingTypeBullet)

	// 添加级别
	bulletLevel0, _ := bulletNum.AddLevel(0)
	bulletLevel0.SetFormat("•")

	bulletLevel1, _ := bulletNum.AddLevel(1)
	bulletLevel1.SetFormat("○")

	// 添加带项目符号的段落
	bulletItems := []string{
		"苹果",
		"香蕉",
		"橙子",
	}

	for _, item := range bulletItems {
		para, _ := doc.AddParagraph()
		para.AddText(item)

		// 应用第0级编号
		para.SetNumbering(domain.NumberingReference{
			ID:    bulletNum.ID(),
			Level: 0,
		})
	}

	// 示例 3: 字母编号列表
	fmt.Println("创建字母编号列表...")
	title3, _ := doc.AddParagraph()
	run3, _ := title3.AddRun()
	run3.SetText("\n3. 字母编号列表:")
	run3.SetBold(true)

	// 创建字母编号定义
	letterNum, err := doc.AddNumbering()
	if err != nil {
		log.Fatal(err)
	}
	letterNum.SetType(domain.NumberingTypeUpperLetter)

	letterLevel0, _ := letterNum.AddLevel(0)
	letterLevel0.SetFormat("%1.")

	// 添加带字母编号的段落
	letters := []string{"第一步：准备材料", "第二步：处理数据", "第三步：生成报告"}

	for _, item := range letters {
		para, _ := doc.AddParagraph()
		para.AddText(item)

		para.SetNumbering(domain.NumberingReference{
			ID:    letterNum.ID(),
			Level: 0,
		})
	}

	// 示例 4: 罗马数字编号
	fmt.Println("创建罗马数字编号列表...")
	title4, _ := doc.AddParagraph()
	run4, _ := title4.AddRun()
	run4.SetText("\n4. 罗马数字编号列表:")
	run4.SetBold(true)

	// 创建罗马数字编号定义
	romanNum, err := doc.AddNumbering()
	if err != nil {
		log.Fatal(err)
	}
	romanNum.SetType(domain.NumberingTypeUpperRoman)

	romanLevel0, _ := romanNum.AddLevel(0)
	romanLevel0.SetFormat("%1.")

	// 添加带罗马数字编号的段落
	romanItems := []string{
		"第一部分：引言",
		"第二部分：方法",
		"第三部分：结果",
		"第四部分：结论",
	}

	for _, item := range romanItems {
		para, _ := doc.AddParagraph()
		para.AddText(item)

		para.SetNumbering(domain.NumberingReference{
			ID:    romanNum.ID(),
			Level: 0,
		})
	}

	// 保存文档
	outputPath := "numbering_test.docx"
	err = doc.Save(outputPath)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("✓ 文档已保存: %s\n\n", outputPath)

	// 验证文档信息
	fmt.Println("验证编号信息...")
	fmt.Printf("编号定义数量: %d\n", len(doc.Numberings()))

	for i, num := range doc.Numberings() {
		fmt.Printf("\n编号定义 %d:\n", i+1)
		fmt.Printf("  ID: %d\n", num.ID())
		fmt.Printf("  类型: %v\n", num.Type())
		fmt.Printf("  级别数: %d\n", len(num.Levels()))

		for j, lvl := range num.Levels() {
			fmt.Printf("    级别 %d: 格式=%s, 起始=%d\n",
				j, lvl.Format(), lvl.Start())
		}
	}

	fmt.Println("\n✓ 编号测试通过!")

	// 询问是否清理
	fmt.Printf("\n是否保留测试文件 '%s'? (y/n): ", outputPath)
	var answer string
	fmt.Scanln(&answer)
	if answer != "y" && answer != "Y" {
		fmt.Println("清理测试文件...")
		os.Remove(outputPath)
		fmt.Println("✓ 清理完成")
	} else {
		fmt.Println("✓ 测试文件已保留")
	}
}
