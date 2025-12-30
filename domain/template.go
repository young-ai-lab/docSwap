package domain

import (
	"io"
)

// Template 文档模板接口
//
// Template 提供了模板变量替换功能，支持在文档中定义占位符并在运行时替换为实际值。
//
// 支持的占位符格式：
//   - {{variable_name}} - 标准格式
//   - ${variable_name}  - 简化格式
//
// 示例：
//
//	doc, _ := docx.OpenDocument("template.docx")
//	vars := map[string]string{
//	    "name": "张三",
//	    "date": "2024-12-30",
//	}
//	err := doc.ReplaceVars(vars)
//	if err != nil {
//	    log.Fatal(err)
//	}
//	doc.Save("output.docx")
type Template interface {
	// ReplaceVars 替换文档中的所有变量
	// vars 是变量名到值的映射
	// 如果操作失败，返回错误
	ReplaceVars(vars map[string]string) error

	// ReplaceVarsWithOptions 使用选项替换文档中的所有变量
	// vars 是变量名到值的映射
	// options 是替换选项配置
	// 如果操作失败，返回错误
	ReplaceVarsWithOptions(vars map[string]string, options *ReplaceOptions) error

	// FindVars 查找文档中的所有变量
	// 返回找到的变量名列表
	// 如果操作失败，返回错误
	FindVars() ([]string, error)

	// SetVarFormat 设置变量占位符格式
	// prefix 是变量前缀，如 "{{" 或 "${"
	// suffix 是变量后缀，如 "}}" 或 "}"
	SetVarFormat(prefix, suffix string) error
}

// ReplaceOptions 变量替换选项
type ReplaceOptions struct {
	// PreserveFormat 保留原始格式（字体、颜色等）
	// 默认为 true
	PreserveFormat bool

	// MissingVarAction 处理未定义变量的行为
	// 默认为 MissingVarActionKeep
	MissingVarAction MissingVarAction

	// CaseSensitive 是否区分大小写
	// 默认为 true
	CaseSensitive bool

	// CustomValidators 自定义验证器
	// 用于在替换前验证变量值
	CustomValidators []VarValidator

	// BeforeReplace 替换前回调
	// 可以用于日志记录或修改变量值
	BeforeReplace func(varName, varValue string) (newValue string, shouldReplace bool, err error)

	// AfterReplace 替换后回调
	// 可以用于统计或验证
	AfterReplace func(varName, oldValue, newValue string) error
}

// MissingVarAction 未定义变量的处理方式
type MissingVarAction int

const (
	// MissingVarActionKeep 保留未定义的变量占位符
	MissingVarActionKeep MissingVarAction = iota

	// MissingVarActionRemove 删除未定义的变量占位符
	MissingVarActionRemove

	// MissingVarActionReplaceEmpty 将未定义的变量替换为空字符串
	MissingVarActionReplaceEmpty

	// MissingVarActionError 遇到未定义变量时返回错误
	MissingVarActionError
)

// VarValidator 变量验证器函数
//
// 用于在替换前验证变量值是否有效
//
// 示例：
//
//	validator := func(varName, varValue string) error {
//	    if varName == "email" && !strings.Contains(varValue, "@") {
//	        return fmt.Errorf("invalid email format: %s", varValue)
//	    }
//	    return nil
//	}
type VarValidator func(varName, varValue string) error

// TemplateProcessor 模板处理器接口
//
// TemplateProcessor 负责实际的变量查找和替换工作
type TemplateProcessor interface {
	// FindInText 在文本中查找变量
	// text 是要搜索的文本
	// 返回找到的变量名列表
	FindInText(text string) []string

	// ReplaceInText 在文本中替换变量
	// text 是要处理的文本
	// vars 是变量映射
	// options 是替换选项
	// 返回处理后的文本和是否发生了替换
	ReplaceInText(text string, vars map[string]string, options *ReplaceOptions) (string, bool)

	// IsValidVarName 检查变量名是否有效
	// 变量名只能包含字母、数字和下划线，且不能以数字开头
	IsValidVarName(varName string) bool
}

// TemplateLoader 模板加载器接口
//
// TemplateLoader 负责从不同来源加载模板文档
type TemplateLoader interface {
	// LoadFromFile 从文件加载模板
	LoadFromFile(path string) (Template, error)

	// LoadFromBytes 从字节流加载模板
	LoadFromBytes(data []byte) (Template, error)

	// LoadFromReader 从 io.Reader 加载模板
	LoadFromReader(r io.Reader) (Template, error)
}

// DefaultReplaceOptions 返回默认的替换选项
func DefaultReplaceOptions() *ReplaceOptions {
	return &ReplaceOptions{
		PreserveFormat:    true,
		MissingVarAction:  MissingVarActionKeep,
		CaseSensitive:     true,
		CustomValidators:  nil,
		BeforeReplace:     nil,
		AfterReplace:      nil,
	}
}
