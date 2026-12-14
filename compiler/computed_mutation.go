package compiler

// publishComputedMutation commits an already admitted replacement through
// common storage. Historical adapters retain their coercion and destination
// establishment rules; canonical BECOMES retains strict typed admission.
// A lifetime check is not a transactional guarantee against cancellation
// concurrent with the final storage operation.
func publishComputedMutation(lifetime executionLifetime, sigils sigilTable, name string, entry sigilEntry, tainted bool) error {
	if err := lifetime.err(); err != nil {
		return err
	}
	assignSigilRepresentation(sigils, name, entry, tainted)
	return nil
}
