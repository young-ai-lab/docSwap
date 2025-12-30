// Package pdf 提供 pdfcpu 和 dslipak/pdf 集成的 PDF 解析实现。
package pdf

import (
	"fmt"
	"io"
	"os"

	"github.com/dslipak/pdf"
	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/zhangyang/docSwap/domain"
)

// PDFCPUParser 基于 pdfcpu 的 PDF 解析器实现。
type PDFCPUParser struct {
	// 不需要 config 字段，使用默认配置
}

// NewPDFCPUParser 创建新的 pdfcpu 解析器。
func NewPDFCPUParser() *PDFCPUParser {
	return &PDFCPUParser{}
}

// Parse 解析 PDF 文件。
func (p *PDFCPUParser) Parse(path string) (domain.PDFDocument, error) {
	// 使用 pdfcpu 读取 PDF 以获取元数据
	ctx, err := api.ReadContextFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取 PDF 文件失败: %w", err)
	}

	// 使用 dslipak/pdf 进行文本提取和页面信息
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("打开 PDF 文件失败: %w", err)
	}
	defer f.Close()

	// 获取文件大小
	fileInfo, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("获取文件信息失败: %w", err)
	}

	pdfReader, err := pdf.NewReader(f, fileInfo.Size())
	if err != nil {
		return nil, fmt.Errorf("创建 PDF reader 失败: %w", err)
	}

	// 创建 PDF 文档
	doc := &pdfcpuDocument{
		ctx:       ctx,
		path:      path,
		pages:     make([]domain.PDFPage, 0),
		pdfReader: pdfReader,
	}

	// 提取元数据
	doc.metadata = p.extractMetadata(ctx)

	// 提取页面
	numPages := pdfReader.NumPage()
	for i := 1; i <= numPages; i++ {
		page := &pdfcpuPage{
			pageNumber: i,
			page:       pdfReader.Page(i),
			pdfReader:  pdfReader,
			path:       path,
		}
		doc.pages = append(doc.pages, page)
	}

	return doc, nil
}

// ParseFromBytes 从字节数组解析 PDF。
func (p *PDFCPUParser) ParseFromBytes(data []byte) (domain.PDFDocument, error) {
	// 创建临时文件
	tmpFile, err := os.CreateTemp("", "pdfcpu_*.pdf")
	if err != nil {
		return nil, fmt.Errorf("创建临时文件失败: %w", err)
	}
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	// 写入数据
	if _, err := tmpFile.Write(data); err != nil {
		return nil, fmt.Errorf("写入临时文件失败: %w", err)
	}

	// 从文件解析
	return p.Parse(tmpFile.Name())
}

// ParseFromReader 从 io.Reader 解析 PDF。
func (p *PDFCPUParser) ParseFromReader(reader interface{}) (domain.PDFDocument, error) {
	var r io.Reader

	switch v := reader.(type) {
	case io.Reader:
		r = v
	default:
		return nil, fmt.Errorf("不支持的 reader 类型: %T", reader)
	}

	// 读取所有数据
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("读取 PDF 数据失败: %w", err)
	}

	return p.ParseFromBytes(data)
}

// Validate 验证 PDF 文件是否有效。
func (p *PDFCPUParser) Validate(path string) error {
	// 使用 pdfcpu 验证 PDF
	_, err := api.ReadContextFile(path)
	if err != nil {
		return err
	}

	return nil
}

// extractMetadata 提取 PDF 元数据。
func (p *PDFCPUParser) extractMetadata(ctx *model.Context) *domain.PDFMetadata {
	metadata := &domain.PDFMetadata{
		PageCount: ctx.PageCount,
		Encrypted: ctx.XRefTable.Encrypt != nil,
	}

	// 提取 PDF 信息 - XRefTable 已经解析好了这些字段
	xref := ctx.XRefTable
	metadata.Title = xref.Title
	metadata.Author = xref.Author
	metadata.Subject = xref.Subject
	metadata.Keywords = xref.Keywords
	metadata.Creator = xref.Creator
	metadata.Producer = xref.Producer
	metadata.CreationDate = xref.CreationDate
	metadata.ModDate = xref.ModDate

	return metadata
}

// pdfcpuDocument pdfcpu 实现的 PDF 文档。
type pdfcpuDocument struct {
	ctx       *model.Context
	path      string
	pages     []domain.PDFPage
	metadata  *domain.PDFMetadata
	pdfReader *pdf.Reader
}

