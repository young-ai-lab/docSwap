package core

import (
	"fmt"
	"sync"

	"github.com/zhangyang/docSwap/domain"
)

// table 是 Table 接口的内部实现。
type table struct {
	mu     sync.RWMutex
	rows   []domain.Row
	style  domain.TableStyle
	width  float64
	widthUnit string
}

// row 是 Row 接口的内部实现。
type row struct {
	mu      sync.RWMutex
	cells   []domain.Cell
	height  float64
	heightRule string
}

// NewTable 创建一个新的表格实例。
func NewTable(rows, cols int) domain.Table {
	t := &table{
		rows:      make([]domain.Row, 0, rows),
		style:     domain.TableStyleGrid,
		width:     0,
		widthUnit: "pct",
	}

	// 创建指定数量的行和单元格
	for i := 0; i < rows; i++ {
		row := &row{
			cells:       make([]domain.Cell, 0, cols),
			height:      0,
			heightRule:  "atLeast",
		}

		// 为每行创建单元格
		for j := 0; j < cols; j++ {
			cell := NewCell()
			row.cells = append(row.cells, cell)
		}

		t.rows = append(t.rows, row)
	}

	return t
}

// Rows 返回表格中的所有行。
func (t *table) Rows() []domain.Row {
	t.mu.RLock()
	defer t.mu.RUnlock()

	result := make([]domain.Row, len(t.rows))
	copy(result, t.rows)
	return result
}

// Row 返回指定索引的行。
func (t *table) Row(index int) domain.Row {
	t.mu.RLock()
	defer t.mu.RUnlock()

	if index < 0 || index >= len(t.rows) {
		return nil
	}

	return t.rows[index]
}

// AddRow 向表格添加一个新行。
func (t *table) AddRow() (domain.Row, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	// 获取第一行的列数
	cols := 0
	if len(t.rows) > 0 {
		firstRow := t.rows[0]
		if rw, ok := firstRow.(*row); ok {
			rw.mu.RLock()
			cols = len(rw.cells)
			rw.mu.RUnlock()
		}
	}

	// 创建新行
	newRow := &row{
		cells:      make([]domain.Cell, 0, cols),
		height:     0,
		heightRule: "atLeast",
	}

	// 创建单元格
	for i := 0; i < cols; i++ {
		cell := NewCell()
		newRow.cells = append(newRow.cells, cell)
	}

	t.rows = append(t.rows, newRow)
	return newRow, nil
}

// RemoveRow 移除指定索引的行。
func (t *table) RemoveRow(index int) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if index < 0 || index >= len(t.rows) {
		return fmt.Errorf("row index out of range: %d", index)
	}

	// 删除指定行
	t.rows = append(t.rows[:index], t.rows[index+1:]...)
	return nil
}

// SetStyle 设置表格的样式。
func (t *table) SetStyle(style domain.TableStyle) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.style = style
	return nil
}

// Style 返回表格的样式。
func (t *table) Style() domain.TableStyle {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.style
}

// SetBorders 设置表格的边框样式。
func (t *table) SetBorders(style domain.BorderStyle) error {
	// TODO: 实现边框设置
	return fmt.Errorf("not implemented yet")
}

// RowCount 返回表格的行数。
func (t *table) RowCount() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return len(t.rows)
}

// ColumnCount 返回表格的列数。
func (t *table) ColumnCount() int {
	t.mu.RLock()
	defer t.mu.RUnlock()

	if len(t.rows) == 0 {
		return 0
	}

	firstRow := t.rows[0]
	if rw, ok := firstRow.(*row); ok {
		rw.mu.RLock()
		defer rw.mu.RUnlock()
		return len(rw.cells)
	}

	return 0
}

// Width 返回表格的宽度。
func (t *table) Width() float64 {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.width
}

// SetWidth 设置表格的宽度。
func (t *table) SetWidth(width float64, unit string) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.width = width
	t.widthUnit = unit
	return nil
}

// ========== Row 方法 ==========

// Cells 返回行中的所有单元格。
func (r *row) Cells() []domain.Cell {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]domain.Cell, len(r.cells))
	copy(result, r.cells)
	return result
}

// Cell 返回指定索引的单元格。
func (r *row) Cell(index int) domain.Cell {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if index < 0 || index >= len(r.cells) {
		return nil
	}

	return r.cells[index]
}

// AddCell 向行添加一个新单元格。
func (r *row) AddCell() (domain.Cell, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	cell := NewCell()
	r.cells = append(r.cells, cell)
	return cell, nil
}

// RemoveCell 移除指定索引的单元格。
func (r *row) RemoveCell(index int) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if index < 0 || index >= len(r.cells) {
		return fmt.Errorf("cell index out of range: %d", index)
	}

	r.cells = append(r.cells[:index], r.cells[index+1:]...)
	return nil
}

// Height 返回行高。
func (r *row) Height() float64 {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.height
}

// SetHeight 设置行高。
func (r *row) SetHeight(height float64, rule string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.height = height
	r.heightRule = rule
	return nil
}
