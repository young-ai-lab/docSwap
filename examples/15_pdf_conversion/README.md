# PDF 转换示例

本目录包含 PDF 文档处理的各种示例代码。

## 示例列表

| 示例文件 | 说明 | 功能 |
|---------|------|------|
| `pdf_text_extraction_demo.go` | 文本提取 | 从 PDF 中提取文本内容 |
| `pdf_to_word_demo.go` | PDF 转 Word | 将 PDF 转换为 Word 文档 |
| `word_to_pdf_demo.go` | Word 转 PDF | 将 Word 文档转换为 PDF |

## 运行示例

```bash
# 进入示例目录
cd examples/15_pdf_conversion

# 运行文本提取示例
go run pdf_text_extraction_demo.go

# 运行 PDF 转 Word 示例
go run pdf_to_word_demo.go

# 运行 Word 转 PDF 示例
go run word_to_pdf_demo.go
```

## 注意事项

⚠️ **重要提示**：

1. **PDF 库依赖**：当前 PDF 功能为框架实现，需要集成实际的 PDF 库（如 pdfcpu 或 unipdf）
2. **功能状态**：
   - ✅ 接口定义完成
   - ✅ 解析器框架实现
   - ⏳ 需要集成底层 PDF 库
   - ⏳ 需要完善复杂 PDF 解析逻辑

3. **下一步**：
   - 集成 pdfcpu 或 unipdf 库
   - 实现真正的 PDF 解析和渲染
   - 添加更多测试用例

## PDF 功能路线图

- [x] domain/pdf.go 接口定义
- [x] internal/parser/pdf/ 解析器框架
- [x] internal/renderer/pdf/ 渲染器框架
- [ ] 集成 pdfcpu/unipdf 库
- [ ] 实现文本提取
- [ ] 实现表格提取
- [ ] 实现图片提取
- [ ] 实现 PDF 生成
- [ ] 完善测试用例
