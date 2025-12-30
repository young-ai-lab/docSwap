package core

import (
	"fmt"
	"sync"

	"github.com/zhangyang/docSwap/domain"
)

// numbering 是 Numbering 接口的内部实现。
type numbering struct {
	mu     sync.RWMutex
	id     int
	typ    domain.NumberingType
	levels []domain.NumberingLevel
}

// NewNumbering 创建一个新的编号定义。
func NewNumbering(id int) domain.Numbering {
	return &numbering{
		id:     id,
		typ:    domain.NumberingTypeDecimal,
		levels: make([]domain.NumberingLevel, 0),
	}
}

// ID 返回编号定义的 ID。
func (n *numbering) ID() int {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return n.id
}

// SetID 设置编号定义的 ID。
func (n *numbering) SetID(id int) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.id = id
	return nil
}

// Type 返回编号类型。
func (n *numbering) Type() domain.NumberingType {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return n.typ
}

// SetType 设置编号类型。
func (n *numbering) SetType(typ domain.NumberingType) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.typ = typ
	return nil
}

// Levels 返回所有编号级别。
func (n *numbering) Levels() []domain.NumberingLevel {
	n.mu.RLock()
	defer n.mu.RUnlock()
	result := make([]domain.NumberingLevel, len(n.levels))
	copy(result, n.levels)
	return result
}

// AddLevel 添加一个新的编号级别。
func (n *numbering) AddLevel(level int) (domain.NumberingLevel, error) {
	n.mu.Lock()
	defer n.mu.Unlock()

	// 检查级别是否已存在
	for _, lvl := range n.levels {
		if lvl.Level() == level {
			return nil, fmt.Errorf("level %d already exists", level)
		}
	}

	lvl := newNumberingLevel(level)
	n.levels = append(n.levels, lvl)
	return lvl, nil
}

// Level 返回指定级别的编号级别。
func (n *numbering) Level(level int) domain.NumberingLevel {
	n.mu.RLock()
	defer n.mu.RUnlock()

	for _, lvl := range n.levels {
		if lvl.Level() == level {
			return lvl
		}
	}
	return nil
}

// numberingLevel 是 NumberingLevel 接口的内部实现。
type numberingLevel struct {
	mu        sync.RWMutex
	level     int
	format    string
	start     int
	text      string
	alignment domain.Alignment
}

// newNumberingLevel 创建一个新的编号级别。
func newNumberingLevel(level int) *numberingLevel {
	return &numberingLevel{
		level:     level,
		format:    "%1.",
		start:     1,
		text:      "",
		alignment: domain.AlignmentLeft,
	}
}

// Level 返回级别编号。
func (nl *numberingLevel) Level() int {
	nl.mu.RLock()
	defer nl.mu.RUnlock()
	return nl.level
}

// Format 返回编号格式。
func (nl *numberingLevel) Format() string {
	nl.mu.RLock()
	defer nl.mu.RUnlock()
	return nl.format
}

// SetFormat 设置编号格式。
func (nl *numberingLevel) SetFormat(format string) error {
	nl.mu.Lock()
	defer nl.mu.Unlock()
	nl.format = format
	return nil
}

// Start 返回起始值。
func (nl *numberingLevel) Start() int {
	nl.mu.RLock()
	defer nl.mu.RUnlock()
	return nl.start
}

// SetStart 设置起始值。
func (nl *numberingLevel) SetStart(start int) error {
	nl.mu.Lock()
	defer nl.mu.Unlock()
	nl.start = start
	return nil
}

// Text 返回编号后的文本。
func (nl *numberingLevel) Text() string {
	nl.mu.RLock()
	defer nl.mu.RUnlock()
	return nl.text
}

// SetText 设置编号后的文本。
func (nl *numberingLevel) SetText(text string) error {
	nl.mu.Lock()
	defer nl.mu.Unlock()
	nl.text = text
	return nil
}

// Alignment 返回编号的对齐方式。
func (nl *numberingLevel) Alignment() domain.Alignment {
	nl.mu.RLock()
	defer nl.mu.RUnlock()
	return nl.alignment
}

// SetAlignment 设置编号的对齐方式。
func (nl *numberingLevel) SetAlignment(alignment domain.Alignment) error {
	nl.mu.Lock()
	defer nl.mu.Unlock()
	nl.alignment = alignment
	return nil
}
