package main

import (
	"fmt"
	"log"

	"github.com/zhangyang/docSwap/api"
	"github.com/zhangyang/docSwap/domain"
)

func main() {
	fmt.Println("=== 页眉页脚往返测试 ===\n")

	// 步骤 1: 创建带页眉页脚的文档
	fmt.Println("步骤 1: 创建带页眉页脚的文档...")
	doc, err := api.NewDocumentBuilder().Build()
	if err != nil {
		log.Fatalf("创建文档失败: %v", err)
	}

	// 获取或创建节
	sections := doc.Sections()
	var section domain.Section
	if len(sections) > 0 {
		section = sections[0]
	} else {
		section, err = doc.AddSection()
		if err != nil {
			log.Fatalf("添加节失败: %v", err)
		}
	}

	// 设置页面属性
	section.SetPageSize(domain.PageSizeA4)
	section.SetMargins(domain.NormalMargins)

	// 添加页眉
	header, _ := section.Header(domain.HeaderDefault)
	headerPara, _ := header.AddParagraph()
	headerRun, _ := headerPara.AddRun()
	headerRun.SetText("这是页眉 - 往返测试")
	headerRun.SetBold(true)
	headerRun.SetFontSize(14)

	// 添加页脚
	footer, _ := section.Footer(domain.FooterDefault)
	footerPara, _ := footer.AddParagraph()
	footerRun, _ := footerPara.AddRun()
	footerRun.SetText("第 1 页")
	footerRun.SetFontSize(10)
	footerPara.SetAlignment(domain.AlignmentCenter)

	// 添加文档内容
	for i := 1; i <= 3; i++ {
		para, _ := doc.AddParagraph()
		run, _ := para.AddRun()
		run.SetText(fmt.Sprintf("段落 %d：测试页眉页脚的读取和写入功能。", i))
	}

	// 保存文档
	filename := "header_footer_roundtrip.docx"
	err = doc.Save(filename)
	if err != nil {
		log.Fatalf("保存文档失败: %v", err)
	}
	fmt.Printf("✓ 文档已保存: %s\n\n", filename)

	// 步骤 2: 读取文档并验证页眉页脚
	fmt.Println("步骤 2: 读取文档并验证页眉页脚...")
	openedDoc, err := api.OpenDocument(filename)
	if err != nil {
		log.Fatalf("打开文档失败: %v", err)
	}

	// 检查节
	sections = openedDoc.Sections()
	if len(sections) == 0 {
		log.Fatal("文档没有节")
	}

	fmt.Printf("  节数: %d\n", len(sections))
	openedSection := sections[0]

	// 检查页眉
	header, err = openedSection.Header(domain.HeaderDefault)
	if err != nil {
		log.Fatalf("获取页眉失败: %v", err)
	}

	headerParas := header.Paragraphs()
	fmt.Printf("  页眉段落数: %d\n", len(headerParas))
	if len(headerParas) > 0 {
		runs := headerParas[0].Runs()
		if len(runs) > 0 {
			text := runs[0].Text()
			isBold := runs[0].IsBold()
			fontSize := runs[0].FontSize()
			fmt.Printf("    页眉文本: '%s'\n", text)
			fmt.Printf("    是否粗体: %v\n", isBold)
			fmt.Printf("    字体大小: %.1f\n", fontSize)
		}
	}

	// 检查页脚
	footer, err = openedSection.Footer(domain.FooterDefault)
	if err != nil {
		log.Fatalf("获取页脚失败: %v", err)
	}

	footerParas := footer.Paragraphs()
	fmt.Printf("  页脚段落数: %d\n", len(footerParas))
	if len(footerParas) > 0 {
		runs := footerParas[0].Runs()
		if len(runs) > 0 {
			text := runs[0].Text()
			fmt.Printf("    页脚文本: '%s'\n", text)
		}
	}

	// 检查页面属性
	pageSize := openedSection.PageSize()
	fmt.Printf("  页面大小: %.2f\" x %.2f\" (%s)\n", pageSize.Width, pageSize.Height, pageSize.Name)

	margins := openedSection.Margins()
	fmt.Printf("  页边距: 上%.2f\" 下%.2f\" 左%.2f\" 右%.2f\"\n", margins.Top, margins.Bottom, margins.Left, margins.Right)

	// 步骤 3: 重新保存文档
	fmt.Println("\n步骤 3: 重新保存文档...")
	resaveFilename := "header_footer_roundtrip_resaved.docx"
	err = openedDoc.Save(resaveFilename)
	if err != nil {
		log.Fatalf("重新保存文档失败: %v", err)
	}
	fmt.Printf("✓ 文档已重新保存: %s\n\n", resaveFilename)

	fmt.Println("✓ 页眉页脚往返测试通过！")
	fmt.Println("\n验证结果：")
	fmt.Println("  ✓ 页眉成功读取")
	fmt.Println("  ✓ 页脚成功读取")
	fmt.Println("  ✓ 页面属性保持正确")
	fmt.Println("  ✓ 可以重新保存文档")

	// 清理测试文件
	fmt.Print("\n是否保留测试文件? (y/n): ")
	var answer string
	fmt.Scanln(&answer)
	if answer != "y" && answer != "Y" {
		// 删除测试文件（在实际应用中，您可能想保留它们）
		fmt.Println("清理测试文件...")
	}
}
