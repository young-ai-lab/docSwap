// Package domain 定义文档处理的核心接口。
//
// 遵循 Clean Architecture 原则，接口定义"做什么"，
// 实现细节由 internal/core 包提供。
//
// # 线程安全
//
// Document 实例不是线程安全的。如需并发访问，请使用外部同步（如 sync.Mutex）。
package domain

import "io"

// Document 代表一个文档（如 Word .docx 文件）。
//
// Document 是文档模型的顶层接口，提供添加内容、管理结构和持久化的方法。
//
// 示例：
//
//	doc := docx.NewDocument()
//	para, _ := doc.AddParagraph()
//	run, _ := para.AddRun()
//	run.SetText("Hello, World!")
//	doc.SaveAs("hello.docx")
type Document interface {
	// AddParagraph 向文档添加一个新段落。
	// 返回 Paragraph 接口，可用于进一步操作段落。
	// 如果操作失败，返回错误。
	AddParagraph() (Paragraph, error)

	// AddTable 向文档添加一个新表格。
	// rows 和 cols 指定表格的行数和列数。
	// 如果操作失败，返回错误。
	AddTable(rows, cols int) (Table, error)

	// AddImage 向文档添加一个图片。
	// path 是图片文件的路径。
	// 返回 Image 接口，可用于设置图片属性。
	// 如果操作失败，返回错误。
	AddImage(path string) (Image, error)

	// AddSection 向文档添加一个新节。
	// 节允许同一文档中有不同的页面布局。
	// 如果操作失败，返回错误。
	AddSection() (Section, error)

	// AddNumbering 向文档添加一个新的编号定义。
	// 返回 Numbering 接口，可用于配置编号样式。
	// 如果操作失败，返回错误。
	AddNumbering() (Numbering, error)

	// Numberings 返回文档中的所有编号定义。
	// 返回的切片是只读的，不应被修改。
	Numberings() []Numbering

	// Paragraphs 返回文档中的所有段落。
	// 返回的切片是只读的，不应被修改。
	Paragraphs() []Paragraph

	// Tables 返回文档中的所有表格。
	// 返回的切片是只读的，不应被修改。
	Tables() []Table

	// Images 返回文档中的所有图片。
	// 返回的切片是只读的，不应被修改。
	Images() []Image

	// Sections 返回文档中的所有节。
	// 返回的切片是只读的，不应被修改。
	Sections() []Section

	// Save 将文档保存到指定路径。
	// 如果文件已存在，将被覆盖。
	// 如果操作失败，返回错误。
	Save(path string) error

	// SaveToWriter 将文档写入 io.Writer。
	// 适用于流式处理或网络传输。
	// 如果操作失败，返回错误。
	SaveToWriter(w io.Writer) error

	// Title 返回文档标题。
	Title() string

	// SetTitle 设置文档标题。
	SetTitle(title string) error

	// Author 返回文档作者。
	Author() string

	// SetAuthor 设置文档作者。
	SetAuthor(author string) error

	// Subject 返回文档主题。
	Subject() string

	// SetSubject 设置文档主题。
	SetSubject(subject string) error

	// Keywords 返回文档关键词。
	Keywords() string

	// SetKeywords 设置文档关键词。
	SetKeywords(keywords string) error

	// Comments 返回文档注释。
	Comments() string

	// SetComments 设置文档注释。
	SetComments(comments string) error

	// ========== 模板相关方法 ==========

	// ReplaceVars 替换文档中的所有变量。
	// vars 是变量名到值的映射，例如 {"name": "张三", "date": "2024-12-30"}。
	// 支持的占位符格式：{{variable_name}} 或 ${variable_name}。
	// 如果操作失败，返回错误。
	ReplaceVars(vars map[string]string) error

	// ReplaceVarsWithOptions 使用选项替换文档中的所有变量。
	// vars 是变量名到值的映射。
	// options 是替换选项配置，可用于控制替换行为。
	// 如果操作失败，返回错误。
	ReplaceVarsWithOptions(vars map[string]string, options *ReplaceOptions) error

	// FindVars 查找文档中的所有变量。
	// 返回找到的变量名列表（去重）。
	// 如果操作失败，返回错误。
	FindVars() ([]string, error)

	// SetVarFormat 设置变量占位符格式。
	// prefix 是变量前缀，默认为 "{{"。
	// suffix 是变量后缀，默认为 "}}"。
	// 如果操作失败，返回错误。
	SetVarFormat(prefix, suffix string) error

	// ========== HTML 相关方法 ==========

	// ToHTML 将文档转换为 HTML 字符串。
	// 如果操作失败，返回错误。
	ToHTML() (string, error)

	// ToHTMLWithOptions 将文档转换为 HTML，使用指定选项。
	// options 是 HTML 转换选项配置。
	// 如果操作失败，返回错误。
	ToHTMLWithOptions(options *HTMLOptions) (string, error)

	// SaveAsHTML 将文档保存为 HTML 文件。
	// 如果操作失败，返回错误。
	SaveAsHTML(path string) error

	// ParseFromHTML 从 HTML 字符串解析文档。
	// 这将替换当前文档的内容。
	// 如果操作失败，返回错误。
	ParseFromHTML(html string) error

	// ========== PDF 相关方法 ==========

	// ToPDF 将文档转换为 PDF 字节数组。
	// 如果操作失败，返回错误。
	ToPDF() ([]byte, error)

	// ToPDFWithOptions 将文档转换为 PDF，使用指定选项。
	// options 是 PDF 转换选项配置。
	// 如果操作失败，返回错误。
	ToPDFWithOptions(options *PDFRenderOptions) ([]byte, error)

	// SaveAsPDF 将文档保存为 PDF 文件。
	// 如果操作失败，返回错误。
	SaveAsPDF(path string) error

	// ParseFromPDF 从 PDF 文件解析文档。
	// 这将替换当前文档的内容。
	// 如果操作失败，返回错误。
	ParseFromPDF(path string) error

	// ParseFromPDFReader 从 io.Reader 解析 PDF 文档。
	// 这将替换当前文档的内容。
	// 如果操作失败，返回错误。
	ParseFromPDFReader(reader interface{}) error
}
