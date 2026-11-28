package meta

import "strings"

type Field struct {
	Index    int
	Field    string
	Column   string
	Property string
	Type     string
}

func (field *Field) UnqualifiedColumn() string {
	start := strings.LastIndexByte(field.Column, '.') + 1
	return field.Column[start:]
}
