package compiler

import "time"

// observationPublicationComparison distinguishes the
// historical metadata decision from the value-specific
// publication decision at one common logical instant.
//
// This comparison is not a publication authority.
// Host lifetime and observation-scope validation remain
// independently enforced by the existing runtime.
type observationPublicationComparison struct {
	historical error
	candidate  error
}

type observationPublicationAgreement uint8

const (
	observationPublicationBothPermit observationPublicationAgreement = iota
	observationPublicationBothReject
	observationPublicationHistoricalOnlyReject
	observationPublicationCandidateOnlyReject
)

// agreement classifies the two metadata decisions without
// granting permission to bypass either safeguard.
func (c observationPublicationComparison) agreement() observationPublicationAgreement {
	switch {
	case c.historical == nil && c.candidate == nil:
		return observationPublicationBothPermit

	case c.historical != nil && c.candidate != nil:
		return observationPublicationBothReject

	case c.historical != nil:
		return observationPublicationHistoricalOnlyReject

	default:
		return observationPublicationCandidateOnlyReject
	}
}

// enforcedError preserves historical rejection precedence.
// No candidate decision can weaken historical validation.
func (c observationPublicationComparison) enforcedError() error {
	if c.historical != nil {
		return c.historical
	}

	return c.candidate
}

func (e *canonicalExecutor) compareObservationPublication(
	value sicValue,
	now time.Time,
) observationPublicationComparison {
	return compareObservationDependencies(
		e.observation, e.valuePublicationDependency(value), now,
	)
}

// compareObservationDependencies classifies the two immutable
// metadata obligations at one supplied instant. It does not
// confer publication authority.
func compareObservationDependencies(
	historical, candidate *observationMetadata,
	now time.Time,
) observationPublicationComparison {
	return observationPublicationComparison{
		historical: historical.freshnessAt(now),
		candidate:  candidate.freshnessAt(now),
	}
}
