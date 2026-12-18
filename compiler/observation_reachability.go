package compiler

// retainObservationReachability preserves a conservative record of decisions
// that may affect whether execution continues, its duration or remaining
// resource allowance. Unlike active control, it is not discharged merely
// because a structured passage returns normally.
//
// This dependency participates in value publication alongside active
// control and the historical safeguard. Accumulation does not establish
// physical timing equivalence or permit discharge.
func (e *canonicalExecutor) retainObservationReachability(dependency *observationMetadata) {
	e.reachabilityObservation = combineObservationMetadata(e.reachabilityObservation, dependency)
}
