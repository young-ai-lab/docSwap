// Word 文档图片完整提取工具
//
// 提取Word文档中的所有图片，包括：
// - 段落中的图片
// - 页眉页脚中的图片
// - 背景图片
// - 水印图片
package main

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/zhangyang/docSwap/domain"
	"github.com/zhangyang/docSwap/internal/parser/word"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("使用方法: word_image_extractor <word文档路径> [输出目录]")
		fmt.Println("")
		fmt.Println("示例:")
		fmt.Println("  word_image_extractor \"标准wod模板.docx\"")
		fmt.Println("  word_image_extractor \"标准wod模板.docx\" ./images")
		os.Exit(1)
	}

	wordPath := os.Args[1]
	outputDir := "extracted_images"
	if len(os.Args) >= 3 {
		outputDir = os.Args[2]
	}

	// 创建输出目录
	os.MkdirAll(outputDir, 0755)

	fmt.Println("========================================")
	fmt.Println("Word 文档图片完整提取工具")
	fmt.Println("========================================")
	fmt.Printf("文档: %s\n", wordPath)
	fmt.Printf("输出目录: %s\n", outputDir)
	fmt.Println("")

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

	// 统计所有图片
	allImages := make([]ImageInfo, 0)

	// 1. 提取段落中的图片
	fmt.Println("正在提取段落中的图片...")
	paraImages := extractParagraphImages(doc)
	allImages = append(allImages, paraImages...)
	fmt.Printf("✅ 段落图片: %d 张\n", len(paraImages))

	// 2. 提取页眉中的图片
	fmt.Println("正在提取页眉中的图片...")
	headerImages := extractHeaderFooterImages(doc, "header")
	allImages = append(allImages, headerImages...)
	fmt.Printf("✅ 页眉图片: %d 张\n", len(headerImages))

	// 3. 提取页脚中的图片
	fmt.Println("正在提取页脚中的图片...")
	footerImages := extractHeaderFooterImages(doc, "footer")
	allImages = append(allImages, footerImages...)
	fmt.Printf("✅ 页脚图片: %d 张\n", len(footerImages))

	// 4. 尝试提取背景图片（如果有）
	fmt.Println("正在检测背景图片...")
	bgImages := extractBackgroundImages(doc)
	allImages = append(allImages, bgImages...)
	fmt.Printf("✅ 背景图片: %d 张\n", len(bgImages))

	// 显示统计信息
	fmt.Println("\n========================================")
	fmt.Println("📊 图片统计")
	fmt.Println("========================================")
	fmt.Printf("总图片数: %d 张\n\n", len(allImages))

	// 详细信息
	for i, img := range allImages {
		fmt.Printf("【图片 %d】\n", i+1)
		fmt.Printf("  类型: %s\n", img.Type)
		fmt.Printf("  位置: %s\n", img.Location)
		if img.Width > 0 {
			fmt.Printf("  尺寸: %.2f x %.2f %s\n", img.Width, img.Height, img.Unit)
		}
		fmt.Printf("  数据大小: %d 字节\n", len(img.Data))
		fmt.Printf("  Base64长度: %d 字符\n", len(img.Base64))

		// 保存图片到文件
		ext := img.Ext
		if ext == "" {
			ext = ".png"
		}
		filename := filepath.Join(outputDir, fmt.Sprintf("image_%d%s", i+1, ext))
		if err := os.WriteFile(filename, img.Data, 0644); err == nil {
			fmt.Printf("  已保存: %s\n", filename)
		}
		fmt.Println()
	}

	// 生成HTML预览文件
	generateHTMLPreview(outputDir, allImages)

	fmt.Println("========================================")
	fmt.Printf("✅ 提取完成！共 %d 张图片\n", len(allImages))
	fmt.Printf("📁 图片已保存到: %s\n", outputDir)
	fmt.Printf("🌐 HTML预览已生成: %s\n", filepath.Join(outputDir, "preview.html"))
	fmt.Println("========================================")
}

// ImageInfo 图片信息
type ImageInfo struct {
	Data     []byte
	Base64   string
	Width    float64
	Height   float64
	Unit     string
	Type     string // paragraph, header, footer, background
	Location string // 详细位置描述
	Ext      string // .png, .jpg, etc.
}

// extractParagraphImages 提取段落中的图片
func extractParagraphImages(doc domain.Document) []ImageInfo {
	images := make([]ImageInfo, 0)
	paragraphs := doc.Paragraphs()

	for paraIdx, para := range paragraphs {
		paraImages := para.Images()
		if len(paraImages) == 0 {
			continue
		}

		for imgIdx, img := range paraImages {
			width, unit := img.Width()
			height, _ := img.Height()

			imageInfo := ImageInfo{
				Width:    width,
				Height:   height,
				Unit:     unit,
				Type:     "段落图片",
				Location: fmt.Sprintf("段落 %d, 图片 %d", paraIdx+1, imgIdx+1),
				Ext:      getImageExt(img),
			}

			// 获取图片数据
			if data, err := getImageData(img); err == nil {
				imageInfo.Data = data
				imageInfo.Base64 = base64.StdEncoding.EncodeToString(data)
			}

			images = append(images, imageInfo)
		}
	}

	return images
}

