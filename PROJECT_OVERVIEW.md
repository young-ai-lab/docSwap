# docSwap 项目概览

> **完整的开源文档处理标准库设计方案**  
> 创建时间：2024年12月

---

## 📚 文档索引

本项目包含完整的架构设计和配套文档，以下是文档导航：

### 核心文档

| 文档 | 说明 | 适合人群 |
|------|------|---------|
| [README.md](README.md) | 项目主页，快速了解项目 | 所有人 |
| [ARCHITECTURE.md](ARCHITECTURE.md) | 完整架构设计文档 | 开发者、架构师 |
| [API.md](API.md) | API 接口文档 | SDK 使用者、开发者 |
| [ROADMAP.md](ROADMAP.md) | 开发路线图 | 贡献者、项目管理者 |

### 使用指南

| 文档 | 说明 | 适合人群 |
|------|------|---------|
| [QUICK_START.md](QUICK_START.md) | 5分钟快速上手指南 | 新用户 |
| [CONTRIBUTING.md](CONTRIBUTING.md) | 贡献者指南 | 开发者、贡献者 |

### 配置文件

| 文件 | 说明 |
|------|------|
| [config.example.yaml](config.example.yaml) | 配置文件示例 |
| [.golangci.yml](.golangci.yml) | 代码检查配置 |
| [Makefile](Makefile) | 构建工具配置 |
| [Dockerfile](Dockerfile) | Docker 镜像配置 |

### GitHub 配置

| 文件 | 说明 |
|------|------|
| [.github/workflows/ci.yml](.github/workflows/ci.yml) | CI 流程 |
| [.github/workflows/release.yml](.github/workflows/release.yml) | 发布流程 |
| [.github/workflows/security.yml](.github/workflows/security.yml) | 安全扫描 |
| [.github/ISSUE_TEMPLATE/bug_report.md](.github/ISSUE_TEMPLATE/bug_report.md) | Bug 报告模板 |
| [.github/ISSUE_TEMPLATE/feature_request.md](.github/ISSUE_TEMPLATE/feature_request.md) | 功能请求模板 |
| [.github/PULL_REQUEST_TEMPLATE.md](.github/PULL_REQUEST_TEMPLATE.md) | PR 模板 |

---

## 🏗️ 项目架构概览

### 分层架构

```
┌─────────────────────────────────────────────────────────┐
│                   应用层 (Applications)                  │
├─────────────────────────────────────────────────────────┤
│  CLI 工具          HTTP 服务          Desktop 应用       │
│  (extensions/     (extensions/       (extensions/        │
│   cli/)           server/)           desktop/)           │
└─────────────────────────────────────────────────────────┘
                           ↓
┌─────────────────────────────────────────────────────────┐
│              SDK 核心层 (docSwap Core SDK)              │
├─────────────────────────────────────────────────────────┤
│  📦 Client 入口                                          │
│  ├─ NewClient() - 创建客户端                            │
│  ├─ Convert() - 简单转换                                │
│  ├─ Builder() - 流式API                                 │
│  └─ RenderToImage() - 长图渲染                          │
└─────────────────────────────────────────────────────────┘
                           ↓
┌─────────────────────────────────────────────────────────┐
│                     转换引擎层                           │
├─────────────────────────────────────────────────────────┤
│  🔄 转换引擎 (pkg/converter/)                           │
│  ├─ Engine - 转换调度                                   │
│  ├─ Converter 接口                                      │
│  ├─ Pipeline - 多步转换                                 │
│  └─ 格式检测                                            │
├─────────────────────────────────────────────────────────┤
│  🎨 渲染引擎 (pkg/renderer/)                            │
│  ├─ LongImageRenderer                                   │
│  ├─ Layout Engine                                       │
│  └─ Canvas Engine                                       │
└─────────────────────────────────────────────────────────┘
                           ↓
┌─────────────────────────────────────────────────────────┐
│                     扩展层                               │
├─────────────────────────────────────────────────────────┤
│  🤖 AI Agent (pkg/agent/)                               │
│  ├─ Translator - 翻译                                   │
│  ├─ OCR - 文字识别                                      │
│  ├─ Summarizer - 摘要                                   │
│  ├─ QA - 问答                                           │
│  └─ 其他 Agent                                          │
├─────────────────────────────────────────────────────────┤
│  🔌 插件系统 (pkg/plugin/)                              │
│  └─ Hooks & 扩展点                                      │
└─────────────────────────────────────────────────────────┘
                           ↓
┌─────────────────────────────────────────────────────────┐
│                   基础设施层                             │
├─────────────────────────────────────────────────────────┤
│  📄 文档模型 (pkg/document/)                            │
│  📝 Markdown (pkg/markdown/)                            │
│  📕 PDF (pkg/pdf/)                                      │
│  🌐 HTML (pkg/html/)                                    │
│  🎨 样式 (pkg/style/)                                   │
└─────────────────────────────────────────────────────────┘
```

