package compiler

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"
)

func metadataGenerationScope(
	started time.Time,
) *observationScope {
	return &observationScope{
		authorization: &observationAuthorization{
			provider: observationProvider{
				filesystem: os.DirFS("."),
			},
			provenance: "SIMULATED",
			maximumAge: time.Second,
		},
		generation: 1,
		attempted:  true,
		acquired:   observationMemoryDependency,
		observation: &canonicalObservation{
			provenance: "SIMULATED",
			snapshot: observationSnapshot{
				source:    "linux-proc-sysfs-v1",
				started:   started,
				completed: started.Add(time.Millisecond),
			},
		},
	}
}

func TestMetadataObservationGenerationFreshRetention(t *testing.T) {
	started := time.Unix(2000, 0)

	for _, now := range []time.Time{
		started.Add(time.Millisecond),
		started.Add(time.Second),
	} {
		scope := metadataGenerationScope(started)

		original := scope.observation
		authority := scope.authorization

		transition, err :=
			scope.prepareNextObservationGeneration(
				context.Background(),
				now,
			)

		if err != nil ||
			transition != observationGenerationRetained {
			t.Fatalf("fresh generation rejected: %v", err)
		}

		if scope.observation != original ||
			scope.authorization != authority ||
			scope.generation != 1 ||
			scope.acquired != observationMemoryDependency ||
			!scope.attempted {
			t.Fatal("fresh generation was modified")
		}
	}
}

func TestMetadataObservationGenerationExpiredReplacement(t *testing.T) {
	started := time.Unix(2000, 0)
	now := started.Add(time.Second + time.Nanosecond)

	for _, sticky := range []bool{false, true} {
		scope := metadataGenerationScope(started)

		original := scope.observation
		authority := scope.authorization

		if sticky {
			scope.failure = errObservationStale
		}

		transition, err :=
			scope.prepareNextObservationGeneration(
				context.Background(),
				now,
			)

		if err != nil ||
			transition != observationGenerationReplaced {
			t.Fatalf("expired generation not replaced: %v", err)
		}

		if scope.observation != nil ||
			scope.attempted ||
			scope.acquired != 0 ||
			scope.failure != nil ||
			scope.generation != 2 {
			t.Fatal("generation state was not replaced coherently")
		}

		if scope.authorization != authority {
			t.Fatal("generation replacement changed authority")
		}

		if !original.snapshot.started.Equal(started) ||
			!original.snapshot.completed.Equal(
				started.Add(time.Millisecond),
			) {
			t.Fatal("retired acquisition was modified")
		}
	}
}

func TestMetadataObservationGenerationNoRetroactiveRenewal(t *testing.T) {
	started := time.Unix(2000, 0)
	now := started.Add(2 * time.Second)

	scope := metadataGenerationScope(started)

	old := valueFromText("OLD")

	old.observation = newObservationMetadata(
		"SIMULATED",
		started,
		time.Second,
		true,
	)

	originalMetadata := old.observation

	transition, err :=
		scope.prepareNextObservationGeneration(
			context.Background(),
			now,
		)

	if err != nil ||
		transition != observationGenerationReplaced {
		t.Fatal("generation replacement failed")
	}

	fresh := valueFromText("NEW")

	fresh.observation = newObservationMetadata(
		"SIMULATED",
		now,
		time.Second,
		true,
	)

	if old.observation != originalMetadata {
		t.Fatal("old value metadata changed")
	}

	if old.observation.freshnessAt(now) == nil {
		t.Fatal("retired value became fresh")
	}

	if fresh.observation.freshnessAt(now) != nil {
		t.Fatal("new value was not fresh")
	}

	mixed := combineObservationMetadata(
		old.observation,
		fresh.observation,
	)

	if mixed.freshnessAt(now) == nil ||
		!mixed.expires.Equal(originalMetadata.expires) {
		t.Fatal("new generation renewed an old dependency")
	}
}

