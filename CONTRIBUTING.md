# 贡献指南

感谢你考虑为 docSwap 做出贡献！我们欢迎所有形式的贡献，无论是报告问题、改进文档、提交代码还是分享想法。

---

## 📋 目录

- [行为准则](#行为准则)
- [如何贡献](#如何贡献)
- [开发环境设置](#开发环境设置)
- [提交代码](#提交代码)
- [代码规范](#代码规范)
- [测试要求](#测试要求)
- [文档贡献](#文档贡献)
- [贡献者福利](#贡献者福利)

---

## 行为准则

### 我们的承诺

为了营造一个开放和友好的环境，我们承诺：

- 使用友好和包容的语言
- 尊重不同的观点和经历
- 优雅地接受建设性批评
- 关注对社区最有利的事情
- 对其他社区成员表示同理心

### 不可接受的行为

- 骚扰、侮辱或贬损性言论
- 发布他人的私人信息
- 其他不道德或不专业的行为

---

## 如何贡献

### 🐛 报告问题

发现 Bug？请：

1. **搜索已有 Issue** - 可能已经有人报告了
2. **创建新 Issue** - 使用我们的 Issue 模板
3. **提供详细信息**：
   - 问题描述
   - 复现步骤
   - 预期行为
   - 实际行为
   - 环境信息（OS、Go版本等）
   - 相关日志/截图

**Issue 模板：**

```markdown
### 问题描述
[简要描述问题]

### 复现步骤
1. ...
2. ...
3. ...

### 预期行为
[描述你期望发生什么]

### 实际行为
[描述实际发生了什么]

### 环境信息
- OS: [e.g. macOS 14.0]
- Go版本: [e.g. 1.22]
- docSwap版本: [e.g. v0.5.0]

### 相关日志
```
[日志内容]
```
```

---

### 💡 提出新功能

有好想法？我们很期待！

1. **检查路线图** - 看是否已在计划中
2. **创建 Feature Request** - 使用我们的模板
3. **讨论可行性** - 在 GitHub Discussions 中讨论
4. **等待反馈** - 维护者会评估优先级

**Feature Request 模板：**

```markdown
### 功能描述
[清晰描述你想要的功能]

### 使用场景
[为什么需要这个功能？解决什么问题？]

### 建议方案
[如果有，描述你的实现想法]

### 替代方案
[考虑过其他方案吗？]

### 优先级
- [ ] 必需
- [ ] 重要
- [ ] 可选

### 愿意贡献
- [ ] 是，我愿意实现这个功能
- [ ] 需要帮助
- [ ] 仅提议
```

---

### 📖 改进文档

文档和代码一样重要！

**文档类型：**
- API 文档
- 使用指南
- 教程示例
- 最佳实践
- 翻译（中英文）

**如何贡献文档：**
1. Fork 仓库
2. 在 `docs/` 目录下编辑
3. 本地预览
4. 提交 PR

---

### 💻 提交代码

最激动人心的贡献方式！

**适合新手的任务：**
- 标记为 `good first issue` 的 Issue
- 文档改进
- 测试用例补充
- 代码注释完善

**贡献流程：**
1. Fork 仓库
2. 创建特性分支
3. 编写代码
4. 编写测试
5. 提交 PR
6. 等待 Review

详细流程见下方。

---

## 开发环境设置

### 前置要求

```bash
# Go 版本
Go 1.22+

# 工具
git
make
golangci-lint
```

### 克隆仓库

```bash
# Fork 仓库后
git clone https://github.com/YOUR_USERNAME/docSwap.git
cd docSwap

# 添加上游仓库
git remote add upstream https://github.com/ZeroHawkeye/docSwap.git
```

### 安装依赖

```bash
# 下载依赖
go mod download

# 安装开发工具
make install-tools
```

### 运行测试

```bash
# 运行所有测试
make test

# 运行单元测试
make test-unit

# 运行集成测试
make test-integration

# 测试覆盖率
make test-coverage
```

### 本地构建

```bash
# 构建二进制
make build

# 构建所有平台
make build-all

# 运行示例
go run examples/basic/convert.go
```

---

## 提交代码

### 1. 创建分支

```bash
# 更新主分支
git checkout main
git pull upstream main

# 创建特性分支
git checkout -b feature/your-feature-name

# 或修复分支
git checkout -b fix/issue-number-description
```

**分支命名规范：**
- `feature/` - 新功能
- `fix/` - Bug修复
- `docs/` - 文档更新
- `refactor/` - 代码重构
- `test/` - 测试相关
- `chore/` - 构建/工具相关

### 2. 编写代码

**代码原则：**
- 遵循 Go 编码规范
- 保持函数简洁（< 50行）
- 添加必要注释
- 使用有意义的命名
- 避免过度设计

**必需的代码：**
- [ ] 实现功能
- [ ] 单元测试
- [ ] 文档/注释
- [ ] 示例代码（如适用）

### 3. 编写提交信息

**提交信息格式：**

```
<type>(<scope>): <subject>

<body>

<footer>
```

**Type 类型：**
- `feat`: 新功能
- `fix`: Bug修复
- `docs`: 文档更新
- `style`: 代码格式（不影响功能）
- `refactor`: 代码重构
- `test`: 测试相关
- `chore`: 构建/工具变更
- `perf`: 性能优化

**示例：**

```bash
# 好的提交信息
git commit -m "feat(converter): add Word to Markdown converter

- Implement document parsing
- Add style conversion
- Support tables and images

Closes #123"

# 不好的提交信息
git commit -m "update code"
```

### 4. 推送代码

```bash
# 推送到你的 Fork
git push origin feature/your-feature-name
```

### 5. 创建 Pull Request

**PR 标题格式：**
```
[Type] Brief description of changes
```

**PR 描述模板：**

```markdown
## 变更说明
[描述你的变更]

## 相关Issue
Closes #123

## 变更类型
- [ ] Bug修复
- [ ] 新功能
- [ ] 破坏性变更
- [ ] 文档更新

## 测试
- [ ] 已添加单元测试
- [ ] 已添加集成测试
- [ ] 已通过所有测试
- [ ] 已测试边界情况

## 检查清单
- [ ] 代码遵循项目规范
- [ ] 已更新相关文档
- [ ] 已添加必要注释
- [ ] 提交信息清晰
- [ ] 已 rebase 到最新 main

## 截图/演示
[如果适用，添加截图或GIF]
```

### 6. Code Review

**Review 过程：**
1. 自动化检查（CI）
2. 维护者 Review
3. 讨论与修改
4. 批准与合并

**如何响应 Review：**
- 礼貌友好
- 解释你的想法
- 虚心接受建议
- 及时更新代码

---

## 代码规范

### Go 代码风格

遵循官方 [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)

**关键规范：**

```go
// ✅ 好的代码
// ConvertToMarkdown converts a Word document to Markdown format.
// It preserves text formatting, tables, and images.
func ConvertToMarkdown(doc *Document) (string, error) {
    if doc == nil {
        return "", ErrNilDocument
    }
    
    var md strings.Builder
    for _, elem := range doc.Elements {
        if err := convertElement(elem, &md); err != nil {
            return "", fmt.Errorf("convert element: %w", err)
        }
    }
    
    return md.String(), nil
}

// ❌ 不好的代码
func convert(d *Document) string {
    // 没有错误处理
    // 没有注释
    // 命名不清晰
    result := ""
    for _, e := range d.Elements {
        result += doSomething(e)
    }
    return result
}
```

### 命名规范

```go
// 包名：小写，单个单词
package converter

// 接口名：名词或形容词
type Converter interface{}
type Readable interface{}

// 函数名：动词开头，驼峰命名
func ConvertDocument() {}
func ParseMarkdown() {}

// 变量名：驼峰命名，有意义
var documentCache map[string]*Document
var maxRetryCount = 3

// 常量名：驼峰命名或全大写（导出）
const DefaultTimeout = 30 * time.Second
const maxBufferSize = 1024
```

### 错误处理

```go
// ✅ 好的错误处理
func Process(input string) error {
    if input == "" {
        return ErrEmptyInput
    }
    
    result, err := doSomething(input)
    if err != nil {
        return fmt.Errorf("process input: %w", err)
    }
    
    return validate(result)
}

// ❌ 不好的错误处理
func Process(input string) error {
    // 忽略错误
    result, _ := doSomething(input)
    
    // 返回原始错误，没有上下文
    return validate(result)
}
```

### 代码组织

```go
// 文件组织顺序
package converter

// 1. 导入
import (
    "context"
    "fmt"
    
    "github.com/external/package"
    
    "github.com/ZeroHawkeye/docSwap/pkg/document"
)

// 2. 常量
const (
    DefaultQuality = QualityHigh
    MaxFileSize    = 100 * 1024 * 1024 // 100MB
)

// 3. 变量
var (
    ErrInvalidFormat = errors.New("invalid format")
)

// 4. 类型定义
type Converter struct {
    // 字段
}

// 5. 构造函数
func NewConverter() *Converter {
    return &Converter{}
}

// 6. 方法
func (c *Converter) Convert() error {
    return nil
}

// 7. 私有函数
func helper() {}
```

---

## 测试要求

### 测试覆盖率

- **最低要求：** 80%
- **目标：** 90%+
- **关键模块：** 必须 100%

### 测试类型

#### 1. 单元测试

```go
// converter_test.go
func TestConvertWordToMarkdown(t *testing.T) {
    tests := []struct {
        name    string
        input   *Document
        want    string
        wantErr bool
    }{
        {
            name:    "simple paragraph",
            input:   newDocWithParagraph("Hello World"),
            want:    "Hello World\n\n",
            wantErr: false,
        },
        {
            name:    "nil document",
            input:   nil,
            want:    "",
            wantErr: true,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := ConvertToMarkdown(tt.input)
            if (err != nil) != tt.wantErr {
                t.Errorf("ConvertToMarkdown() error = %v, wantErr %v", err, tt.wantErr)
                return
            }
            if got != tt.want {
                t.Errorf("ConvertToMarkdown() = %v, want %v", got, tt.want)
            }
        })
    }
}
```

#### 2. 集成测试

```go
// integration_test.go
// +build integration

func TestFullConversionPipeline(t *testing.T) {
    // 测试完整流程
    input := "testdata/sample.docx"
    output := "testdata/output.md"
    
    client := docswap.NewClient()
    err := client.Convert(input, output)
    
    assert.NoError(t, err)
    assert.FileExists(t, output)
    
    // 验证输出质量
    content, _ := os.ReadFile(output)
    assert.Contains(t, string(content), "Expected Content")
}
```

#### 3. 基准测试

```go
func BenchmarkConvertWordToMarkdown(b *testing.B) {
    doc := loadTestDocument()
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _, _ = ConvertToMarkdown(doc)
    }
}
```

### 运行测试

```bash
# 单元测试
go test ./...

# 集成测试
go test -tags=integration ./...

# 覆盖率
go test -cover ./...

# 生成覆盖率报告
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# 基准测试
go test -bench=. -benchmem ./...
```

---

## 文档贡献

### 文档类型

1. **API 文档** - godoc 注释
2. **用户指南** - `docs/user-guide/`
3. **开发者指南** - `docs/developer-guide/`
4. **示例代码** - `examples/`

### 文档规范

#### API 文档（godoc）

```go
// Package converter provides document format conversion capabilities.
//
// The converter package is the core of docSwap, offering high-quality
// conversion between various document formats including Word, PDF,
// Markdown, and HTML.
//
// Basic usage:
//
//     client := docswap.NewClient()
//     err := client.Convert("input.docx", "output.pdf")
//
package converter

// Convert converts a document from one format to another.
//
// The source and target formats are automatically detected from file extensions.
// Supported formats: docx, pdf, md, html.
//
// Example:
//
//     err := client.Convert("document.docx", "document.pdf")
//     if err != nil {
//         log.Fatal(err)
//     }
//
func (c *Client) Convert(input, output string) error {
    // ...
}
```

#### Markdown 文档

- 使用清晰的标题层级
- 添加目录（长文档）
- 使用代码示例
- 添加截图/图表（如适用）
- 保持语言简洁

---

## 贡献者福利

### 🏆 贡献者认可

- **贡献者列表** - README 展示
- **月度贡献者** - 特别感谢
- **年度贡献者** - 特殊奖励

### 📜 签名证书

- 代码贡献 > 10 PR：贡献者证书
- 文档贡献优秀：文档专家证书
- 长期维护：核心贡献者证书

### 🎁 特殊福利

- **T恤/贴纸** - 重要贡献者
- **会议门票** - 核心贡献者
- **推荐信** - 长期贡献者

### 💼 职业机会

- 优秀贡献者可能获得：
  - 开源实习机会
  - 全职工作推荐
  - 技术咨询机会

---

## 💬 联系我们

- **GitHub Issues** - Bug 报告和功能请求
- **GitHub Discussions** - 一般讨论
- **Discord** - 实时交流（待开通）
- **Email** - maintainers@docswap.dev

---

## 📄 许可证

提交代码即表示同意以 MIT 许可证授权你的贡献。

---

**感谢你为 docSwap 做出贡献！** 🎉

每一个贡献，无论大小，都让这个项目变得更好。

