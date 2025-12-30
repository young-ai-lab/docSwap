# docSwap PDF 解析功能使用指南

## 概述

docSwap 现在支持完整的 PDF 解析功能，包括：
- ✅ PDF 文本提取
- ✅ PDF 元数据提取
- ✅ PDF 图片提取
- ✅ 页面信息获取
- ✅ PDF 加密检测

## 快速开始

### 安装依赖

```bash
go get github.com/zhangyang/docSwap
```

依赖库会自动安装：
- `github.com/pdfcpu/pdfcpu` (v0.11.1) - PDF 元数据和结构
- `github.com/dslipak/pdf` (v0.0.2) - PDF 文本提取

### 基本使用

```go
package main

import (
    "fmt"
    "github.com/zhangyang/docSwap/internal/parser/pdf"
)

func main() {
    // 创建 PDF 解析器
    parser := pdf.NewParser()

    // 解析 PDF 文件
    doc, err := parser.Parse("example.pdf")
    if err != nil {
        panic(err)
    }

    // 提取文本
    text, err := doc.ExtractText()
    if err != nil {
        panic(err)
    }
    fmt.Println(text)

    // 获取元数据
    metadata, _ := doc.Metadata()
    fmt.Printf("标题: %s\n", metadata.Title)
    fmt.Printf("作者: %s\n", metadata.Author)

    // 提取图片
    images, _ := doc.ExtractImages()
    for i, img := range images {
        fmt.Printf("图片 %d: %dx%d %s\n", i+1, img.Width, img.Height, img.MimeType)
    }
}
```

## API 参考

### PDFParser 接口

```go
type PDFParser interface {
    // Parse 解析 PDF 文件
    Parse(path string) (PDFDocument, error)

    // ParseFromBytes 从字节数组解析 PDF
    ParseFromBytes(data []byte) (PDFDocument, error)

    // ParseFromReader 从 io.Reader 解析 PDF
    ParseFromReader(reader interface{}) (PDFDocument, error)

    // Validate 验证 PDF 文件
    Validate(path string) error
}
```

### PDFDocument 接口

```go
type PDFDocument interface {
    // ExtractText 提取所有文本
    ExtractText() (string, error)

    // ExtractTextWithOptions 使用选项提取文本
    ExtractTextWithOptions(options *PDFExtractOptions) (string, error)

    // ExtractImages 提取所有图片
    ExtractImages() ([]PDFImage, error)

    // ExtractTables 提取表格（TODO）
    ExtractTables() ([]Table, error)

    // Pages 获取所有页面
    Pages() []PDFPage

    // PageCount 获取页数
    PageCount() int

    // Metadata 获取元数据
    Metadata() (*PDFMetadata, error)
}
```

### PDFPage 接口

```go
type PDFPage interface {
    // PageNumber 获取页码
    PageNumber() int

    // Width 获取页面宽度（点）
    Width() float64

    // Height 获取页面高度（点）
    Height() float64

    // ExtractText 提取页面文本
    ExtractText() (string, error)

    // ExtractImages 提取页面图片
    ExtractImages() ([]PDFImage, error)

    // Text 获取页面文本（缓存）
    Text() string

    // Rotation 获取旋转角度
    Rotation() int
}
```

### PDFMetadata 结构

```go
type PDFMetadata struct {
    Title       string  // 标题
    Author      string  // 作者
    Subject     string  // 主题
    Keywords    string  // 关键词
    Creator     string  // 创建程序
    Producer    string  // PDF 生成程序
    CreationDate string // 创建日期
    ModDate     string  // 修改日期
    PageCount   int     // 页数
    Encrypted   bool    // 是否加密
}
```

### PDFImage 结构

```go
type PDFImage struct {
    Data      []byte  // 图片数据
    Width     int     // 宽度（像素）
    Height    int     // 高度（像素）
    MimeType  string  // MIME 类型
    PageIndex int     // 所在页码
    Format    string  // 图片格式
}
```

## 高级用法

### 文本提取选项

```go
options := &domain.PDFExtractOptions{
    PreserveWhitespace:   true,  // 保留空白字符
    IncludePageNumbers:   true,  // 包含页码
    ExtractAnnotations:   false, // 提取注释
    Concatenate:          true,  // 连接所有页面
}

text, err := doc.ExtractTextWithOptions(options)
```

### 处理加密 PDF

```go
parser := pdf.NewParser()
doc, err := parser.Parse("encrypted.pdf")

metadata, _ := doc.Metadata()
if metadata.Encrypted {
    fmt.Println("PDF 是加密的，需要密码才能提取内容")
}
```

### 逐页处理

```go
pages := doc.Pages()
for i, page := range pages {
    fmt.Printf("第 %d 页:\n", i+1)
    fmt.Printf("  尺寸: %.2f x %.2f 点\n", page.Width(), page.Height())
    fmt.Printf("  旋转角度: %d°\n", page.Rotation())

    // 提取单页文本
    text, _ := page.ExtractText()
    fmt.Printf("  文本: %s\n", text[:100]) // 前 100 字符

    // 提取单页图片
    images, _ := page.ExtractImages()
    fmt.Printf("  图片数: %d\n", len(images))
}
```

### 从内存中读取 PDF

```go
// 从字节数组
data, _ := os.ReadFile("example.pdf")
doc, _ := parser.ParseFromBytes(data)

// 从 io.Reader
file, _ := os.Open("example.pdf")
doc, _ := parser.ParseFromReader(file)
```

### 保存提取的图片