---

## 🎯 核心能力

### 1. 文档转换

**支持格式：**
- Word (DOCX)
- PDF
- Markdown
- HTML
- 文本 (TXT)

**转换路径：**
```
Word ←→ Markdown ←→ HTML
  ↓         ↓         ↓
PDF ←─────────────────┘
  ↓
长图 (PNG/JPEG/WebP)
```

### 2. 长图渲染

将文档渲染为精美的长图预览：

**特性：**
- 可配置宽度、DPI、质量
- 多种主题（Paper、Minimal、Dark）
- 支持水印
- 保持文档格式

### 3. AI 增强（可选）

**内置 7 个 Agent：**
1. **结构分析** - 自动识别文档结构
2. **智能翻译** - 多语言翻译，保持格式
3. **OCR识别** - 图像文字识别
4. **内容摘要** - 自动生成摘要
5. **文档美化** - 智能排版优化
6. **智能问答** - 文档内容问答
7. **自动分类** - 文档分类与标签

**隐私保护：**
- 优先本地 AI 模型（Ollama/LLaMA.cpp）
- 敏感文档强制本地处理
- 完全离线可用

---

## 📂 目录结构

```
docSwap/
├── pkg/                        # SDK 核心包
│   ├── client/                 # Client 入口
│   ├── converter/              # 转换引擎
│   │   ├── engine.go           # 引擎核心
│   │   ├── pipeline.go         # 管道转换
│   │   └── converters/         # 各类转换器
│   │       ├── word2md/        # Word → Markdown
│   │       ├── md2word/        # Markdown → Word
│   │       ├── word2pdf/       # Word → PDF
│   │       └── ...
│   ├── renderer/               # 渲染引擎
│   │   ├── long_image.go       # 长图渲染
│   │   ├── layout.go           # 布局引擎
│   │   └── canvas.go           # 画布引擎
│   ├── agent/                  # AI Agent
│   │   ├── agent.go            # Agent 接口
│   │   ├── translator/         # 翻译
│   │   ├── ocr/                # OCR
│   │   └── ...
│   ├── plugin/                 # 插件系统
│   ├── document/               # 文档模型（现有）
│   ├── markdown/               # Markdown（现有）
│   ├── pdf/                    # PDF 处理
│   ├── html/                   # HTML 处理
│   └── style/                  # 样式（现有）
│
├── extensions/                 # 扩展应用
│   ├── cli/                    # 命令行工具
│   └── server/                 # HTTP 服务
│
├── examples/                   # 示例代码
│   ├── basic/                  # 基础示例
│   ├── ai_enhanced/            # AI 增强示例
│   ├── long_image/             # 长图渲染示例
│   └── ...
│
├── test/                       # 测试
│   ├── integration/            # 集成测试
│   └── ...
│
├── docs/                       # 文档
│   ├── user-guide/             # 用户指南
│   └── developer-guide/        # 开发者指南
│
├── .github/                    # GitHub 配置
│   ├── workflows/              # CI/CD
│   └── ISSUE_TEMPLATE/         # Issue 模板
│
├── ARCHITECTURE.md             # 架构文档 ⭐
├── README.md                   # 项目主页
├── API.md                      # API 文档
├── ROADMAP.md                  # 路线图
├── QUICK_START.md              # 快速开始
├── CONTRIBUTING.md             # 贡献指南
├── config.example.yaml         # 配置示例
├── Makefile                    # 构建工具
├── Dockerfile                  # Docker 配置
├── .golangci.yml               # Linter 配置
└── go.mod                      # Go 模块
```

---

## 🚀 开发路线

### Phase 1: 核心 SDK (3个月)
- ✅ 架构设计（已完成）
- ⏳ 转换引擎实现
- ⏳ 长图渲染引擎
- ⏳ 基础格式支持

### Phase 2: AI 增强 (3个月)
- ⏳ 本地 AI 模型集成
- ⏳ 内置 7 个 Agent
- ⏳ 隐私保护机制

### Phase 3: 生态建设 (6个月)
- ⏳ 插件系统
- ⏳ 社区运营
- ⏳ 企业功能

