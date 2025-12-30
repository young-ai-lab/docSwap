package domain

// Alignment 文本对齐方式。
type Alignment string

const (
	AlignmentLeft       Alignment = "left"        // 左对齐
	AlignmentCenter     Alignment = "center"      // 居中
	AlignmentRight      Alignment = "right"       // 右对齐
	AlignmentJustify    Alignment = "both"        // 两端对齐
	AlignmentDistribute Alignment = "distribute"  // 分散对齐
)

// UnderlineStyle 下划线样式。
type UnderlineStyle string

const (
	UnderlineNone   UnderlineStyle = "none"    // 无下划线
	UnderlineSingle UnderlineStyle = "single"  // 单下划线
	UnderlineDouble UnderlineStyle = "double"  // 双下划线
	UnderlineThick  UnderlineStyle = "thick"   // 粗下划线
	UnderlineDotted UnderlineStyle = "dotted"  // 点线
	UnderlineDashed UnderlineStyle = "dashed"  // 虚线
	UnderlineWave   UnderlineStyle = "wave"    // 波浪线
)

// VerticalAlignment 垂直对齐方式。
type VerticalAlignment string

const (
	VerticalAlignmentTop    VerticalAlignment = "top"     // 顶端对齐
	VerticalAlignmentCenter VerticalAlignment = "center"  // 居中对齐
	VerticalAlignmentBottom VerticalAlignment = "bottom"  // 底端对齐
)

// 预定义颜色（RGB 值）
const (
	Black   uint64 = 0x000000 // 黑色
	White   uint64 = 0xFFFFFF // 白色
	Red     uint64 = 0xFF0000 // 红色
	Green   uint64 = 0x00FF00 // 绿色
	Blue    uint64 = 0x0000FF // 蓝色
	Yellow  uint64 = 0xFFFF00 // 黄色
	Cyan    uint64 = 0x00FFFF // 青色
	Magenta uint64 = 0xFF00FF // 品红
	Orange  uint64 = 0xFFA500 // 橙色
	Purple  uint64 = 0x800080 // 紫色
	Gray    uint64 = 0x808080 // 灰色
	Silver  uint64 = 0xC0C0C0 // 银色
)

// 常用字体名称
const (
	FontArial           = "Arial"
	FontCalibri         = "Calibri"
	FontTimesNewRoman   = "Times New Roman"
	FontCourierNew      = "Courier New"
	FontVerdana         = "Verdana"
	FontGeorgia         = "Georgia"
	FontSimSun          = "SimSun"       // 宋体
	FontSimHei          = "SimHei"       // 黑体
	FontMicrosoftYaHei  = "Microsoft YaHei" // 微软雅黑
)

// 常用样式名称
const (
	StyleNormal      = "Normal"       // 正文
	StyleHeading1    = "Heading1"     // 标题1
	StyleHeading2    = "Heading2"     // 标题2
	StyleHeading3    = "Heading3"     // 标题3
	StyleHeading4    = "Heading4"     // 标题4
	StyleHeading5    = "Heading5"     // 标题5
	StyleHeading6    = "Heading6"     // 标题6
	StyleTitle       = "Title"        // 标题
	StyleSubtitle    = "Subtitle"     // 副标题
	StyleQuote       = "Quote"        // 引用
	StyleIntenseQuote = "Intense Quote" // 强调引用
	StyleListParagraph = "List Paragraph" // 列表段落
)

// BreakType 分节符类型。
type BreakType string

const (
	BreakTypePage   BreakType = "page"   // 分页符
	BreakTypeColumn BreakType = "column" // 分栏符
	BreakTypeLine   BreakType = "line"   // 换行符
)
