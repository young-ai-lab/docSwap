package main

import (
	"fmt"
	"log"

	"github.com/zhangyang/docSwap/api"
)

func main() {
	// 测试 1: 创建简单文档
	fmt.Println("测试 1: 创建简单文档")
	doc, err := api.NewDocumentBuilder().
		WithTitle("测试文档").
		WithAuthor("docSwap").
		AddParagraph().
			Text("Hello, World!").
			End().
		Build()

	if err != nil {
		log.Fatal(err)
	}

	// 保存文档
	err = doc.Save("test_output.docx")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("✓ 文档已保存到 test_output.docx")

	// 测试 2: 使用 Builder API
	fmt.Println("\n测试 2: 使用 Builder API")
	err = api.CreateAndSaveDocument("builder_output.docx", func(b *api.DocumentBuilder) {
		b.WithTitle("Builder 测试文档").
			WithAuthor("docSwap").
			AddParagraph().
				Text("这是使用 Builder API 创建的文档").
				End()
	})

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("✓ Builder 文档已保存到 builder_output.docx")

	// 测试 3: 检查文档内容
	fmt.Println("\n测试 3: 检查文档内容")
	for i, para := range doc.Paragraphs() {
		text := ""
		for _, run := range para.Runs() {
			text += run.Text()
		}
		fmt.Printf("段落 %d: %s\n", i+1, text)
	}

	fmt.Println("\n✓ 所有测试通过!")
}
