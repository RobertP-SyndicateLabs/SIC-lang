package compiler

import (
	"context"
	"time"
)

// generationValueFor integrates generation selection,
// replacement, acquisition and value consumption under
// one scope synchronization boundary.
//
// This is an internal candidate acquisition path.
// It does not grant publication authority or change
// the ordinary production observation entry point.
func (s *observationScope) generationValueFor(
	ctx context.Context,
	identity string,
) (sicValue, error) {
	required, valid := observationDependency(identity)

	if !valid {
		return sicValue{}, errObservationInvalid
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return sicValue{}, err
	}

	// Preserve the original acquisition path for
	// identity-only observations. Reading provider
	// identity does not start or replace a generation.
	if required == 0 {
		return s.valueForDependencyLocked(
			ctx,
			identity,
			required,
		)
	}

	_, err := s.prepareNextObservationGenerationLocked(
		ctx,
		time.Now(),
	)

	if err != nil {
		return sicValue{}, err
	}

	// An initial generation is assigned before its
	// first measurement acquisition. Replacement
	// already advances the generation identifier.
	if s.generation == 0 {
		s.generation = 1
	}

	value, err := s.valueForDependencyLocked(
		ctx,
		identity,
		required,
	)

	if err != nil {
		return sicValue{}, err
	}

	if err := ctx.Err(); err != nil {
		s.failure = err
		return sicValue{}, err
	}

	// Verify the consumed value's original deadline
	// at the transaction's final validation point.
	if err := value.observation.freshnessAt(
		time.Now(),
	); err != nil {
		return sicValue{}, err
	}

	return value, nil
}
