package main

import (
	"fmt"
	"log"

	"github.com/zhangyang/docSwap/api"
)

func main() {
	fmt.Println("=== 模板变量替换示例 ===\n")

	// 1. 创建一个模板文档
	fmt.Println("步骤 1: 创建模板文档...")
	doc, err := api.NewDocumentBuilder().Build()
	if err != nil {
		log.Fatalf("创建文档失败: %v", err)
	}

	// 添加标题
	titlePara, _ := doc.AddParagraph()
	titleRun, _ := titlePara.AddRun()
	titleRun.SetText("合同编号: {{contract_number}}")
	titleRun.SetBold(true)
	titleRun.SetFontSize(28)

	// 添加空行
	doc.AddParagraph()

	// 添加甲方信息
	para1, _ := doc.AddParagraph()
	run1, _ := para1.AddRun()
	run1.SetText("甲方: {{party_a}}")

	// 添加乙方信息
	para2, _ := doc.AddParagraph()
	run2, _ := para2.AddRun()
	run2.SetText("乙方: {{party_b}}")

	// 添加日期
	doc.AddParagraph()
	para3, _ := doc.AddParagraph()
	run3, _ := para3.AddRun()
	run3.SetText("签订日期: {{contract_date}}")

	// 添加金额
	doc.AddParagraph()
	para4, _ := doc.AddParagraph()
	run4, _ := para4.AddRun()
	run4.SetText("合同金额: ¥{{amount}}")

	// 添加地点
	para5, _ := doc.AddParagraph()
	run5, _ := para5.AddRun()
	run5.SetText("签订地点: {{location}}")

	// 2. 保存模板文档
	templateFile := "contract_template.docx"
	err = doc.Save(templateFile)
	if err != nil {
		log.Fatalf("保存模板失败: %v", err)
	}
	fmt.Printf("✓ 模板文档已保存: %s\n\n", templateFile)

	// 3. 定义变量值
	fmt.Println("步骤 2: 定义变量值...")
	vars := map[string]string{
		"contract_number": "HT-2024-1234",
		"party_a":         "北京科技有限公司",
		"party_b":         "上海贸易集团",
		"contract_date":   "2024年12月30日",
		"amount":          "1,000,000.00",
		"location":        "北京市",
	}
	fmt.Println("变量值:")
	for k, v := range vars {
		fmt.Printf("  %s = %s\n", k, v)
	}
	fmt.Println()

	// 4. 替换变量
	fmt.Println("步骤 3: 替换变量...")
	err = doc.ReplaceVars(vars)
	if err != nil {
		log.Fatalf("变量替换失败: %v", err)
	}
	fmt.Println("✓ 变量替换成功\n")

	// 5. 保存结果文档
	resultFile := "contract_result.docx"
	err = doc.Save(resultFile)
	if err != nil {
		log.Fatalf("保存结果文档失败: %v", err)
	}
	fmt.Printf("✓ 结果文档已保存: %s\n\n", resultFile)

	// 6. 查找文档中的变量（演示 FindVars 功能）
	fmt.Println("步骤 4: 查找模板中的变量...")
	// 重新加载模板文档来演示 FindVars
	templateDoc, err := api.NewDocumentBuilder().Build()
	if err != nil {
		log.Fatalf("创建文档失败: %v", err)
	}

	// 重新添加模板内容
	titlePara2, _ := templateDoc.AddParagraph()
	titleRun2, _ := titlePara2.AddRun()
	titleRun2.SetText("合同编号: {{contract_number}}")
	titleRun2.SetBold(true)

	para1b, _ := templateDoc.AddParagraph()
	run1b, _ := para1b.AddRun()
	run1b.SetText("甲方: {{party_a}}")

	// 查找变量
	foundVars, err := templateDoc.FindVars()
	if err != nil {
		log.Fatalf("查找变量失败: %v", err)
	}
	fmt.Printf("找到的变量 (%d 个):\n", len(foundVars))
	for _, v := range foundVars {
		fmt.Printf("  - %s\n", v)
	}
	fmt.Println()

	fmt.Println("=== 功能说明 ===")
	fmt.Println("  ✓ 使用 {{variable}} 格式定义占位符")
	fmt.Println("  ✓ 通过 ReplaceVars() 批量替换变量")
	fmt.Println("  ✓ 通过 FindVars() 查找文档中的所有变量")
	fmt.Println("  ✓ 支持中文变量值")
	fmt.Println("  ✓ 保留原始格式（粗体、字号等）")
}
