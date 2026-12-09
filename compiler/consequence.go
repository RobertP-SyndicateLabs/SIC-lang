package compiler

// omenIdentityMatches preserves the established
// case-sensitive named consequence comparison.
func omenIdentityMatches(raised, expected string) bool {
	return raised == expected
}
