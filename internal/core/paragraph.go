package core

import (
	"fmt"
	"sync"

	"github.com/zhangyang/docSwap/domain"
)

// paragraph 是 Paragraph 接口的内部实现。
type paragraph struct {
	mu            sync.RWMutex
	alignment     domain.Alignment
	spacingBefore float64
	spacingAfter  float64
	indentLeft    float64
	indentRight   float64
	indentFirst   float64
	lineSpacing   string
	style         string
	runs          []domain.Run
	numbering     domain.NumberingReference // 编号引用
	images        []domain.Image            // 图片列表
	breaks        []domain.BreakType        // 分隔符列表
}

// NewParagraph 创建一个新段落实例。
func NewParagraph() domain.Paragraph {
	return &paragraph{
		alignment:     domain.AlignmentLeft,
		spacingBefore: 0,
		spacingAfter:  0,
		indentLeft:    0,
		indentRight:   0,
		indentFirst:   0,
		lineSpacing:   "1.0",
		style:         domain.StyleNormal,
		runs:          make([]domain.Run, 0),
		images:        make([]domain.Image, 0),
		breaks:        make([]domain.BreakType, 0),
	}
}

// AddRun 向段落添加一个新的文本运行。
func (p *paragraph) AddRun() (domain.Run, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	run := NewRun()
	p.runs = append(p.runs, run)
	return run, nil
}

// AddText 向段落添加一个包含指定文本的新 Run。
func (p *paragraph) AddText(text string) (domain.Run, error) {
	run, err := p.AddRun()
	if err != nil {
		return nil, err
	}

	err = run.SetText(text)
	if err != nil {
		return nil, err
	}

	return run, nil
}

// Runs 返回段落中的所有 Run。
func (p *paragraph) Runs() []domain.Run {
	p.mu.RLock()
	defer p.mu.RUnlock()

	result := make([]domain.Run, len(p.runs))
	copy(result, p.runs)
	return result
}

// Text 返回段落中的所有文本内容。
func (p *paragraph) Text() string {
	p.mu.RLock()
	defer p.mu.RUnlock()

	var text string
	for _, run := range p.runs {
		text += run.Text()
	}
	return text
}

// SetAlignment 设置段落的对齐方式。
func (p *paragraph) SetAlignment(alignment domain.Alignment) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.alignment = alignment
	return nil
}

// SetSpacing 设置段前和段后间距。
func (p *paragraph) SetSpacing(before, after float64) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.spacingBefore = before
	p.spacingAfter = after
	return nil
}

// SetIndent 设置左缩进、右缩进和首行缩进。
func (p *paragraph) SetIndent(left, right, firstLine float64) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.indentLeft = left
	p.indentRight = right
	p.indentFirst = firstLine
	return nil
}

// SetLineSpacing 设置行距。
func (p *paragraph) SetLineSpacing(value string) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.lineSpacing = value
	return nil
}

// Style 返回段落的样式名称。
func (p *paragraph) Style() string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.style
}

// SetStyle 设置段落的样式。
func (p *paragraph) SetStyle(style string) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.style = style
	return nil
}

// AddImage 向段落添加一个图片。
func (p *paragraph) AddImage(path string) (domain.Image, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	img := NewImage(path)
	p.images = append(p.images, img)
	return img, nil
}

// Images 返回段落中的所有图片。
func (p *paragraph) Images() []domain.Image {
	p.mu.RLock()
	defer p.mu.RUnlock()

	result := make([]domain.Image, len(p.images))
	copy(result, p.images)
	return result
}

// AddTable 向段落添加一个表格。
func (p *paragraph) AddTable(rows, cols int) (domain.Table, error) {
	// TODO: 实现表格添加
	return nil, fmt.Errorf("not implemented yet")
}

// SetNumbering 设置段落的编号。
func (p *paragraph) SetNumbering(ref domain.NumberingReference) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.numbering = ref
	return nil
}

// Numbering 返回段落的编号引用。
func (p *paragraph) Numbering() domain.NumberingReference {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.numbering
}

// AddBreak 向段落添加一个分隔符。
func (p *paragraph) AddBreak(breakType domain.BreakType) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.breaks = append(p.breaks, breakType)
	return nil
}

// Breaks 返回段落中的所有分隔符。
func (p *paragraph) Breaks() []domain.BreakType {
	p.mu.RLock()
	defer p.mu.RUnlock()

	result := make([]domain.BreakType, len(p.breaks))
	copy(result, p.breaks)
	return result
}