// ParseFromPDF 实现 domain.PDFDocument 接口。
func (d *pdfcpuDocument) ParseFromPDF(path string) error {
	return fmt.Errorf("文档已从 PDF 解析，无需再次解析")
}

// ParseFromPDFReader 实现 domain.PDFDocument 接口。
func (d *pdfcpuDocument) ParseFromPDFReader(reader interface{}) error {
	return fmt.Errorf("文档已从 PDF 解析，无需再次解析")
}

// ExtractText 实现 domain.PDFDocument 接口。
func (d *pdfcpuDocument) ExtractText() (string, error) {
	options := domain.DefaultPDFExtractOptions()
	return d.ExtractTextWithOptions(options)
}

// ExtractTextWithOptions 实现 domain.PDFDocument 接口。
func (d *pdfcpuDocument) ExtractTextWithOptions(options *domain.PDFExtractOptions) (string, error) {
	// 使用 dslipak/pdf 提取所有页面的文本
	var result string

	for i := 1; i <= d.pdfReader.NumPage(); i++ {
		page := d.pdfReader.Page(i)
		if page.V.IsNull() {
			return "", fmt.Errorf("页面 %d 不存在", i)
		}

		// 获取字体映射
		fonts := make(map[string]*pdf.Font)
		for _, fontName := range page.Fonts() {
			font := page.Font(fontName)
			fonts[fontName] = &font
		}

		// 提取文本
		text, err := page.GetPlainText(fonts)
		if err != nil {
			return "", fmt.Errorf("提取页面 %d 文本失败: %w", i, err)
		}

		if options.IncludePageNumbers && i > 1 {
			result += fmt.Sprintf("\n--- 第 %d 页 ---\n", i)
		}
		result += text
		if options.Concatenate && i < d.pdfReader.NumPage() {
			result += "\n\n"
		}
	}

	return result, nil
}

// ExtractTables 实现 domain.PDFDocument 接口。
func (d *pdfcpuDocument) ExtractTables() ([]domain.Table, error) {
	// TODO: 实现 PDF 表格提取
	// 这需要更复杂的布局分析
	return []domain.Table{}, nil
}

// ExtractImages 实现 domain.PDFDocument 接口。
func (d *pdfcpuDocument) ExtractImages() ([]domain.PDFImage, error) {
	// 使用 pdfcpu 提取图片
	// 需要打开文件作为 io.ReadSeeker
	f, err := os.Open(d.path)
	if err != nil {
		return nil, fmt.Errorf("打开 PDF 文件失败: %w", err)
	}
	defer f.Close()

	// 提取所有页面的图片
	images, err := api.ExtractImagesRaw(f, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("提取图片失败: %w", err)
	}

	// 转换为 domain.PDFImage
	result := make([]domain.PDFImage, 0)
	for _, pageImages := range images {
		for _, img := range pageImages {
			// 读取图片数据到字节数组
			data, err := io.ReadAll(&img)
			if err != nil {
				continue // 跳过读取失败的图片
			}

			domainImg := domain.PDFImage{
				Data:      data,
				Width:     img.Width,
				Height:    img.Height,
				MimeType:  detectMimeType(img.FileType),
				PageIndex: img.PageNr,
				Format:    img.FileType,
			}
			result = append(result, domainImg)
		}
	}

	return result, nil
}

// detectMimeType 根据文件类型检测 MIME 类型
func detectMimeType(fileType string) string {
	switch fileType {
	case "png":
		return "image/png"
	case "jpeg", "jpg":
		return "image/jpeg"
	case "tiff", "tif":
		return "image/tiff"
	case "webp":
		return "image/webp"
	default:
		return "image/" + fileType
	}
}

// Pages 实现 domain.PDFDocument 接口。
func (d *pdfcpuDocument) Pages() []domain.PDFPage {
	return d.pages
}

// PageCount 实现 domain.PDFDocument 接口。
func (d *pdfcpuDocument) PageCount() int {
	return len(d.pages)
}

// Metadata 实现 domain.PDFDocument 接口。
func (d *pdfcpuDocument) Metadata() (*domain.PDFMetadata, error) {
	return d.metadata, nil
}

