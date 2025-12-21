# docSwap 快速开始指南

> 5分钟上手 docSwap 文档转换

---

## 🚀 安装

### 前置要求

- Go 1.22+
- (可选) Ollama - 用于本地AI功能

### 安装 docSwap

```bash
go get github.com/ZeroHawkeye/docSwap
```

---

## 📝 Hello World

### 第一个转换程序

创建 `main.go`:

```go
package main

import (
    "log"
    "github.com/ZeroHawkeye/docSwap/pkg/client"
)

func main() {
    // 创建客户端
    c := client.NewClient()
    
    // 转换文档
    err := c.Convert("input.docx", "output.pdf")
    if err != nil {
        log.Fatal(err)
    }
    
    log.Println("转换成功！")
}
```

运行：

```bash
go run main.go
```

🎉 恭喜！你已经完成了第一次文档转换！

---

## 🔄 更多转换示例

### Word → PDF

```go
client := docswap.NewClient()
client.Convert("document.docx", "document.pdf")
```

### Word → Markdown

```go
client := docswap.NewClient()
client.Convert("document.docx", "document.md")
```

### Markdown → Word

```go
client := docswap.NewClient()
client.Convert("README.md", "README.docx")
```

### Word → HTML

```go
client := docswap.NewClient()
client.Convert("document.docx", "document.html")
```

---

## 🎨 生成长图预览

```go
client := docswap.NewClient()

// 基础用法
err := client.RenderToImage("document.docx", "preview.png")

// 自定义配置
err := client.RenderToImage("document.docx", "preview.png",
    renderer.WithWidth(800),
    renderer.WithQuality(renderer.QualityHigh),
)
```

---

## 🔗 使用 Builder API

更灵活的链式调用：

```go
client := docswap.NewClient()

err := client.Builder().
    From("input.docx").
    To("output.pdf").
    WithQuality(client.QualityHigh).
    WithProgress(func(current, total int64, msg string) {
        fmt.Printf("进度: %d/%d\n", current, total)
    }).
    Convert()
```

---

## 🤖 启用 AI 功能

### 1. 安装 Ollama

```bash
# macOS/Linux
curl -fsSL https://ollama.ai/install.sh | sh

# 或访问 https://ollama.ai 下载
```

### 2. 下载推荐模型

```bash
ollama pull qwen2.5:7b
```

### 3. 启动 Ollama

```bash
ollama serve
```

### 4. 使用 AI 功能

```go
client := docswap.NewClient(
    docswap.WithAI(true),
)

// 智能翻译
err := client.Builder().
    From("chinese.docx").
    To("english.docx").
    WithAgent("translator", map[string]any{
        "source_lang": "zh",
        "target_lang": "en",
    }).
    Convert()
```

---

## 📊 实际场景示例

### 场景 1: 批量转换

```go
package main

import (
    "log"
    "path/filepath"
    "strings"
    
    "github.com/ZeroHawkeye/docSwap/pkg/client"
)

func main() {
    client := docswap.NewClient()
    
    files := []string{
        "report1.docx",
        "report2.docx",
        "report3.docx",
    }
    
    for _, file := range files {
        output := strings.Replace(file, ".docx", ".pdf", 1)
        
        log.Printf("转换: %s -> %s", file, output)
        err := client.Convert(file, output)
        if err != nil {
            log.Printf("失败: %v", err)
            continue
        }
        log.Printf("成功: %s", output)
    }
}
```

### 场景 2: Web 服务

```go
package main

import (
    "io"
    "net/http"
    "os"
    
    "github.com/ZeroHawkeye/docSwap/pkg/client"
)

func main() {
    client := docswap.NewClient()
    
    http.HandleFunc("/convert", func(w http.ResponseWriter, r *http.Request) {
        // 接收上传文件
        file, _, err := r.FormFile("document")
        if err != nil {
            http.Error(w, err.Error(), http.StatusBadRequest)
            return
        }
        defer file.Close()
        
        // 保存临时文件
        tmpFile, _ := os.CreateTemp("", "upload-*.docx")
        defer os.Remove(tmpFile.Name())
        io.Copy(tmpFile, file)
        tmpFile.Close()
        
        // 转换
        outputPath := tmpFile.Name() + ".pdf"
        defer os.Remove(outputPath)
        
        err = client.Convert(tmpFile.Name(), outputPath)
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        
        // 返回PDF
        w.Header().Set("Content-Type", "application/pdf")
        http.ServeFile(w, r, outputPath)
    })
    
    log.Println("服务启动: http://localhost:8080")
    http.ListenAndServe(":8080", nil)
}
```

### 场景 3: 文档预览服务

```go
package main

import (
    "fmt"
    "net/http"
    
    "github.com/ZeroHawkeye/docSwap/pkg/client"
    "github.com/ZeroHawkeye/docSwap/pkg/renderer"
)

func main() {
    client := docswap.NewClient()
    
    http.HandleFunc("/preview", func(w http.ResponseWriter, r *http.Request) {
        docPath := r.URL.Query().Get("path")
        
        // 生成预览图
        previewPath := "/tmp/preview.png"
        err := client.RenderToImage(docPath, previewPath,
            renderer.WithWidth(800),
        )
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        
        // 返回图片
        w.Header().Set("Content-Type", "image/png")
        http.ServeFile(w, r, previewPath)
    })
    
    fmt.Println("预览服务: http://localhost:8080/preview?path=doc.docx")
    http.ListenAndServe(":8080", nil)
}
```

