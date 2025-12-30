// Word 文档完整图片提取工具
//
// 直接访问 DOCX 的 ZIP 文件结构，提取所有图片
package main

import (
	"archive/zip"
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type ImageInfo struct {
	FileName    string
	FilePath    string
	Data        []byte
	Size        int64
	Base64      string
	ContentType string
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("使用方法: extract_all_images <word文档路径> [输出目录]")
		fmt.Println("")
		fmt.Println("示例:")
		fmt.Println("  extract_all_images \"标准wod模板.docx\"")
		fmt.Println("  extract_all_images \"标准wod模板.docx\" ./extracted_images")
		os.Exit(1)
	}

	wordPath := os.Args[1]
	outputDir := "extracted_images"
	if len(os.Args) >= 3 {
		outputDir = os.Args[2]
	}

	fmt.Println("========================================")
	fmt.Println("Word 文档完整图片提取工具")
	fmt.Println("========================================")
	fmt.Printf("文档: %s\n", wordPath)
	fmt.Printf("输出目录: %s\n", outputDir)
	fmt.Println("")

	// 创建输出目录
	os.MkdirAll(outputDir, 0755)

	// 打开 DOCX 文件（实际上是 ZIP 文件）
	fmt.Println("正在打开 DOCX 文件...")
	reader, err := zip.OpenReader(wordPath)
	if err != nil {
		fmt.Printf("❌ 打开文件失败: %v\n", err)
		os.Exit(1)
	}
	defer reader.Close()

	// 收集所有图片
	allImages := make([]ImageInfo, 0)
	mediaFiles := make(map[string]*zip.File)

	// 遍历 ZIP 文件中的所有文件
	fmt.Println("正在扫描文档内容...")
	for _, file := range reader.File {
		// 检查是否是 media 目录下的图片文件
		if strings.HasPrefix(file.Name, "word/media/") {
			mediaFiles[file.Name] = file
		}
	}

	fmt.Printf("✅ 发现 %d 个图片文件\n\n", len(mediaFiles))

	// 提取所有图片
	fmt.Println("正在提取图片...")
	for zipPath, file := range mediaFiles {
		// 打开文件
		rc, err := file.Open()
		if err != nil {
			fmt.Printf("⚠️  无法打开 %s: %v\n", zipPath, err)
			continue
		}

		// 读取数据
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			fmt.Printf("⚠️  无法读取 %s: %v\n", zipPath, err)
			continue
		}

		// 提取文件名
		fileName := filepath.Base(zipPath)
		ext := strings.ToLower(filepath.Ext(fileName))

		// 检测内容类型
		contentType := detectContentType(ext, data)

		imageInfo := ImageInfo{
			FileName:    fileName,
			FilePath:    zipPath,
			Data:        data,
			Size:        int64(len(data)),
			Base64:      base64.StdEncoding.EncodeToString(data),
			ContentType: contentType,
		}

		allImages = append(allImages, imageInfo)

		// 保存图片到文件
		outputPath := filepath.Join(outputDir, fileName)
		if err := os.WriteFile(outputPath, data, 0644); err != nil {
			fmt.Printf("⚠️  保存失败 %s: %v\n", fileName, err)
		} else {
			fmt.Printf("✅ 提取: %s (%.2f KB) - %s\n",
				fileName,
				float64(len(data))/1024,
				contentType)
		}
	}

	fmt.Println("\n========================================")
	fmt.Println("📊 提取统计")
	fmt.Println("========================================")
	fmt.Printf("总图片数: %d 张\n\n", len(allImages))

	// 显示详细信息
	for i, img := range allImages {
		fmt.Printf("【图片 %d】\n", i+1)
		fmt.Printf("  文件名: %s\n", img.FileName)
		fmt.Printf("  路径: %s\n", img.FilePath)
		fmt.Printf("  大小: %.2f KB (%d 字节)\n", float64(img.Size)/1024, img.Size)
		fmt.Printf("  类型: %s\n", img.ContentType)
		fmt.Printf("  Base64长度: %d 字符\n", len(img.Base64))
		fmt.Println()
	}

	// 分析图片用途
	fmt.Println("========================================")
	fmt.Println("🔍 图片用途分析")
	fmt.Println("========================================")
	analyzeImageUsage(reader, allImages)

	// 生成 HTML 预览
	fmt.Println("正在生成 HTML 预览...")
	generateHTMLPreview(outputDir, allImages)

	fmt.Println("========================================")
	fmt.Printf("✅ 提取完成！共 %d 张图片\n", len(allImages))
	fmt.Printf("📁 图片已保存到: %s\n", outputDir)
	fmt.Printf("🌐 HTML预览: %s\n", filepath.Join(outputDir, "preview.html"))
	fmt.Println("========================================")
}