详见 [ROADMAP.md](ROADMAP.md)

---

## 🎨 核心设计理念

### 1. SDK-First（SDK 优先）
- 库优先，应用是扩展
- 清晰的 API 设计
- 完善的文档

### 2. Privacy by Design（隐私优先）
- 本地 AI 模型优先
- 敏感文档本地处理
- 数据不出境

### 3. Extensibility（高扩展性）
- 插件系统
- 扩展点设计
- Hooks 机制

### 4. Performance（高性能）
- 流式处理
- 并发优化
- 内存高效

### 5. Quality（高质量）
- 测试覆盖率 > 80%
- 代码规范
- 持续集成

---

## 💡 使用场景

### 1. 文档转换工具
```go
client.Convert("document.docx", "document.pdf")
```

### 2. 文档预览服务
```go
client.RenderToImage("document.docx", "preview.png")
```

### 3. 智能翻译工具
```go
client.Builder().
    From("chinese.docx").
    To("english.docx").
    WithAgent("translator", opts).
    Convert()
```

### 4. 知识库系统
```go
qa := agent.NewQAAgent()
qa.IndexDocument(doc)
answer, _ := qa.AskQuestion("问题")
```

---

## 🔧 技术栈

### 核心技术
- **语言**: Go 1.22+
- **现有基础**: WordZero（Word 处理能力）
- **PDF**: gofpdf / unipdf
- **Markdown**: goldmark
- **HTML**: golang.org/x/net/html

### AI 技术
- **本地模型**: Ollama, LLaMA.cpp, LocalAI
- **云端 API**: OpenAI, Claude, Gemini（可选）

### 开发工具
- **代码检查**: golangci-lint
- **测试**: Go testing
- **CI/CD**: GitHub Actions
- **容器**: Docker

---

## 📊 项目状态

- **当前阶段**: Phase 0 - 架构设计 ✅
- **下一步**: Phase 1 - 核心 SDK 实现
- **目标版本**: v1.0.0
- **预计时间**: 6-12 个月

---

## 🤝 如何参与

### 开发者
1. 阅读 [CONTRIBUTING.md](CONTRIBUTING.md)
2. 查看 [Issues](https://github.com/ZeroHawkeye/docSwap/issues)
3. 提交 Pull Request

### 用户
1. Star ⭐ 本项目
2. 提交 [Bug 报告](https://github.com/ZeroHawkeye/docSwap/issues/new?template=bug_report.md)
3. 提出 [功能建议](https://github.com/ZeroHawkeye/docSwap/issues/new?template=feature_request.md)

---

## 📄 许可证

本项目采用 [MIT 许可证](LICENSE)。

---

## 📞 联系方式

- **GitHub**: [ZeroHawkeye/docSwap](https://github.com/ZeroHawkeye/docSwap)
- **Issues**: [提交问题](https://github.com/ZeroHawkeye/docSwap/issues)
- **Discussions**: [参与讨论](https://github.com/ZeroHawkeye/docSwap/discussions)

---

**Made with ❤️ by the docSwap Team**

---

## 附录：文档创建清单

本次创建的所有文档和配置文件：

### ✅ 核心文档
- [x] ARCHITECTURE.md - 架构设计（1074 行）
- [x] README.md - 项目主页（中英双语）
- [x] API.md - API 文档（完整接口说明）
- [x] ROADMAP.md - 开发路线图（详细计划）
- [x] QUICK_START.md - 快速开始指南
- [x] CONTRIBUTING.md - 贡献者指南
- [x] PROJECT_OVERVIEW.md - 项目概览（本文档）

### ✅ 配置文件
- [x] config.example.yaml - 配置文件示例
- [x] .golangci.yml - 代码检查配置
- [x] Makefile - 构建工具
- [x] Dockerfile - Docker 镜像配置
- [x] .dockerignore - Docker 忽略文件
- [x] .gitignore - Git 忽略文件

### ✅ GitHub 配置
- [x] .github/workflows/ci.yml - CI 流程
- [x] .github/workflows/release.yml - 发布流程
- [x] .github/workflows/security.yml - 安全扫描
- [x] .github/ISSUE_TEMPLATE/bug_report.md - Bug 报告模板
- [x] .github/ISSUE_TEMPLATE/feature_request.md - 功能请求模板
- [x] .github/PULL_REQUEST_TEMPLATE.md - PR 模板

**总计：20 个文件**

---

**文档版本**: 1.0.0  
**最后更新**: 2024年12月21日  
**维护者**: docSwap Team