### 场景 4: 智能翻译工具

```go
package main

import (
    "flag"
    "log"
    "strings"
    
    "github.com/ZeroHawkeye/docSwap/pkg/client"
)

func main() {
    var (
        input  = flag.String("input", "", "输入文件")
        source = flag.String("source", "zh", "源语言")
        target = flag.String("target", "en", "目标语言")
    )
    flag.Parse()
    
    if *input == "" {
        log.Fatal("请指定输入文件")
    }
    
    client := docswap.NewClient(docswap.WithAI(true))
    
    // 生成输出文件名
    output := strings.Replace(*input, ".docx", 
        fmt.Sprintf("_%s.docx", *target), 1)
    
    log.Printf("翻译: %s -> %s (%s -> %s)", *input, output, *source, *target)
    
    err := client.Builder().
        From(*input).
        To(output).
        WithAgent("translator", map[string]any{
            "source_lang": *source,
            "target_lang": *target,
        }).
        Convert()
    
    if err != nil {
        log.Fatal(err)
    }
    
    log.Println("翻译完成!")
}
```

使用：

```bash
go run translate.go -input=chinese.docx -source=zh -target=en
```

---

## ⚙️ 配置

### 使用配置文件

创建 `config.yaml`:

```yaml
default_quality: high
enable_ai: true
ai_provider: ollama
ai_model: qwen2.5:7b

privacy_level: internal
force_local: false

max_concurrent: 4
```

加载配置：

```go
config, err := docswap.LoadConfig("config.yaml")
if err != nil {
    log.Fatal(err)
}

client := docswap.NewClient(docswap.WithConfig(config))
```

### 程序化配置

```go
config := &docswap.Config{
    DefaultQuality:  docswap.QualityHigh,
    EnableAI:        true,
    AIProvider:      "ollama",
    AIModel:         "qwen2.5:7b",
    PrivacyLevel:    docswap.PrivacyInternal,
    MaxConcurrent:   4,
}

client := docswap.NewClient(docswap.WithConfig(config))
```

---

## 🔍 错误处理

### 基础错误处理

```go
err := client.Convert("input.docx", "output.pdf")
if err != nil {
    log.Printf("转换失败: %v", err)
    return
}
```

### 详细错误处理

```go
err := client.Convert("input.docx", "output.pdf")
if err != nil {
    // 判断错误类型
    if errors.Is(err, docswap.ErrUnsupportedFormat) {
        log.Println("不支持的格式")
    } else if errors.Is(err, docswap.ErrFileNotFound) {
        log.Println("文件不存在")
    } else if errors.Is(err, docswap.ErrAINotAvailable) {
        log.Println("AI服务不可用，尝试不使用AI")
        
        // 重试
        client := docswap.NewClient(docswap.WithAI(false))
        err = client.Convert("input.docx", "output.pdf")
    } else {
        log.Printf("未知错误: %v", err)
    }
}
```

### 使用上下文超时

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
defer cancel()

err := client.Builder().
    From("input.docx").
    To("output.pdf").
    WithContext(ctx).
    Convert()
```

---

## 📚 进阶主题

### 自定义转换器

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

// 注册并使用
client := docswap.NewClient()
client.RegisterConverter(&MyConverter{})
client.Convert("input.custom", "output.docx")
```

### 使用钩子

```go
client := docswap.NewClient(
    docswap.WithHooks(&docswap.Hooks{
        PreConvert: func(input *Input) error {
            log.Printf("转换前: %s", input.Path)
            // 可以修改输入或执行预处理
            return nil
        },
        PostConvert: func(output *Output) error {
            log.Printf("转换后: %s", output.Path)
            // 可以对输出进行后处理
            return nil
        },
        OnError: func(err error) error {
            log.Printf("错误: %v", err)
            // 可以记录日志或发送通知
            return err
        },
    }),
)
```

---

## 🐛 常见问题

### Q: 转换速度慢？

**A:** 尝试：
1. 降低质量级别：`WithQuality(QualityFast)`
2. 禁用AI：`WithAI(false)`
3. 增加并发：`MaxConcurrent: 8`

### Q: AI功能不可用？

**A:** 检查：
1. Ollama是否运行：`ollama list`
2. 模型是否下载：`ollama pull qwen2.5:7b`
3. 端点是否正确：默认 `http://localhost:11434`

### Q: 内存占用过高？

**A:** 配置：
```go
config := &docswap.Config{
    MaxMemory:    100 * 1024 * 1024, // 100MB
    BufferSize:   4096,
}
```

### Q: 如何处理大文件？

**A:** 使用流式API：
```go
inputFile, _ := os.Open("large.docx")
outputFile, _ := os.Create("large.pdf")
defer inputFile.Close()
defer outputFile.Close()

client.ConvertStream(
    context.Background(),
    inputFile,
    outputFile,
    FormatWord,
    FormatPDF,
)
```

---

## 📖 下一步

- 阅读 [完整文档](README.md)
- 查看 [API 参考](API.md)
- 了解 [架构设计](ARCHITECTURE.md)
- 浏览 [示例代码](examples/)
- 参与 [贡献](CONTRIBUTING.md)

---

## 💬 获取帮助

- [GitHub Issues](https://github.com/ZeroHawkeye/docSwap/issues) - Bug 报告
- [Discussions](https://github.com/ZeroHawkeye/docSwap/discussions) - 讨论
- [Discord](#) - 实时交流

---

**开始你的文档转换之旅！** 🚀