// detectContentType 检测图片的 MIME 类型
func detectContentType(ext string, data []byte) string {
	ext = strings.ToLower(ext)

	// 根据扩展名判断
	switch ext {
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	case ".bmp":
		return "image/bmp"
	case ".tiff", ".tif":
		return "image/tiff"
	case ".webp":
		return "image/webp"
	case ".svg":
		return "image/svg+xml"
	default:
		// 根据文件头判断
		if len(data) >= 8 {
			// PNG: 89 50 4E 47 0D 0A 1A 0A
			if data[0] == 0x89 && data[1] == 0x50 && data[2] == 0x4E && data[3] == 0x47 {
				return "image/png"
			}
			// JPEG: FF D8 FF
			if data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF {
				return "image/jpeg"
			}
			// GIF: 47 49 46 38
			if data[0] == 0x47 && data[1] == 0x49 && data[2] == 0x46 && data[3] == 0x38 {
				return "image/gif"
			}
			// BMP: 42 4D
			if data[0] == 0x42 && data[1] == 0x4D {
				return "image/bmp"
			}
		}
		return "application/octet-stream"
	}
}

// analyzeImageUsage 分析图片在文档中的用途
func analyzeImageUsage(zipReader *zip.ReadCloser, images []ImageInfo) {
	// 读取 document.xml 以查找图片引用
	documentXML, err := getFileFromZip(zipReader, "word/document.xml")
	if err != nil {
		fmt.Println("⚠️  无法读取 document.xml")
		return
	}
	defer documentXML.Close()

	content, err := io.ReadAll(documentXML)
	if err != nil {
		fmt.Println("⚠️  无法读取 document.xml 内容")
		return
	}

	documentContent := string(content)

	// 检查每张图片是否在文档中被引用
	fmt.Println("\n图片使用情况:")
	for i, img := range images {
		fileName := img.FileName
		refCount := strings.Count(documentContent, fileName)

		// 也检查关系文件中的引用
		relRef := checkRelationships(zipReader, fileName)

		usage := "未使用"
		if refCount > 0 || relRef {
			usage = "✅ 已引用"
		}

		fmt.Printf("  %d. %s - %s", i+1, fileName, usage)
		if refCount > 0 {
			fmt.Printf(" (引用 %d 次)", refCount)
		}
		fmt.Println()
	}

	// 检查页眉页脚中的图片
	fmt.Println("\n检查页眉页脚中的图片...")
	checkHeaderFooterImages(zipReader, images)
}

// checkRelationships 检查关系文件中是否引用了图片
func checkRelationships(zipReader *zip.ReadCloser, imageFileName string) bool {
	// 遍历所有关系文件
	for _, file := range zipReader.File {
		if strings.HasSuffix(file.Name, ".rels") {
			rc, err := file.Open()
			if err != nil {
				continue
			}
			content, err := io.ReadAll(rc)
			rc.Close()

			if err != nil {
				continue
			}

			if strings.Contains(string(content), imageFileName) {
				return true
			}
		}
	}
	return false
}

// checkHeaderFooterImages 检查页眉页脚中的图片
func checkHeaderFooterImages(zipReader *zip.ReadCloser, images []ImageInfo) {
	headerFooterFiles := make([]string, 0)
	imageUsage := make(map[string][]string) // 图片名 -> 位置列表

	// 找到所有页眉页脚文件
	for _, file := range zipReader.File {
		if strings.Contains(file.Name, "word/header") ||
			strings.Contains(file.Name, "word/footer") {
			headerFooterFiles = append(headerFooterFiles, file.Name)

			// 读取文件内容
			rc, err := file.Open()
			if err != nil {
				continue
			}
			content, err := io.ReadAll(rc)
			rc.Close()

			if err != nil {
				continue
			}

			// 检查每张图片是否在这个页眉/页脚中
			for _, img := range images {
				if strings.Contains(string(content), img.FileName) {
					imageUsage[img.FileName] = append(imageUsage[img.FileName], file.Name)
				}
			}
		}
	}

	fmt.Printf("  发现 %d 个页眉页脚文件\n", len(headerFooterFiles))

	// 显示在页眉页脚中使用的图片
	if len(imageUsage) > 0 {
		fmt.Println("\n  在页眉页脚中使用的图片:")
		for imgName, locations := range imageUsage {
			fmt.Printf("    • %s:\n", imgName)
			for _, loc := range locations {
				fmt.Printf("      - %s\n", loc)
			}
		}
	}
}

// getFileFromZip 从 ZIP 中获取文件
func getFileFromZip(zipReader *zip.ReadCloser, filename string) (io.ReadCloser, error) {
	for _, file := range zipReader.File {
		if file.Name == filename {
			return file.Open()
		}
	}
	return nil, fmt.Errorf("file not found: %s", filename)
}

