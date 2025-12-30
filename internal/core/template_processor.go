package core

import (
	"fmt"
	"regexp"
	"strings"
	"sync"

	"github.com/zhangyang/docSwap/domain"
)

// templateProcessor 模板处理器实现
type templateProcessor struct {
	mu              sync.RWMutex
	varPrefix       string
	varSuffix       string
	varRegex        *regexp.Regexp
	caseSensitive   bool
}

// NewTemplateProcessor 创建新的模板处理器
func NewTemplateProcessor() domain.TemplateProcessor {
	tp := &templateProcessor{
		varPrefix:     "{{",
		varSuffix:     "}}",
		caseSensitive: true,
	}
	tp.updateRegex()
	return tp
}

// SetVarFormat 设置变量占位符格式
func (tp *templateProcessor) SetVarFormat(prefix, suffix string) {
	tp.mu.Lock()
	defer tp.mu.Unlock()

	tp.varPrefix = prefix
	tp.varSuffix = suffix
	tp.updateRegex()
}

// updateRegex 更新正则表达式
func (tp *templateProcessor) updateRegex() {
	// 转义特殊字符
	prefix := regexp.QuoteMeta(tp.varPrefix)
	suffix := regexp.QuoteMeta(tp.varSuffix)

	// 构建正则表达式：匹配前缀、变量名、后缀
	// 变量名：字母开头，包含字母、数字、下划线
	pattern := prefix + `([a-zA-Z_][a-zA-Z0-9_]*)` + suffix

	// 编译正则表达式
	var err error
	tp.varRegex, err = regexp.Compile(pattern)
	if err != nil {
		// 如果正则表达式编译失败，使用默认模式
		tp.varRegex = regexp.MustCompile(`{{([a-zA-Z_][a-zA-Z0-9_]*)}}`)
	}
}

// FindInText 在文本中查找变量
func (tp *templateProcessor) FindInText(text string) []string {
	tp.mu.RLock()
	defer tp.mu.RUnlock()

	matches := tp.varRegex.FindAllStringSubmatch(text, -1)

	// 使用 map 去重
	varMap := make(map[string]bool)
	for _, match := range matches {
		if len(match) > 1 {
			varName := match[1]
			if !tp.caseSensitive {
				varName = strings.ToLower(varName)
			}
			varMap[varName] = true
		}
	}

	// 转换为切片
	result := make([]string, 0, len(varMap))
	for varName := range varMap {
		result = append(result, varName)
	}

	return result
}

// ReplaceInText 在文本中替换变量
func (tp *templateProcessor) ReplaceInText(text string, vars map[string]string, options *domain.ReplaceOptions) (string, bool) {
	tp.mu.RLock()
	defer tp.mu.RUnlock()

	replaced := false
	result := tp.varRegex.ReplaceAllStringFunc(text, func(match string) string {
		// 提取变量名
		submatches := tp.varRegex.FindStringSubmatch(match)
		if len(submatches) < 2 {
			return match
		}

		varName := submatches[1]

		// 处理大小写
		lookupKey := varName
		if !tp.caseSensitive {
			lookupKey = strings.ToLower(varName)
		}

		// 查找变量值
		varValue, found := tp.lookupVar(vars, lookupKey, tp.caseSensitive)

		// 处理未定义的变量
		if !found {
			switch options.MissingVarAction {
			case domain.MissingVarActionRemove:
				replaced = true
				return ""
			case domain.MissingVarActionReplaceEmpty:
				replaced = true
				return ""
			case domain.MissingVarActionError:
				panic(fmt.Errorf("undefined variable: %s", varName))
			case domain.MissingVarActionKeep:
				fallthrough
			default:
				return match
			}
		}

		// 执行自定义验证器
		if options.CustomValidators != nil {
			for _, validator := range options.CustomValidators {
				if err := validator(varName, varValue); err != nil {
					// 验证失败，保留原样或返回错误
					return match
				}
			}
		}

		// 执行替换前回调
		if options.BeforeReplace != nil {
			newValue, shouldReplace, err := options.BeforeReplace(varName, varValue)
			if err != nil {
				// 发生错误，保留原样
				return match
			}
			if !shouldReplace {
				return match
			}
			varValue = newValue
		}

		// 标记已替换
		replaced = true

		// 执行替换后回调
		if options.AfterReplace != nil {
			if err := options.AfterReplace(varName, match, varValue); err != nil {
				// 发生错误，但仍使用新值
			}
		}

		return varValue
	})

	return result, replaced
}

// lookupVar 查找变量值
func (tp *templateProcessor) lookupVar(vars map[string]string, key string, caseSensitive bool) (string, bool) {
	if caseSensitive {
		value, found := vars[key]
		return value, found
	}

	// 不区分大小写，遍历查找
	for k, v := range vars {
		if strings.ToLower(k) == key {
			return v, true
		}
	}

	return "", false
}

// IsValidVarName 检查变量名是否有效
func (tp *templateProcessor) IsValidVarName(varName string) bool {
	// 变量名必须：
	// 1. 非空
	// 2. 以字母或下划线开头
	// 3. 只包含字母、数字和下划线

	if varName == "" {
		return false
	}

	firstChar := varName[0]
	if !isLetter(firstChar) && firstChar != '_' {
		return false
	}

	for _, c := range varName {
		if !isLetter(byte(c)) && !isDigit(byte(c)) && c != '_' {
			return false
		}
	}

	return true
}

// isLetter 检查是否是字母
func isLetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// isDigit 检查是否是数字
func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}
