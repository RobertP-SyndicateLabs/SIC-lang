package compiler

import (
	"time"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

// valueObservationPublicationError evaluates the obligations
// associated with a value and its current delivery boundary.
//
// Historical observation metadata is deliberately excluded
// from this candidate calculation. It remains independently
// enforced by the historical publication safeguard.
//
// Reachability remains conservative until a qualified
// discharge rule is available.
func (e *canonicalExecutor) valuePublicationDependency(
	value sicValue,
) *observationMetadata {
	dependency := combineObservationMetadata(
		value.observation,
		e.controlObservation,
	)

	dependency = combineObservationMetadata(
		dependency,
		e.reachabilityObservation,
	)

	return dependency
}

func (e *canonicalExecutor) valueObservationPublicationError(
	value sicValue,
	now time.Time,
) error {
	return e.valuePublicationDependency(value).freshnessAt(now)
}

// checkValueObservationPublication retains the historical
// safeguard throughout the staged publication migration.
//
// Neither a successful candidate check nor a fresh value
// can bypass the existing execution-wide validation.
func (e *canonicalExecutor) checkValueObservationPublication(
	span canonical.Span,
	value sicValue,
) {
	e.checkObservationPublication(span)

	comparison := e.compareObservationPublication(
		value, time.Now(),
	)

	if err := comparison.enforcedError(); err != nil {
		e.fail("C1-R020", span, err)
	}
}
