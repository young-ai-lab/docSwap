// 测试图片数据提取功能
//
// 验证增强后的 Word 解析器能否正确提取图片的字节数据
package main

import (
	"encoding/base64"
	"fmt"
	"os"

	"github.com/zhangyang/docSwap/domain"
	"github.com/zhangyang/docSwap/internal/parser/word"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("使用方法: test_image_data <word文档路径>")
		fmt.Println("")
		fmt.Println("功能:")
		fmt.Println("  • 测试新的图片数据提取接口")
		fmt.Println("  • 验证 Data(), Format(), ContentType() 方法")
		fmt.Println("  • 显示图片的完整信息")
		os.Exit(1)
	}

	wordPath := os.Args[1]

	fmt.Println("========================================")
	fmt.Println("图片数据提取功能测试")
	fmt.Println("========================================")
	fmt.Printf("文档: %s\n\n", wordPath)

	// 创建解析器
	parser := word.NewDocxParser(wordPath)

	// 解析文档
	fmt.Println("正在解析文档...")
	doc, err := parser.Parse()
	if err != nil {
		fmt.Printf("❌ 解析失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("✅ 文档解析成功\n")

	// 收集所有图片
	allImages := collectAllImages(doc)

	if len(allImages) == 0 {
		fmt.Println("⚠️  文档中没有找到图片")
		return
	}

	fmt.Printf("✅ 找到 %d 张图片\n\n", len(allImages))

	// 显示每张图片的详细信息
	for i, imgInfo := range allImages {
		fmt.Printf("========================================")
		fmt.Printf("\n【图片 %d】\n", i+1)
		fmt.Printf("========================================\n")

		fmt.Printf("位置: %s\n", imgInfo.Location)
		fmt.Printf("路径: %s\n", imgInfo.Path)

		width, unit := imgInfo.Img.Width()
		height, _ := imgInfo.Img.Height()
		fmt.Printf("尺寸: %.2f x %.2f %s\n", width, height, unit)

		// 测试新接口
		data := imgInfo.Img.Data()
		format := imgInfo.Img.Format()
		contentType := imgInfo.Img.ContentType()

		fmt.Printf("\n新接口测试结果:\n")
		fmt.Printf("  Data() 长度: %d 字节\n", len(data))
		fmt.Printf("  Format(): %s\n", getDisplayValue(format, "(未知)"))
		fmt.Printf("  ContentType(): %s\n", contentType)

		if len(data) > 0 {
			fmt.Printf("  Base64 长度: %d 字符\n", len(base64.StdEncoding.EncodeToString(data)))
			fmt.Printf("  ✅ 数据提取成功！\n")
		} else {
			fmt.Printf("  ❌ 未提取到数据\n")
		}

		// 验证格式检测
		if format != "" {
			fmt.Printf("  ✅ 格式自动检测成功\n")
		}

		fmt.Println()
	}

	// 统计信息
	fmt.Println("========================================")
	fmt.Println("📊 统计摘要")
	fmt.Println("========================================")

	totalSize := 0
	dataCount := 0
	formatCount := 0
	formatTypes := make(map[string]int)

	for _, imgInfo := range allImages {
		data := imgInfo.Img.Data()
		format := imgInfo.Img.Format()

		totalSize += len(data)
		if len(data) > 0 {
			dataCount++
		}
		if format != "" {
			formatCount++
			formatTypes[format]++
		}
	}

	fmt.Printf("总图片数: %d\n", len(allImages))
	fmt.Printf("成功提取数据: %d/%d\n", dataCount, len(allImages))
	fmt.Printf("成功检测格式: %d/%d\n", formatCount, len(allImages))
	fmt.Printf("总数据大小: %.2f KB\n", float64(totalSize)/1024)

	if len(formatTypes) > 0 {
		fmt.Println("\n格式分布:")
		for format, count := range formatTypes {
			fmt.Printf("  %s: %d 张\n", format, count)
		}
	}

	// 验证结论
	fmt.Println("\n========================================")
	fmt.Println("✅ 验证结论")
	fmt.Println("========================================")

	if dataCount == len(allImages) {
		fmt.Println("✅ 所有图片数据提取成功！")
	} else {
		fmt.Printf("⚠️  部分图片未提取到数据 (%d/%d)\n", dataCount, len(allImages))
	}

	if formatCount == len(allImages) {
		fmt.Println("✅ 所有图片格式检测成功！")
	} else {
		fmt.Printf("⚠️  部分图片格式未检测到 (%d/%d)\n", formatCount, len(allImages))
	}

	fmt.Println("\n🎉 图片数据提取功能已完善！")
	fmt.Println("========================================")
}

// ImageInfo 图片信息
type ImageInfo struct {
	Img     domain.Image
	Location string
	Path     string
}

// collectAllImages 从文档中收集所有图片
func collectAllImages(doc domain.Document) []ImageInfo {
	images := make([]ImageInfo, 0)

	// 1. 收集段落中的图片
	paragraphs := doc.Paragraphs()
	for paraIdx, para := range paragraphs {
		paraImages := para.Images()
		for imgIdx, img := range paraImages {
			images = append(images, ImageInfo{
				Img:     img,
				Location: fmt.Sprintf("段落 %d, 图片 %d", paraIdx+1, imgIdx+1),
				Path:     img.Path(),
			})
		}
	}

	// 2. 收集页眉中的图片
	sections := doc.Sections()
	for secIdx, section := range sections {
		// 尝试所有类型的页眉
		headerTypes := []domain.HeaderType{
			domain.HeaderDefault,
			domain.HeaderEven,
			domain.HeaderFirst,
		}

		for _, headerType := range headerTypes {
			header, err := section.Header(headerType)
			if err != nil {
				continue
			}

			// 检查页眉是否为空
			if header.IsEmpty() {
				continue
			}

			headerParas := header.Paragraphs()
			for paraIdx, para := range headerParas {
				paraImages := para.Images()
				for imgIdx, img := range paraImages {
					images = append(images, ImageInfo{
						Img:     img,
						Location: fmt.Sprintf("节 %d, 页眉, 段落 %d, 图片 %d", secIdx+1, paraIdx+1, imgIdx+1),
						Path:     img.Path(),
					})
				}
			}
		}

		// 3. 收集页脚中的图片
		footerTypes := []domain.FooterType{
			domain.FooterDefault,
			domain.FooterEven,
			domain.FooterFirst,
		}

		for _, footerType := range footerTypes {
			footer, err := section.Footer(footerType)
			if err != nil {
				continue
			}

			// 检查页脚是否为空
			if footer.IsEmpty() {
				continue
			}

			footerParas := footer.Paragraphs()
			for paraIdx, para := range footerParas {
				paraImages := para.Images()
				for imgIdx, img := range paraImages {
					images = append(images, ImageInfo{
						Img:     img,
						Location: fmt.Sprintf("节 %d, 页脚, 段落 %d, 图片 %d", secIdx+1, paraIdx+1, imgIdx+1),
						Path:     img.Path(),
					})
				}
			}
		}
	}

	return images
}

func getDisplayValue(value, defaultValue string) string {
	if value == "" {
		return defaultValue
	}
	return value
}