// generateHTMLPreview 生成 HTML 预览文件
func generateHTMLPreview(outputDir string, images []ImageInfo) {
	html := `<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Word 图片完整提取</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        body {
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, "Noto Sans SC", sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
            padding: 20px;
        }
        .container {
            max-width: 1400px;
            margin: 0 auto;
            background: white;
            border-radius: 16px;
            box-shadow: 0 20px 60px rgba(0,0,0,0.3);
            overflow: hidden;
        }
        .header {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            padding: 40px;
            text-align: center;
        }
        .header h1 {
            font-size: 32px;
            margin-bottom: 10px;
        }
        .header p {
            font-size: 16px;
            opacity: 0.9;
        }
        .stats {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
            gap: 20px;
            padding: 30px 40px;
            background: #f8f9fa;
            border-bottom: 1px solid #e9ecef;
        }
        .stat-card {
            background: white;
            padding: 20px;
            border-radius: 10px;
            text-align: center;
            box-shadow: 0 2px 8px rgba(0,0,0,0.1);
        }
        .stat-card .number {
            font-size: 32px;
            font-weight: bold;
            color: #667eea;
        }
        .stat-card .label {
            color: #6c757d;
            margin-top: 5px;
        }
        .image-grid {
            display: grid;
            grid-template-columns: repeat(auto-fill, minmax(350px, 1fr));
            gap: 25px;
            padding: 40px;
        }
        .image-card {
            background: white;
            border: 1px solid #e9ecef;
            border-radius: 12px;
            overflow: hidden;
            transition: all 0.3s ease;
            box-shadow: 0 2px 8px rgba(0,0,0,0.1);
        }
        .image-card:hover {
            transform: translateY(-5px);
            box-shadow: 0 8px 25px rgba(0,0,0,0.15);
        }
        .image-card-header {
            background: #f8f9fa;
            padding: 15px;
            border-bottom: 1px solid #e9ecef;
        }
        .image-card-header h3 {
            font-size: 16px;
            color: #495057;
            margin-bottom: 5px;
        }
        .image-card-header .badge {
            display: inline-block;
            padding: 4px 10px;
            background: #667eea;
            color: white;
            border-radius: 12px;
            font-size: 12px;
            font-weight: 500;
        }
        .image-card-body {
            padding: 20px;
            background: #ffffff;
        }
        .image-card-body img {
            width: 100%;
            height: auto;
            border-radius: 8px;
            border: 1px solid #dee2e6;
        }
        .image-card-footer {
            padding: 15px;
            background: #f8f9fa;
            border-top: 1px solid #e9ecef;
        }
        .image-info {
            font-size: 13px;
            color: #6c757d;
        }
        .image-info div {
            margin: 5px 0;
        }
        .download-link {
            display: inline-block;
            margin-top: 10px;
            padding: 8px 16px;
            background: #667eea;
            color: white;
            text-decoration: none;
            border-radius: 6px;
            font-size: 13px;
            transition: background 0.3s;
        }
        .download-link:hover {
            background: #5568d3;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>📷 Word 文档图片完整提取</h1>
            <p>共提取 ` + fmt.Sprintf("%d", len(images)) + ` 张图片</p>
        </div>

        <div class="stats">
            <div class="stat-card">
                <div class="number">` + fmt.Sprintf("%d", len(images)) + `</div>
                <div class="label">总图片数</div>
            </div>
`

	// 计算总大小
	totalSize := int64(0)
	for _, img := range images {
		totalSize += img.Size
	}

	html += `
            <div class="stat-card">
                <div class="number">` + fmt.Sprintf("%.1f", float64(totalSize)/1024) + ` KB</div>
                <div class="label">总大小</div>
            </div>
            <div class="stat-card">
                <div class="number">100%</div>
                <div class="label">提取率</div>
            </div>
        </div>

        <div class="image-grid">
`

	for i, img := range images {
		src := ""
		if img.Base64 != "" {
			src = "data:" + img.ContentType + ";base64," + img.Base64
		} else {
			src = img.FileName
		}

		html += fmt.Sprintf(`
            <div class="image-card">
                <div class="image-card-header">
                    <h3>图片 %d</h3>
                    <span class="badge">%s</span>
                </div>
                <div class="image-card-body">
                    <img src="%s" alt="%s">
                </div>
                <div class="image-card-footer">
                    <div class="image-info">
                        <div><strong>文件名:</strong> %s</div>
                        <div><strong>大小:</strong> %.2f KB (%d 字节)</div>
                        <div><strong>类型:</strong> %s</div>
                        <div><strong>路径:</strong> %s</div>
                        <a href="%s" download="%s" class="download-link">⬇️ 下载图片</a>
                    </div>
                </div>
            </div>`, i+1, img.ContentType, src, img.FileName, img.FileName, float64(img.Size)/1024, img.Size, img.ContentType, img.FilePath, img.FileName, img.FileName)
	}

	html += `
        </div>
    </div>
</body>
</html>`

	outputPath := filepath.Join(outputDir, "preview.html")
	os.WriteFile(outputPath, []byte(html), 0644)
}
