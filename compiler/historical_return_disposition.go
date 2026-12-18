package compiler

// historicalTextReturn records a redacted publication without retaining
// its original protected payload. A literal equal to sicRedacted is
// still an ordinary public value. Existing textual adapters preserve
// the historical publication contract, including composition.
func historicalTextReturn(value string, protected bool) executionOutcome {
	return executionOutcome{
		returned: true,
		value:    redactIfTainted(value, protected),
		redacted: protected,
	}
}
