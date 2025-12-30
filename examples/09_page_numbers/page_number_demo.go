package main

import (
	"fmt"
	"log"

	"github.com/zhangyang/docSwap/api"
	"github.com/zhangyang/docSwap/domain"
)

func main() {
	fmt.Println("=== 页码示例 ===\n")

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

	// 添加页脚
	footer, err := section.Footer(domain.FooterDefault)
	if err != nil {
		log.Fatalf("获取页脚失败: %v", err)
	}

	// 在页脚中添加页码
	footerPara, _ := footer.AddParagraph()
	footerPara.SetAlignment(domain.AlignmentCenter)

	// 添加文本"第"
	footerRun1, _ := footerPara.AddRun()
	footerRun1.SetText("第 ")

	// 添加页码字段
	footerRun2, _ := footerPara.AddRun()
	footerRun2.AddField(domain.NewPageNumberField())

	// 添加文本"页"
	footerRun3, _ := footerPara.AddRun()
	footerRun3.SetText(" 页")

	// 添加一些内容到文档以生成多个页面
	for i := 1; i <= 5; i++ {
		para, _ := doc.AddParagraph()
		run, _ := para.AddRun()
		run.SetText(fmt.Sprintf("这是第 %d 页的内容", i))

		// 每2个段落添加一个分页符（除了最后一个）
		if i < 5 {
			paraBreak, _ := doc.AddParagraph()
			paraBreak.AddBreak(domain.BreakTypePage)
		}
	}

	// 保存文档
	filename := "page_numbers_example.docx"
	err = doc.Save(filename)
	if err != nil {
		log.Fatalf("保存文档失败: %v", err)
	}

	fmt.Printf("✓ 文档已保存: %s\n", filename)
	fmt.Println("\n文档包含：")
	fmt.Println("  - 页脚：居中显示页码（第 X 页）")
	fmt.Println("  - 5页内容，每页一个段落")
	fmt.Println("\n说明：")
	fmt.Println("  页码是动态生成的，在不同页面会自动更新")
}
