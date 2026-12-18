package compiler

import (
	"net/http"
	"time"
)

// canonicalAltarPublicationAssessment records the separate
// historical and candidate decisions without retiring either.
// The historical combined check and scope check continue to
// govern actual delivery, including its final lifetime check.
type canonicalAltarPublicationAssessment struct {
	comparison observationPublicationComparison
	dependency *observationMetadata
	err        error
}

func assessCanonicalAltarPublication(
	e *canonicalExecutor,
	candidate *observationMetadata,
	now time.Time,
) canonicalAltarPublicationAssessment {
	a := canonicalAltarPublicationAssessment{
		comparison: compareObservationDependencies(e.observation, candidate, now),
		dependency: combineObservationMetadata(e.observation, candidate),
	}
	a.err = a.dependency.freshnessAt(now)
	if a.err == nil {
		a.err = observationPublicationError(e.lifetime.ctx)
	}
	return a
}

// canonicalAltarConsequenceHandled preserves the existing
// termination policy and generic public error representation.
// Diagnostic identity and provenance stay internal.
func canonicalAltarConsequenceHandled(
	w http.ResponseWriter,
	request *http.Request,
	lifetime executionLifetime,
	err error,
) bool {
	if altarLifetimeTerminated(w, request, lifetime, err) {
		return true
	}
	if err == nil {
		return false
	}
	http.Error(w, "internal error", http.StatusInternalServerError)
	return true
}