```go
images, _ := doc.ExtractImages()
for i, img := range images {
    filename := fmt.Sprintf("image_%d.%s", i+1, img.Format)
    err := os.WriteFile(filename, img.Data, 0644)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("保存图片: %s\n", filename)
}
```

## 示例程序

完整的示例程序位于 `examples/15_pdf_integration/`：

### pdf_parser_demo.go

完整的 PDF 解析演示程序：

```bash
cd examples/15_pdf_integration
go build -o pdf_parser_demo pdf_parser_demo.go
./pdf_parser_demo your_file.pdf
```

### create_test_pdf.py

生成测试 PDF 文件的 Python 脚本：

```bash
cd examples/15_pdf_integration
pip install reportlab pillow
python3 create_test_pdf.py
```

生成的测试文件：
- `test_simple.pdf` - 简单的文本 PDF
- `test_with_images.pdf` - 包含图片的 PDF
- `test_multipage.pdf` - 多页 PDF
- `test_metadata.pdf` - 包含元数据的 PDF

## 测试

运行测试：

```bash
# 单元测试
go test ./internal/parser/pdf/...

# 集成测试（需要先创建测试 PDF）
cd examples/15_pdf_integration
python3 create_test_pdf.py
cd ../..
go test ./internal/parser/pdf/... -v -run TestPDFParserIntegration

# 性能基准测试
go test ./internal/parser/pdf/... -bench=.
```

## 技术架构

### 依赖库选择

**pdfcpu** (v0.11.1)
- ✅ 强大的 PDF 元数据和结构解析
- ✅ 图片提取功能
- ✅ PDF 验证功能
- ❌ 没有文本提取功能

**dslipak/pdf** (v0.0.2)
- ✅ 优秀的 PDF 文本提取
- ✅ 页面信息获取
- ✅ rsc.io/pdf 的改进版本

### 混合架构

```
┌─────────────────────────────────────┐
│        PDFParser (Parser)           │
│  ┌───────────────────────────────┐  │
│  │  pdfcpu + dslipak/pdf        │  │
│  └───────────────────────────────┘  │
└─────────────────────────────────────┘
                │
        ┌───────┴───────┐
        ▼               ▼
┌──────────────┐  ┌──────────────┐
│  pdfcpu      │  │ dslipak/pdf  │
│              │  │              │
│ • 元数据     │  │ • 文本提取   │
│ • 图片提取   │  │ • 页面信息   │
│ • PDF 验证   │  │              │
└──────────────┘  └──────────────┘
```

### 代码结构

```
domain/
  └── pdf.go                    # PDF 接口定义
      ├── PDFDocument           # 文档接口
      ├── PDFPage               # 页面接口
      ├── PDFMetadata           # 元数据
      └── PDFImage              # 图片结构

internal/parser/pdf/
  ├── parser.go                 # 主解析器
  ├── pdfcpu_parser.go          # pdfcpu 实现
  ├── text_extractor.go         # 文本处理
  ├── table_extractor.go        # 表格提取（TODO）
  ├── parser_test.go            # 单元测试
  └── integration_test.go       # 集成测试

examples/15_pdf_integration/
  ├── pdf_parser_demo.go        # 示例程序
  ├── create_test_pdf.py        # PDF 生成器
  └── README.md                 # 详细文档
```

## 限制和注意事项

### 当前限制

1. **表格提取** - 尚未实现，需要复杂的布局分析
2. **加密 PDF** - 只能检测加密状态，无法解密
3. **扫描版 PDF** - 不支持 OCR，无法提取图片中的文字

### 已知问题

1. 某些复杂的 PDF 布局可能导致文本提取顺序不正确
2. 嵌入字体可能影响文本提取的准确性
3. 某些矢量图形可能无法被识别为图片

### 性能建议

1. 大文件处理：对于大型 PDF，建议分页处理
2. 图片提取：图片数据会占用大量内存，及时保存到文件
3. 并发处理：不同的 PDF 文件可以并发解析

## 故障排除

### 错误：打开 PDF 文件失败

```
错误: open example.pdf: no such file or directory
```

**解决方案：**
- 检查文件路径是否正确
- 使用绝对路径
- 确认文件存在

### 错误：无效的 PDF 文件格式

```
错误: 读取 PDF 文件失败: invalid PDF file
```

**解决方案：**
- 确认文件是有效的 PDF
- 尝试用 PDF 阅读器打开
- 检查文件是否损坏

### 错误：提取文本失败

```
错误: 提取文本失败: ...
```

**解决方案：**
- PDF 可能是扫描版（图片格式），没有可提取的文本
- 尝试其他 PDF 文件测试

### 错误：找不到测试文件

```
没有找到测试 PDF 文件
```

**解决方案：**
```bash
cd examples/15_pdf_integration
python3 create_test_pdf.py
```

## 未来计划

- [ ] PDF 表格提取
- [ ] OCR 支持（扫描版 PDF）
- [ ] PDF 加密解密
- [ ] PDF 注释提取
- [ ] PDF 表单处理
- [ ] PDF 生成功能
- [ ] 性能优化

## 相关资源

- [pdfcpu GitHub](https://github.com/pdfcpu/pdfcpu)
- [dslipak/pdf 文档](https://pkg.go.dev/github.com/dslipak/pdf)
- [PDF 规范](https://www.adobe.com/devnet/pdf/pdf_reference.html)
- [示例代码](../examples/15_pdf_integration/)

## 贡献

欢迎贡献代码！请查看 [CONTRIBUTING.md](../CONTRIBUTING.md)

## 许可证

[Apache License 2.0](../LICENSE)
