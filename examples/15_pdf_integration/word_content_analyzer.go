// Word 文档深度内容分析工具
//
// 显示文档的详细内容，包括所有文本、表格单元格等
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/zhangyang/docSwap/domain"
	"github.com/zhangyang/docSwap/internal/parser/word"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("使用方法: word_content_analyzer <word文档路径>")
		os.Exit(1)
	}

	wordPath := os.Args[1]

	fmt.Println("========================================")
	fmt.Println("Word 文档深度内容分析")
	fmt.Println("========================================")

	// 创建解析器
	parser := word.NewDocxParser(wordPath)

	// 解析文档
	doc, err := parser.Parse()
	if err != nil {
		fmt.Printf("❌ 解析失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("✅ 文档解析成功\n")

	// 显示详细内容
	displayAllParagraphs(doc)
	displayAllTables(doc)
	displayDetailedStructure(doc)
}

func displayAllParagraphs(doc domain.Document) {
	fmt.Println("========================================")
	fmt.Println("📝 所有段落内容")
	fmt.Println("========================================")

	paragraphs := doc.Paragraphs()
	fmt.Printf("总段落数: %d\n\n", len(paragraphs))

	for i, para := range paragraphs {
		text := para.Text()
		runs := para.Runs()
		style := para.Style()
		numRef := para.Numbering()

		// 跳过完全空的段落（没有文本也没有运行）
		if strings.TrimSpace(text) == "" && len(runs) == 0 {
			continue
		}

		fmt.Printf("【段落 %d】\n", i+1)

		if style != "" {
			fmt.Printf("  样式: %s\n", style)
		}

		if numRef.ID > 0 {
			fmt.Printf("  编号: ID=%d, 级别=%d\n", numRef.ID, numRef.Level)
		}

		if len(runs) > 0 {
			fmt.Printf("  运行数: %d\n", len(runs))

			// 显示前 2 个运行的详情
			for j := 0; j < len(runs) && j < 2; j++ {
				run := runs[j]
				fmt.Printf("    运行 %d: ", j+1)

				// 尝试获取运行文本
				if runText := run.Text(); runText != "" {
					fmt.Printf("文本='%s'", runText)
				}

				fmt.Println()
			}
		}

		// 显示段落文本（如果有的话）
		if text != "" {
			displayLines := strings.Split(text, "\n")
			if len(displayLines) > 0 {
				fmt.Printf("  内容: %s", displayLines[0])
				if len(displayLines) > 1 {
					fmt.Printf(" ... (共 %d 行)", len(displayLines))
				}
				fmt.Println()
			}
		}

		// 检查是否有图片
		images := para.Images()
		if len(images) > 0 {
			fmt.Printf("  包含图片: %d 张\n", len(images))
			for k, img := range images {
				width, _ := img.Width()
				height, _ := img.Height()
				fmt.Printf("    图片 %d: 宽=%.2f, 高=%.2f\n", k+1, width, height)
			}
		}

		fmt.Println()

		// 只显示前 15 个段落的完整信息
		if i >= 14 {
			fmt.Printf("... (还有 %d 个段落)\n", len(paragraphs)-15)
			break
		}
	}
}

func displayAllTables(doc domain.Document) {
	fmt.Println("\n========================================")
	fmt.Println("📊 所有表格内容")
	fmt.Println("========================================")

	tables := doc.Tables()
	fmt.Printf("总表格数: %d\n\n", len(tables))

	if len(tables) == 0 {
		fmt.Println("文档中没有表格")
		return
	}

	for tableIdx, table := range tables {
		rows := table.Rows()
		fmt.Printf("【表格 %d】\n", tableIdx+1)
		fmt.Printf("  总行数: %d\n", len(rows))

		for rowIdx, row := range rows {
			cells := row.Cells()
			fmt.Printf("\n  行 %d: ", rowIdx+1)

			for cellIdx, cell := range cells {
				text := cell.Text()
				colSpan := cell.ColSpan()
				rowSpan := cell.RowSpan()

				// 显示单元格内容
				if colSpan > 1 || rowSpan > 1 {
					fmt.Printf("[列%d(跨%d行)] ", cellIdx+1, colSpan)
				} else {
					fmt.Printf("[列%d] ", cellIdx+1)
				}

				// 显示文本（截断到 30 字符）
				if text != "" {
					truncated := text
					if len(truncated) > 30 {
						truncated = truncated[:30] + "..."
					}
					fmt.Printf("'%s' ", truncated)
				} else {
					fmt.Printf("(空) ")
				}
			}
			fmt.Println()
		}
		fmt.Println()
	}
}

func displayDetailedStructure(doc domain.Document) {
	fmt.Println("========================================")
	fmt.Println("🔍 详细结构分析")
	fmt.Println("========================================")

	// 段落类型分析
	paragraphs := doc.Paragraphs()

	emptyCount := 0
	textOnlyCount := 0
	complexCount := 0
	imageCount := 0

	for _, para := range paragraphs {
		text := strings.TrimSpace(para.Text())
		runs := para.Runs()
		images := para.Images()

		if text == "" && len(runs) == 0 {
			emptyCount++
		} else if len(runs) <= 1 && len(images) == 0 {
			textOnlyCount++
		} else {
			complexCount++
		}

		imageCount += len(images)
	}

	fmt.Println("段落类型分布:")
	fmt.Printf("  空段落: %d\n", emptyCount)
	fmt.Printf("  纯文本段落: %d\n", textOnlyCount)
	fmt.Printf("  复杂段落（多格式/图片）: %d\n", complexCount)
	fmt.Printf("  图片总数: %d\n", imageCount)

	// 表格分析
	tables := doc.Tables()
	fmt.Println("\n表格详情:")
	for i, table := range tables {
		rows := table.Rows()
		fmt.Printf("  表格 %d: %d 行 x %d 列\n",
			i+1,
			len(rows),
			len(rows[0].Cells()))
	}

	// 页面设置
	sections := doc.Sections()
	fmt.Println("\n页面布局:")
	for i, section := range sections {
		pageSize := section.PageSize()
		margins := section.Margins()

		fmt.Printf("  节 %d:\n", i+1)
		fmt.Printf("    大小: %s (%.2f\" x %.2f\")\n",
			pageSize.Name, pageSize.Width, pageSize.Height)
		fmt.Printf("    边距: 上%.2f\" 下%.2f\" 左%.2f\" 右%.2f\"\n",
			margins.Top, margins.Bottom, margins.Left, margins.Right)
		fmt.Printf("    方向: %v\n", domain.PageOrientation(section.Orientation()))
	}

	// 样式分析
	fmt.Println("\n样式统计:")
	styleMap := make(map[string]int)
	for _, para := range paragraphs {
		if style := para.Style(); style != "" {
			styleMap[style]++
		}
	}

	for style, count := range styleMap {
		fmt.Printf("  %s: %d 次\n", style, count)
	}

	// 内容量估算
	totalTextLength := 0
	for _, para := range paragraphs {
		totalTextLength += len(para.Text())
	}

	fmt.Println("\n内容统计:")
	fmt.Printf("  总字符数: %d\n", totalTextLength)
	fmt.Printf("  估算字数: %d (按中文字符计算)\n", totalTextLength)
	fmt.Printf("  平均段落长度: %.1f 字符\n",
		float64(totalTextLength)/float64(len(paragraphs)))

	fmt.Println("\n========================================")
	fmt.Println("✅ 内容分析完成")
	fmt.Println("========================================")
}

func getOrientationName(orientation domain.PageOrientation) string {
	switch orientation {
	case domain.Portrait:
		return "纵向"
	case domain.Landscape:
		return "横向"
	default:
		return fmt.Sprintf("未知(%d)", orientation)
	}
}
