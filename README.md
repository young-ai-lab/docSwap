# docSwap

> Go 生态最优秀的文档处理标准库

[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat&logo=go)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Build Status](https://github.com/zhangyang/docSwap/actions/workflows/test.yml/badge.svg)](https://github.com/zhangyang/docSwap/actions/workflows/test.yml)

**docSwap** 是一个功能强大的 Go 语言文档处理库，提供高质量的文档创建、转换和渲染能力。采用 Clean Architecture 设计，完全遵循 Go 语言最佳实践。

## ✨ 特性

### 核心功能
- ✅ **Word 文档** - 完整的 DOCX 创建、读取和修改
- ✅ **Markdown 支持** - 双向转换，保留格式
- ✅ **HTML 支持** - 标准的 HTML5 导入导出
- ✅ **表格处理** - 创建表格、合并单元格、样式设置
- ✅ **模板系统** - 变量替换，支持条件验证
- ✅ **文本样式** - 字体、颜色、对齐等丰富样式
- ✅ **CLI 工具** - 命令行界面，开箱即用

### 设计亮点
- 🏗️ **Clean Architecture** - 清晰的分层设计
- 🎯 **接口导向** - 面向接口编程，易于测试和扩展
- 🧵 **并发安全** - 使用 sync.RWMutex 保护共享状态
- 📦 **零依赖** - 最小化外部依赖，易于集成
- 🚀 **高性能** - 流式处理，内存高效

## 🚀 快速开始

### 安装

```bash
go get github.com/zhangyang/docSwap
```

### 基础使用

```go
package main

import (
    "fmt"
    "log"

    "github.com/zhangyang/docSwap/api"
    "github.com/zhangyang/docSwap/domain"
)

func main() {
    // 创建文档
    doc, err := api.NewDocumentBuilder().
        WithTitle("我的文档").
        WithAuthor("作者名").
        Build()
    if err != nil {
        log.Fatal(err)
    }

    // 添加标题
    titlePara, _ := doc.AddParagraph()
    titleRun, _ := titlePara.AddRun()
    titleRun.SetText("欢迎使用 docSwap")
    titleRun.SetBold(true)
    titleRun.SetFontSize(32)

    // 添加段落
    para, _ := doc.AddParagraph()
    run, _ := para.AddRun()
    run.SetText("这是一个功能强大的文档处理库")

    // 保存为 Word
    err = doc.Save("output.docx")
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println("文档创建成功！")
}
```

## 📖 详细文档

### 创建 Word 文档

```go
// 创建文档
doc, _ := api.NewDocumentBuilder().Build()

// 添加段落
para, _ := doc.AddParagraph()
run, _ := para.AddRun()
run.SetText("Hello, World!")
run.SetBold(true)
run.SetColor(0xFF0000) // 红色

// 添加表格
table, _ := doc.AddTable(3, 3) // 3行3列
table.SetStyle(domain.TableStyleGrid)

// 设置单元格内容
cell := table.Row(0).Cell(0)
cellPara, _ := cell.AddParagraph()
cellRun, _ := cellPara.AddRun()
cellRun.SetText("标题")

doc.Save("table.docx")
```

### 单元格合并

```go
table, _ := doc.AddTable(2, 3)

// 水平合并
row := table.Row(0)
cell1 := row.Cell(0)
cell2 := row.Cell(1)
cell1.MergeWith(cell2)

para, _ := cell1.AddParagraph()
run, _ := para.AddRun()
run.SetText("合并的单元格")
```

### 模板变量替换

```go
// 创建带变量的模板
doc, _ := api.NewDocumentBuilder().Build()
para, _ := doc.AddParagraph()
run, _ := para.AddRun()
run.SetText("姓名: {{name}}, 日期: {{date}}")

// 替换变量
vars := map[string]string{
    "name": "张三",
    "date": "2024-12-30",
}
doc.ReplaceVars(vars)

doc.Save("contract.docx")
```

### 格式转换

```go
// Word → HTML
doc, _ := api.NewDocumentBuilder().Build()
// ... 添加内容 ...

html, _ := doc.ToHTML()
fmt.Println(html)

// Word → Markdown
doc.Save("output.md")
```

### 使用 CLI 工具

```bash
# 构建 CLI
go build -o docswap github.com/zhangyang/docSwap/cmd/docswap

# 查看文档信息
./docswap info document.docx

# 查看版本
./docswap version
```

## 🎯 示例代码

项目包含丰富的示例代码：

| 示例 | 说明 | 路径 |
|------|------|------|
| 基础示例 | 文档创建、段落、样式 | `examples/01_basic/` |
| 样式示例 | 字体、颜色、对齐 | `examples/02_styles/` |
| 表格示例 | 表格创建、样式 | `examples/03_tables/` |
| 图片示例 | 图片插入、调整 | `examples/04_images/` |
| 页码示例 | 页眉页脚、页码 | `examples/09_page_numbers/` |
| 合并示例 | 单元格合并 | `examples/10_cell_merge/` |
| 模板示例 | 变量替换 | `examples/11_template_variables/` |
| HTML 示例 | HTML 转换 | `examples/12_html_conversion/` |
| 综合示例 | 所有功能展示 | `examples/14_comprehensive/` |

运行示例：
```bash
cd examples/01_basic
go run creation_demo.go
```

## 🏗️ 架构设计

docSwap 采用 [Clean Architecture](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html) 设计：

```
docSwap/
├── domain/          # 接口层（对外 API）
│   ├── document.go
│   ├── paragraph.go
│   ├── table.go
│   └── ...
├── internal/        # 实现层（隐藏细节）
│   ├── core/        # 核心领域模型
│   ├── writer/      # Word 写入
│   ├── reader/      # Word 读取
│   └── parser/      # 文档解析
└── api/             # 对外公开 API
    └── builder.go   # Builder 模式
```

### 分层说明

- **domain** - 定义所有接口，对外公开 API
- **internal/core** - 实现领域模型和业务逻辑
- **internal/writer** - Word 文档写入
- **internal/reader** - Word 文档读取
- **internal/parser** - 文档解析
- **internal/renderer** - 格式渲染（Markdown、HTML）
- **api** - 对外公开的高级 API

## 📊 项目进度

### ✅ 已完成功能

#### Phase 1: MVP
- ✅ 核心接口定义
- ✅ Word 文档读写
- ✅ Markdown 支持
- ✅ Builder API

#### Phase 2: 核心功能
- ✅ 完整的 Word 支持（95%+）
- ✅ HTML 导入导出
- ✅ 表格高级功能（合并单元格）
- ✅ 模板变量替换
- ✅ 页眉页脚
- ✅ 页码和分页符

#### Phase 3: 工具和生态
- ✅ CLI 工具框架
- ✅ 完整示例代码
- ✅ 文档和指南

### 🚧 开发中

- PDF 基础支持
- 性能优化和测试
- 更多格式支持

## 🧪 测试

```bash
# 运行所有测试
go test ./...

# 运行测试并显示覆盖率
go test -cover ./...

# 运行指定包的测试
go test ./internal/core/...
```

## 🤝 贡献

欢迎贡献代码！请查看 [CONTRIBUTING.md](CONTRIBUTING.md) 了解详情。

### 开发流程

1. Fork 本仓库
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 创建 Pull Request

## 📄 许可证

本项目采用 MIT 许可证 - 详见 [LICENSE](LICENSE) 文件

## 🙏 致谢

感谢所有为本项目做出贡献的开发者！

## 📞 联系方式

- GitHub Issues: [提交问题](https://github.com/zhangyang/docSwap/issues)
- Email: 技术支持（待定）

---

**让文档处理变得简单优雅！** 🚀
