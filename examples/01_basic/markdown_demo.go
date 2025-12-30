package main

import (
	"fmt"
	"log"
	"os"

	"github.com/zhangyang/docSwap/api"
)

func main() {
	// 测试 Markdown 功能

	// 步骤 1: 创建 Markdown 测试文件
	fmt.Println("步骤 1: 创建 Markdown 测试文件")
	mdContent := `# 测试文档

这是第一段文本。

这是第二段文本。

## 标题 2

这是标题下的内容。`

	err := os.WriteFile("test.md", []byte(mdContent), 0644)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("✓ Markdown 文件已创建: test.md")

	// 步骤 2: 打开 Markdown 文件
	fmt.Println("\n步骤 2: 打开 Markdown 文件")
	doc, err := api.OpenDocument("test.md")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("✓ Markdown 文件已打开")

	// 步骤 3: 检查文档内容
	fmt.Println("\n步骤 3: 检查文档内容")
	paras := doc.Paragraphs()
	fmt.Printf("段落数: %d\n", len(paras))

	for i, para := range paras {
		text := ""
		for _, run := range para.Runs() {
			text += run.Text()
		}
		fmt.Printf("段落 %d: %s\n", i+1, text)
	}

	// 步骤 4: 转换为 Word 文档
	fmt.Println("\n步骤 4: 转换为 Word 文档")
	err = doc.Save("test_from_md.docx")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("✓ 已保存为 Word 文档: test_from_md.docx")

	// 步骤 5: 转换回 Markdown
	fmt.Println("\n步骤 5: 转换回 Markdown")
	err = doc.Save("test_from_word.md")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("✓ 已保存为 Markdown 文档: test_from_word.md")

	// 清理测试文件
	fmt.Println("\n清理测试文件...")
	os.Remove("test.md")
	os.Remove("test_from_md.docx")
	os.Remove("test_from_word.md")
	fmt.Println("✓ 测试完成!")
}