// pdfcpuPage pdfcpu 实现的 PDF 页面。
type pdfcpuPage struct {
	pageNumber int
	page       pdf.Page
	pdfReader  *pdf.Reader
	text       string // 缓存的文本
	path       string // PDF 文件路径，用于图片提取
}

// PageNumber 实现 domain.PDFPage 接口。
func (p *pdfcpuPage) PageNumber() int {
	return p.pageNumber
}

// Width 实现 domain.PDFPage 接口。
func (p *pdfcpuPage) Width() float64 {
	// 获取页面的 MediaBox
	if p.page.V.IsNull() {
		return 0
	}

	// 从页面字典中获取 MediaBox
	mediaBox := p.page.V.Key("MediaBox")
	if mediaBox.Kind() != pdf.Array || mediaBox.Len() < 4 {
		return 0
	}

	// MediaBox 是 [llx, lly, urx, ury]
	// 宽度 = urx - llx
	llx := mediaBox.Index(0).Float64()
	urx := mediaBox.Index(2).Float64()

	return urx - llx
}

// Height 实现 domain.PDFPage 接口。
func (p *pdfcpuPage) Height() float64 {
	// 获取页面的 MediaBox
	if p.page.V.IsNull() {
		return 0
	}

	// 从页面字典中获取 MediaBox
	mediaBox := p.page.V.Key("MediaBox")
	if mediaBox.Kind() != pdf.Array || mediaBox.Len() < 4 {
		return 0
	}

	// MediaBox 是 [llx, lly, urx, ury]
	// 高度 = ury - lly
	lly := mediaBox.Index(1).Float64()
	ury := mediaBox.Index(3).Float64()

	return ury - lly
}

// ExtractText 实现 domain.PDFPage 接口。
func (p *pdfcpuPage) ExtractText() (string, error) {
	// 使用 dslipak/pdf 提取单页文本
	if p.page.V.IsNull() {
		return "", fmt.Errorf("页面不存在")
	}

	// 获取字体映射
	fonts := make(map[string]*pdf.Font)
	for _, fontName := range p.page.Fonts() {
		font := p.page.Font(fontName)
		fonts[fontName] = &font
	}

	// 提取文本
	text, err := p.page.GetPlainText(fonts)
	if err != nil {
		return "", fmt.Errorf("提取页面文本失败: %w", err)
	}

	return text, nil
}

// ExtractTables 实现 domain.PDFPage 接口。
func (p *pdfcpuPage) ExtractTables() ([]domain.Table, error) {
	// TODO: 实现页面表格提取
	return []domain.Table{}, nil
}

// ExtractImages 实现 domain.PDFPage 接口。
func (p *pdfcpuPage) ExtractImages() ([]domain.PDFImage, error) {
	// 使用 pdfcpu 提取单页图片
	f, err := os.Open(p.path)
	if err != nil {
		return nil, fmt.Errorf("打开 PDF 文件失败: %w", err)
	}
	defer f.Close()

	// 只提取当前页面的图片
	pageStr := fmt.Sprintf("%d", p.pageNumber)
	images, err := api.ExtractImagesRaw(f, []string{pageStr}, nil)
	if err != nil {
		return nil, fmt.Errorf("提取页面图片失败: %w", err)
	}

	// 转换为 domain.PDFImage
	result := make([]domain.PDFImage, 0)
	if len(images) > 0 {
		for _, pageImages := range images {
			for _, img := range pageImages {
				// 读取图片数据到字节数组
				data, err := io.ReadAll(&img)
				if err != nil {
					continue // 跳过读取失败的图片
				}

				domainImg := domain.PDFImage{
					Data:      data,
					Width:     img.Width,
					Height:    img.Height,
					MimeType:  detectMimeType(img.FileType),
					PageIndex: img.PageNr,
					Format:    img.FileType,
				}
				result = append(result, domainImg)
			}
		}
	}

	return result, nil
}

// Text 实现 domain.PDFPage 接口。
func (p *pdfcpuPage) Text() string {
	if p.text == "" {
		text, err := p.ExtractText()
		if err == nil {
			p.text = text
		}
	}
	return p.text
}

// Rotation 实现 domain.PDFPage 接口。
func (p *pdfcpuPage) Rotation() int {
	// 获取页面旋转角度
	if p.page.V.IsNull() {
		return 0
	}

	// 从页面字典中获取 Rotate
	rotate := p.page.V.Key("Rotate").Int64()

	return int(rotate)
}