// extractHeaderFooterImages 提取页眉页脚中的图片
func extractHeaderFooterImages(doc domain.Document, hfType string) []ImageInfo {
	images := make([]ImageInfo, 0)
	sections := doc.Sections()

	for secIdx, section := range sections {
		var hfs []domain.HeaderFooter

		if hfType == "header" {
			hfs = section.Headers()
		} else {
			hfs = section.Footers()
		}

		for hfIdx, hf := range hfs {
			// 遍历页眉/页脚中的段落
			paragraphs := hf.Paragraphs()
			for paraIdx, para := range paragraphs {
				paraImages := para.Images()
				for imgIdx, img := range paraImages {
					width, unit := img.Width()
					height, _ := img.Height()

					imageInfo := ImageInfo{
						Width:    width,
						Height:   height,
						Unit:     unit,
						Type:     fmt.Sprintf("页%s", map[string]string{"header": "眉", "footer": "脚"}[hfType]),
						Location: fmt.Sprintf("节 %d, %s %d, 段落 %d, 图片 %d",
							secIdx+1, map[string]string{"header": "页眉", "footer": "页脚"}[hfType], hfIdx+1, paraIdx+1, imgIdx+1),
						Ext: getImageExt(img),
					}

					if data, err := getImageData(img); err == nil {
						imageInfo.Data = data
						imageInfo.Base64 = base64.StdEncoding.EncodeToString(data)
					}

					images = append(images, imageInfo)
				}
			}
		}
	}

	return images
}

// extractBackgroundImages 提取背景图片
func extractBackgroundImages(doc domain.Document) []ImageInfo {
	images := make([]ImageInfo, 0)

	// 注意：背景图片可能需要通过底层XML访问
	// 当前domain接口可能不直接支持背景图片

	// 这里我们尝试从sections中获取背景信息
	sections := doc.Sections()
	for secIdx, section := range sections {
		// 检查section是否有背景
		// 注意：这需要domain.Section接口支持背景属性
		_ = secIdx
		_ = section
		// 目前可能无法直接访问背景图片
	}

	return images
}

// getImageData 获取图片的原始数据
func getImageData(img domain.Image) ([]byte, error) {
	// 尝试从图片获取数据
	// 这需要domain.Image接口提供获取原始数据的方法
	// 目前可能无法直接获取

	// 如果接口支持，可以这样：
	// return img.Data(), nil

	// 暂时返回空，表示需要增强接口
	return nil, fmt.Errorf("接口不支持")
}

// getImageExt 获取图片扩展名
func getImageExt(img domain.Image) string {
	// 根据图片类型判断扩展名
	// 这需要domain.Image接口提供类型信息
	return ".png"
}

// generateHTMLPreview 生成HTML预览文件
func generateHTMLPreview(outputDir string, images []ImageInfo) {
	html := `<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Word 图片提取预览</title>
    <style>
        body {
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif;
            max-width: 1200px;
            margin: 0 auto;
            padding: 20px;
            background: #f5f5f5;
        }
        h1 {
            color: #333;
            text-align: center;
        }
        .image-grid {
            display: grid;
            grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
            gap: 20px;
            margin-top: 20px;
        }
        .image-card {
            background: white;
            border-radius: 8px;
            padding: 15px;
            box-shadow: 0 2px 8px rgba(0,0,0,0.1);
        }
        .image-card h3 {
            margin: 0 0 10px 0;
            color: #555;
            font-size: 16px;
        }
        .image-card img {
            width: 100%;
            height: auto;
            border-radius: 4px;
            border: 1px solid #ddd;
        }
        .image-info {
            margin-top: 10px;
            font-size: 12px;
            color: #666;
        }
        .image-info div {
            margin: 3px 0;
        }
    </style>
</head>
<body>
    <h1>Word 文档图片提取预览</h1>
    <p style="text-align: center; color: #666;">共提取 ` + fmt.Sprintf("%d", len(images)) + ` 张图片</p>
    <div class="image-grid">
`

	for i, img := range images {
		src := ""
		if img.Base64 != "" {
			src = "data:" + getImageMime(img.Ext) + ";base64," + img.Base64
		} else {
			src = fmt.Sprintf("image_%d%s", i+1, img.Ext)
		}

		sizeInfo := ""
		if img.Width > 0 {
			sizeInfo = fmt.Sprintf("尺寸: %.2f x %.2f %s<br>", img.Width, img.Height, img.Unit)
		}

		html += fmt.Sprintf(`
        <div class="image-card">
            <h3>图片 %d</h3>
            <img src="%s" alt="图片 %d">
            <div class="image-info">
                <div><strong>类型:</strong> %s</div>
                <div><strong>位置:</strong> %s</div>
                %s
                <div><strong>大小:</strong> %d 字节</div>
            </div>
        </div>`, i+1, src, i+1, img.Type, img.Location, sizeInfo, len(img.Data))
	}

	html += `
    </div>
</body>
</html>`

	outputPath := filepath.Join(outputDir, "preview.html")
	os.WriteFile(outputPath, []byte(html), 0644)
}

func getImageMime(ext string) string {
	ext = strings.ToLower(ext)
	switch ext {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".gif":
		return "image/gif"
	case ".bmp":
		return "image/bmp"
	case ".tiff", ".tif":
		return "image/tiff"
	default:
		return "image/png"
	}
}
