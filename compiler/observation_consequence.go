package compiler

// consequenceObservation conservatively retains failure
// dependencies without authorizing external disclosure.
func (e *canonicalExecutor) consequenceObservation() *observationMetadata {
	dependency := combineObservationMetadata(
		e.observation,
		e.controlObservation,
	)
	dependency = combineObservationMetadata(
		dependency,
		e.reachabilityObservation,
	)
	return combineObservationMetadata(
		dependency,
		e.expressionObservation,
	)
}

// associateCollectiveFailure preserves consequence identity
// and precedence without mutating another worker's error.
func (e *canonicalExecutor) associateCollectiveFailure(
	aborted canonicalAbort,
) canonicalAbort {
	if aborted.err == nil {
		return aborted
	}

	failure := *aborted.err

	failure.observation = combineObservationMetadata(
		failure.observation,
		e.consequenceObservation(),
	)

	return canonicalAbort{err: &failure}
}
