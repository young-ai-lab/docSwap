# docSwap CLI 工具使用说明

## 安装

```bash
go build -o docswap cmd/docswap/main.go
```

## 使用方法

### 1. 查看帮助

```bash
./docswap --help
./docswap convert --help
./docswap info --help
```

### 2. 转换文档

```bash
# Word 转 Markdown
./docswap convert document.docx document.md

# Word 转 HTML
./docswap convert document.docx document.html

# 显示详细信息
./docswap convert document.docx document.md --verbose
```

### 3. 查询文档信息

```bash
# 文本格式
./docswap info document.docx

# JSON 格式
./docswap info document.docx --json
```

### 4. 查看版本

```bash
./docswap version
```

## 支持的格式

| 格式 | 扩展名 | 读取 | 写入 |
|------|--------|------|------|
| Word | .docx | ✓ | ✓ |
| Markdown | .md | ✓ | ✓ |
| HTML | .html | ✓ | ✓ |

## 示例

### 创建一个测试文档

```bash
# 使用 Go 代码创建示例文档
go run examples/01_basic/creation_demo.go
```

### 转换文档

```bash
# 转换为 Markdown
./docswap output.docx output.md

# 转换为 HTML
./docswap output.docx output.html --verbose
```

### 查看文档信息

```bash
./docswap info output.docx
```

## 开发状态

当前版本正在积极开发中。部分功能可能尚未完全实现。

已实现：
- ✓ 基本命令框架
- ✓ 帮助文档
- ✓ 文档信息查询

开发中：
- ⏳ 文档格式转换
- ⏳ 批量转换
- ⏳ 模板变量替换

计划中：
- 📋 PDF 支持
- 📋 性能优化
- 📋 更多格式支持
