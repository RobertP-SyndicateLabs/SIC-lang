package canonical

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
