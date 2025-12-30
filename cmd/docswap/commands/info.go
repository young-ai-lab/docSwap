package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// InfoCmd 返回信息查询命令
func InfoCmd() *cobra.Command {
	var jsonOutput bool

	cmd := &cobra.Command{
		Use:   "info <文档文件>",
		Short: "显示文档信息",
		Long:  `显示文档的详细信息，包括格式、大小、修改时间等`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runInfo(cmd, args, jsonOutput)
		},
	}

	cmd.Flags().BoolVar(&jsonOutput, "json", false, "以 JSON 格式输出")

	return cmd
}

func runInfo(cmd *cobra.Command, args []string, jsonOutput bool) error {
	filePath := args[0]

	// 获取文件信息
	info, err := os.Stat(filePath)
	if os.IsNotExist(err) {
		return fmt.Errorf("文件不存在: %s", filePath)
	}
	if err != nil {
		return fmt.Errorf("无法读取文件信息: %v", err)
	}

	// 获取文件扩展名
	ext := strings.TrimPrefix(filepath.Ext(filePath), ".")

	// 构建文档信息
	docInfo := map[string]interface{}{
		"文件名":   info.Name(),
		"文件路径": filePath,
		"文件大小": info.Size(),
		"修改时间": info.ModTime().Format("2006-01-02 15:04:05"),
		"格式":     strings.ToUpper(ext),
	}

	// 如果是 Word 文档，尝试提取更多信息
	if ext == "docx" {
		docInfo["文档类型"] = "Word 文档"
		// TODO: 从文档中提取更多信息
		docInfo["标题"] = "未知"
		docInfo["作者"] = "未知"
	}

	// 输出信息
	if jsonOutput {
		return outputJSON(docInfo)
	}

	return outputText(docInfo)
}

// outputText 以文本格式输出
func outputText(info map[string]interface{}) error {
	fmt.Println("=== 文档信息 ===")
	fmt.Println()

	for key, value := range info {
		switch v := value.(type) {
		case int64:
			fmt.Printf("%-12s: %d 字节\n", key, v)
		case string:
			fmt.Printf("%-12s: %s\n", key, v)
		default:
			fmt.Printf("%-12s: %v\n", key, v)
		}
	}

	return nil
}

// outputJSON 以 JSON 格式输出
func outputJSON(info map[string]interface{}) error {
	data, err := json.MarshalIndent(info, "", "  ")
	if err != nil {
		return err
	}

	fmt.Println(string(data))
	return nil
}

// VersionCmd 返回版本命令
func VersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "显示版本信息",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("docSwap version 1.0.0")
			fmt.Println("Build Date:", time.Now().Format("2006-01-02"))
			fmt.Println("Go Version: 1.24")
			fmt.Println("\n文档格式支持:")
			fmt.Println("  - Word (.docx)")
			fmt.Println("  - Markdown (.md)")
			fmt.Println("  - HTML (.html)")
		},
	}
}
