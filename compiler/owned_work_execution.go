package compiler

// executeOwnedWork establishes the lifetime of an admitted WORK.
// Preparation, body execution and outcome validation occur inside this
// boundary. Restoration precedes both successful delivery and failure
// propagation, including canonical aborts. Borrowed passages do not
// enter this boundary: they use their enclosing lifetime ledger.
//
// Admission, cancellation and publication policies remain the
// responsibility of the respective invocation adapters.
func executeOwnedWork(execute func(bindingLifetime) (executionOutcome, error)) (executionOutcome, error) {
	lifetime := make(bindingLifetime)
	defer lifetime.restore()
	return execute(lifetime)
}
