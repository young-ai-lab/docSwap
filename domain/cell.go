package domain

// Cell 代表表格中的一个单元格。
//
// 单元格可以包含段落、表格等内容，并可以设置样式。
//
// 示例：
//
//	cell := table.Row(0).Cell(0)
//	para, _ := cell.AddParagraph()
//	run, _ := para.AddRun()
//	run.SetText("Cell content")
//	cell.SetBackground(0xFFFF00) // 黄色背景
type Cell interface {
	// AddParagraph 向单元格添加一个新段落。
	// 如果操作失败，返回错误。
	AddParagraph() (Paragraph, error)

	// Paragraphs 返回单元格中的所有段落。
	// 返回的切片是只读的，不应被修改。
	Paragraphs() []Paragraph

	// Text 返回单元格中的所有文本内容。
	// 多个段落的文本会被连接起来。
	Text() string

	// MergeWith 将当前单元格与另一个单元格合并。
	// 另一个单元格必须在当前单元格的右侧或下方。
	// 如果操作失败，返回错误。
	MergeWith(other Cell) error

	// SetBackground 设置单元格的背景颜色。
	// color 是 RGB 颜色值，格式：0xRRGGBB。
	// 如果操作失败，返回错误。
	SetBackground(color uint64) error

	// SetWidth 设置单元格的宽度。
	// width 是宽度值。
	// unit 是单位："pct"（百分比）或 "dxa"（缇）。
	// 如果操作失败，返回错误。
	SetWidth(width float64, unit string) error

	// Width 返回单元格的宽度。
	Width() float64

	// VerticalAlignment 返回单元格的垂直对齐方式。
	VerticalAlignment() VerticalAlignment

	// SetVerticalAlignment 设置单元格的垂直对齐方式。
	// alignment 可以是：Top, Center, Bottom
	// 如果操作失败，返回错误。
	SetVerticalAlignment(alignment VerticalAlignment) error

	// SetBorders 设置单元格的边框样式。
	// 如果操作失败，返回错误。
	SetBorders(style BorderStyle) error

	// RowSpan 返回单元格的行跨度（合并的行数）。
	RowSpan() int

	// ColSpan 返回单元格的列跨度（合并的列数）。
	ColSpan() int

	// IsMerged 返回单元格是否已被合并到其他单元格中。
	// 如果单元格被合并，它不应被写入文档。
	IsMerged() bool

	// GetVerticalMerge 返回垂直合并状态。
	// 返回值：""（无合并）, "restart"（合并开始）, "continue"（合并继续）。
	GetVerticalMerge() string

	// SetColSpan 设置单元格的列跨度。
	// 这是内部方法，用于解析器设置从文档读取的合并信息。
	SetColSpan(span int) error

	// SetVerticalMerge 设置垂直合并状态。
	// 这是内部方法，用于解析器设置从文档读取的合并信息。
	SetVerticalMerge(vMerge string) error
}
