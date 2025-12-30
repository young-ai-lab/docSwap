package core

import (
	"sync"

	"github.com/zhangyang/docSwap/domain"
)

// section 是 Section 接口的内部实现。
type section struct {
	mu          sync.RWMutex
	pageSize    domain.PageSize
	margins     domain.PageMargins
	orientation domain.PageOrientation
	headers     map[domain.HeaderType]domain.Header
	footers     map[domain.FooterType]domain.Footer
}

// header 是 Header 接口的内部实现。
type header struct {
	paragraphs []domain.Paragraph
}

// footer 是 Footer 接口的内部实现。
type footer struct {
	paragraphs []domain.Paragraph
}

// NewSection 创建一个新的节实例。
func NewSection() domain.Section {
	return &section{
		pageSize:    domain.PageSizeA4,
		margins:     domain.NormalMargins,
		orientation: domain.Portrait,
		headers:     make(map[domain.HeaderType]domain.Header),
		footers:     make(map[domain.FooterType]domain.Footer),
	}
}

// SetPageSize 设置页面大小。
func (s *section) SetPageSize(size domain.PageSize) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pageSize = size
	return nil
}

// SetMargins 设置页边距。
func (s *section) SetMargins(margins domain.PageMargins) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.margins = margins
	return nil
}

// Header 返回页眉。
func (s *section) Header(headerType domain.HeaderType) (domain.Header, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if header, exists := s.headers[headerType]; exists {
		return header, nil
	}

	// 创建新页眉
	header := &header{
		paragraphs: make([]domain.Paragraph, 0),
	}
	s.headers[headerType] = header
	return header, nil
}

// Footer 返回页脚。
func (s *section) Footer(footerType domain.FooterType) (domain.Footer, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if footer, exists := s.footers[footerType]; exists {
		return footer, nil
	}

	// 创建新页脚
	footer := &footer{
		paragraphs: make([]domain.Paragraph, 0),
	}
	s.footers[footerType] = footer
	return footer, nil
}

// PageSize 返回页面大小。
func (s *section) PageSize() domain.PageSize {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.pageSize
}

// Margins 返回页边距。
func (s *section) Margins() domain.PageMargins {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.margins
}

// Orientation 返回页面方向。
func (s *section) Orientation() domain.PageOrientation {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.orientation
}

// SetOrientation 设置页面方向。
func (s *section) SetOrientation(orientation domain.PageOrientation) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.orientation = orientation
	return nil
}

// ========== Header 方法 ==========

// AddParagraph 向页眉添加一个段落。
func (h *header) AddParagraph() (domain.Paragraph, error) {
	para := NewParagraph()
	h.paragraphs = append(h.paragraphs, para)
	return para, nil
}

// Paragraphs 返回页眉中的所有段落。
func (h *header) Paragraphs() []domain.Paragraph {
	result := make([]domain.Paragraph, len(h.paragraphs))
	copy(result, h.paragraphs)
	return result
}

// IsEmpty 返回页眉是否为空。
func (h *header) IsEmpty() bool {
	return len(h.paragraphs) == 0
}

// ========== Footer 方法 ==========

// AddParagraph 向页脚添加一个段落。
func (f *footer) AddParagraph() (domain.Paragraph, error) {
	para := NewParagraph()
	f.paragraphs = append(f.paragraphs, para)
	return para, nil
}

// Paragraphs 返回页脚中的所有段落。
func (f *footer) Paragraphs() []domain.Paragraph {
	result := make([]domain.Paragraph, len(f.paragraphs))
	copy(result, f.paragraphs)
	return result
}

// IsEmpty 返回页脚是否为空。
func (f *footer) IsEmpty() bool {
	return len(f.paragraphs) == 0
}
