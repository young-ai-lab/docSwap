package domain

// field 是 Field 接口的默认实现。
type field struct {
	fieldType FieldType
	code       string
}

// NewField 创建一个新字段。
func NewField(fieldType FieldType) Field {
	return &field{
		fieldType: fieldType,
		code:      string(fieldType),
	}
}

// NewPageNumberField 创建页码字段。
func NewPageNumberField() Field {
	return NewField(FieldTypePageNumber)
}

// NewPageCountField 创建总页数字段。
func NewPageCountField() Field {
	return NewField(FieldTypePageCount)
}

// Type 返回字段类型。
func (f *field) Type() FieldType {
	return f.fieldType
}

// Code 返回字段代码。
func (f *field) Code() string {
	return f.code
}
