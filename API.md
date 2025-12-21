# docSwap API 文档

> 版本：v1.0.0 (设计阶段)  
> 最后更新：2024年12月

本文档详细描述 docSwap SDK 的 API 接口设计。

---

## 📋 目录

- [核心 Client API](#核心-client-api)
- [转换器 API](#转换器-api)
- [渲染器 API](#渲染器-api)
- [AI Agent API](#ai-agent-api)
- [扩展点 API](#扩展点-api)
- [配置 API](#配置-api)
- [错误处理](#错误处理)

---

## 核心 Client API

### Client 创建

```go
// NewClient 创建新的 docSwap 客户端
func NewClient(opts ...Option) *Client

// Option 配置选项
type Option func(*Client)

// 常用选项
func WithConfig(cfg *Config) Option
func WithAI(enable bool) Option
func WithCache(cache Cache) Option
func WithLogger(logger Logger) Option
```

**示例：**

```go
// 最简单的创建
client := docswap.NewClient()

// 带配置创建
client := docswap.NewClient(
    docswap.WithAI(true),
    docswap.WithCache(memoryCache),
    docswap.WithLogger(customLogger),
)
```

---

### 简单转换 API

#### Convert

```go
// Convert 简单的文档转换（最常用）
func (c *Client) Convert(input, output string, opts ...ConvertOption) error
```

**参数：**
- `input`: 输入文件路径
- `output`: 输出文件路径
- `opts`: 可选的转换选项

**自动功能：**
- 自动检测输入格式
- 自动检测输出格式
- 自动选择最佳转换器

**示例：**

```go
// 基础转换
err := client.Convert("input.docx", "output.pdf")

// 带选项转换
err := client.Convert("input.docx", "output.pdf",
    WithQuality(QualityHigh),
    WithProgress(progressFunc),
)
```

#### ConvertStream

```go
// ConvertStream 流式转换
func (c *Client) ConvertStream(
    ctx context.Context,
    input io.Reader,
    output io.Writer,
    from, to Format,
    opts ...ConvertOption,
) error
```

**参数：**
- `ctx`: 上下文（用于取消）
- `input`: 输入流
- `output`: 输出流
- `from`: 源格式
- `to`: 目标格式
- `opts`: 转换选项

**示例：**

```go
inputFile, _ := os.Open("input.docx")
outputFile, _ := os.Create("output.pdf")
defer inputFile.Close()
defer outputFile.Close()

err := client.ConvertStream(
    context.Background(),
    inputFile,
    outputFile,
    FormatWord,
    FormatPDF,
)
```

---

### Builder API（链式调用）

```go
// Builder 创建转换构建器
func (c *Client) Builder() *ConversionBuilder

type ConversionBuilder struct {
    // 私有字段
}

// 链式方法
func (b *ConversionBuilder) From(input string) *ConversionBuilder
func (b *ConversionBuilder) FromReader(r io.Reader, format Format) *ConversionBuilder
func (b *ConversionBuilder) To(output string) *ConversionBuilder
func (b *ConversionBuilder) ToWriter(w io.Writer, format Format) *ConversionBuilder
func (b *ConversionBuilder) WithQuality(q Quality) *ConversionBuilder
func (b *ConversionBuilder) WithProgress(fn ProgressFunc) *ConversionBuilder
func (b *ConversionBuilder) WithAgent(name string, opts map[string]any) *ConversionBuilder
func (b *ConversionBuilder) WithTimeout(d time.Duration) *ConversionBuilder
func (b *ConversionBuilder) WithContext(ctx context.Context) *ConversionBuilder

// 执行转换
func (b *ConversionBuilder) Convert() error
func (b *ConversionBuilder) ConvertAsync() <-chan Result
```

**示例：**

```go
// 基础用法
err := client.Builder().
    From("input.docx").
    To("output.pdf").
    Convert()

// 完整配置
err := client.Builder().
    From("input.docx").
    To("output.pdf").
    WithQuality(QualityHigh).
    WithProgress(func(current, total int64, msg string) {
        fmt.Printf("进度: %d/%d - %s\n", current, total, msg)
    }).
    WithTimeout(5 * time.Minute).
    Convert()

// 使用 AI Agent
err := client.Builder().
    From("chinese.docx").
    To("english.docx").
    WithAgent("translator", map[string]any{
        "source_lang": "zh",
        "target_lang": "en",
    }).
    Convert()

// 异步转换
resultChan := client.Builder().
    From("input.docx").
    To("output.pdf").
    ConvertAsync()

result := <-resultChan
if result.Error != nil {
    log.Fatal(result.Error)
}
```

---

### 长图渲染 API

```go
// RenderToImage 渲染文档为长图
func (c *Client) RenderToImage(input, output string, opts ...RenderOption) error

// RenderToImageStream 流式渲染
func (c *Client) RenderToImageStream(
    ctx context.Context,
    input io.Reader,
    inputFormat Format,
    output io.Writer,
    opts ...RenderOption,
) error
```

**示例：**

```go
// 基础渲染
err := client.RenderToImage("document.docx", "output.png")

// 自定义配置
err := client.RenderToImage("document.docx", "output.png",
    renderer.WithWidth(800),
    renderer.WithQuality(renderer.QualityHigh),
    renderer.WithTheme("paper"),
    renderer.WithDPI(144),
)

// 添加水印
err := client.RenderToImage("document.docx", "output.png",
    renderer.WithWatermark("CONFIDENTIAL", 0.1),
)
```

---

## 转换器 API

### 转换器接口

```go
// Converter 转换器接口
type Converter interface {
    // Name 转换器名称
    Name() string
    
    // Description 转换器描述
    Description() string
    
    // Source 源格式
    Source() Format
    
    // Target 目标格式
    Target() Format
    
    // Convert 执行转换
    Convert(ctx context.Context, input io.Reader, output io.Writer, opts *Options) error
    
    // Quality 转换质量级别
    Quality() QualityLevel
    
    // Version 转换器版本
    Version() string
}
```

### 注册自定义转换器

```go
// RegisterConverter 注册转换器
func (c *Client) RegisterConverter(converter Converter) error

// GetConverter 获取转换器
func (c *Client) GetConverter(from, to Format) (Converter, error)

// ListConverters 列出所有转换器
func (c *Client) ListConverters() []ConverterInfo
```

**示例：**

```go
// 实现自定义转换器
type MyConverter struct{}

func (m *MyConverter) Name() string { return "MyConverter" }
func (m *MyConverter) Source() Format { return FormatCustom }
func (m *MyConverter) Target() Format { return FormatWord }
func (m *MyConverter) Convert(ctx context.Context, input io.Reader, output io.Writer, opts *Options) error {
    // 实现转换逻辑
    return nil
}

// 注册转换器
client := docswap.NewClient()
err := client.RegisterConverter(&MyConverter{})

// 使用转换器
err = client.Convert("input.custom", "output.docx")
```

---

## 渲染器 API

### 渲染器接口

```go
// Renderer 渲染器接口
type Renderer interface {
    // Render 渲染文档为图像
    Render(doc *document.Document) (image.Image, error)
    
    // RenderToFile 渲染并保存到文件
    RenderToFile(doc *document.Document, outputPath string) error
}

// LongImageRenderer 长图渲染器
type LongImageRenderer struct {
    config *RenderConfig
}

func NewLongImageRenderer(cfg *RenderConfig) *LongImageRenderer
```

### 渲染配置

```go
// RenderConfig 渲染配置
type RenderConfig struct {
    // 画布设置
    Width         int           // 宽度（像素）
    Quality       ImageQuality  // 质量
    Format        ImageFormat   // 格式 (PNG/JPEG/WebP)
    DPI           int           // DPI（默认144）
    Background    color.Color   // 背景色
    
    // 布局设置
    Padding       Padding       // 内边距
    LineSpacing   float64       // 行间距
    PageSpacing   int           // 页间距
    
    // 样式设置
    Theme         string        // 主题
    FontFamily    string        // 字体
    FontScale     float64       // 字体缩放
    
    // 高级选项
    RenderPages   []int         // 渲染指定页面
    Watermark     *Watermark    // 水印
    ShowPageNum   bool          // 显示页码
}
```

**示例：**

```go
// 创建自定义渲染器
renderer := renderer.NewLongImageRenderer(&renderer.RenderConfig{
    Width:       800,
    DPI:         144,
    Quality:     renderer.QualityHigh,
    Format:      renderer.FormatPNG,
    Theme:       "paper",
    LineSpacing: 1.5,
    Padding: renderer.Padding{
        Top:    50,
        Right:  40,
        Bottom: 50,
        Left:   40,
    },
    Watermark: &renderer.Watermark{
        Text:    "DRAFT",
        Opacity: 0.1,
    },
})

// 渲染文档
doc, _ := document.Open("input.docx")
img, err := renderer.Render(doc)

// 保存图像
err = renderer.SaveImage(img, "output.png")
```

---

## AI Agent API

### Agent 接口

```go
// Agent AI代理接口
type Agent interface {
    // 基础信息
    Name() string
    Version() string
    Description() string
    
    // 能力声明
    Capabilities() []Capability
    
    // 生命周期
    Init(config Config) error
    Process(ctx context.Context, input *Input) (*Output, error)
    Shutdown() error
}

// Capability Agent能力
type Capability string

const (
    CapabilityTranslate   Capability = "translate"
    CapabilityOCR         Capability = "ocr"
    CapabilitySummarize   Capability = "summarize"
    CapabilityQA          Capability = "qa"
    CapabilityBeautify    Capability = "beautify"
    CapabilityStructure   Capability = "structure"
)
```

### 注册和使用 Agent

```go
// RegisterAgent 注册Agent
func (c *Client) RegisterAgent(agent Agent) error

// GetAgent 获取Agent
func (c *Client) GetAgent(name string) (Agent, error)

// ListAgents 列出所有Agent
func (c *Client) ListAgents() []AgentInfo
```

**示例：**

```go
// 使用内置Agent
client := docswap.NewClient(docswap.WithAI(true))

// 翻译Agent
translator := agent.NewTranslator(agent.Config{
    Provider: "ollama",
    Model:    "qwen2.5:7b",
})
client.RegisterAgent(translator)

// 使用Agent
err := client.Builder().
    From("input.docx").
    To("output.docx").
    WithAgent("translator", map[string]any{
        "source_lang": "zh",
        "target_lang": "en",
    }).
    Convert()
```

### 内置 Agent

#### 翻译 Agent

```go
// NewTranslator 创建翻译Agent
func NewTranslator(cfg Config) *TranslatorAgent

type TranslatorOptions struct {
    SourceLang string   // 源语言
    TargetLang string   // 目标语言
    Domain     string   // 领域（technical/legal/medical）
    Glossary   map[string]string // 术语表
}
```

#### OCR Agent

```go
// NewOCR 创建OCR Agent
func NewOCR(cfg Config) *OCRAgent

type OCROptions struct {
    Language   string   // 语言
    Mode       OCRMode  // 模式（text/table/formula）
    Preprocess bool     // 是否预处理
}
```

#### 摘要 Agent

```go
// NewSummarizer 创建摘要Agent
func NewSummarizer(cfg Config) *SummarizerAgent

type SummarizerOptions struct {
    MaxLength  int      // 最大长度
    Style      string   // 风格（executive/technical/casual）
    ExtractKeys bool    // 是否提取关键信息
}
```

---

## 扩展点 API

### 钩子（Hooks）

```go
// Hooks 转换钩子
type Hooks struct {
    PreConvert  func(input *Input) error
    PostConvert func(output *Output) error
    OnError     func(err error) error
}

// WithHooks 设置钩子
func WithHooks(hooks *Hooks) Option
```

**示例：**

```go
client := docswap.NewClient(
    docswap.WithHooks(&docswap.Hooks{
        PreConvert: func(input *Input) error {
            fmt.Println("转换前:", input.Path)
            return nil
        },
        PostConvert: func(output *Output) error {
            fmt.Println("转换后:", output.Path)
            return nil
        },
        OnError: func(err error) error {
            log.Printf("错误: %v", err)
            return err
        },
    }),
)
```

### 插件系统

```go
// Plugin 插件接口
type Plugin interface {
    Name() string
    Version() string
    Description() string
    Init(config map[string]interface{}) error
    Shutdown() error
}

// LoadPlugin 加载插件
func (c *Client) LoadPlugin(path string) error

// UnloadPlugin 卸载插件
func (c *Client) UnloadPlugin(name string) error
```

---

## 配置 API

### 配置结构

```go
// Config 全局配置
type Config struct {
    // 转换配置
    DefaultQuality  QualityLevel
    DefaultTimeout  time.Duration
    EnableCache     bool
    CacheDir        string
    
    // AI配置
    EnableAI        bool
    AIProvider      string  // "ollama", "llamacpp", "localai"
    AIModel         string
    AIEndpoint      string
    
    // 隐私配置
    PrivacyLevel    PrivacyLevel
    ForceLocal      bool
    DisableTelemetry bool
    
    // 性能配置
    MaxConcurrent   int
    MaxMemory       int64
    BufferSize      int
}

// LoadConfig 加载配置
func LoadConfig(path string) (*Config, error)

// SaveConfig 保存配置
func (c *Config) Save(path string) error
```

**示例：**

```go
// 从文件加载配置
config, err := docswap.LoadConfig("config.yaml")
client := docswap.NewClient(docswap.WithConfig(config))

// 程序化配置
config := &docswap.Config{
    DefaultQuality:  docswap.QualityHigh,
    EnableAI:        true,
    AIProvider:      "ollama",
    AIModel:         "qwen2.5:7b",
    PrivacyLevel:    docswap.PrivacyConfidential,
    ForceLocal:      true,
}
client := docswap.NewClient(docswap.WithConfig(config))
```

---

## 错误处理

### 错误类型

```go
// 标准错误
var (
    ErrInvalidFormat     = errors.New("invalid format")
    ErrUnsupportedFormat = errors.New("unsupported format")
    ErrFileNotFound      = errors.New("file not found")
    ErrConversionFailed  = errors.New("conversion failed")
    ErrAINotAvailable    = errors.New("AI service not available")
    ErrPermissionDenied  = errors.New("permission denied")
)

// ConversionError 转换错误
type ConversionError struct {
    Op      string  // 操作
    Path    string  // 文件路径
    Err     error   // 原始错误
}

func (e *ConversionError) Error() string
func (e *ConversionError) Unwrap() error
```

### 错误处理示例

```go
err := client.Convert("input.docx", "output.pdf")
if err != nil {
    // 判断错误类型
    if errors.Is(err, docswap.ErrUnsupportedFormat) {
        fmt.Println("不支持的格式")
    } else if errors.Is(err, docswap.ErrAINotAvailable) {
        fmt.Println("AI服务不可用，尝试不使用AI")
        // 重试不使用AI
        client2 := docswap.NewClient(docswap.WithAI(false))
        err = client2.Convert("input.docx", "output.pdf")
    }
    
    // 获取详细错误信息
    var convErr *docswap.ConversionError
    if errors.As(err, &convErr) {
        fmt.Printf("操作: %s, 文件: %s, 错误: %v\n",
            convErr.Op, convErr.Path, convErr.Err)
    }
}
```

---

## 常量和类型

### Format (格式)

```go
type Format string

const (
    FormatWord     Format = "docx"
    FormatPDF      Format = "pdf"
    FormatMarkdown Format = "md"
    FormatHTML     Format = "html"
    FormatText     Format = "txt"
)
```

### Quality (质量)

```go
type QualityLevel int

const (
    QualityFast     QualityLevel = 1  // 快速
    QualityBalanced QualityLevel = 2  // 平衡
    QualityHigh     QualityLevel = 3  // 高质量（默认）
    QualityMax      QualityLevel = 4  // 最高质量
)
```

### PrivacyLevel (隐私级别)

```go
type PrivacyLevel int

const (
    PrivacyPublic       PrivacyLevel = 1  // 公开
    PrivacyInternal     PrivacyLevel = 2  // 内部
    PrivacyConfidential PrivacyLevel = 3  // 机密
    PrivacySecret       PrivacyLevel = 4  // 绝密
)
```

---

## 完整示例

### 综合使用示例

```go
package main

import (
    "context"
    "fmt"
    "log"
    "time"
    
    "github.com/ZeroHawkeye/docSwap/pkg/client"
    "github.com/ZeroHawkeye/docSwap/pkg/agent"
    "github.com/ZeroHawkeye/docSwap/pkg/renderer"
)

func main() {
    // 1. 创建配置
    config := &client.Config{
        DefaultQuality:  client.QualityHigh,
        EnableAI:        true,
        AIProvider:      "ollama",
        PrivacyLevel:    client.PrivacyInternal,
        MaxConcurrent:   4,
    }
    
    // 2. 创建客户端
    c := client.NewClient(
        client.WithConfig(config),
        client.WithHooks(&client.Hooks{
            PreConvert: func(input *client.Input) error {
                log.Printf("开始转换: %s", input.Path)
                return nil
            },
            PostConvert: func(output *client.Output) error {
                log.Printf("转换完成: %s", output.Path)
                return nil
            },
        }),
    )
    
    // 3. 简单转换
    err := c.Convert("document.docx", "document.pdf")
    if err != nil {
        log.Fatal(err)
    }
    
    // 4. 使用Builder API
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
    defer cancel()
    
    err = c.Builder().
        From("document.docx").
        To("document.md").
        WithContext(ctx).
        WithQuality(client.QualityHigh).
        WithProgress(func(current, total int64, msg string) {
            fmt.Printf("进度: %.2f%% - %s\n", 
                float64(current)/float64(total)*100, msg)
        }).
        Convert()
    
    // 5. AI增强转换
    err = c.Builder().
        From("chinese.docx").
        To("english.docx").
        WithAgent("translator", map[string]any{
            "source_lang": "zh",
            "target_lang": "en",
            "domain":      "technical",
        }).
        Convert()
    
    // 6. 长图渲染
    err = c.RenderToImage("document.docx", "preview.png",
        renderer.WithWidth(800),
        renderer.WithTheme("paper"),
        renderer.WithWatermark("DRAFT", 0.1),
    )
    
    // 7. 批量处理
    files := []string{"doc1.docx", "doc2.docx", "doc3.docx"}
    for _, file := range files {
        err := c.Convert(file, strings.Replace(file, ".docx", ".pdf", 1))
        if err != nil {
            log.Printf("转换失败 %s: %v", file, err)
        }
    }
}
```

---

**文档版本：** v1.0.0 (设计阶段)  
**最后更新：** 2024年12月  
**维护者：** docSwap Team

