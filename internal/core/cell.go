package core

import (
	"fmt"
	"sync"

	"github.com/zhangyang/docSwap/domain"
)

// cell 是 Cell 接口的内部实现。
type cell struct {
	mu                sync.RWMutex
	paragraphs        []domain.Paragraph
	background        uint64
	width             float64
	widthUnit         string
	verticalAlignment domain.VerticalAlignment
	rowSpan           int
	colSpan           int
	vMerge            string // 垂直合并标记："", "restart", "continue"
	hMerge            bool   // 水平合并标记：是否被合并
}

// NewCell 创建一个新的单元格实例。
func NewCell() domain.Cell {
	return &cell{
		paragraphs:        make([]domain.Paragraph, 0),
		background:        0xFFFFFF, // 默认白色背景
		width:             0,
		widthUnit:         "pct",
		verticalAlignment: domain.VerticalAlignmentTop,
		rowSpan:           1,
		colSpan:           1,
		vMerge:            "",     // 无垂直合并
		hMerge:            false,  // 无水平合并
	}
}

// AddParagraph 向单元格添加一个新段落。
func (c *cell) AddParagraph() (domain.Paragraph, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	para := NewParagraph()
	c.paragraphs = append(c.paragraphs, para)
	return para, nil
}

// Paragraphs 返回单元格中的所有段落。
func (c *cell) Paragraphs() []domain.Paragraph {
	c.mu.RLock()
	defer c.mu.RUnlock()

	result := make([]domain.Paragraph, len(c.paragraphs))
	copy(result, c.paragraphs)
	return result
}

// Text 返回单元格中的所有文本内容。
func (c *cell) Text() string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	var text string
	for _, para := range c.paragraphs {
		text += para.Text()
	}
	return text
}

// MergeWith 将当前单元格与另一个单元格合并。
// 另一个单元格必须在当前单元格的右侧或下方。
func (c *cell) MergeWith(other domain.Cell) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// 类型断言，获取内部的 cell 实例以访问字段
	otherCell, ok := other.(*cell)
	if !ok {
		return fmt.Errorf("无法合并单元格：类型不匹配")
	}

	otherCell.mu.Lock()
	defer otherCell.mu.Unlock()

	// 简化实现：标记其他单元格为被合并
	// 设置 hMerge 标记表示这个单元格被水平合并
	otherCell.hMerge = true

	// 增加当前单元格的列跨度
	c.colSpan += otherCell.colSpan

	return nil
}

// SetBackground 设置单元格的背景颜色。
func (c *cell) SetBackground(color uint64) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.background = color
	return nil
}

// SetWidth 设置单元格的宽度。
func (c *cell) SetWidth(width float64, unit string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.width = width
	c.widthUnit = unit
	return nil
}

// Width 返回单元格的宽度。
func (c *cell) Width() float64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.width
}

// VerticalAlignment 返回单元格的垂直对齐方式。
func (c *cell) VerticalAlignment() domain.VerticalAlignment {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.verticalAlignment
}

// SetVerticalAlignment 设置单元格的垂直对齐方式。
func (c *cell) SetVerticalAlignment(alignment domain.VerticalAlignment) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.verticalAlignment = alignment
	return nil
}

// SetBorders 设置单元格的边框样式。
func (c *cell) SetBorders(style domain.BorderStyle) error {
	// TODO: 实现边框设置
	return nil
}

// RowSpan 返回单元格的行跨度。
func (c *cell) RowSpan() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.rowSpan
}

// ColSpan 返回单元格的列跨度。
func (c *cell) ColSpan() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.colSpan
}

// IsMerged 返回单元格是否已被合并到其他单元格中。
func (c *cell) IsMerged() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.hMerge
}

// GetVerticalMerge 返回垂直合并状态。
func (c *cell) GetVerticalMerge() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.vMerge
}

// SetColSpan 设置单元格的列跨度。
func (c *cell) SetColSpan(span int) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.colSpan = span
	return nil
}

// SetVerticalMerge 设置垂直合并状态。
func (c *cell) SetVerticalMerge(vMerge string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.vMerge = vMerge
	return nil
}
