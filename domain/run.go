package domain

// Run 代表段落中的一个文本运行。
//
// Run 是具有相同样式的文本单元。例如，一个段落可能包含多个 Run：
// "Hello " (正常), "World" (粗体), "!" (斜体)
//
// 示例：
//
//	run, _ := para.AddRun()
//	run.SetText("Hello, World!")
//	run.SetBold(true)
//	run.SetColor(0xFF0000) // 红色
type Run interface {
	// SetText 设置 Run 的文本内容。
	// 如果操作失败，返回错误。
	SetText(text string) error

	// Text 返回 Run 的文本内容。
	Text() string

	// AddText 向 Run 追加文本。
	// 如果操作失败，返回错误。
	AddText(text string) error

	// SetBold 设置文本是否为粗体。
	// 如果操作失败，返回错误。
	SetBold(bold bool) error

	// SetItalic 设置文本是否为斜体。
	// 如果操作失败，返回错误。
	SetItalic(italic bool) error

	// SetUnderline 设置文本的下划线样式。
	// style 可以是：None, Single, Double, Dotted, Dashed
	// 如果操作失败，返回错误。
	SetUnderline(style UnderlineStyle) error

	// SetFontSize 设置字体大小。
	// size 的单位是半磅（half-points）。
	// 例如：24 表示 12pt，22 表示 11pt。
	// 如果操作失败，返回错误。
	SetFontSize(size float64) error

	// SetFont 设置字体名称。
	// name 是字体名称，如 "Arial", "Calibri", "Times New Roman"。
	// 如果操作失败，返回错误。
	SetFont(name string) error

	// SetColor 设置文本颜色。
	// color 是 RGB 颜色值，格式：0xRRGGBB。
	// 例如：0xFF0000（红色）, 0x00FF00（绿色）, 0x0000FF（蓝色）。
	// 如果操作失败，返回错误。
	SetColor(color uint64) error

	// SetHighlight 设置文本的高亮颜色。
	// color 是 RGB 颜色值，格式：0xRRGGBB。
	// 如果操作失败，返回错误。
	SetHighlight(color uint64) error

	// SetStrike 设置文本是否为删除线。
	// 如果操作失败，返回错误。
	SetStrike(strike bool) error

	// SetDoubleStrike 设置文本是否为双删除线。
	// 如果操作失败，返回错误。
	SetDoubleStrike(doubleStrike bool) error

	// SetSubscript 设置文本是否为下标。
	// 如果操作失败，返回错误。
	SetSubscript(subscript bool) error

	// SetSuperscript 设置文本是否为上标。
	// 如果操作失败，返回错误。
	SetSuperscript(superscript bool) error

	// IsBold 返回文本是否为粗体。
	IsBold() bool

	// IsItalic 返回文本是否为斜体。
	IsItalic() bool

	// FontSize 返回字体大小。
	FontSize() float64

	// Font 返回字体名称。
	Font() string

	// Color 返回文本颜色。
	Color() uint64

	// AddField 向 Run 添加一个字段。
	// 字段可以用于页码、目录等动态内容。
	// 如果操作失败，返回错误。
	AddField(field Field) error

	// Fields 返回 Run 中的所有字段。
	// 返回的切片是只读的，不应被修改。
	Fields() []Field
}
