package compiler

import "github.com/RobertP-SyndicateLabs/SIC-lang/canonical"

// preparedGuardBindingsOrdinary inspects current binding markers, never cached values.
// The validator describes only the bounded left prefix where short-circuit decisions occur.
func preparedGuardBindingsOrdinary(names canonical.GuardNameView, f *canonicalFrame) bool {
	for i := 0; i < names.Len(); i++ {
		name := names.At(i)
		for c := f; c != nil; c = c.parent {
			_, exists, protected := readSigilBinding(c.sigils, name)
			if exists {
				if protected {
					return false
				}
				break
			}
		}
	}
	return true
}
