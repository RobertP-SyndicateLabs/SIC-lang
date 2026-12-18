package compiler

import (
	"context"
	"time"
)

// observationGenerationTransition records whether an
// expired acquisition was replaced. It is internal
// acquisition accounting, not a publication authority.
type observationGenerationTransition uint8

const (
	observationGenerationRetained observationGenerationTransition = iota
	observationGenerationReplaced
)

// prepareNextObservationGenerationLocked separates the
// lifetime of an authorized observation scope from the
// lifetime of a single accepted acquisition.
//
// The caller must own the scope mutex. No retained value,
// previous snapshot or associated metadata is modified.
//
// This transition is intentionally not invoked by ordinary
// production acquisition during Q3.3 foundation qualification.
func (s *observationScope) prepareNextObservationGenerationLocked(
	ctx context.Context,
	now time.Time,
) (observationGenerationTransition, error) {
	if err := ctx.Err(); err != nil {
		return observationGenerationRetained, err
	}

	authorization := s.authorization

	if authorization == nil {
		return observationGenerationRetained,
			errObservationUnavailable
	}

	if authorization.provenance != "MEASURED" &&
		authorization.provenance != "SIMULATED" {
		return observationGenerationRetained,
			errObservationInvalid
	}

	if authorization.provider.filesystem == nil {
		return observationGenerationRetained,
			errObservationUnavailable
	}

	if authorization.maximumAge <= 0 {
		return observationGenerationRetained,
			errObservationStale
	}

	// Only age-based expiration is eligible for replacement.
	// Persistent provider, authority and cancellation failures
	// must never be silently cleared.
	if s.failure != nil &&
		s.failure != errObservationStale {
		return observationGenerationRetained, s.failure
	}

	if s.observation == nil || !s.attempted {
		if s.failure != nil {
			return observationGenerationRetained, s.failure
		}

		return observationGenerationRetained, nil
	}

	snapshot := s.observation.snapshot

	if snapshot.started.IsZero() ||
		now.Before(snapshot.started) {
		return observationGenerationRetained,
			errObservationStale
	}

	deadline := snapshot.started.Add(
		authorization.maximumAge,
	)

	if !now.After(deadline) {
		if s.failure != nil {
			return observationGenerationRetained, s.failure
		}

		return observationGenerationRetained, nil
	}

	// An expired, incomplete acquisition is not treated as
	// an accepted historical generation. Preserve its failure.
	if s.acquired == 0 ||
		snapshot.completed.IsZero() ||
		snapshot.completed.Before(snapshot.started) ||
		snapshot.completed.After(deadline) {
		return observationGenerationRetained,
			errObservationStale
	}

	// Generation identity must never wrap around.
	if s.generation == ^uint64(0) {
		return observationGenerationRetained,
			errObservationUnavailable
	}

	if err := ctx.Err(); err != nil {
		return observationGenerationRetained, err
	}

	// Provider group failures are retained on the acquisition,
	// not necessarily on the scope. Expiration alone cannot
	// authorize retry of a failed group. Keep the generation
	// intact until an explicit retry policy is qualified.
	if s.acquired&observationMemoryDependency != 0 &&
		s.observation.memoryFailure != nil {
		return observationGenerationRetained, s.observation.memoryFailure
	}
	if s.acquired&observationThermalDependency != 0 &&
		s.observation.thermalFailure != nil {
		return observationGenerationRetained, s.observation.thermalFailure
	}

	// Replace the scope's current acquisition reference.
	// Never modify the retired snapshot itself.
	s.observation = nil
	s.attempted = false
	s.acquired = 0
	s.failure = nil
	s.generation++

	return observationGenerationReplaced, nil
}

// prepareNextObservationGeneration provides the ordinary
// synchronized entry point for a generation transition.
//
// Q3.4 will qualify combined transition, acquisition and
// consumption under one shared synchronization boundary.
func (s *observationScope) prepareNextObservationGeneration(
	ctx context.Context,
	now time.Time,
) (observationGenerationTransition, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.prepareNextObservationGenerationLocked(
		ctx,
		now,
	)
}
