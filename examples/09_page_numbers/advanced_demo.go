package main

import (
	"fmt"
	"log"

	"github.com/zhangyang/docSwap/api"
	"github.com/zhangyang/docSwap/domain"
)

func main() {
	fmt.Println("=== 高级页码示例 ===\n")

	// 创建新文档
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

	// 设置页面大小
	section.SetPageSize(domain.PageSizeA4)
	section.SetMargins(domain.NormalMargins)

	// 添加页脚 - 显示"第 X 页 / 共 Y 页"
	footer, err := section.Footer(domain.FooterDefault)
	if err != nil {
		log.Fatalf("获取页脚失败: %v", err)
	}

	footerPara, _ := footer.AddParagraph()
	footerPara.SetAlignment(domain.AlignmentCenter)

	// 添加文本"第"
	footerRun1, _ := footerPara.AddRun()
	footerRun1.SetText("第 ")

	// 添加页码字段
	footerRun2, _ := footerPara.AddRun()
	footerRun2.AddField(domain.NewPageNumberField())

	// 添加文本" 页 / 共 "
	footerRun3, _ := footerPara.AddRun()
	footerRun3.SetText(" 页 / 共 ")

	// 添加总页数字段
	footerRun4, _ := footerPara.AddRun()
	footerRun4.AddField(domain.NewPageCountField())

	// 添加文本" 页"
	footerRun5, _ := footerPara.AddRun()
	footerRun5.SetText(" 页")

	// 添加页眉 - 显示文档标题
	header, err := section.Header(domain.HeaderDefault)
	if err != nil {
		log.Fatalf("获取页眉失败: %v", err)
	}

	headerPara, _ := header.AddParagraph()
	headerRun, _ := headerPara.AddRun()
	headerRun.SetText("页码示例文档")
	headerRun.SetBold(true)

	// 添加多个段落以生成多个页面
	for i := 1; i <= 10; i++ {
		para, _ := doc.AddParagraph()
		run, _ := para.AddRun()
		run.SetText(fmt.Sprintf("第 %d 页的内容：这是一个包含页码的文档示例。", i))

		// 每2个段落添加一个分页符
		if i%2 == 0 && i < 10 {
			paraBreak, _ := doc.AddParagraph()
			paraBreak.AddBreak(domain.BreakTypePage)
		}
	}

	// 保存文档
	filename := "page_numbers_advanced_example.docx"
	err = doc.Save(filename)
	if err != nil {
		log.Fatalf("保存文档失败: %v", err)
	}

	fmt.Printf("✓ 文档已保存: %s\n", filename)
	fmt.Println("\n文档包含：")
	fmt.Println("  - 页眉：显示文档标题（粗体）")
	fmt.Println("  - 页脚：居中显示页码（第 X 页 / 共 Y 页）")
	fmt.Println("  - 10个段落，分为多个页面")
	fmt.Println("\n功能说明：")
	fmt.Println("  ✓ PAGE - 当前页码")
	fmt.Println("  ✓ NUMPAGES - 总页数")
	fmt.Println("  ✓ 页码在每一页自动更新")
}
