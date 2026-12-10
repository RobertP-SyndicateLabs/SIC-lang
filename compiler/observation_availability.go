package compiler

import (
	"context"
	"errors"
	"time"
)

// An absent measurement must never be consumed as
// the zero value of its numerical representation.
type observationGroupOutcome struct {
	failure error
}

func (o observationGroupOutcome) state() string {
	switch {
	case o.failure == nil:
		return "AVAILABLE"
	case errors.Is(o.failure, errObservationInvalid):
		return "INVALID"
	default:
		return "UNAVAILABLE"
	}
}

type partialObservation struct {
	snapshot observationSnapshot
	memory   observationGroupOutcome
	thermal  observationGroupOutcome
}

// One acquisition interval contains both independent
// group outcomes. Cancellation remains scope-wide.
func (p observationProvider) acquirePartial(
	ctx context.Context,
) (partialObservation, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	if err := ctx.Err(); err != nil {
		return partialObservation{}, err
	}

	if p.filesystem == nil {
		return partialObservation{}, errObservationUnavailable
	}

	result := partialObservation{
		snapshot: observationSnapshot{
			source:  "linux-proc-sysfs-v1",
			started: time.Now(),
		},
	}

	result.memory.failure =
		p.acquireMemory(ctx, &result.snapshot)

	if err := ctx.Err(); err != nil {
		return partialObservation{}, err
	}

	result.thermal.failure =
		p.acquireThermal(ctx, &result.snapshot)

	if err := ctx.Err(); err != nil {
		return partialObservation{}, err
	}

	// A failed group exposes no partial numerical data.
	if result.memory.failure != nil {
		result.snapshot.memoryTotal = observationMeasurement{}
		result.snapshot.memoryAvailable = observationMeasurement{}
	}

	if result.thermal.failure != nil {
		result.snapshot.cpuTemperatures = nil
	}

	result.snapshot.completed = time.Now()

	return result, nil
}

func (o *partialObservation) value(
	identity string,
	provenance string,
) (sicValue, error) {
	observed := canonicalObservation{
		snapshot:       o.snapshot,
		provenance:     provenance,
		memoryFailure:  o.memory.failure,
		thermalFailure: o.thermal.failure,
	}
	return observed.value(identity)
}
