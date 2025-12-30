// Package main 提供 PDF 解析演示程序
//
// 此程序演示如何使用 docSwap 的 PDF 解析功能：
// - 解析 PDF 文件
// - 提取文本内容
// - 提取图片
// - 获取元数据
// - 遍历页面
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/zhangyang/docSwap/internal/parser/pdf"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("使用方法: pdf_parser_demo <pdf文件路径>")
		fmt.Println("\n示例:")
		fmt.Println("  pdf_parser_demo ./test.pdf")
		fmt.Println("  pdf_parser_demo ~/Documents/sample.pdf")
		os.Exit(1)
	}

	pdfPath := os.Args[1]

	// 检查文件是否存在
	if _, err := os.Stat(pdfPath); os.IsNotExist(err) {
		fmt.Printf("错误: 文件不存在: %s\n", pdfPath)
		os.Exit(1)
	}

	// 创建 PDF 解析器
	parser := pdf.NewParser()

	// 验证 PDF 文件
	fmt.Println("========================================")
	fmt.Println("验证 PDF 文件...")
	fmt.Println("========================================")
	if err := parser.Validate(pdfPath); err != nil {
		fmt.Printf("验证失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("✓ PDF 文件有效")

	// 解析 PDF 文件
	fmt.Println("\n========================================")
	fmt.Println("解析 PDF 文件...")
	fmt.Println("========================================")
	doc, err := parser.Parse(pdfPath)
	if err != nil {
		fmt.Printf("解析失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✓ 成功解析 PDF 文件\n")

	// 获取元数据
	fmt.Println("\n========================================")
	fmt.Println("PDF 元数据")
	fmt.Println("========================================")
	metadata, err := doc.Metadata()
	if err == nil {
		fmt.Printf("标题: %s\n", metadata.Title)
		fmt.Printf("作者: %s\n", metadata.Author)
		fmt.Printf("主题: %s\n", metadata.Subject)
		fmt.Printf("关键词: %s\n", metadata.Keywords)
		fmt.Printf("创建程序: %s\n", metadata.Creator)
		fmt.Printf("生成程序: %s\n", metadata.Producer)
		fmt.Printf("创建日期: %s\n", metadata.CreationDate)
		fmt.Printf("修改日期: %s\n", metadata.ModDate)
		fmt.Printf("页数: %d\n", metadata.PageCount)
		fmt.Printf("是否加密: %v\n", metadata.Encrypted)
	}

	// 页面信息
	fmt.Println("\n========================================")
	fmt.Println("页面信息")
	fmt.Println("========================================")
	fmt.Printf("总页数: %d\n", doc.PageCount())

	pages := doc.Pages()
	if len(pages) > 0 {
		firstPage := pages[0]
		fmt.Printf("\n第 1 页尺寸:\n")
		fmt.Printf("  宽度: %.2f 点\n", firstPage.Width())
		fmt.Printf("  高度: %.2f 点\n", firstPage.Height())
		fmt.Printf("  旋转角度: %d°\n", firstPage.Rotation())
	}

	// 提取文本
	fmt.Println("\n========================================")
	fmt.Println("提取文本内容")
	fmt.Println("========================================")
	text, err := doc.ExtractText()
	if err != nil {
		fmt.Printf("提取文本失败: %v\n", err)
	} else {
		// 显示前 500 个字符
		if len(text) > 500 {
			fmt.Printf("文本预览 (前 500 字符):\n%s\n...\n(总共 %d 字符)\n", text[:500], len(text))
		} else {
			fmt.Printf("文本内容:\n%s\n", text)
		}
	}

	// 提取图片
	fmt.Println("\n========================================")
	fmt.Println("提取图片")
	fmt.Println("========================================")
	images, err := doc.ExtractImages()
	if err != nil {
		fmt.Printf("提取图片失败: %v\n", err)
	} else if len(images) == 0 {
		fmt.Println("PDF 中没有找到图片")
	} else {
		fmt.Printf("找到 %d 张图片\n", len(images))
		for i, img := range images {
			fmt.Printf("\n图片 %d:\n", i+1)
			fmt.Printf("  尺寸: %dx%d\n", img.Width, img.Height)
			fmt.Printf("  格式: %s\n", img.Format)
			fmt.Printf("  MIME 类型: %s\n", img.MimeType)
			fmt.Printf("  所在页码: %d\n", img.PageIndex)
			fmt.Printf("  数据大小: %d 字节\n", len(img.Data))

			// 保存图片到文件
			if i < 10 { // 只保存前 10 张图片作为示例
				ext := img.Format
				if ext == "" {
					ext = "png"
				}
				outputFile := filepath.Join(filepath.Dir(pdfPath), fmt.Sprintf("extracted_image_%d.%s", i+1, ext))
				if err := os.WriteFile(outputFile, img.Data, 0644); err != nil {
					fmt.Printf("  保存失败: %v\n", err)
				} else {
					fmt.Printf("  已保存到: %s\n", outputFile)
				}
			}
		}
	}

	// 遍历页面
	fmt.Println("\n========================================")
	fmt.Println("遍历所有页面")
	fmt.Println("========================================")
	for i, page := range pages {
		if i >= 3 { // 只显示前 3 页的详细信息
			fmt.Printf("\n... (还有 %d 页)\n", len(pages)-3)
			break
		}

		fmt.Printf("\n第 %d 页:\n", page.PageNumber())
		fmt.Printf("  尺寸: %.2f x %.2f 点\n", page.Width(), page.Height())
		fmt.Printf("  旋转角度: %d°\n", page.Rotation())

		// 提取单页文本
		pageText, err := page.ExtractText()
		if err == nil {
			preview := pageText
			if len(preview) > 100 {
				preview = preview[:100] + "..."
			}
			fmt.Printf("  文本预览: %s\n", preview)
		}

		// 提取单页图片
		pageImages, err := page.ExtractImages()
		if err == nil && len(pageImages) > 0 {
			fmt.Printf("  图片数量: %d\n", len(pageImages))
		}
	}

	fmt.Println("\n========================================")
	fmt.Println("处理完成！")
	fmt.Println("========================================")
}
