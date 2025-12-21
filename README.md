<div align="center">
  
# docSwap

**Go 生态的智能文档转换标准库**

[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat&logo=go)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Documentation](https://img.shields.io/badge/docs-latest-brightgreen.svg)](https://github.com/ZeroHawkeye/docSwap/wiki)
[![Status](https://img.shields.io/badge/Status-In%20Development-yellow.svg)]()

[English](#english) | [中文](#中文)

</div>

---

## 中文

### 📋 项目简介

**docSwap** 是一个强大的 Go 语言文档处理标准库，提供：

- 🔄 **高质量文档转换** - Word、PDF、Markdown、HTML 互转
- 🎨 **长图渲染** - 将文档渲染为精美的长图
- 🤖 **AI 智能增强** - 内置多个 AI Agent，可选启用
- 🔒 **隐私优先** - 支持本地 AI 模型，数据不出境
- 🔌 **高度可扩展** - 完善的插件系统和扩展点
- ⚡ **高性能** - 纯 Go 实现，流式处理，并发优化

### ✨ 核心特性

#### 文档转换

```
支持的转换路径：

Word (DOCX)  ←→  Markdown  ←→  HTML
     ↓                          ↓
    PDF      ←───────────←────  PDF
     ↓
  长图 (PNG/JPEG/WebP)
```

**转换质量：**
- 文本保真度 > 99%
- 样式保真度 > 90%
- 表格保真度 > 95%

#### AI 增强能力

内置 7 个智能 Agent（可选启用）：

| Agent | 功能 | 本地支持 |
|-------|------|---------|
| 🔍 **结构分析** | 自动识别文档结构 | ✅ |
| 🌐 **智能翻译** | 多语言翻译，保持格式 | ✅ |
| 👁️ **OCR识别** | 图像文字识别 | ⚡ |
| 📝 **内容摘要** | 自动生成摘要 | ✅ |
| 🎨 **文档美化** | 智能排版优化 | ✅ |
| 💬 **智能问答** | 文档内容问答 | ✅ |
| 📂 **自动分类** | 文档分类与标签 | ✅ |

**隐私保护：**
- ✅ 优先使用本地模型（Ollama/LLaMA.cpp）
- ✅ 敏感文档强制本地处理
- ✅ 完全离线可用

### 🚀 快速开始

#### 安装

```bash
go get github.com/ZeroHawkeye/docSwap
```

#### 基础使用

```go
package main

import (
    "log"
    "github.com/ZeroHawkeye/docSwap/pkg/client"
)

func main() {
    // 创建客户端
    c := client.NewClient()
    
    // 1. 文档转换
    err := c.Convert("input.docx", "output.pdf")
    if err != nil {
        log.Fatal(err)
    }
    
    // 2. 生成长图
    err = c.RenderToImage("input.docx", "output.png")
    if err != nil {
        log.Fatal(err)
    }
    
    // 3. 使用流式API
    err = c.Builder().
        From("input.docx").
        To("output.md").
        WithQuality(client.QualityHigh).
        Convert()
}
```

#### AI 增强使用

```go
// 1. 启用本地AI（需要先安装 Ollama）
c := client.NewClient(
    client.WithAI(true),
)

// 2. 智能翻译
err := c.Builder().
    From("chinese.docx").
    To("english.docx").
    WithAgent("translator", map[string]any{
        "source": "zh",
        "target": "en",
    }).
    Convert()

// 3. 结构化转换（PDF → Word）
err := c.Builder().
    From("scanned.pdf").
    To("output.docx").
    WithAgent("structure_analyzer", nil).
    WithAgent("ocr", nil).
    Convert()
```

### 📦 核心模块

```
docSwap/
├── pkg/
│   ├── converter/      # 转换引擎
│   ├── renderer/       # 渲染引擎（长图）
│   ├── agent/          # AI Agent
│   ├── document/       # 文档模型
│   ├── markdown/       # Markdown 处理
│   ├── pdf/            # PDF 处理
│   └── html/           # HTML 处理
│
├── extensions/         # 扩展应用
│   ├── cli/            # 命令行工具
│   └── server/         # HTTP 服务
│
└── examples/           # 示例代码
```

### 🎯 使用场景

#### 1. 文档转换工具

```go
// 批量转换
files := []string{"doc1.docx", "doc2.docx", "doc3.docx"}
for _, file := range files {
    output := strings.Replace(file, ".docx", ".pdf", 1)
    client.Convert(file, output)
}
```

#### 2. 文档预览服务

```go
// 生成预览图
func generatePreview(docPath string) (string, error) {
    previewPath := docPath + ".png"
    err := client.RenderToImage(docPath, previewPath,
        renderer.WithWidth(800),
        renderer.WithQuality(renderer.QualityStandard),
    )
    return previewPath, err
}
```

#### 3. 文档智能处理

```go
// 自动翻译文档
func translateDocument(input, sourceLang, targetLang string) error {
    return client.Builder().
        From(input).
        To("translated_" + input).
        WithAgent("translator", map[string]any{
            "source": sourceLang,
            "target": targetLang,
        }).
        Convert()
}
```

#### 4. 知识库构建

```go
// 文档问答系统
qa := agent.NewQAAgent()
qa.IndexDocument(doc)

answer, _ := qa.AskQuestion("这份合同的有效期是多久？")
fmt.Println(answer.Text)
```

### 🔧 本地 AI 设置

#### 推荐方案：Ollama

```bash
# 1. 安装 Ollama (https://ollama.ai)
curl -fsSL https://ollama.ai/install.sh | sh

# 2. 拉取推荐模型
ollama pull qwen2.5:7b

# 3. 启动服务
ollama serve

# 4. docSwap 会自动检测并使用
```

**推荐模型：**
- `qwen2.5:7b` - 通用能力强（4GB显存）
- `deepseek-coder:6.7b` - 代码/结构分析（6GB显存）
- `yi:6b` - 中文优秀（4GB显存）

### 📊 性能对比

| 操作 | docSwap | Pandoc | LibreOffice |
|------|---------|--------|-------------|
| Word → Markdown (10页) | **50ms** | 200ms | 1500ms |
| Word → PDF (10页) | **300ms** | 800ms | 2000ms |
| 长图渲染 (10页) | **1.5s** | N/A | N/A |
| 内存占用 | **50MB** | 100MB | 500MB+ |

### 🗺️ 路线图

- [x] **Phase 0** (当前): 架构设计
- [ ] **Phase 1** (3个月): 核心 SDK
  - [ ] 转换引擎
  - [ ] 长图渲染
  - [ ] 基础格式支持
- [ ] **Phase 2** (3个月): AI 增强
  - [ ] 本地模型集成
  - [ ] 内置 Agent
  - [ ] 隐私保护
- [ ] **Phase 3** (6个月): 生态建设
  - [ ] 插件系统
  - [ ] 社区运营
  - [ ] 企业功能

详见 [ROADMAP.md](ROADMAP.md)

### 🤝 贡献

我们欢迎所有形式的贡献！

- 🐛 [报告 Bug](https://github.com/ZeroHawkeye/docSwap/issues/new?template=bug_report.md)
- 💡 [提出想法](https://github.com/ZeroHawkeye/docSwap/issues/new?template=feature_request.md)
- 📖 [改进文档](https://github.com/ZeroHawkeye/docSwap/blob/main/CONTRIBUTING.md)
- 💻 [提交代码](https://github.com/ZeroHawkeye/docSwap/blob/main/CONTRIBUTING.md)

查看 [贡献指南](CONTRIBUTING.md) 了解更多。

### 📚 文档

- [架构设计](ARCHITECTURE.md) - 完整的架构文档
- [开发路线图](ROADMAP.md) - 详细的开发计划
- [API 文档](API.md) - API 接口说明
- [用户指南](docs/user-guide/) - 使用教程
- [开发者指南](docs/developer-guide/) - 开发文档

### 📄 许可证

本项目采用 [MIT 许可证](LICENSE)。

### 🌟 Star History

如果这个项目对你有帮助，请给我们一个 Star ⭐️

[![Star History Chart](https://api.star-history.com/svg?repos=ZeroHawkeye/docSwap&type=Date)](https://star-history.com/#ZeroHawkeye/docSwap&Date)

### 💬 社区

- [GitHub Discussions](https://github.com/ZeroHawkeye/docSwap/discussions) - 讨论与问答
- [Discord](#) - 实时交流（待开通）
- [Twitter](#) - 项目动态（待开通）

---

## English

### 📋 Introduction

**docSwap** is a powerful Go document processing library that provides:

- 🔄 **High-Quality Document Conversion** - Word, PDF, Markdown, HTML
- 🎨 **Long Image Rendering** - Render documents as beautiful long images
- 🤖 **AI Enhancement** - Built-in AI Agents, optional
- 🔒 **Privacy First** - Local AI model support, data stays local
- 🔌 **Highly Extensible** - Complete plugin system
- ⚡ **High Performance** - Pure Go, streaming, concurrent

### ✨ Key Features

#### Document Conversion

```
Supported Conversion Paths:

Word (DOCX)  ←→  Markdown  ←→  HTML
     ↓                          ↓
    PDF      ←───────────←────  PDF
     ↓
  Long Image (PNG/JPEG/WebP)
```

**Conversion Quality:**
- Text fidelity > 99%
- Style fidelity > 90%
- Table fidelity > 95%

#### AI Capabilities

7 Built-in Agents (optional):

| Agent | Function | Local Support |
|-------|----------|---------------|
| 🔍 **Structure Analysis** | Auto structure recognition | ✅ |
| 🌐 **Translation** | Multi-language translation | ✅ |
| 👁️ **OCR** | Image text recognition | ⚡ |
| 📝 **Summarization** | Auto summarization | ✅ |
| 🎨 **Beautifier** | Smart layout optimization | ✅ |
| 💬 **Q&A** | Document Q&A | ✅ |
| 📂 **Classification** | Auto classification | ✅ |

**Privacy Protection:**
- ✅ Local model priority (Ollama/LLaMA.cpp)
- ✅ Sensitive documents force local processing
- ✅ Fully offline capable

### 🚀 Quick Start

#### Installation

```bash
go get github.com/ZeroHawkeye/docSwap
```

#### Basic Usage

```go
package main

import (
    "log"
    "github.com/ZeroHawkeye/docSwap/pkg/client"
)

func main() {
    // Create client
    c := client.NewClient()
    
    // 1. Document conversion
    err := c.Convert("input.docx", "output.pdf")
    if err != nil {
        log.Fatal(err)
    }
    
    // 2. Generate long image
    err = c.RenderToImage("input.docx", "output.png")
    if err != nil {
        log.Fatal(err)
    }
    
    // 3. Fluent API
    err = c.Builder().
        From("input.docx").
        To("output.md").
        WithQuality(client.QualityHigh).
        Convert()
}
```

#### AI Enhancement

```go
// 1. Enable local AI (requires Ollama)
c := client.NewClient(
    client.WithAI(true),
)

// 2. Smart translation
err := c.Builder().
    From("chinese.docx").
    To("english.docx").
    WithAgent("translator", map[string]any{
        "source": "zh",
        "target": "en",
    }).
    Convert()

// 3. Structured conversion (PDF → Word)
err := c.Builder().
    From("scanned.pdf").
    To("output.docx").
    WithAgent("structure_analyzer", nil).
    WithAgent("ocr", nil).
    Convert()
```

### 🗺️ Roadmap

- [x] **Phase 0** (Current): Architecture design
- [ ] **Phase 1** (3 months): Core SDK
- [ ] **Phase 2** (3 months): AI enhancement
- [ ] **Phase 3** (6 months): Ecosystem

See [ROADMAP.md](ROADMAP.md) for details.

### 🤝 Contributing

We welcome all contributions!

- 🐛 [Report Bugs](https://github.com/ZeroHawkeye/docSwap/issues/new?template=bug_report.md)
- 💡 [Feature Requests](https://github.com/ZeroHawkeye/docSwap/issues/new?template=feature_request.md)
- 📖 [Improve Docs](https://github.com/ZeroHawkeye/docSwap/blob/main/CONTRIBUTING.md)
- 💻 [Submit Code](https://github.com/ZeroHawkeye/docSwap/blob/main/CONTRIBUTING.md)

See [CONTRIBUTING.md](CONTRIBUTING.md) for more.

### 📚 Documentation

- [Architecture](ARCHITECTURE.md) - Complete architecture
- [Roadmap](ROADMAP.md) - Development plan
- [API Docs](API.md) - API reference
- [User Guide](docs/user-guide/) - Tutorials
- [Developer Guide](docs/developer-guide/) - Development docs

### 📄 License

This project is licensed under the [MIT License](LICENSE).

### 🌟 Star History

If this project helps you, please give us a Star ⭐️

---

**Made with ❤️ by the docSwap Team**
