package domain

// Table 代表文档中的一个表格。
//
// 表格由行和列组成，每个单元格可以包含段落和其他内容。
//
// 示例：
//
//	table, _ := doc.AddTable(3, 2) // 3行2列
//	cell := table.Row(0).Cell(0)
//	para, _ := cell.AddParagraph()
//	run, _ := para.AddRun()
//	run.SetText("Header")
type Table interface {
	// Rows 返回表格中的所有行。
	// 返回的切片是只读的，不应被修改。
	Rows() []Row

	// Row 返回指定索引的行。
	// 索引从 0 开始。
	// 如果索引超出范围，返回 nil。
	Row(index int) Row

	// AddRow 向表格添加一个新行。
	// 如果操作失败，返回错误。
	AddRow() (Row, error)

	// RemoveRow 移除指定索引的行。
	// 如果操作失败，返回错误。
	RemoveRow(index int) error

	// SetStyle 设置表格的样式。
	// style 可以是预定义样式（如 TableStyleGrid, TableStyleLightShading）
	// 或自定义样式名称。
	// 如果操作失败，返回错误。
	SetStyle(style TableStyle) error

	// Style 返回表格的样式。
	Style() TableStyle

	// SetBorders 设置表格的边框样式。
	// 如果操作失败，返回错误。
	SetBorders(style BorderStyle) error

	// RowCount 返回表格的行数。
	RowCount() int

	// ColumnCount 返回表格的列数。
	// 注意：如果表格有合并的单元格，返回的值可能不准确。
	ColumnCount() int

	// Width 返回表格的宽度。
	// 单位取决于表格的宽度设置（可能是百分比或绝对值）。
	Width() float64

	// SetWidth 设置表格的宽度。
	// width 是宽度值。
	// unit 是单位："pct"（百分比）或 "dxa"（缇，twip）。
	// 如果操作失败，返回错误。
	SetWidth(width float64, unit string) error
}

// Row 代表表格中的一行。
type Row interface {
	// Cells 返回行中的所有单元格。
	// 返回的切片是只读的，不应被修改。
	Cells() []Cell

	// Cell 返回指定索引的单元格。
	// 索引从 0 开始。
	// 如果索引超出范围，返回 nil。
	Cell(index int) Cell

	// AddCell 向行添加一个新单元格。
	// 如果操作失败，返回错误。
	AddCell() (Cell, error)

	// RemoveCell 移除指定索引的单元格。
	// 如果操作失败，返回错误。
	RemoveCell(index int) error

	// Height 返回行高。
	// 单位是磅（points）。
	Height() float64

	// SetHeight 设置行高。
	// height 是高度值。
	// rule 是高度规则："atLeast"（最小）或 "exact"（精确）。
	// 如果操作失败，返回错误。
	SetHeight(height float64, rule string) error
}
