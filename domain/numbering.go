package domain

// Numbering 代表文档的编号定义。
//
// 编号用于创建有序列表（1, 2, 3...）和无序列表（项目符号）。
type Numbering interface {
	// ID 返回编号定义的唯一标识符。
	ID() int

	// SetID 设置编号定义的 ID。
	SetID(id int) error

	// Type 返回编号类型（数字、字母、罗马数字、项目符号等）。
	Type() NumberingType

	// SetType 设置编号类型。
	SetType(numberingType NumberingType) error

	// Levels 返回所有编号级别（1级、2级、3级等）。
	Levels() []NumberingLevel

	// AddLevel 添加一个新的编号级别。
	// level 从 0 开始（0表示第1级，1表示第2级，以此类推）。
	AddLevel(level int) (NumberingLevel, error)

	// Level 返回指定级别的编号级别。
	// 如果级别不存在，返回 nil。
	Level(level int) NumberingLevel
}

// NumberingType 编号类型。
type NumberingType string

const (
	NumberingTypeDecimal      NumberingType = "decimal"       // 十进制数字 (1, 2, 3)
	NumberingTypeLowerRoman   NumberingType = "lowerRoman"    // 小写罗马数字 (i, ii, iii)
	NumberingTypeUpperRoman   NumberingType = "upperRoman"    // 大写罗马数字 (I, II, III)
	NumberingTypeLowerLetter  NumberingType = "lowerLetter"   // 小写字母 (a, b, c)
	NumberingTypeUpperLetter  NumberingType = "upperLetter"   // 大写字母 (A, B, C)
	NumberingTypeBullet       NumberingType = "bullet"        // 项目符号
	NumberingTypeNone         NumberingType = "none"          // 无编号
)

// NumberingLevel 编号级别定义。
//
// 每个级别定义了该级别的编号格式、起始值、文本对齐等。
type NumberingLevel interface {
	// Level 返回级别编号（0-8）。
	Level() int

	// Format 返回编号格式字符串。
	// 例如："%1." 表示 "1.", "%1." 表示 "(1)", "•" 表示项目符号
	Format() string

	// SetFormat 设置编号格式。
	SetFormat(format string) error

	// Start 返回起始值。
	// 例如：1 表示从 1 开始
	Start() int

	// SetStart 设置起始值。
	SetStart(start int) error

	// Text 返回编号后的文本。
	Text() string

	// SetText 设置编号后的文本。
	// 例如：". " 表示在编号后添加点号和空格
	SetText(text string) error

	// Alignment 返回编号的对齐方式。
	Alignment() Alignment

	// SetAlignment 设置编号的对齐方式。
	SetAlignment(alignment Alignment) error
}

// NumberingReference 段落对编号的引用。
//
// 这个结构告诉段落使用哪个编号定义的哪个级别。
type NumberingReference struct {
	ID    int     // 编号定义的 ID
	Level int     // 编号级别（0-8）
}
