// 调试图片位置工具
//
// 详细分析图片在文档中的确切位置
package main

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("使用方法: debug_images <word文档路径>")
		os.Exit(1)
	}

	wordPath := os.Args[1]

	fmt.Println("========================================")
	fmt.Println("调试：图片位置详细分析")
	fmt.Println("========================================")
	fmt.Printf("文档: %s\n\n", wordPath)

	// 打开 DOCX 文件
	reader, err := zip.OpenReader(wordPath)
	if err != nil {
		fmt.Printf("❌ 打开文件失败: %v\n", err)
		os.Exit(1)
	}
	defer reader.Close()

	// 1. 列出所有 XML 文件
	fmt.Println("📁 DOCX 文件结构:")
	fmt.Println("========================================")
	xmlFiles := make([]string, 0)
	for _, file := range reader.File {
		if strings.HasSuffix(file.Name, ".xml") && !strings.HasSuffix(file.Name, ".rels") {
			xmlFiles = append(xmlFiles, file.Name)
			fmt.Printf("  • %s\n", file.Name)
		}
	}

	// 2. 检查 document.xml 中的图片引用
	fmt.Println("\n📄 document.xml 图片引用:")
	fmt.Println("========================================")
	checkXMLForImages(reader, "word/document.xml", "文档主体")

	// 3. 检查页眉文件
	fmt.Println("\n📄 页眉文件图片引用:")
	fmt.Println("========================================")
	headerFiles := make([]string, 0)
	for _, file := range reader.File {
		if strings.Contains(file.Name, "header") && strings.HasSuffix(file.Name, ".xml") {
			headerFiles = append(headerFiles, file.Name)
		}
	}

	if len(headerFiles) == 0 {
		fmt.Println("  ⚠️  未找到页眉文件")
	} else {
		for _, hf := range headerFiles {
			checkXMLForImages(reader, hf, "页眉")
		}
	}

	// 4. 检查页脚文件
	fmt.Println("\n📄 页脚文件图片引用:")
	fmt.Println("========================================")
	footerFiles := make([]string, 0)
	for _, file := range reader.File {
		if strings.Contains(file.Name, "footer") && strings.HasSuffix(file.Name, ".xml") {
			footerFiles = append(footerFiles, file.Name)
		}
	}

	if len(footerFiles) == 0 {
		fmt.Println("  ⚠️  未找到页脚文件")
	} else {
		for _, ff := range footerFiles {
			checkXMLForImages(reader, ff, "页脚")
		}
	}

	// 5. 检查关系文件
	fmt.Println("\n📄 关系文件中的图片引用:")
	fmt.Println("========================================")
	relFiles := make([]string, 0)
	for _, file := range reader.File {
		if strings.HasSuffix(file.Name, ".rels") {
			relFiles = append(relFiles, file.Name)
		}
	}

	for _, rf := range relFiles {
		fmt.Printf("\n%s:\n", rf)
		checkRelsForImages(reader, rf)
	}

	fmt.Println("\n========================================")
	fmt.Println("✅ 分析完成")
	fmt.Println("========================================")
}

func checkXMLForImages(zipReader *zip.ReadCloser, xmlPath string, location string) {
	rc, err := zipReader.Open(xmlPath)
	if err != nil {
		fmt.Printf("  ⚠️  无法打开 %s: %v\n", xmlPath, err)
		return
	}
	defer rc.Close()

	content, err := io.ReadAll(rc)
	if err != nil {
		fmt.Printf("  ⚠️  无法读取 %s: %v\n", xmlPath, err)
		return
	}

	contentStr := string(content)

	// 查找图片引用
	images := make(map[string]int)
	if strings.Contains(contentStr, "image1.png") {
		images["image1.png"] = strings.Count(contentStr, "image1.png")
	}
	if strings.Contains(contentStr, "image2.png") {
		images["image2.png"] = strings.Count(contentStr, "image2.png")
	}
	if strings.Contains(contentStr, "image3.png") {
		images["image3.png"] = strings.Count(contentStr, "image3.png")
	}
	if strings.Contains(contentStr, "image4.png") {
		images["image4.png"] = strings.Count(contentStr, "image4.png")
	}

	// 查找 drawing 标签（表示内联图片）
	drawingCount := strings.Count(contentStr, "<w:drawing>")
	inlineCount := strings.Count(contentStr, "<wp:inline>")
	anchorCount := strings.Count(contentStr, "<wp:anchor>")

	fmt.Printf("\n%s (%s):\n", location, xmlPath)
	fmt.Printf("  <w:drawing> 标签: %d 个\n", drawingCount)
	fmt.Printf("  <wp:inline> 标签: %d 个\n", inlineCount)
	fmt.Printf("  <wp:anchor> 标签: %d 个\n", anchorCount)

	if len(images) > 0 {
		fmt.Printf("  引用的图片:\n")
		for img, count := range images {
			fmt.Printf("    • %s (%d 次引用)\n", img, count)
		}
	} else {
		fmt.Printf("  ⚠️  未找到图片引用\n")
	}
}

func checkRelsForImages(zipReader *zip.ReadCloser, relsPath string) {
	rc, err := zipReader.Open(relsPath)
	if err != nil {
		fmt.Printf("  ⚠️  无法打开 %s: %v\n", relsPath, err)
		return
	}
	defer rc.Close()

	content, err := io.ReadAll(rc)
	if err != nil {
		fmt.Printf("  ⚠️  无法读取 %s: %v\n", relsPath, err)
		return
	}

	contentStr := string(content)

	// 查找图片关系
	lines := strings.Split(contentStr, "\n")
	imageCount := 0
	for _, line := range lines {
		if strings.Contains(line, "image") &&
		   (strings.Contains(line, "Target") || strings.Contains(line, "Target")) {
			imageCount++
			fmt.Printf("  %s\n", strings.TrimSpace(line))
		}
	}

	if imageCount == 0 {
		fmt.Printf("  (未找到图片关系)\n")
	}
}
