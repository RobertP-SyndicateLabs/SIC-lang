package compiler

import "github.com/RobertP-SyndicateLabs/SIC-lang/canonical"

func newCanonicalInvocationFrame(work *canonical.Undertaking, arguments []canonicalArgument) *canonicalFrame {
	// Each protected argument uses a payload and a visibility-marker
	// entry. Do not choose compact storage for a frame known to spill
	// during admission. This uses protection metadata, never the payload.
	keys := len(arguments)
	if keys <= 2 {
		for _, argument := range arguments {
			if argument.tainted {
				keys++
			}
		}
		if keys >= 1 && keys <= 2 && !work.Sealed && !work.BroadContext &&
			len(work.Context) == 0 && len(work.RequiredContext) == 0 {
			return &canonicalFrame{sigils: newCompactSigilTable()}
		}
	}
	return newCanonicalFrame(nil)
}
