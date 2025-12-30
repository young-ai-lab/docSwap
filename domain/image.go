package domain

// Image 代表文档中的一个图片。
//
// 图片可以是嵌入的（内联）或浮动的（绝对定位）。
//
// 示例：
//
//	img, _ := para.AddImage("photo.png")
//	size := NewImageSizeInches(3.0, 2.0)
//	img.SetSize(size)
type Image interface {
	// SetWidth 设置图片的宽度。
	// width 是宽度值。
	// unit 是单位："in"（英寸）, "cm"（厘米）, "px"（像素）, "pct"（百分比）。
	// 如果操作失败，返回错误。
	SetWidth(width float64, unit string) error

	// SetHeight 设置图片的高度。
	// height 是高度值。
	// unit 是单位："in"（英寸）, "cm"（厘米）, "px"（像素）, "pct"（百分比）。
	// 如果操作失败，返回错误。
	SetHeight(height float64, unit string) error

	// SetSize 设置图片的尺寸。
	// size 是 ImageSize 接口。
	// 如果操作失败，返回错误。
	SetSize(size ImageSize) error

	// Width 返回图片的宽度。
	// 返回值和单位取决于具体的设置。
	Width() (float64, string)

	// Height 返回图片的高度。
	// 返回值和单位取决于具体的设置。
	Height() (float64, string)

	// Path 返回图片的原始路径。
	Path() string

	// Data 返回图片的原始二进制数据。
	// 用于解析场景，获取从文档中提取的图片字节数据。
	// 如果图片数据不可用，返回 nil。
	Data() []byte

	// Format 返回图片格式。
	// 返回值如："png", "jpeg", "gif" 等。
	// 如果格式未知，返回空字符串。
	Format() string

	// ContentType 返回图片的 MIME 类型。
	// 返回值如："image/png", "image/jpeg" 等。
	// 如果类型未知，返回 "application/octet-stream"。
	ContentType() string

	// SetAlignment 设置图片的对齐方式。
	// alignment 可以是：Left, Center, Right
	// 如果操作失败，返回错误。
	SetAlignment(alignment Alignment) error

	// SetPosition 设置图片的位置。
	// 用于浮动图片（绝对定位）。
	// x, y 是坐标值。
	// unit 是单位："in"（英寸）, "cm"（厘米）, "px"（像素）。
	// 如果操作失败，返回错误。
	SetPosition(x, y float64, unit string) error

	// SetWrapText 设置文字环绕方式。
	// wrapStyle 可以是："none", "both", "left", "right", "largest"
	// 如果操作失败，返回错误。
	SetWrapText(wrapStyle string) error
}

// ImageSize 代表图片的尺寸。
type ImageSize interface {
	// Width 返回宽度值和单位。
	Width() (float64, string)

	// Height 返回高度值和单位。
	Height() (float64, string)
}

// NewImageSizeInches 创建以英寸为单位的尺寸。
func NewImageSizeInches(width, height float64) ImageSize {
	return &imageSize{
		width:  width,
		height: height,
		unit:   "in",
	}
}

// NewImageSizeCentimeters 创建以厘米为单位的尺寸。
func NewImageSizeCentimeters(width, height float64) ImageSize {
	return &imageSize{
		width:  width,
		height: height,
		unit:   "cm",
	}
}

// NewImageSizePixels 创建以像素为单位的尺寸。
func NewImageSizePixels(width, height float64) ImageSize {
	return &imageSize{
		width:  width,
		height: height,
		unit:   "px",
	}
}

// imageSize 是 ImageSize 的默认实现。
type imageSize struct {
	width  float64
	height float64
	unit   string
}

func (s *imageSize) Width() (float64, string) {
	return s.width, s.unit
}

func (s *imageSize) Height() (float64, string) {
	return s.height, s.unit
}