func TestMetadataObservationGenerationPersistentFailures(t *testing.T) {
	started := time.Unix(2000, 0)
	now := started.Add(2 * time.Second)

	for _, failure := range []error{
		errObservationInvalid,
		errObservationUnavailable,
		context.Canceled,
		context.DeadlineExceeded,
		errors.New("persistent provider failure"),
	} {
		scope := metadataGenerationScope(started)

		scope.failure = failure

		original := scope.observation

		transition, err :=
			scope.prepareNextObservationGeneration(
				context.Background(),
				now,
			)

		if err != failure ||
			transition != observationGenerationRetained {
			t.Fatal("persistent failure was not preserved")
		}

		if scope.failure != failure ||
			scope.observation != original ||
			scope.generation != 1 {
			t.Fatal("persistent failure changed generation state")
		}
	}
}

func TestMetadataObservationGenerationAuthorityBoundary(t *testing.T) {
	started := time.Unix(2000, 0)
	now := started.Add(2 * time.Second)

	specimens := []struct {
		name     string
		change   func(*observationScope)
		expected error
	}{
		{
			name: "missing authority",
			change: func(s *observationScope) {
				s.authorization = nil
			},
			expected: errObservationUnavailable,
		},
		{
			name: "invalid provenance",
			change: func(s *observationScope) {
				s.authorization.provenance = "INVALID"
			},
			expected: errObservationInvalid,
		},
		{
			name: "missing provider",
			change: func(s *observationScope) {
				s.authorization.provider.filesystem = nil
			},
			expected: errObservationUnavailable,
		},
		{
			name: "invalid maximum age",
			change: func(s *observationScope) {
				s.authorization.maximumAge = 0
			},
			expected: errObservationStale,
		},
	}

	for _, specimen := range specimens {
		t.Run(specimen.name, func(t *testing.T) {
			scope := metadataGenerationScope(started)

			specimen.change(scope)

			original := scope.observation

			transition, err :=
				scope.prepareNextObservationGeneration(
					context.Background(),
					now,
				)

			if !errors.Is(err, specimen.expected) ||
				transition != observationGenerationRetained {
				t.Fatalf("authority failure not retained: %v", err)
			}

			if scope.observation != original ||
				scope.generation != 1 {
				t.Fatal("invalid authority replaced generation")
			}
		})
	}
}

func TestMetadataObservationGenerationCancellation(t *testing.T) {
	started := time.Unix(2000, 0)
	now := started.Add(2 * time.Second)

	scope := metadataGenerationScope(started)

	original := scope.observation

	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	transition, err :=
		scope.prepareNextObservationGeneration(
			ctx,
			now,
		)

	if !errors.Is(err, context.Canceled) ||
		transition != observationGenerationRetained {
		t.Fatal("cancelled transition was accepted")
	}

	if scope.observation != original ||
		scope.generation != 1 {
		t.Fatal("cancellation modified generation state")
	}
}

func TestMetadataObservationGenerationIncompleteRejection(t *testing.T) {
	started := time.Unix(2000, 0)
	now := started.Add(2 * time.Second)

	specimens := []func(*observationScope){
		func(s *observationScope) {
			s.acquired = 0
		},
		func(s *observationScope) {
			s.observation.snapshot.completed = time.Time{}
		},
		func(s *observationScope) {
			s.observation.snapshot.completed =
				started.Add(2 * time.Second)
		},
		func(s *observationScope) {
			s.observation.snapshot.completed =
				started.Add(-time.Second)
		},
		func(s *observationScope) {
			s.observation.snapshot.started = time.Time{}
		},
	}

	for index, change := range specimens {
		scope := metadataGenerationScope(started)

		change(scope)

		original := scope.observation

		transition, err :=
			scope.prepareNextObservationGeneration(
				context.Background(),
				now,
			)

		if !errors.Is(err, errObservationStale) ||
			transition != observationGenerationRetained {
			t.Fatalf("invalid acquisition admitted: %d", index)
		}

		if scope.observation != original ||
			scope.generation != 1 {
			t.Fatal("invalid acquisition state was replaced")
		}
	}
}

func TestMetadataObservationGenerationOverflow(t *testing.T) {
	started := time.Unix(2000, 0)

	scope := metadataGenerationScope(started)

	scope.generation = ^uint64(0)

	original := scope.observation

	transition, err :=
		scope.prepareNextObservationGeneration(
			context.Background(),
			started.Add(2*time.Second),
		)

	if err == nil ||
		transition != observationGenerationRetained ||
		scope.observation != original ||
		scope.generation != ^uint64(0) {
		t.Fatal("generation identity overflow was permitted")
	}
}
