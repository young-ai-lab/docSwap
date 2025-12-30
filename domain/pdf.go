// Package domain 定义 PDF 文档处理的核心接口。
//
// 遵循 Clean Architecture 原则，接口定义"做什么"，
// 实现细节由 internal/parser/pdf 和 internal/renderer/pdf 包提供。
package domain

// PDFDocument 代表 PDF 文档接口。
//
// PDFDocument 提供 PDF 文档的读取、解析和转换功能。
// 支持 PDF 文本提取、表格提取、图片提取等操作。
type PDFDocument interface {
	// ParseFromPDF 从 PDF 文件解析文档。
	// path 是 PDF 文件的路径。
	// 如果操作失败，返回错误。
	ParseFromPDF(path string) error

	// ParseFromPDFReader 从 io.Reader 解析 PDF 文档。
	// 适用于流式处理或网络传输。
	// 如果操作失败，返回错误。
	ParseFromPDFReader(reader interface{}) error

	// ExtractText 提取 PDF 中的所有文本内容。
	// 返回提取的文本字符串。
	// 如果操作失败，返回错误。
	ExtractText() (string, error)

	// ExtractTextWithOptions 使用选项提取 PDF 文本。
	// options 是文本提取选项配置。
	// 如果操作失败，返回错误。
	ExtractTextWithOptions(options *PDFExtractOptions) (string, error)

	// ExtractTables 提取 PDF 中的所有表格。
	// 返回表格列表。
	// 如果操作失败，返回错误。
	ExtractTables() ([]Table, error)

	// ExtractImages 提取 PDF 中的所有图片。
	// 返回图片列表。
	// 如果操作失败，返回错误。
	ExtractImages() ([]PDFImage, error)

	// Pages 返回 PDF 中的所有页面。
	Pages() []PDFPage

	// PageCount 返回 PDF 的总页数。
	PageCount() int

	// Metadata 返回 PDF 的元数据。
	Metadata() (*PDFMetadata, error)
}

// PDFPage 代表 PDF 页面接口。
type PDFPage interface {
	// PageNumber 返回页码（从 1 开始）。
	PageNumber() int

	// Width 返回页面宽度（单位：点）。
	Width() float64

	// Height 返回页面高度（单位：点）。
	Height() float64

	// ExtractText 提取当前页面的文本。
	ExtractText() (string, error)

	// ExtractTables 提取当前页面的表格。
	ExtractTables() ([]Table, error)

	// ExtractImages 提取当前页面的图片。
	ExtractImages() ([]PDFImage, error)

	// Text 返回页面文本内容。
	Text() string

	// Rotation 返回页面旋转角度。
	Rotation() int
}

// PDFMetadata 代表 PDF 元数据。
type PDFMetadata struct {
	// Title 文档标题
	Title string

	// Author 文档作者
	Author string

	// Subject 文档主题
	Subject string

	// Keywords 文档关键词
	Keywords string

	// Creator 文档创建程序
	Creator string

	// Producer PDF 生成程序
	Producer string

	// CreationDate 创建日期
	CreationDate string

	// ModDate 修改日期
	ModDate string

	// PageCount 页数
	PageCount int

	// Encrypted 是否加密
	Encrypted bool
}

// PDFImage 代表从 PDF 中提取的图片。
type PDFImage struct {
	// Data 图片数据
	Data []byte

	// Width 图片宽度（像素）
	Width int

	// Height 图片高度（像素）
	Height int

	// MimeType MIME 类型（image/png, image/jpeg 等）
	MimeType string

	// PageIndex 图片所在页码（从 1 开始）
	PageIndex int

	// Format 图片格式（png, jpeg, tiff 等）
	Format string
}

// PDFExtractOptions PDF 文本提取选项。
type PDFExtractOptions struct {
	// PreserveWhitespace 保留空白字符
	PreserveWhitespace bool

	// IncludePageNumbers 包含页码
	IncludePageNumbers bool

	// PageRange 指定提取的页面范围（如 "1-3,5,7-"）
	PageRange string

	// ExtractAnnotations 提取注释
	ExtractAnnotations bool

	// Concatenate 连接所有页面文本
	Concatenate bool
}

// PDFRenderOptions PDF 渲染选项。
type PDFRenderOptions struct {
	// PageSize 页面大小（A4, Letter 等）
	PageSize string

	// Margin 页面边距（单位：点）
	Margin float64

	// EmbedFont 嵌入字体
	EmbedFont bool

	// Compress 压缩内容
	Compress bool

	// Version PDF 版本（1.4, 1.5, 1.6, 1.7）
	Version string

	// Permission PDF 权限设置
	Permission *PDFPermission
}

// PDFPermission PDF 权限设置。
type PDFPermission struct {
	// Print 允许打印
	Print bool

	// Copy 允许复制内容
	Copy bool

	// Modify 允许修改
	Modify bool

	// Annotate 允许添加注释
	Annotate bool

	// FillForms 允许填写表单
	FillForms bool

	// Extract 允许提取内容
	Extract bool

	// Assemble 允许组装文档
	Assemble bool

	// PrintHighQuality 允许高质量打印
	PrintHighQuality bool

	// OwnerPassword 主密码
	OwnerPassword string

	// UserPassword 用户密码
	UserPassword string
}

// PDFParser PDF 解析器接口。
type PDFParser interface {
	// Parse 解析 PDF 文件。
	// path 是 PDF 文件的路径。
	// 返回 PDFDocument 接口。
	Parse(path string) (PDFDocument, error)

	// ParseFromBytes 从字节数组解析 PDF。
	ParseFromBytes(data []byte) (PDFDocument, error)

	// ParseFromReader 从 io.Reader 解析 PDF。
	ParseFromReader(reader interface{}) (PDFDocument, error)

	// Validate 验证 PDF 文件是否有效。
	Validate(path string) error
}

// PDFRenderer PDF 渲染器接口。
type PDFRenderer interface {
	// Render 将文档渲染为 PDF。
	Render(doc Document, options *PDFRenderOptions) ([]byte, error)

	// RenderToFile 将文档渲染并保存为 PDF 文件。
	RenderToFile(doc Document, path string, options *PDFRenderOptions) error

	// RenderToWriter 将文档渲染并写入 io.Writer。
	RenderToWriter(doc Document, writer interface{}, options *PDFRenderOptions) error
}

// DefaultPDFExtractOptions 返回默认的 PDF 文本提取选项。
func DefaultPDFExtractOptions() *PDFExtractOptions {
	return &PDFExtractOptions{
		PreserveWhitespace:   true,
		IncludePageNumbers:   false,
		ExtractAnnotations:   false,
		Concatenate:          true,
	}
}

// DefaultPDFRenderOptions 返回默认的 PDF 渲染选项。
func DefaultPDFRenderOptions() *PDFRenderOptions {
	return &PDFRenderOptions{
		PageSize:  "A4",
		Margin:    72.0, // 1 inch = 72 points
		EmbedFont: true,
		Compress:  true,
		Version:   "1.7",
	}
}
