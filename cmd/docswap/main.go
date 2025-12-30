package main

import (
	"fmt"
	"os"

	"github.com/zhangyang/docSwap/cmd/docswap/commands"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "docswap",
	Short: "docSwap - Go 文档处理工具",
	Long: `docSwap 是一个强大的文档处理工具，支持多种格式之间的转换。

支持格式：
  - Word (.docx)
  - Markdown (.md)
  - HTML (.html)

示例：
  docswap convert document.docx document.md
  docswap convert document.docx document.html
  docswap info document.docx`,
	Version: "1.0.0",
}

func main() {
	// 添加子命令
	rootCmd.AddCommand(commands.ConvertCmd())
	rootCmd.AddCommand(commands.InfoCmd())
	rootCmd.AddCommand(commands.VersionCmd())

	// 执行
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "错误: %v\n", err)
		os.Exit(1)
	}
}
