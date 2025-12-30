package main

import (
	"fmt"
	"log"
	"os"

	"github.com/zhangyang/docSwap/api"
)

func main() {
	// 步骤 1: 创建一个测试文档
	fmt.Println("步骤 1: 创建测试文档")
	testDoc, err := api.NewDocumentBuilder().
		WithTitle("测试文档").
		WithAuthor("docSwap").
		AddParagraph().
			Text("这是第一段文本").
			End().
		AddParagraph().
			Text("这是第二段文本").
			End().
		Build()

	if err != nil {
		log.Fatal(err)
	}

	err = testDoc.Save("test_input.docx")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("✓ 测试文档已创建: test_input.docx")

	// 步骤 2: 打开刚创建的文档
	fmt.Println("\n步骤 2: 打开文档")
	openedDoc, err := api.OpenDocument("test_input.docx")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("✓ 文档已打开")

	// 步骤 3: 检查文档内容
	fmt.Println("\n步骤 3: 检查文档内容")
	paras := openedDoc.Paragraphs()
	fmt.Printf("段落数: %d\n", len(paras))

	for i, para := range paras {
		text := ""
		for _, run := range para.Runs() {
			text += run.Text()
		}
		fmt.Printf("段落 %d: %s\n", i+1, text)
	}

	// 步骤 4: 添加新段落并保存
	fmt.Println("\n步骤 4: 添加新段落并保存")
	openedDoc.AddParagraph()
	newPara, _ := openedDoc.Paragraphs()[len(openedDoc.Paragraphs())-1].AddRun()
	newPara.SetText("这是新添加的段落")

	err = openedDoc.Save("test_modified.docx")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("✓ 修改后的文档已保存: test_modified.docx")

	// 清理测试文件
	fmt.Println("\n清理测试文件...")
	os.Remove("test_input.docx")
	os.Remove("test_modified.docx")
	fmt.Println("✓ 测试完成!")
}
