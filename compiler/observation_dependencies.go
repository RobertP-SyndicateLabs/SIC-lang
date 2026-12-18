package compiler

import (
	"context"
	"time"
)

type observationDependencies uint8

const (
	observationMemoryDependency observationDependencies = 1 << iota
	observationThermalDependency
)

func observationDependency(
	identity string,
) (observationDependencies, bool) {
	switch identity {
	case "source", "provenance":
		return 0, true
	case "memory.total", "memory.available",
		"memory.availability":
		return observationMemoryDependency, true
	case "cpu.temperature.maximum",
		"cpu.temperature.minimum",
		"cpu.sensor.count", "cpu.availability":
		return observationThermalDependency, true
	}
	return 0, false
}

// The scope lock protects acquisition, retained outcomes,
// freshness and consumption. No new execution engine.
func (s *observationScope) obtainDependenciesLocked(
	ctx context.Context,
	required observationDependencies,
) (*canonicalObservation, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if err := s.freshnessLocked(); err != nil {
		return nil, err
	}

	authorization := s.authorization

	if authorization == nil {
		return nil, errObservationUnavailable
	}

	if s.observation == nil {
		if authorization.provenance != "MEASURED" &&
			authorization.provenance != "SIMULATED" {

			s.failure = errObservationInvalid
			return nil, s.failure
		}

		if authorization.provider.filesystem == nil {
			s.failure = errObservationUnavailable
			return nil, s.failure
		}

		s.observation = &canonicalObservation{
			snapshot: observationSnapshot{
				source: "linux-proc-sysfs-v1",
			},
			provenance: authorization.provenance,
		}
	}

	observed := s.observation
	pending := required &^ s.acquired

	if pending != 0 && !s.attempted {
		s.attempted = true
		observed.snapshot.started = time.Now()
	}

	for _, dependency := range []observationDependencies{
		observationMemoryDependency,
		observationThermalDependency,
	} {
		if pending&dependency == 0 {
			continue
		}

		if err := ctx.Err(); err != nil {
			s.failure = err
			return nil, err
		}

		if err := s.freshnessLocked(); err != nil {
			return nil, err
		}

		switch dependency {
		case observationMemoryDependency:
			observed.memoryFailure =
				authorization.provider.acquireMemory(
					ctx, &observed.snapshot,
				)

			if observed.memoryFailure != nil {
				observed.snapshot.memoryTotal =
					observationMeasurement{}
				observed.snapshot.memoryAvailable =
					observationMeasurement{}
			}

		case observationThermalDependency:
			observed.thermalFailure =
				authorization.provider.acquireThermal(
					ctx, &observed.snapshot,
				)

			if observed.thermalFailure != nil {
				observed.snapshot.cpuTemperatures = nil
			}
		}

		s.acquired |= dependency
		observed.snapshot.completed = time.Now()

		if err := ctx.Err(); err != nil {
			s.failure = err
			return nil, err
		}

		if err := s.freshnessLocked(); err != nil {
			return nil, err
		}
	}

	return observed, nil
}

// Select and consume under the same synchronization
// boundary. Unrequested groups cannot be read.
func (s *observationScope) valueFor(
	ctx context.Context,
	identity string,
) (sicValue, error) {
	required, valid := observationDependency(identity)

	if !valid {
		return sicValue{}, errObservationInvalid
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	return s.valueForDependencyLocked(ctx, identity, required)
}

func (s *observationScope) valueForDependencyLocked(
	ctx context.Context,
	identity string,
	required observationDependencies,
) (sicValue, error) {
	observed, err := s.obtainDependenciesLocked(
		ctx, required,
	)

	if err != nil {
		return sicValue{}, err
	}

	value, err := observed.value(identity)
	if err != nil {
		return sicValue{}, err
	}
	value.observation = newObservationMetadata(observed.provenance, observed.snapshot.started, s.authorization.maximumAge, required != 0)
	return value, nil
}
