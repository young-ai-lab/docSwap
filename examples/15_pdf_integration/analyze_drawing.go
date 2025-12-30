// 深度分析 drawing 标签
//
// 查看 drawing 标签的详细内容和关系ID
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
		fmt.Println("使用方法: analyze_drawing <word文档路径>")
		os.Exit(1)
	}

	wordPath := os.Args[1]

	fmt.Println("========================================")
	fmt.Println("深度分析 Drawing 标签")
	fmt.Println("========================================")
	fmt.Printf("文档: %s\n\n", wordPath)

	// 打开 DOCX 文件
	reader, err := zip.OpenReader(wordPath)
	if err != nil {
		fmt.Printf("❌ 打开文件失败: %v\n", err)
		os.Exit(1)
	}
	defer reader.Close()

	// 读取 document.xml
	fmt.Println("📄 分析 word/document.xml:")
	fmt.Println("========================================")

	docFile, err := reader.Open("word/document.xml")
	if err != nil {
		fmt.Printf("❌ 无法打开 document.xml: %v\n", err)
		os.Exit(1)
	}
	defer docFile.Close()

	content, err := io.ReadAll(docFile)
	if err != nil {
		fmt.Printf("❌ 无法读取 document.xml: %v\n", err)
		os.Exit(1)
	}

	contentStr := string(content)

	// 查找所有 drawing 标签及其周围的上下文
	lines := strings.Split(contentStr, "\n")
	drawingCount := 0
	embedCount := 0
	blipCount := 0

	fmt.Println("\n正在扫描 <w:drawing> 标签...\n")

	for i, line := range lines {
		if strings.Contains(line, "<w:drawing>") {
			drawingCount++
			fmt.Printf("【Drawing %d】在第 %d 行\n", drawingCount, i+1)

			// 查找前后几行的上下文
			start := i - 2
			if start < 0 {
				start = 0
			}
			end := i + 10
			if end > len(lines) {
				end = len(lines)
			}

			fmt.Println("上下文:")
			for j := start; j < end; j++ {
				if j < len(lines) {
					prefix := "    "
					if j == i {
						prefix = " >>> "
					}

					lineText := strings.TrimSpace(lines[j])
					if lineText != "" {
						fmt.Printf("%s%s\n", prefix, lineText)

						// 检查关键标签
						if strings.Contains(lineText, "<a:blip") {
							blipCount++
							// 提取 embed 属性
							if strings.Contains(lineText, "r:embed=") {
								embedStart := strings.Index(lineText, "r:embed=\"")
								if embedStart >= 0 {
									embedStart += len("r:embed=\"")
									embedEnd := strings.Index(lineText[embedStart:], "\"")
									if embedEnd >= 0 {
										embedID := lineText[embedStart : embedStart+embedEnd]
										fmt.Printf("          🔗 关系ID: %s\n", embedID)
										embedCount++
									}
								}
							}
						}
					}
				}
			}
			fmt.Println()

			// 只显示前3个drawing的详细信息
			if drawingCount >= 3 {
				fmt.Printf("... (还有 %d 个 drawing 标签)\n\n", drawingCount-3)
				break
			}
		}
	}

	fmt.Println("========================================")
	fmt.Println("📊 统计信息:")
	fmt.Println("========================================")
	fmt.Printf("<w:drawing> 标签总数: %d\n", drawingCount)
	fmt.Printf("发现的关系ID数: %d\n", embedCount)
	fmt.Printf("<a:blip> 标签数: %d\n", blipCount)

	// 读取关系文件
	fmt.Println("\n========================================")
	fmt.Println("📄 分析 word/_rels/document.xml.rels:")
	fmt.Println("========================================")

	relsFile, err := reader.Open("word/_rels/document.xml.rels")
	if err != nil {
		fmt.Printf("❌ 无法打开关系文件: %v\n", err)
		os.Exit(1)
	}
	defer relsFile.Close()

	relsContent, err := io.ReadAll(relsFile)
	if err != nil {
		fmt.Printf("❌ 无法读取关系文件: %v\n", err)
		os.Exit(1)
	}

	relsStr := string(relsContent)

	// 解析关系
	fmt.Println("\n图片关系映射:")
	fmt.Println("----------------------------------------")
	lines = strings.Split(relsStr, "\n")
	for _, line := range lines {
		if strings.Contains(line, "Type=\"http://schemas.openxmlformats.org/officeDocument/2006/relationships/image\"") {
			// 提取 ID 和 Target
			idStart := strings.Index(line, "Id=\"")
			if idStart >= 0 {
				idStart += 4
				idEnd := strings.Index(line[idStart:], "\"")
				if idEnd >= 0 {
					id := line[idStart : idStart+idEnd]

					targetStart := strings.Index(line, "Target=\"")
					if targetStart >= 0 {
						targetStart += 8
						targetEnd := strings.Index(line[targetStart:], "\"")
						if targetEnd >= 0 {
							target := line[targetStart : targetStart+targetEnd]
							fmt.Printf("  %s → %s\n", id, target)
						}
					}
				}
			}
		}
	}

	fmt.Println("\n========================================")
	fmt.Println("✅ 分析完成")
	fmt.Println("========================================")
}
