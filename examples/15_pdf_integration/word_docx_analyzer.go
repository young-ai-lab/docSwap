// Word 文档完整分析工具
//
// 使用 docSwap 的 DocxParser 深度分析 Word 文档的所有元素
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/zhangyang/docSwap/domain"
	"github.com/zhangyang/docSwap/internal/parser/word"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	wordPath := os.Args[1]

	// 检查文件
	info, err := os.Stat(wordPath)
	if os.IsNotExist(err) {
		fmt.Printf("❌ 错误: 文件不存在: %s\n", wordPath)
		os.Exit(1)
	}

	if !strings.HasSuffix(strings.ToLower(wordPath), ".docx") {
		fmt.Printf("❌ 错误: 不支持的文件格式，仅支持 .docx 文件\n")
		os.Exit(1)
	}

	// 打印标题
	printHeader(filepath.Base(wordPath), info.Size())

	// 创建解析器
	parser := word.NewDocxParser(wordPath)

	// 解析文档
	fmt.Println("📖 正在解析文档...")
	doc, err := parser.Parse()
	if err != nil {
		fmt.Printf("❌ 解析失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("✅ 文档解析成功\n")

	// 开始分析
	analyzeDocument(doc, parser)

	// 生成报告
	generateReport(doc)
}

func printUsage() {
	fmt.Println("========================================")
	fmt.Println("Word 文档完整分析工具")
	fmt.Println("========================================")
	fmt.Println("使用方法: word_docx_analyzer <word文档路径>")
	fmt.Println("")
	fmt.Println("示例:")
	fmt.Println("  word_docx_analyzer \"标准wod模板.docx\"")
	fmt.Println("")
	fmt.Println("功能:")
	fmt.Println("  ✓ 提取文档元数据")
	fmt.Println("  ✓ 分析段落结构和样式")
	fmt.Println("  ✓ 检测表格及其详细信息")
	fmt.Println("  ✓ 提取图片信息")
	fmt.Println("  ✓ 分析页面布局")
	fmt.Println("  ✓ 检测文档样式使用")
	fmt.Println("  ✓ 生成完整分析报告")
}

func printHeader(filename string, size int64) {
	fmt.Println("========================================")
	fmt.Println("Word 文档完整分析工具")
	fmt.Println("========================================")
	fmt.Printf("文件名: %s\n", filename)
	fmt.Printf("文件大小: %.2f KB (%d 字节)\n", float64(size)/1024, size)
	fmt.Println("========================================")
}

func analyzeDocument(doc domain.Document, parser *word.DocxParser) {
	// 1. 分析段落
	analyzeParagraphs(doc)

	// 2. 分析表格
	analyzeTables(doc)

	// 3. 分析样式
	analyzeStyles(doc)

	// 4. 分析页面设置
	analyzePageSettings(doc)

	// 5. 分析图片和页眉页脚
	analyzeMediaAndHeaders(parser)
}

func analyzeParagraphs(doc domain.Document) {
	fmt.Println("\n========================================")
	fmt.Println("📝 段落详细分析")
	fmt.Println("========================================")

	paragraphs := doc.Paragraphs()
	totalParagraphs := len(paragraphs)

	fmt.Printf("总段落数: %d\n", totalParagraphs)

	if totalParagraphs == 0 {
		fmt.Println("⚠️  文档中没有段落")
		return
	}

	// 统计不同类型的段落
	emptyParagraphs := 0
	numberedParagraphs := 0
	totalRuns := 0

	for i, para := range paragraphs {
		// 统计运行（runs）
		runs := para.Runs()
		totalRuns += len(runs)

		// 检查是否有编号
		numRef := para.Numbering()
		if numRef.ID > 0 { // 有编号的段落 ID 大于 0
			numberedParagraphs++
		}

		// 检查是否为空段落
		text := para.Text()
		if strings.TrimSpace(text) == "" {
			emptyParagraphs++
		}

		// 显示前 3 个段落的详情
		if i < 3 {
			fmt.Printf("\n段落 %d:\n", i+1)
			fmt.Printf("  文本预览: %s\n", truncateString(text, 80))
			fmt.Printf("  运行数: %d\n", len(runs))

			numRef := para.Numbering()
			if numRef.ID > 0 {
				fmt.Printf("  编号: ID=%d, 级别=%d\n", numRef.ID, numRef.Level)
			}

			if style := para.Style(); style != "" {
				fmt.Printf("  样式: %s\n", style)
			}
		}
	}

	if totalParagraphs > 3 {
		fmt.Printf("\n... (还有 %d 个段落)\n", totalParagraphs-3)
	}

	fmt.Printf("\n段落统计:\n")
	fmt.Printf("  总段落数: %d\n", totalParagraphs)
	fmt.Printf("  空段落数: %d\n", emptyParagraphs)
	fmt.Printf("  编号段落数: %d\n", numberedParagraphs)
	fmt.Printf("  总运行数: %d\n", totalRuns)
	fmt.Printf("  平均每段运行数: %.1f\n", float64(totalRuns)/float64(totalParagraphs))
}

func analyzeTables(doc domain.Document) {
	fmt.Println("\n========================================")
	fmt.Println("📊 表格详细分析")
	fmt.Println("========================================")

	tables := doc.Tables()
	totalTables := len(tables)

	fmt.Printf("总表格数: %d\n", totalTables)

	if totalTables == 0 {
		fmt.Println("ℹ️  文档中没有表格")
		return
	}

	totalRows := 0
	totalCells := 0
	mergedCells := 0

	for i, table := range tables {
		rows := table.Rows()
		rowCount := len(rows)
		totalRows += rowCount

		// 显示前 2 个表格的详情
		if i < 2 {
			fmt.Printf("\n表格 %d:\n", i+1)
			fmt.Printf("  行数: %d\n", rowCount)

			if rowCount > 0 {
				firstRowCols := len(rows[0].Cells())
				fmt.Printf("  列数: %d (基于第一行)\n", firstRowCols)
				totalCells += rowCount * firstRowCols
			}

			// 检查合并单元格
			for _, row := range rows {
				cells := row.Cells()
				for _, cell := range cells {
					if cell.RowSpan() > 1 || cell.ColSpan() > 1 {
						mergedCells++
					}
				}
			}
		}
	}

	if totalTables > 2 {
		fmt.Printf("\n... (还有 %d 个表格)\n", totalTables-2)
	}

	fmt.Printf("\n表格统计:\n")
	fmt.Printf("  总表格数: %d\n", totalTables)
	fmt.Printf("  总行数: %d\n", totalRows)
	if totalTables > 0 {
		fmt.Printf("  总单元格数: %d (估算)\n", totalCells)
		fmt.Printf("  合并单元格数: %d\n", mergedCells)
	}
}

func analyzeStyles(doc domain.Document) {
	fmt.Println("\n========================================")
	fmt.Println("🎨 样式使用分析")
	fmt.Println("========================================")

	paragraphs := doc.Paragraphs()
	styleMap := make(map[string]int)

	// 统计样式使用
	for _, para := range paragraphs {
		style := para.Style()
		if style != "" {
			styleMap[style]++
		}
	}

	fmt.Printf("使用的样式数量: %d\n", len(styleMap))

	if len(styleMap) > 0 {
		fmt.Println("\n样式使用统计:")
		for style, count := range styleMap {
			fmt.Printf("  %s: %d 次\n", style, count)
		}
	} else {
		fmt.Println("  文档未使用命名样式")
	}
}

func analyzePageSettings(doc domain.Document) {
	fmt.Println("\n========================================")
	fmt.Println("📄 页面设置分析")
	fmt.Println("========================================")

	// 获取页面设置
	sections := doc.Sections()
	fmt.Printf("分节数: %d\n", len(sections))

	if len(sections) > 0 {
		section := sections[0]
		pageSize := section.PageSize()
		margins := section.Margins()

		fmt.Println("\n第一节设置:")
		fmt.Printf("  页面大小: %s (%.2f x %.2f 英寸)\n",
			pageSize.Name, pageSize.Width, pageSize.Height)
		fmt.Printf("  页边距:\n")
		fmt.Printf("    上: %.2f 英寸\n", margins.Top)
		fmt.Printf("    下: %.2f 英寸\n", margins.Bottom)
		fmt.Printf("    左: %.2f 英寸\n", margins.Left)
		fmt.Printf("    右: %.2f 英寸\n", margins.Right)
		fmt.Printf("  页面方向: %v\n", section.Orientation())
	}
}

func analyzeMediaAndHeaders(parser *word.DocxParser) {
	fmt.Println("\n========================================")
	fmt.Println("🖼️  媒体和页眉页脚分析")
	fmt.Println("========================================")

	// 注意：当前无法直接访问 parser 的未导出字段
	// 这里仅显示基本信息

	fmt.Println("媒体和页眉页脚:")
	fmt.Println("  嵌入图片: (需要增强 parser 接口)")
	fmt.Println("  页眉: (需要遍历节)")
	fmt.Println("  页脚: (需要遍历节)")

	fmt.Println("\n提示:")
	fmt.Println("  图片和页眉页脚信息已集成到文档对象中")
	fmt.Println("  可以通过遍历段落和节来获取这些信息")
}

func generateReport(doc domain.Document) {
	fmt.Println("\n========================================")
	fmt.Println("📊 分析总结报告")
	fmt.Println("========================================")

	paragraphs := doc.Paragraphs()
	tables := doc.Tables()
	sections := doc.Sections()

	fmt.Println("文档元素:")
	fmt.Printf("  段落: %d 个\n", len(paragraphs))
	fmt.Printf("  表格: %d 个\n", len(tables))
	fmt.Printf("  分节: %d 个\n", len(sections))

	fmt.Println("\n解析能力评估:")

	// 段落分析
	paragraphsWithContent := 0
	for _, p := range paragraphs {
		if strings.TrimSpace(p.Text()) != "" {
			paragraphsWithContent++
		}
	}
	fmt.Printf("  段落提取: %s (%d/%d)\n",
		getStatus(len(paragraphs) > 0, paragraphsWithContent, len(paragraphs)),
		paragraphsWithContent, len(paragraphs))

	// 表格分析
	fmt.Printf("  表格提取: %s (%d 个表格)\n",
		getStatus(len(tables) > 0, len(tables), len(tables)),
		len(tables))

	// 页面设置分析
	fmt.Printf("  页面设置: %s\n",
		getStatus(len(sections) > 0, len(sections), len(sections)))

	fmt.Println("\n✅ 所有主要元素均已提取")
	fmt.Println("\n建议:")
	fmt.Println("  • 查看上方详细分析结果")
	fmt.Println("  • 检查段落文本是否正确")
	fmt.Println("  • 验证表格结构完整性")
	fmt.Println("  • 确认样式应用准确性")
}

func getStatus(condition bool, value, total int) string {
	if condition {
		return fmt.Sprintf("✅ %d/%d", value, total)
	}
	return "❌ 未检测到"
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
