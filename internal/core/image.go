package core

import (
	"sync"

	"github.com/zhangyang/docSwap/domain"
)

// image 是 Image 接口的内部实现。
type image struct {
	mu          sync.RWMutex
	path        string
	width       float64
	widthUnit   string
	height      float64
	heightUnit  string
	alignment   domain.Alignment
	x           float64
	y           float64
	posUnit     string
	wrapStyle   string
	data        []byte       // 图片的原始二进制数据
	format      string       // 图片格式 (png, jpeg, gif 等)
	contentType string       // MIME 类型
}

// NewImage 创建一个新的图片实例。
func NewImage(path string) domain.Image {
	return &image{
		path:       path,
		width:      0,
		widthUnit:  "in",
		height:     0,
		heightUnit: "in",
		alignment:  domain.AlignmentLeft,
		wrapStyle:  "both",
	}
}

// SetWidth 设置图片的宽度。
func (img *image) SetWidth(width float64, unit string) error {
	img.mu.Lock()
	defer img.mu.Unlock()
	img.width = width
	img.widthUnit = unit
	return nil
}

// SetHeight 设置图片的高度。
func (img *image) SetHeight(height float64, unit string) error {
	img.mu.Lock()
	defer img.mu.Unlock()
	img.height = height
	img.heightUnit = unit
	return nil
}

// SetSize 设置图片的尺寸。
func (img *image) SetSize(size domain.ImageSize) error {
	width, unit := size.Width()
	height, _ := size.Height()
	
	img.mu.Lock()
	defer img.mu.Unlock()
	img.width = width
	img.height = height
	img.widthUnit = unit
	img.heightUnit = unit
	return nil
}

// Width 返回图片的宽度。
func (img *image) Width() (float64, string) {
	img.mu.RLock()
	defer img.mu.RUnlock()
	return img.width, img.widthUnit
}

// Height 返回图片的高度。
func (img *image) Height() (float64, string) {
	img.mu.RLock()
	defer img.mu.RUnlock()
	return img.height, img.heightUnit
}

// Path 返回图片的原始路径。
func (img *image) Path() string {
	img.mu.RLock()
	defer img.mu.RUnlock()
	return img.path
}

// SetAlignment 设置图片的对齐方式。
func (img *image) SetAlignment(alignment domain.Alignment) error {
	img.mu.Lock()
	defer img.mu.Unlock()
	img.alignment = alignment
	return nil
}

// SetPosition 设置图片的位置。
func (img *image) SetPosition(x, y float64, unit string) error {
	img.mu.Lock()
	defer img.mu.Unlock()
	img.x = x
	img.y = y
	img.posUnit = unit
	return nil
}

// SetWrapText 设置文字环绕方式。
func (img *image) SetWrapText(wrapStyle string) error {
	img.mu.Lock()
	defer img.mu.Unlock()
	img.wrapStyle = wrapStyle
	return nil
}

// Data 返回图片的原始二进制数据。
func (img *image) Data() []byte {
	img.mu.RLock()
	defer img.mu.RUnlock()
	return img.data
}

// SetData 设置图片的原始二进制数据。
// 用于解析场景，将从文档中提取的图片数据存储到 Image 对象中。
func (img *image) SetData(data []byte) {
	img.mu.Lock()
	defer img.mu.Unlock()
	img.data = data
	// 自动检测格式和 MIME 类型
	img.format, img.contentType = detectImageFormat(data)
}

// Format 返回图片格式。
func (img *image) Format() string {
	img.mu.RLock()
	defer img.mu.RUnlock()
	return img.format
}

// ContentType 返回图片的 MIME 类型。
func (img *image) ContentType() string {
	img.mu.RLock()
	defer img.mu.RUnlock()
	if img.contentType == "" {
		return "application/octet-stream"
	}
	return img.contentType
}

// detectImageFormat 根据文件数据检测图片格式和 MIME 类型。
func detectImageFormat(data []byte) (format string, contentType string) {
	if len(data) < 8 {
		return "", "application/octet-stream"
	}

	// 检查文件头签名
	switch {
	// PNG: 89 50 4E 47 0D 0A 1A 0A
	case data[0] == 0x89 && data[1] == 0x50 && data[2] == 0x4E && data[3] == 0x47 &&
		data[4] == 0x0D && data[5] == 0x0A && data[6] == 0x1A && data[7] == 0x0A:
		return "png", "image/png"

	// JPEG: FF D8 FF
	case data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF:
		return "jpeg", "image/jpeg"

	// GIF: 47 49 46 38
	case data[0] == 0x47 && data[1] == 0x49 && data[2] == 0x46 && data[3] == 0x38:
		return "gif", "image/gif"

	// BMP: 42 4D
	case data[0] == 0x42 && data[1] == 0x4D:
		return "bmp", "image/bmp"

	// WebP: 52 49 46 46 ... 57 45 42 50
	case len(data) >= 12 && data[0] == 0x52 && data[1] == 0x49 &&
		data[2] == 0x46 && data[3] == 0x46 &&
		data[8] == 0x57 && data[9] == 0x45 && data[10] == 0x42 && data[11] == 0x50:
		return "webp", "image/webp"

	// TIFF (little-endian): 49 49 2A 00
	case len(data) >= 4 && data[0] == 0x49 && data[1] == 0x49 &&
		data[2] == 0x2A && data[3] == 0x00:
		return "tiff", "image/tiff"

	// TIFF (big-endian): 4D 4D 00 2A
	case len(data) >= 4 && data[0] == 0x4D && data[1] == 0x4D &&
		data[2] == 0x00 && data[3] == 0x2A:
		return "tiff", "image/tiff"

	default:
		return "", "application/octet-stream"
	}
}

// SetImageData 是一个辅助函数，用于设置 Image 的数据。
// 它通过类型断言访问内部实现，用于解析器存储图片数据。
func SetImageData(img domain.Image, data []byte) bool {
	if internalImg, ok := img.(*image); ok {
		internalImg.SetData(data)
		return true
	}
	return false
}
