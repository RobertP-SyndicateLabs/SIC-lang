package compiler

// retainObservationReachability preserves a conservative record of decisions
// that may affect whether execution continues, its duration or remaining
// resource allowance. Unlike active control, it is not discharged merely
// because a structured passage returns normally.
//
// This is a shadow accounting channel for Q3.2c. It is not yet a publication
// gate, and it is not a complete analysis of expression failure, alternative
// resource consumption, external errors or host termination.
func (e *canonicalExecutor) retainObservationReachability(dependency *observationMetadata) {
	e.reachabilityObservation = combineObservationMetadata(e.reachabilityObservation, dependency)
}
