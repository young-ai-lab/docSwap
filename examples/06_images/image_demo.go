package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"os"

	"github.com/zhangyang/docSwap/api"
	"github.com/zhangyang/docSwap/domain"
)

func main() {
	fmt.Println("=== 图片功能演示 ===\n")

	// 创建测试图片
	testImage1 := "test_image_1.png"
	testImage2 := "test_image_2.png"

	fmt.Println("生成测试图片...")
	if err := createTestImage(testImage1, 200, 200, color.RGBA{100, 149, 237, 255}); err != nil {
		log.Fatal(err)
	}
	defer os.Remove(testImage1)

	if err := createTestImage(testImage2, 300, 200, color.RGBA{255, 182, 193, 255}); err != nil {
		log.Fatal(err)
	}
	defer os.Remove(testImage2)

	// 创建文档
	doc, err := api.NewDocumentBuilder().
		WithTitle("图片功能演示").
		WithAuthor("docSwap").
		Build()

	if err != nil {
		log.Fatal(err)
	}

	// 添加标题
	titlePara, _ := doc.AddParagraph()
	titleRun, _ := titlePara.AddRun()
	titleRun.SetText("图片功能演示")
	titleRun.SetBold(true)
	titleRun.SetFontSize(24)
	titlePara.SetAlignment(domain.AlignmentCenter)

	// 示例 1: 默认尺寸图片
	fmt.Println("示例 1: 添加默认尺寸图片")
	para1, _ := doc.AddParagraph()
	run1, _ := para1.AddRun()
	run1.SetText("1. 默认尺寸图片（2x2 英寸）:")
	run1.SetBold(true)

	para2, _ := doc.AddParagraph()
	img1, _ := para2.AddImage(testImage1)

	// 获取图片信息
	width, unit := img1.Width()
	height, _ := img1.Height()
	fmt.Printf("  图片尺寸: %.2f x %.2f %s\n", width, height, unit)

	// 示例 2: 自定义尺寸图片
	fmt.Println("\n示例 2: 添加自定义尺寸图片")
	para3, _ := doc.AddParagraph()
	run3, _ := para3.AddRun()
	run3.SetText("\n2. 自定义尺寸图片（4x3 英寸）:")
	run3.SetBold(true)

	para4, _ := doc.AddParagraph()
	img2, _ := para4.AddImage(testImage2)
	img2.SetSize(domain.NewImageSizeInches(4.0, 3.0))

	width, unit = img2.Width()
	height, _ = img2.Height()
	fmt.Printf("  图片尺寸: %.2f x %.2f %s\n", width, height, unit)

	// 示例 3: 图片与文本混合
	fmt.Println("\n示例 3: 图片与文本混合")
	para5, _ := doc.AddParagraph()
	run5, _ := para5.AddRun()
	run5.SetText("\n3. 图片与文本混合:")
	run5.SetBold(true)

	para6, _ := doc.AddParagraph()
	run6, _ := para6.AddRun()
	run6.SetText("这是图片前面的文字。 ")

	para6.AddImage(testImage1)

	run7, _ := para6.AddRun()
	run7.SetText(" 这是图片后面的文字。")

	// 保存文档
	outputPath := "image_demo.docx"
	fmt.Printf("\n保存文档到: %s\n", outputPath)
	err = doc.Save(outputPath)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("✓ 文档已保存: %s\n", outputPath)

	// 统计信息
	fmt.Println("\n文档统计:")
	fmt.Printf("  总段落数: %d\n", len(doc.Paragraphs()))

	totalImages := 0
	for _, para := range doc.Paragraphs() {
		totalImages += len(para.Images())
	}
	fmt.Printf("  总图片数: %d\n", totalImages)

	// 清理
	fmt.Println("\n是否保留测试文件? (y/n): ")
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

// createTestImage 创建一个简单的测试图片
func createTestImage(path string, width, height int, bgColor color.RGBA) error {
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	// 填充背景
	draw.Draw(img, img.Bounds(), &image.Uniform{bgColor}, image.Point{}, draw.Src)

	// 在中间画一个白色矩形
	white := color.RGBA{255, 255, 255, 255}
	rect := image.Rect(width/4, height/4, 3*width/4, 3*height/4)
	draw.Draw(img, rect, &image.Uniform{white}, image.Point{}, draw.Src)

	// 保存图片
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	return png.Encode(file, img)
}
