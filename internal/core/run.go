package core

import (
	"sync"

	"github.com/zhangyang/docSwap/domain"
)

// run 是 Run 接口的内部实现。
type run struct {
	mu           sync.RWMutex
	text         string
	bold         bool
	italic       bool
	underline    domain.UnderlineStyle
	fontSize     float64
	fontName     string
	color        uint64
	highlight    uint64
	strike       bool
	doubleStrike bool
	subscript    bool
	superscript  bool
	fields       []domain.Field
}

// NewRun 创建一个新的文本运行实例。
func NewRun() domain.Run {
	return &run{
		bold:         false,
		italic:       false,
		underline:    domain.UnderlineNone,
		fontSize:     22, // 11pt in half-points
		fontName:     domain.FontCalibri,
		color:        domain.Black,
		highlight:    0,
		strike:       false,
		doubleStrike: false,
		subscript:    false,
		superscript:  false,
		fields:       make([]domain.Field, 0),
	}
}

// SetText 设置 Run 的文本内容。
func (r *run) SetText(text string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.text = text
	return nil
}

// Text 返回 Run 的文本内容。
func (r *run) Text() string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.text
}

// AddText 向 Run 追加文本。
func (r *run) AddText(text string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.text += text
	return nil
}

// SetBold 设置文本是否为粗体。
func (r *run) SetBold(bold bool) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.bold = bold
	return nil
}

// SetItalic 设置文本是否为斜体。
func (r *run) SetItalic(italic bool) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.italic = italic
	return nil
}

// SetUnderline 设置文本的下划线样式。
func (r *run) SetUnderline(style domain.UnderlineStyle) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.underline = style
	return nil
}

// SetFontSize 设置字体大小。
func (r *run) SetFontSize(size float64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.fontSize = size
	return nil
}

// SetFont 设置字体名称。
func (r *run) SetFont(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.fontName = name
	return nil
}

// SetColor 设置文本颜色。
func (r *run) SetColor(color uint64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.color = color
	return nil
}

// SetHighlight 设置文本的高亮颜色。
func (r *run) SetHighlight(color uint64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.highlight = color
	return nil
}

// SetStrike 设置文本是否为删除线。
func (r *run) SetStrike(strike bool) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.strike = strike
	return nil
}

// SetDoubleStrike 设置文本是否为双删除线。
func (r *run) SetDoubleStrike(doubleStrike bool) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.doubleStrike = doubleStrike
	return nil
}

// SetSubscript 设置文本是否为下标。
func (r *run) SetSubscript(subscript bool) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.subscript = subscript
	return nil
}

// SetSuperscript 设置文本是否为上标。
func (r *run) SetSuperscript(superscript bool) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.superscript = superscript
	return nil
}

// IsBold 返回文本是否为粗体。
func (r *run) IsBold() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.bold
}

// IsItalic 返回文本是否为斜体。
func (r *run) IsItalic() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.italic
}

// FontSize 返回字体大小。
func (r *run) FontSize() float64 {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.fontSize
}

// Font 返回字体名称。
func (r *run) Font() string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.fontName
}

// Color 返回文本颜色。
func (r *run) Color() uint64 {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.color
}

// AddField 向 Run 添加一个字段。
func (r *run) AddField(field domain.Field) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.fields = append(r.fields, field)
	return nil
}

// Fields 返回 Run 中的所有字段。
func (r *run) Fields() []domain.Field {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]domain.Field, len(r.fields))
	copy(result, r.fields)
	return result
}
