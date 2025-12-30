package domain

// Section 代表文档中的一个节。
//
// 节是文档的独立部分，可以有不同的页面布局、页眉页脚等。
//
// 示例：
//
//	section, _ := doc.AddSection()
//	section.SetPageSize(docx.PageSizeA4)
//	section.SetMargins(docx.NormalMargins)
type Section interface {
	// SetPageSize 设置页面大小。
	// size 可以是预定义大小（如 PageSizeA4, PageSizeLetter）
	// 或自定义大小。
	// 如果操作失败，返回错误。
	SetPageSize(size PageSize) error

	// SetMargins 设置页边距。
	// margins 是页边距值。
	// 如果操作失败，返回错误。
	SetMargins(margins PageMargins) error

	// Header 返回页眉。
	// type 可以是：HeaderDefault, HeaderEven, HeaderFirst
	// 如果操作失败，返回错误。
	Header(headerType HeaderType) (Header, error)

	// Footer 返回页脚。
	// type 可以是：FooterDefault, FooterEven, FooterFirst
	// 如果操作失败，返回错误。
	Footer(footerType FooterType) (Footer, error)

	// PageSize 返回页面大小。
	PageSize() PageSize

	// Margins 返回页边距。
	Margins() PageMargins

	// Orientation 返回页面方向。
	Orientation() PageOrientation

	// SetOrientation 设置页面方向。
	// orientation 可以是：Portrait, Landscape
	// 如果操作失败，返回错误。
	SetOrientation(orientation PageOrientation) error
}

// PageSize 页面大小。
type PageSize struct {
	Width  float64 // 宽度（英寸）
	Height float64 // 高度（英寸）
	Name   string  // 名称（如 "A4", "Letter"）
}

// PageMargins 页边距。
type PageMargins struct {
	Top    float64 // 上边距（英寸）
	Bottom float64 // 下边距（英寸）
	Left   float64 // 左边距（英寸）
	Right  float64 // 右边距（英寸）
}

// HeaderType 页眉类型。
type HeaderType int

const (
	HeaderDefault HeaderType = iota // 默认页眉
	HeaderEven                     // 偶数页页眉
	HeaderFirst                    // 首页页眉
)

// FooterType 页脚类型。
type FooterType int

const (
	FooterDefault FooterType = iota // 默认页脚
	FooterEven                     // 偶数页页脚
	FooterFirst                    // 首页页脚
)

// Header 页眉。
type Header interface {
	// AddParagraph 向页眉添加一个段落。
	AddParagraph() (Paragraph, error)

	// Paragraphs 返回页眉中的所有段落。
	Paragraphs() []Paragraph

	// IsEmpty 返回页眉是否为空。
	IsEmpty() bool
}

// Footer 页脚。
type Footer interface {
	// AddParagraph 向页脚添加一个段落。
	AddParagraph() (Paragraph, error)

	// Paragraphs 返回页脚中的所有段落。
	Paragraphs() []Paragraph

	// IsEmpty 返回页脚是否为空。
	IsEmpty() bool
}

// HeaderFooter 页眉页脚的公共接口
type HeaderFooter interface {
	// AddParagraph 向页眉或页脚添加一个段落。
	AddParagraph() (Paragraph, error)

	// Paragraphs 返回页眉或页脚中的所有段落。
	Paragraphs() []Paragraph
}


// 预定义页面大小
var (
	PageSizeA4     = PageSize{Width: 8.27, Height: 11.69, Name: "A4"}
	PageSizeLetter = PageSize{Width: 8.5, Height: 11.0, Name: "Letter"}
	PageSizeLegal  = PageSize{Width: 8.5, Height: 14.0, Name: "Legal"}
	PageSizeA3     = PageSize{Width: 11.69, Height: 16.54, Name: "A3"}
	PageSizeA5     = PageSize{Width: 5.83, Height: 8.27, Name: "A5"}
)

// 预定义页边距
var (
	NormalMargins = PageMargins{Top: 1.0, Bottom: 1.0, Left: 1.0, Right: 1.0}   // 1 英寸
	NarrowMargins = PageMargins{Top: 0.5, Bottom: 0.5, Left: 0.5, Right: 0.5}  // 0.5 英寸
	WideMargins   = PageMargins{Top: 2.0, Bottom: 2.0, Left: 2.0, Right: 2.0}   // 2 英寸
)

// PageOrientation 页面方向。
type PageOrientation int

const (
	Portrait  PageOrientation = iota // 纵向
	Landscape                        // 横向
)
