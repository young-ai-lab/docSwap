package domain

// Field 代表文档中的一个字段。
//
// 字段用于动态内容，如页码、目录、超链接等。
//
// 示例：
//
//	run.AddField(docx.NewPageNumberField())
type Field interface {
	// Type 返回字段的类型。
	Type() FieldType

	// Code 返回字段的代码。
	// 用于高级场景，大多数情况下不需要直接使用。
	Code() string
}

// FieldType 字段类型。
type FieldType string

const (
	FieldTypePageNumber   FieldType = "PAGE"   // 页码
	FieldTypePageCount    FieldType = "NUMPAGES" // 总页数
	FieldTypeTOC          FieldType = "TOC"        // 目录
	FieldTypeHyperlink    FieldType = "HYPERLINK"  // 超链接
	FieldTypeStyleRef     FieldType = "STYLEREF"   // 样式引用
	FieldTypePageRef      FieldType = "PAGEREF"    // 页引用
	FieldTypeFormula      FieldType = "FORMULA"    // 公式
)

// BorderStyle 边框样式。
type BorderStyle struct {
	Top    *Border
	Left   *Border
	Bottom *Border
	Right  *Border
}

// Border 单个边框。
type Border struct {
	Width  float64 // 宽度（单位：八分之一磅）
	Color  uint64  // 颜色（RGB）
	Style  string  // 样式：single, double, dashed, dotted
}

// TableStyle 表格样式。
type TableStyle string

const (
	TableStyleNone           TableStyle = "None"             // 无样式
	TableStyleGrid           TableStyle = "TableGrid"         // 网格
	TableStyleLightShading   TableStyle = "LightShading"     // 浅底纹
	TableStyleLightList      TableStyle = "LightList"        // 浅色列表
	TableStyleMediumShading  TableStyle = "MediumShading"    // 中等底纹
	TableStyleMediumList     TableStyle = "MediumList"       // 中等列表
	TableStyleDarkShading    TableStyle = "DarkShading"      // 深底纹
	TableStyleDarkList       TableStyle = "DarkList"         // 深色列表
)

// NewBorderStyle 创建一个边框样式。
func NewBorderStyle(width float64, color uint64, style string) *Border {
	return &Border{
		Width: width,
		Color: color,
		Style: style,
	}
}

// NewTableBorderStyle 创建表格边框样式（四周相同）。
func NewTableBorderStyle(width float64, color uint64, style string) BorderStyle {
	border := NewBorderStyle(width, color, style)
	return BorderStyle{
		Top:    border,
		Left:   border,
		Bottom: border,
		Right:  border,
	}
}
