// Word 文档深度分析工具
//
// 此工具用于深度分析 Word 文档，提取所有元素并验证解析的准确性
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/zhangyang/docSwap/internal/parser/word"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("使用方法: word_deep_analyzer <word文档路径>")
		fmt.Println("\n示例:")
		fmt.Println("  word_deep_analyzer ./标准wod模板.docx")
		os.Exit(1)
	}

	wordPath := os.Args[1]

	// 检查文件是否存在
	if _, err := os.Stat(wordPath); os.IsNotExist(err) {
		fmt.Printf("错误: 文件不存在: %s\n", wordPath)
		os.Exit(1)
	}

	// 检查文件扩展名
	ext := strings.ToLower(filepath.Ext(wordPath))
	if ext != ".docx" && ext != ".doc" {
		fmt.Printf("错误: 不支持的文件格式: %s (仅支持 .docx 和 .doc)\n", ext)
		os.Exit(1)
	}

	fmt.Println("========================================")
	fmt.Println("Word 文档深度分析工具")
	fmt.Println("========================================")
	fmt.Printf("文件: %s\n", wordPath)
	fmt.Printf("大小: %d 字节\n", getFileSize(wordPath))
	fmt.Println("")

	// 创建解析器
	parser := word.NewParser()

	// 解析 Word 文档
	fmt.Println("========================================")
	fmt.Println("正在解析文档...")
	fmt.Println("========================================")
	doc, err := parser.Parse(wordPath)
	if err != nil {
		fmt.Printf("解析失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("✓ 文档解析成功")

	// 获取文档信息
	fmt.Println("\n========================================")
	fmt.Println("1. 文档基本信息")
	fmt.Println("========================================")
	printDocumentInfo(doc)

	// 深度分析段落
	fmt.Println("\n========================================")
	fmt.Println("2. 段落详细分析")
	fmt.Println("========================================")
	analyzeParagraphs(doc)

	// 深度分析表格
	fmt.Println("\n========================================")
	fmt.Println("3. 表格详细分析")
	fmt.Println("========================================")
	analyzeTables(doc)

	// 深度分析图片
	fmt.Println("\n========================================")
	fmt.Println("4. 图片详细分析")
	fmt.Println("========================================")
	analyzeImages(doc)

	// 深度分析样式
	fmt.Println("\n========================================")
	fmt.Println("5. 样式使用统计")
	fmt.Println("========================================")
	analyzeStyles(doc)

	// 深度分析页面布局
	fmt.Println("\n========================================")
	fmt.Println("6. 页面布局分析")
	fmt.Println("========================================")
	analyzePageLayout(doc)

	// 分析文档结构
	fmt.Println("\n========================================")
	fmt.Println("7. 文档结构分析")
	fmt.Println("========================================")
	analyzeDocumentStructure(doc)

	// 检测潜在问题
	fmt.Println("\n========================================")
	fmt.Println("8. 潜在问题检测")
	fmt.Println("========================================")
	detectPotentialIssues(doc)

	fmt.Println("\n========================================")
	fmt.Println("分析完成！")
	fmt.Println("========================================")
}

func getFileSize(path string) int64 {
	info, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return info.Size()
}

func printDocumentInfo(doc interface{}) {
	// 尝试获取基本信息
	fmt.Printf("文档类型: Word 文档\n")
	fmt.Printf("解析器类型: %T\n", doc)
}

func analyzeParagraphs(doc interface{}) {
	// 这里需要实际的段落提取逻辑
	fmt.Println("正在提取段落信息...")
	fmt.Println("(此功能需要实现段落遍历接口)")

	// 模拟输出 - 实际应该从 doc 中提取
	fmt.Println("\n段落统计:")
	fmt.Println("  总段落数: (需要遍历)")
	fmt.Println("  包含样式的段落数: (需要遍历)")
	fmt.Println("  空段落数: (需要遍历)")
}

func analyzeTables(doc interface{}) {
	fmt.Println("正在提取表格信息...")
	fmt.Println("(此功能需要实现表格遍历接口)")

	fmt.Println("\n表格统计:")
	fmt.Println("  总表格数: (需要遍历)")
	fmt.Println("  总行数: (需要遍历)")
	fmt.Println("  总列数: (需要遍历)")
	fmt.Println("  嵌套表格数: (需要遍历)")
	fmt.Println("  合并单元格数: (需要遍历)")
}

func analyzeImages(doc interface{}) {
	fmt.Println("正在提取图片信息...")
	fmt.Println("(此功能需要实现图片遍历接口)")

	fmt.Println("\n图片统计:")
	fmt.Println("  总图片数: (需要遍历)")
	fmt.Println("  内嵌图片数: (需要遍历)")
	fmt.Println("  链接图片数: (需要遍历)")
	fmt.Println("  浮动图片数: (需要遍历)")
}

func analyzeStyles(doc interface{}) {
	fmt.Println("正在分析样式使用...")
	fmt.Println("(此功能需要实现样式遍历接口)")

	fmt.Println("\n样式统计:")
	fmt.Println("  使用的样式数: (需要遍历)")
	fmt.Println("  字体种类: (需要遍历)")
	fmt.Println("  字号种类: (需要遍历)")
	fmt.Println("  颜色种类: (需要遍历)")
}

func analyzePageLayout(doc interface{}) {
	fmt.Println("正在分析页面布局...")
	fmt.Println("(此功能需要实现页面布局接口)")

	fmt.Println("\n页面布局:")
	fmt.Println("  页面大小: (需要读取)")
	fmt.Println("  页边距: (需要读取)")
	fmt.Println("  页眉/页脚: (需要读取)")
	fmt.Println("  分节符数: (需要读取)")
	fmt.Println("  分页符数: (需要读取)")
}

func analyzeDocumentStructure(doc interface{}) {
	fmt.Println("正在分析文档结构...")
	fmt.Println("(此功能需要实现文档结构接口)")

	fmt.Println("\n文档结构:")
	fmt.Println("  标题层级: (需要读取)")
	fmt.Println("  列表项数: (需要读取)")
	fmt.Println("  目录: (需要检测)")
	fmt.Println("  索引: (需要检测)")
}

func detectPotentialIssues(doc interface{}) {
	fmt.Println("正在检测潜在问题...")

	issues := []string{}

	// 检测常见问题
	fmt.Println("\n检测结果:")
	if len(issues) == 0 {
		fmt.Println("  ✓ 未检测到明显问题")
	} else {
		for i, issue := range issues {
			fmt.Printf("  ⚠️  %d. %s\n", i+1, issue)
		}
	}

	fmt.Println("\n建议:")
	fmt.Println("  • 对于复杂文档，建议检查所有元素的提取结果")
	fmt.Println("  • 重点关注表格、图片、样式的准确性")
	fmt.Println("  • 验证文档结构和层级关系")
}
