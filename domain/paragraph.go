package domain

// Paragraph 代表文档中的一个段落。
//
// 段落可以包含多个 Run（文本运行），每个 Run 可以有不同的格式。
//
// 示例：
//
//	para, _ := doc.AddParagraph()
//	run1, _ := para.AddRun()
//	run1.SetText("Normal text")
//	run2, _ := para.AddRun()
//	run2.SetText("Bold text")
//	run2.SetBold(true)
type Paragraph interface {
	// AddRun 向段落添加一个新的文本运行。
	// Run 是段落中具有相同样式的文本单元。
	// 如果操作失败，返回错误。
	AddRun() (Run, error)

	// AddText 向段落添加一个包含指定文本的新 Run。
	// 这是 AddRun().SetText() 的便捷方法。
	// 如果操作失败，返回错误。
	AddText(text string) (Run, error)

	// Runs 返回段落中的所有 Run。
	// 返回的切片是只读的，不应被修改。
	Runs() []Run

	// Text 返回段落中的所有文本内容。
	// Run 之间的文本会被连接起来。
	Text() string

	// SetAlignment 设置段落的对齐方式。
	// alignment 可以是：Left, Center, Right, Justify
	// 如果操作失败，返回错误。
	SetAlignment(alignment Alignment) error

	// SetSpacing 设置段前和段后间距。
	// spacing 的单位是磅（points）。
	// 如果操作失败，返回错误。
	SetSpacing(before, after float64) error

	// SetIndent 设置左缩进、右缩进和首行缩进。
	// 单位是磅（points）。
	// 如果操作失败，返回错误。
	SetIndent(left, right, firstLine float64) error

	// SetLineSpacing 设置行距。
	// value 可以是：
	//   - 倍数：1.0（单倍行距）, 1.5（1.5倍行距）, 2.0（双倍行距）
	//   - 固定值：20.0pt（20磅固定行距）
	// 如果操作失败，返回错误。
	SetLineSpacing(value string) error

	// Style 返回段落的样式名称。
	// 样式可以是预定义样式（如 "Normal", "Heading1"）或自定义样式。
	Style() string

	// SetStyle 设置段落的样式。
	// style 是样式名称。
	// 如果操作失败，返回错误。
	SetStyle(style string) error

	// AddImage 向段落添加一个图片。
	// path 是图片文件的路径。
	// 返回 Image 接口。
	// 如果操作失败，返回错误。
	AddImage(path string) (Image, error)

	// Images 返回段落中的所有图片。
	// 返回的切片是只读的，不应被修改。
	Images() []Image

	// AddTable 向段落添加一个表格。
	// rows 和 cols 指定表格的行数和列数。
	// 如果操作失败，返回错误。
	AddTable(rows, cols int) (Table, error)

	// SetNumbering 设置段落的编号。
	// ref 指定使用哪个编号定义的哪个级别。
	// 如果操作失败，返回错误。
	//
	// 示例：
	//
	//	// 创建编号定义
	//	num, _ := doc.AddNumbering()
	//	num.SetType(domain.NumberingTypeDecimal)
	//
	//	// 在段落中应用编号
	//	para.SetNumbering(domain.NumberingReference{
	//	    ID: num.ID(),
	//	    Level: 0,  // 第1级
	//	})
	SetNumbering(ref NumberingReference) error

	// Numbering 返回段落的编号引用。
	// 如果段落没有编号，返回零值。
	Numbering() NumberingReference

	// AddBreak 向段落添加一个分隔符。
	// breakType 可以是：Page, Column, Line
	// 如果操作失败，返回错误。
	AddBreak(breakType BreakType) error

	// Breaks 返回段落中的所有分隔符。
	// 返回的切片是只读的，不应被修改。
	Breaks() []BreakType
}
