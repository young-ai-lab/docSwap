# PDF 集成示例

此目录包含 docSwap PDF 解析功能的集成示例。

## 示例程序

### pdf_parser_demo.go

完整的 PDF 解析演示程序，展示所有 PDF 解析功能。

**功能：**
- ✅ PDF 文件验证
- ✅ 解析 PDF 文档
- ✅ 提取元数据（标题、作者、创建日期等）
- ✅ 提取文本内容
- ✅ 提取图片（自动保存到文件）
- ✅ 遍历页面
- ✅ 获取页面尺寸和旋转角度

**使用方法：**

```bash
# 编译程序
go build -o pdf_parser_demo pdf_parser_demo.go

# 运行程序
./pdf_parser_demo /path/to/your/file.pdf

# 或直接使用 go run
go run pdf_parser_demo.go /path/to/your/file.pdf
```

**输出示例：**

```
========================================
验证 PDF 文件...
========================================
✓ PDF 文件有效

========================================
解析 PDF 文件...
========================================
✓ 成功解析 PDF 文件

========================================
PDF 元数据
========================================
标题: 示例文档
作者: 张三
主题: PDF 解析测试
关键词: docSwap, PDF, Go
创建程序: docSwap
生成程序: pdfcpu
创建日期: 2025-12-30
修改日期: 2025-12-30
页数: 5
是否加密: false

========================================
页面信息
========================================
总页数: 5

第 1 页尺寸:
  宽度: 595.00 点
  高度: 842.00 点
  旋转角度: 0°

========================================
提取文本内容
========================================
文本预览 (前 500 字符):
这是第一页的文本内容。
docSwap PDF 解析器可以提取文本、图片和元数据...
...(总共 2500 字符)

========================================
提取图片
========================================
找到 3 张图片

图片 1:
  尺寸: 800x600
  格式: jpeg
  MIME 类型: image/jpeg
  所在页码: 1
  数据大小: 45678 字节
  已保存到: ./extracted_image_1.jpeg

...
```

## 创建测试 PDF 文件

如果你没有 PDF 文件用于测试，可以使用以下方法创建：

### 方法 1: 使用在线工具

访问以下网站创建简单的 PDF：
- https://www.ilovepdf.com/pdf_creator
- https://smallpdf.com/pdf-converter

### 方法 2: 使用 LibreOffice

```bash
# 创建一个简单的文本文档
echo "测试文档内容" > test.txt

# 使用 LibreOffice 转换为 PDF
libreoffice --headless --convert-to pdf test.txt
```

### 方法 3: 使用 Python (如果已安装)

```python
from reportlab.pdfgen import canvas
from reportlab.lib.pagesizes import letter

def create_test_pdf(filename):
    c = canvas.Canvas(filename, pagesize=letter)
    c.drawString(100, 750, "Hello, this is a test PDF!")
    c.drawString(100, 730, "Created for docSwap PDF parser testing.")
    c.showPage()
    c.save()

create_test_pdf("test.pdf")
```

## 测试建议

1. **简单文本 PDF** - 测试文本提取功能
2. **包含图片的 PDF** - 测试图片提取功能
3. **多页 PDF** - 测试页面遍历功能
4. **有元数据的 PDF** - 测试元数据提取功能

## 技术细节

### 依赖库

- **pdfcpu** (v0.11.1) - PDF 元数据和结构解析
- **github.com/dslipak/pdf** (v0.0.2) - PDF 文本提取

### 架构

```
domain/pdf.go           # 接口定义
├── PDFDocument         # 文档接口
├── PDFPage             # 页面接口
├── PDFMetadata         # 元数据结构
└── PDFImage            # 图片结构

internal/parser/pdf/
├── parser.go           # 主解析器
└── pdfcpu_parser.go    # pdfcpu + dslipak/pdf 实现
```

### 功能特性

| 功能 | 实现库 | 状态 |
|------|--------|------|
| PDF 验证 | pdfcpu | ✅ |
| 元数据提取 | pdfcpu XRefTable | ✅ |
| 文本提取 | dslipak/pdf | ✅ |
| 图片提取 | pdfcpu ExtractImagesRaw | ✅ |
| 页面尺寸 | dslipak/pdf MediaBox | ✅ |
| 旋转角度 | dslipak/pdf Rotate | ✅ |
| 加密检测 | pdfcpu Encrypt field | ✅ |
| 表格提取 | TODO | ⏳ |

## 故障排除

### 错误: "无效的 PDF 文件格式"

确保文件是有效的 PDF 文件：
- 检查文件扩展名是否为 `.pdf`
- 尝试用 PDF 阅读器打开文件确认其有效

### 错误: "打开 PDF 文件失败"

检查：
- 文件路径是否正确
- 是否有读取权限
- 文件是否存在

### 文本提取为空

某些 PDF 可能是扫描版（图片格式），不包含可提取的文本。这种情况下需要 OCR 功能。

### 图片提取失败

- 确保PDF中包含嵌入的图片
- 检查图片是否已压缩或编码
- 某些矢量图形可能无法提取

## 下一步

- [ ] 实现表格提取功能
- [ ] 添加 OCR 支持（用于扫描版 PDF）
- [ ] 实现 PDF 生成功能
- [ ] 添加 PDF 加密支持

## 相关文档

- [pdfcpu 官方文档](https://github.com/pdfcpu/pdfcpu)
- [dslipak/pdf 文档](https://pkg.go.dev/github.com/dslipak/pdf)
- [docSwap 主文档](../../README.md)
