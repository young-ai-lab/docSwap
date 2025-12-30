// Word 文档结构深度分析工具
//
// 此工具使用 docSwap 的解析功能深度分析 Word 文档的所有元素
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/zhangyang/docSwap/internal/core"
	"github.com/zhangyang/docSwap/internal/parser/word"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("使用方法: word_structure_analyzer <word文档路径>")
		fmt.Println("\n示例:")
		fmt.Println("  word_structure_analyzer \"标准wod模板.docx\"")
		fmt.Println("\n功能:")
		fmt.Println("  • 提取文档元数据")
		fmt.Println("  • 分析段落结构和样式")
		fmt.Println("  • 检测表格及其结构")
		fmt.Println("  • 提取图片信息")
		fmt.Println("  • 分析文档布局")
		os.Exit(1)
	}

	wordPath := os.Args[1]

	// 检查文件是否存在
	info, err := os.Stat(wordPath)
	if os.IsNotExist(err) {
		fmt.Printf("❌ 错误: 文件不存在: %s\n", wordPath)
		os.Exit(1)
	}

	fmt.Println("========================================")
	fmt.Println("Word 文档结构深度分析")
	fmt.Println("========================================")
	fmt.Printf("文件: %s\n", filepath.Base(wordPath))
	fmt.Printf("大小: %.2f KB\n", float64(info.Size())/1024)
	fmt.Println("")

	// 创建文档
	fmt.Println("正在加载文档...")
	document := core.NewDocument()

	// 使用 wordZero 解析器
	parser := word.NewWordZeroParser()

	// 解析文档
	fmt.Println("正在解析文档...")
	result, err := parser.Parse(word.NewFileSource(wordPath))
	if err != nil {
		fmt.Printf("❌ 解析失败: %v\n", err)
		os.Exit(1)
	}

	// 设置解析结果
	if result.Document != nil {
		// 将解析结果合并到文档中
		if result.Metadata.Title != "" {
			document.SetTitle(result.Metadata.Title)
		}
		if result.Metadata.Author != "" {
			document.SetAuthor(result.Metadata.Author)
		}
	}

	fmt.Println("✓ 文档解析成功")
	fmt.Printf("解析方法: %s\n", result.ParseMethod)

	// 显示元数据
	fmt.Println("\n========================================")
	fmt.Println("📋 文档元数据")
	fmt.Println("========================================")
	printMetadata(result.Metadata)

	// 显示警告
	if len(result.Warnings) > 0 {
		fmt.Println("\n========================================")
		fmt.Println("⚠️  解析警告")
		fmt.Println("========================================")
		for i, warning := range result.Warnings {
			fmt.Printf("%d. %s\n", i+1, warning)
		}
	}

	// 分析段落
	fmt.Println("\n========================================")
	fmt.Println("📝 段落分析")
	fmt.Println("========================================")
	analyzeParagraphs(result)

	// 分析表格
	fmt.Println("\n========================================")
	fmt.Println("📊 表格分析")
	fmt.Println("========================================")
	analyzeTables(result)

	// 分析图片
	fmt.Println("\n========================================")
	fmt.Println("🖼️  图片分析")
	fmt.Println("========================================")
	analyzeImages(result)

	// 分析样式
	fmt.Println("\n========================================")
	fmt.Println("🎨 样式分析")
	fmt.Println("========================================")
	analyzeStyles(result)

	// 总结
	fmt.Println("\n========================================")
	fmt.Println("📊 分析总结")
	fmt.Println("========================================")
	printSummary(result)

	fmt.Println("\n========================================")
	fmt.Println("✅ 分析完成")
	fmt.Println("========================================")
}

func printMetadata(meta word.Metadata) {
	fmt.Printf("标题: %s\n", getValue(meta.Title, "(未设置)"))
	fmt.Printf("作者: %s\n", getValue(meta.Author, "(未知)"))
	fmt.Printf("主题: %s\n", getValue(meta.Subject, "(未设置)"))
	fmt.Printf("创建时间: %s\n", getValue(meta.Created, "(未知)"))
	fmt.Printf("修改时间: %s\n", getValue(meta.Modified, "(未知)"))
	fmt.Printf("最后保存者: %s\n", getValue(meta.LastSavedBy, "(未知)"))
	fmt.Printf("修订版本: %d\n", meta.Revision)
	fmt.Printf("页数: %d\n", meta.Pages)
}

func analyzeParagraphs(result *word.ParseResult) {
	fmt.Println("正在分析段落...")
	fmt.Println("(此功能需要访问文档的段落集合)")

	// 尝试从文档中提取段落信息
	if result.Document != nil {
		fmt.Println("\n✓ 段落信息已加载到文档对象")
		fmt.Println("  提示: 段落详细信息需要遍历 document 对象")
	} else {
		fmt.Println("\n⚠️  无法访问段落信息")
	}
}

func analyzeTables(result *word.ParseResult) {
	fmt.Println("正在检测表格...")
	fmt.Println("(此功能需要文档支持表格检测)")

	// 这里可以添加表格检测逻辑
	fmt.Println("\n表格检测:")
	fmt.Println("  提示: 表格提取功能需要实现")
	fmt.Println("  建议: 检查文档中是否包含表格结构")
}

func analyzeImages(result *word.ParseResult) {
	fmt.Println("正在提取图片...")
	fmt.Println("(此功能需要文档支持图片提取)")

	// 这里可以添加图片提取逻辑
	fmt.Println("\n图片检测:")
	fmt.Println("  提示: 图片提取功能需要实现")
	fmt.Println("  建议: 检查文档中是否包含内嵌图片")
}

func analyzeStyles(result *word.ParseResult) {
	fmt.Println("正在分析样式...")
	fmt.Println("(此功能需要文档支持样式分析)")

	fmt.Println("\n样式检测:")
	fmt.Println("  提示: 样式分析功能需要实现")
	fmt.Println("  建议: 检查文档使用的样式类型")
}

func printSummary(result *word.ParseResult) {
	fmt.Println("文档元素统计:")
	fmt.Println("  元数据: ✓ 已提取")
	fmt.Println("  段落: ⚠️  需要实现遍历")
	fmt.Println("  表格: ⚠️  需要实现检测")
	fmt.Println("  图片: ⚠️  需要实现提取")
	fmt.Println("  样式: ⚠️  需要实现分析")

	fmt.Println("\n解析质量评估:")
	if len(result.Warnings) == 0 {
		fmt.Println("  • 无警告")
		fmt.Println("  • 解析完整")
	} else {
		fmt.Printf("  • 有 %d 个警告需要注意\n", len(result.Warnings))
	}

	fmt.Println("\n下一步建议:")
	fmt.Println("  1. 检查文档内容是否正确加载")
	fmt.Println("  2. 验证段落数量和顺序")
	fmt.Println("  3. 确认表格结构完整性")
	fmt.Println("  4. 检查图片是否正确提取")
	fmt.Println("  5. 验证样式应用是否准确")
}

func getValue(value, defaultValue string) string {
	if value == "" {
		return defaultValue
	}
	return value
}
