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
	fmt.Println("=== 图片往返测试（写入 + 读取）===\n")

	// 创建测试图片
	testImage := "test_image_roundtrip.png"
	if err := createTestImage(testImage, 200, 200, color.RGBA{100, 149, 237, 255}); err != nil {
		log.Fatal(err)
	}
	defer os.Remove(testImage)

	// 步骤 1: 创建并保存带图片的文档
	fmt.Println("步骤 1: 创建带图片的文档...")
	doc, err := api.NewDocumentBuilder().
		WithTitle("图片往返测试").
		WithAuthor("docSwap").
		Build()

	if err != nil {
		log.Fatal(err)
	}

	// 添加标题
	titlePara, _ := doc.AddParagraph()
	titleRun, _ := titlePara.AddRun()
	titleRun.SetText("图片往返测试")
	titleRun.SetBold(true)
	titleRun.SetFontSize(24)

	// 添加不同尺寸的图片
	fmt.Println("  - 添加图片 1: 2x2 英寸")
	para1, _ := doc.AddParagraph()
	img1, _ := para1.AddImage(testImage)
	img1.SetSize(domain.NewImageSizeInches(2.0, 2.0))

	fmt.Println("  - 添加图片 2: 3x2 英寸")
	para2, _ := doc.AddParagraph()
	img2, _ := para2.AddImage(testImage)
	img2.SetSize(domain.NewImageSizeInches(3.0, 2.0))

	fmt.Println("  - 添加图片 3: 默认尺寸")
	para3, _ := doc.AddParagraph()
	para3.AddImage(testImage)

	// 保存文档
	outputPath := "image_roundtrip_test.docx"
	fmt.Printf("  - 保存文档到: %s\n", outputPath)
	err = doc.Save(outputPath)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("✓ 文档已保存: %s\n\n", outputPath)

	// 步骤 2: 读取并验证文档
	fmt.Println("步骤 2: 读取并验证文档...")
	openedDoc, err := api.OpenDocument(outputPath)
	if err != nil {
		log.Fatalf("读取文档失败: %v", err)
	}

	// 统计信息
	paragraphs := openedDoc.Paragraphs()
	fmt.Printf("  总段落数: %d\n", len(paragraphs))

	totalImages := 0
	for i, para := range paragraphs {
		images := para.Images()
		if len(images) > 0 {
			totalImages += len(images)
			fmt.Printf("\n  段落 %d 包含 %d 个图片:\n", i+1, len(images))
			for j, img := range images {
				width, unit := img.Width()
				height, _ := img.Height()
				fmt.Printf("    图片 %d: %.2f x %.2f %s, 路径=%s\n",
					j+1, width, height, unit, img.Path())
			}
		}
	}

	fmt.Printf("\n  总图片数: %d\n", totalImages)

	// 步骤 3: 重新保存并验证
	fmt.Println("\n步骤 3: 重新保存文档...")
	reSavePath := "image_roundtrip_resaved.docx"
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

	reopenedImages := 0
	for _, para := range reopenedDoc.Paragraphs() {
		reopenedImages += len(para.Images())
	}
	fmt.Printf("  重新保存后的图片数: %d\n", reopenedImages)

	// 验证一致性
	if reopenedImages != totalImages {
		log.Fatalf("图片数量不一致: 原始=%d, 重新保存=%d", totalImages, reopenedImages)
	}

	fmt.Println("\n✓ 图片往返测试通过!")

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
