package canonical

// NativeDataArity identifies proposed contextual parenthesized data operations.
// Bare identifiers and ordinary mutations are unaffected.
func NativeDataArity(name string) int {
	switch name {
	case "DECIMAL":
		return 1
	case "FIELD", "APPEND", "SPLIT":
		return 2
	}
	return 0
}

// TextOperationArity identifies the initial contextual TEXT functions.
// Names are not globally reserved identifiers.
func TextOperationArity(name string) int {
	switch name {
	case "UPPER", "LOWER", "TRIM", "LENGTH":
		return 1
	default:
		return 0
	}
}
