package compiler

// refineJSONWithLifetime shares the historical text normalization contract
// without granting publication authority. It checks cancellation on both
// sides of host decoding; decoding itself is not interruptible.
func refineJSONWithLifetime(lifetime executionLifetime, raw string) (string, error) {
	if err := lifetime.err(); err != nil {
		return "", err
	}
	result, err := compactJSONText(raw)
	if lifetimeErr := lifetime.err(); lifetimeErr != nil {
		return "", lifetimeErr
	}
	return result, err
}
