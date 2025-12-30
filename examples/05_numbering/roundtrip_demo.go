package main

import (
	"fmt"
	"log"
	"os"

	"github.com/zhangyang/docSwap/api"
	"github.com/zhangyang/docSwap/domain"
)

func main() {
	fmt.Println("=== 编号功能完整测试（写入+读取）===\n")

	outputPath := "numbering_roundtrip_test.docx"

	// 步骤 1: 创建并保存带编号的文档
	fmt.Println("步骤 1: 创建带编号的文档...")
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
	titleRun.SetText("编号功能完整测试")
	titleRun.SetBold(true)
	titleRun.SetFontSize(24)

	// 创建数字编号定义
	decimalNum, err := doc.AddNumbering()
	if err != nil {
		log.Fatal(err)
	}
	decimalNum.SetType(domain.NumberingTypeDecimal)

	// 添加级别
	level0, _ := decimalNum.AddLevel(0)
	level0.SetFormat("%1.")

	level1, _ := decimalNum.AddLevel(1)
	level1.SetFormat("%1.%2.")

	// 添加带编号的段落
	fmt.Println("  - 添加编号段落...")
	items := []string{
		"第一项：项目启动",
		"第二项：需求分析",
		"第三项：系统设计",
	}

	for i, item := range items {
		para, _ := doc.AddParagraph()
		para.AddText(item)

		// 应用第0级编号
		para.SetNumbering(domain.NumberingReference{
			ID:    decimalNum.ID(),
			Level: 0,
		})

		// 添加子项
		for j := 1; j <= 2; j++ {
			subPara, _ := doc.AddParagraph()
			subPara.AddText(fmt.Sprintf("  子任务 %d.%d", i+1, j))

			// 应用第1级编号
			subPara.SetNumbering(domain.NumberingReference{
				ID:    decimalNum.ID(),
				Level: 1,
			})
		}
	}

	// 创建项目符号列表
	fmt.Println("  - 添加项目符号列表...")
	bulletNum, err := doc.AddNumbering()
	if err != nil {
		log.Fatal(err)
	}
	bulletNum.SetType(domain.NumberingTypeBullet)

	bulletLevel0, _ := bulletNum.AddLevel(0)
	bulletLevel0.SetFormat("•")

	// 添加分隔段落
	sepPara, _ := doc.AddParagraph()
	sepPara.AddText("")

	bulletItems := []string{
		"苹果",
		"香蕉",
		"橙子",
	}

	for _, item := range bulletItems {
		para, _ := doc.AddParagraph()
		para.AddText(item)

		para.SetNumbering(domain.NumberingReference{
			ID:    bulletNum.ID(),
			Level: 0,
		})
	}

	// 保存文档
	fmt.Println("  - 保存文档...")
	err = doc.Save(outputPath)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("✓ 文档已保存: %s\n\n", outputPath)

	// 步骤 2: 读取并验证文档
	fmt.Println("步骤 2: 读取并验证文档...")

	// 读取文档
	openedDoc, err := api.OpenDocument(outputPath)
	if err != nil {
		log.Fatalf("读取文档失败: %v", err)
	}

	// 验证编号定义
	fmt.Println("  - 验证编号定义:")
	numberings := openedDoc.Numberings()
	fmt.Printf("    编号定义数量: %d\n", len(numberings))

	for i, num := range numberings {
		fmt.Printf("\n    编号定义 %d:\n", i+1)
		fmt.Printf("      ID: %d\n", num.ID())
		fmt.Printf("      类型: %v\n", num.Type())
		fmt.Printf("      级别数: %d\n", len(num.Levels()))

		for j, lvl := range num.Levels() {
			fmt.Printf("        级别 %d: 格式=%s, 起始=%d\n",
				j, lvl.Format(), lvl.Start())
		}
	}

	// 验证段落编号
	fmt.Println("\n  - 验证段落编号:")
	paragraphs := openedDoc.Paragraphs()

	numberingParagraphCount := 0
	for _, para := range paragraphs {
		numRef := para.Numbering()
		if numRef.ID > 0 {
			numberingParagraphCount++
			text := para.Text()
			if text != "" {
				fmt.Printf("    段落 %d: ID=%d, Level=%d, 文本='%s'\n",
					numberingParagraphCount, numRef.ID, numRef.Level, text)
			}
		}
	}

	fmt.Printf("\n    总共 %d 个段落带有编号\n", numberingParagraphCount)

	// 步骤 3: 重新保存并验证（可选）
	fmt.Println("\n步骤 3: 重新保存文档...")
	reSavePath := "numbering_roundtrip_resaved.docx"
	err = openedDoc.Save(reSavePath)
	if err != nil {
		log.Fatalf("重新保存失败: %v", err)
	}

	fmt.Printf("✓ 文档已重新保存: %s\n", reSavePath)

	// 再次读取验证
	fmt.Println("\n步骤 4: 再次读取验证...")
	reopenedDoc, err := api.OpenDocument(reSavePath)
	if err != nil {
		log.Fatalf("重新读取失败: %v", err)
	}

	reopenedNumberings := reopenedDoc.Numberings()
	fmt.Printf("  重新保存后的编号定义数量: %d\n", len(reopenedNumberings))

	// 验证编号定义是否一致
	if len(reopenedNumberings) != len(numberings) {
		log.Fatalf("编号定义数量不一致: 原始=%d, 重新保存=%d",
			len(numberings), len(reopenedNumberings))
	}

	fmt.Println("\n✓ 编号功能完整测试通过!")

	// 清理测试文件
	fmt.Println("\n是否保留测试文件? (y/n): ")
	var answer string
	fmt.Scanln(&answer)
	if answer != "y" && answer != "Y" {
		fmt.Println("清理测试文件...")
		os.Remove(outputPath)
		os.Remove(reSavePath)
		fmt.Println("✓ 清理完成")
	} else {
		fmt.Println("✓ 测试文件已保留")
	}
}
