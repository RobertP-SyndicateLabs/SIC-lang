package compiler

import (
	"strings"
	"unicode/utf8"
)

// applyTextOperation shares Unicode computation, not historical coercion.
// Canonical callers supply typed TEXT; historical callers realize TEXT
// through the established compatibility adapter.
func applyTextOperation(name, value string) (sicValue, bool) {
	switch name {
	case "UPPER":
		return valueFromText(strings.ToUpper(value)), true
	case "LOWER":
		return valueFromText(strings.ToLower(value)), true
	case "TRIM":
		return valueFromText(strings.TrimSpace(value)), true
	case "LENGTH":
		return valueFromInt64(int64(utf8.RuneCountInString(value))), true
	default:
		return sicValue{}, false
	}
}
