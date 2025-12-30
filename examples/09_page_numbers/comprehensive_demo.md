docSwap - Go 文档处理库



完整的功能展示



docSwap 是一个功能强大的 Go 文档处理库，支持多种格式的文档创建和转换。

核心特性：

✓ Word 文档 (.docx) 创建和读取

✓ Markdown (.md) 导入导出

✓ HTML (.html) 双向转换

✓ 表格支持（包括单元格合并）

✓ 模板变量替换

✓ 丰富的文本样式

✓ 图片插入

✓ 页眉页脚和页码





使用示例：



// 创建文档
doc, _ := api.NewDocumentBuilder().Build()

// 添加段落
para, _ := doc.AddParagraph()
run, _ := para.AddRun()
run.SetText("Hello, World!")

// 保存文档
doc.Save("output.docx")