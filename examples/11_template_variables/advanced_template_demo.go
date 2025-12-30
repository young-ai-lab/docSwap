package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/zhangyang/docSwap/api"
	"github.com/zhangyang/docSwap/domain"
)

func main() {
	fmt.Println("=== 高级模板变量替换示例 ===\n")

	// 1. 创建包含表格的发票模板
	fmt.Println("步骤 1: 创建发票模板...")
	doc, err := api.NewDocumentBuilder().Build()
	if err != nil {
		log.Fatalf("创建文档失败: %v", err)
	}

	// 添加发票标题
	titlePara, _ := doc.AddParagraph()
	titleRun, _ := titlePara.AddRun()
	titleRun.SetText("发  票")
	titleRun.SetBold(true)
	titleRun.SetFontSize(32)
	titlePara.SetAlignment(domain.AlignmentCenter)

	// 添加发票信息
	infoPara, _ := doc.AddParagraph()
	infoRun, _ := infoPara.AddRun()
	infoRun.SetText("发票号码: {{invoice_number}}   日期: {{invoice_date}}")

	doc.AddParagraph()

	// 添加客户信息
	customerPara, _ := doc.AddParagraph()
	customerRun, _ := customerPara.AddRun()
	customerRun.SetText("客户: {{customer_name}}")
	customerRun.SetBold(true)

	customerPara2, _ := doc.AddParagraph()
	customerRun2, _ := customerPara2.AddRun()
	customerRun2.SetText("地址: {{customer_address}}")

	doc.AddParagraph()

	// 添加商品明细表格
	table, _ := doc.AddTable(5, 4)
	table.SetStyle(domain.TableStyleGrid)

	// 表头
	headerRow := table.Row(0)
	headers := []string{"商品名称", "数量", "单价", "小计"}
	for i, text := range headers {
		cell := headerRow.Cell(i)
		para, _ := cell.AddParagraph()
		run, _ := para.AddRun()
		run.SetText(text)
		run.SetBold(true)
		cell.SetBackground(0xD9D9D9)
	}

	// 商品行
	row1 := table.Row(1)
	para1_1, _ := row1.Cell(0).AddParagraph()
	run1_1, _ := para1_1.AddRun()
	run1_1.SetText("{{product_1_name}}")
	para1_2, _ := row1.Cell(1).AddParagraph()
	run1_2, _ := para1_2.AddRun()
	run1_2.SetText("{{product_1_qty}}")
	para1_3, _ := row1.Cell(2).AddParagraph()
	run1_3, _ := para1_3.AddRun()
	run1_3.SetText("¥{{product_1_price}}")
	para1_4, _ := row1.Cell(3).AddParagraph()
	run1_4, _ := para1_4.AddRun()
	run1_4.SetText("¥{{product_1_total}}")

	row2 := table.Row(2)
	para2_1, _ := row2.Cell(0).AddParagraph()
	run2_1, _ := para2_1.AddRun()
	run2_1.SetText("{{product_2_name}}")
	para2_2, _ := row2.Cell(1).AddParagraph()
	run2_2, _ := para2_2.AddRun()
	run2_2.SetText("{{product_2_qty}}")
	para2_3, _ := row2.Cell(2).AddParagraph()
	run2_3, _ := para2_3.AddRun()
	run2_3.SetText("¥{{product_2_price}}")
	para2_4, _ := row2.Cell(3).AddParagraph()
	run2_4, _ := para2_4.AddRun()
	run2_4.SetText("¥{{product_2_total}}")

	row3 := table.Row(3)
	para3_1, _ := row3.Cell(0).AddParagraph()
	run3_1, _ := para3_1.AddRun()
	run3_1.SetText("{{product_3_name}}")
	para3_2, _ := row3.Cell(1).AddParagraph()
	run3_2, _ := para3_2.AddRun()
	run3_2.SetText("{{product_3_qty}}")
	para3_3, _ := row3.Cell(2).AddParagraph()
	run3_3, _ := para3_3.AddRun()
	run3_3.SetText("¥{{product_3_price}}")
	para3_4, _ := row3.Cell(3).AddParagraph()
	run3_4, _ := para3_4.AddRun()
	run3_4.SetText("¥{{product_3_total}}")

	// 总计行
	totalRow := table.Row(4)
	para4, _ := totalRow.Cell(3).AddParagraph()
	run4, _ := para4.AddRun()
	run4.SetText("¥{{total_amount}}")
	run4.SetBold(true)

	doc.AddParagraph()

	// 添加备注
	remarkPara, _ := doc.AddParagraph()
	remarkRun, _ := remarkPara.AddRun()
	remarkRun.SetText("备注: {{remark}}")

	// 2. 定义变量值
	fmt.Println("步骤 2: 定义变量值...")
	vars := map[string]string{
		"invoice_number":     "INV-2024-1201",
		"invoice_date":       "2024年12月30日",
		"customer_name":      "深圳电子科技有限公司",
		"customer_address":   "深圳市南山区科技园",
		"product_1_name":     "笔记本电脑",
		"product_1_qty":      "2",
		"product_1_price":    "5,000.00",
		"product_1_total":    "10,000.00",
		"product_2_name":     "无线鼠标",
		"product_2_qty":      "5",
		"product_2_price":    "150.00",
		"product_2_total":    "750.00",
		"product_3_name":     "键盘",
		"product_3_qty":      "3",
		"product_3_price":    "300.00",
		"product_3_total":    "900.00",
		"total_amount":       "11,650.00",
		"remark":             "感谢您的惠顾！",
	}

	// 3. 使用高级选项替换变量
	fmt.Println("步骤 3: 使用高级选项替换变量...")
	options := &domain.ReplaceOptions{
		PreserveFormat:   true,
		MissingVarAction: domain.MissingVarActionKeep,
		CaseSensitive:    true,
		CustomValidators: []domain.VarValidator{
			// 自定义验证器：检查发票号码格式
			func(varName, varValue string) error {
				if varName == "invoice_number" && !strings.HasPrefix(varValue, "INV-") {
					return fmt.Errorf("发票号码必须以 INV- 开头")
				}
				return nil
			},
			// 自定义验证器：检查金额不为空
			func(varName, varValue string) error {
				if strings.HasSuffix(varName, "_amount") || strings.HasSuffix(varName, "_total") {
					if varValue == "" {
						return fmt.Errorf("金额不能为空")
					}
				}
				return nil
			},
		},
		BeforeReplace: func(varName, varValue string) (string, bool, error) {
			// 替换前回调：记录替换操作
			fmt.Printf("  替换变量: %s = %s\n", varName, varValue)
			return varValue, true, nil
		},
		AfterReplace: func(varName, oldValue, newValue string) error {
			// 替换后回调：验证替换结果
			if newValue != "" && oldValue != newValue {
				// fmt.Printf("  ✓ %s 已替换\n", varName)
			}
			return nil
		},
	}

	err = doc.ReplaceVarsWithOptions(vars, options)
	if err != nil {
		log.Fatalf("变量替换失败: %v", err)
	}
	fmt.Println("✓ 变量替换成功\n")

	// 4. 保存结果
	resultFile := "invoice_result.docx"
	err = doc.Save(resultFile)
	if err != nil {
		log.Fatalf("保存文档失败: %v", err)
	}
	fmt.Printf("✓ 发票已保存: %s\n\n", resultFile)

	// 5. 演示自定义变量格式
	fmt.Println("步骤 4: 演示自定义变量格式...")
	doc2, err := api.NewDocumentBuilder().Build()
	if err != nil {
		log.Fatalf("创建文档失败: %v", err)
	}

	// 使用 ${variable} 格式
	para, _ := doc2.AddParagraph()
	run, _ := para.AddRun()
	run.SetText("用户: ${username}, 邮箱: ${email}")

	// 设置变量格式为 ${}
	doc2.SetVarFormat("${", "}")

	vars2 := map[string]string{
		"username": "zhangsan",
		"email":    "zhangsan@example.com",
	}

	err = doc2.ReplaceVars(vars2)
	if err != nil {
		log.Fatalf("变量替换失败: %v", err)
	}

	err = doc2.Save("custom_format_result.docx")
	if err != nil {
		log.Fatalf("保存文档失败: %v", err)
	}
	fmt.Println("✓ 自定义格式文档已保存: custom_format_result.docx\n")

	fmt.Println("=== 高级功能说明 ===")
	fmt.Println("  ✓ 表格中的变量替换")
	fmt.Println("  ✓ 自定义验证器（验证发票号码、金额等）")
	fmt.Println("  ✓ BeforeReplace/AfterReplace 回调")
	fmt.Println("  ✓ 自定义变量格式（${}）")
	fmt.Println("  ✓ 保留原始文本格式（粗体、背景色等）")
}
