// Package pdf 提供 PDF 表格提取功能。
package pdf

import (
	"fmt"
	"math"
	"sort"

	"github.com/zhangyang/docSwap/domain"
)

// TableExtractor PDF 表格提取器。
type TableExtractor struct {
	minRowCount int
	minColCount int
	tolerance   float64
}

// NewTableExtractor 创建新的表格提取器。
func NewTableExtractor() *TableExtractor {
	return &TableExtractor{
		minRowCount: 2,
		minColCount: 2,
		tolerance:   5.0, // 5 points tolerance
	}
}

// ExtractFromPage 从页面提取表格。
func (e *TableExtractor) ExtractFromPage(page domain.PDFPage) ([]domain.Table, error) {
	// TODO: 实现实际的表格提取逻辑
	// 这里需要分析 PDF 的文本布局，识别表格结构

	// 临时实现：返回空列表
	return []domain.Table{}, nil
}

// DetectTableBorders 检测表格边框。
func (e *TableExtractor) DetectTableBorders(page domain.PDFPage) ([]*TableBorder, error) {
	// TODO: 实现 PDF 线条检测
	return []*TableBorder{}, nil
}

// AnalyzeTableStructure 分析表格结构。
func (e *TableExtractor) AnalyzeTableStructure(textBlocks []TextBlock) (*TableStructure, error) {
	if len(textBlocks) == 0 {
		return nil, fmt.Errorf("没有文本块可供分析")
	}

	// 按位置排序文本块
	sort.Slice(textBlocks, func(i, j int) bool {
		if textBlocks[i].Y < textBlocks[j].Y {
			return true
		}
		if textBlocks[i].Y > textBlocks[j].Y {
			return false
		}
		return textBlocks[i].X < textBlocks[j].X
	})

	// 识别行和列
	rows := e.groupByRow(textBlocks)
	cols := e.detectColumns(textBlocks)

	return &TableStructure{
		RowCount: len(rows),
		ColCount: len(cols),
		Rows:     rows,
		Cols:     cols,
	}, nil
}

// groupByRow 将文本块按行分组。
func (e *TableExtractor) groupByRow(blocks []TextBlock) [][]TextBlock {
	var rows [][]TextBlock
	var currentRow []TextBlock
	var currentY float64
	var firstY bool = true

	for _, block := range blocks {
		if firstY {
			currentRow = append(currentRow, block)
			currentY = block.Y
			firstY = false
			continue
		}

		if math.Abs(block.Y-currentY) < e.tolerance {
			// 同一行
			currentRow = append(currentRow, block)
		} else {
			// 新行
			if len(currentRow) > 0 {
				rows = append(rows, currentRow)
			}
			currentRow = []TextBlock{block}
			currentY = block.Y
		}
	}

	// 添加最后一行
	if len(currentRow) > 0 {
		rows = append(rows, currentRow)
	}

	return rows
}

// detectColumns 检测列位置。
func (e *TableExtractor) detectColumns(blocks []TextBlock) []float64 {
	xPositions := make(map[float64]bool)

	for _, block := range blocks {
		// 对相近的 X 坐标进行聚合
		found := false
		for x := range xPositions {
			if math.Abs(block.X-x) < e.tolerance {
				found = true
				break
			}
		}
		if !found {
			xPositions[block.X] = true
		}
	}

	var cols []float64
	for x := range xPositions {
		cols = append(cols, x)
	}

	sort.Float64s(cols)
	return cols
}

// TextBlock 文本块（用于表格分析）。
type TextBlock struct {
	X      float64 // X 坐标
	Y      float64 // Y 坐标
	Width  float64 // 宽度
	Height float64 // 高度
	Text   string  // 文本内容
}

// TableBorder 表格边框。
type TableBorder struct {
	X      float64
	Y      float64
	Width  float64
	Height float64
	Horizontal bool
}

// TableStructure 表格结构。
type TableStructure struct {
	RowCount int
	ColCount int
	Rows     [][]TextBlock
	Cols     []float64
}

// CreateTableFromStructure 从结构创建表格。
func (e *TableExtractor) CreateTableFromStructure(structure *TableStructure) domain.Table {
	// TODO: 实现从结构创建 domain.Table 的逻辑
	return nil
}
