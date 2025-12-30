package main

import (
	"fmt"
	"log"

	"github.com/zhangyang/docSwap/api"
	"github.com/zhangyang/docSwap/domain"
)

func main() {
	fmt.Println("=== 页眉页脚示例 ===\n")

	// 创建新文档
	doc, err := api.NewDocumentBuilder().Build()
	if err != nil {
		log.Fatalf("创建文档失败: %v", err)
	}

	// 获取或创建第一个节
	sections := doc.Sections()
	var section domain.Section
	if len(sections) > 0 {
		section = sections[0]
	} else {
		// 如果没有节，添加一个新节
		section, err = doc.AddSection()
		if err != nil {
			log.Fatalf("添加节失败: %v", err)
		}
	}

	// 设置页面大小和边距
	section.SetPageSize(domain.PageSizeA4)
	section.SetMargins(domain.NormalMargins)

	// 添加默认页眉
	header, err := section.Header(domain.HeaderDefault)
	if err != nil {
		log.Fatalf("获取页眉失败: %v", err)
	}
	headerPara, _ := header.AddParagraph()
	headerRun, _ := headerPara.AddRun()
	headerRun.SetText("这是页眉 - docSwap")
	headerRun.SetBold(true)
	headerRun.SetFontSize(12)

	// 添加默认页脚
	footer, err := section.Footer(domain.FooterDefault)
	if err != nil {
		log.Fatalf("获取页脚失败: %v", err)
	}
	footerPara, _ := footer.AddParagraph()
	footerRun, _ := footerPara.AddRun()
	footerRun.SetText("第 1 页")
	footerRun.SetFontSize(10)
	footerPara.SetAlignment(domain.AlignmentCenter)

	// 添加文档内容
	para1, _ := doc.AddParagraph()
	run1, _ := para1.AddRun()
	run1.SetText("这是一个带有页眉和页脚的文档示例。")

	para2, _ := doc.AddParagraph()
	run2, _ := para2.AddRun()
	run2.SetText("文档内容应该显示在页眉和页脚之间。")

	// 添加多个段落以演示页码
	for i := 1; i <= 5; i++ {
		para, _ := doc.AddParagraph()
		run, _ := para.AddRun()
		run.SetText(fmt.Sprintf("这是第 %d 段内容，用于演示多页文档的页眉页脚效果。", i))
	}

	// 保存文档
	filename := "header_footer_example.docx"
	err = doc.Save(filename)
	if err != nil {
		log.Fatalf("保存文档失败: %v", err)
	}

	fmt.Printf("✓ 文档已保存: %s\n", filename)
	fmt.Println("\n文档包含：")
	fmt.Println("  - 页眉：'这是页眉 - docSwap'（粗体，12号字体）")
	fmt.Println("  - 页脚：'第 1 页'（居中，10号字体）")
	fmt.Println("  - 正文：多个段落演示内容")
}
