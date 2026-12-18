package compiler

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

func TestMetadataMigrationGroupFailureMatrix(t *testing.T) {
	started := time.Unix(2000, 0)
	memory := errors.New("retained memory provider failure")
	thermal := errors.New("retained thermal provider failure")

	for _, c := range []struct {
		name            string
		memory, thermal error
		sticky          bool
	}{
		{"memory", memory, nil, false},
		{"thermal", nil, thermal, false},
		{"both", memory, thermal, false},
		{"historical_stale", memory, thermal, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := metadataGenerationScope(started)
			s.acquired = observationMemoryDependency | observationThermalDependency
			s.observation.memoryFailure = c.memory
			s.observation.thermalFailure = c.thermal
			original := s.observation

			// A failed group must not poison other admitted groups
			// before expiration.
			transition, err := s.prepareNextObservationGeneration(
				context.Background(), started.Add(time.Second),
			)
			if transition != observationGenerationRetained || err != nil {
				t.Fatalf("fresh generation changed: %v", err)
			}

			if c.sticky {
				s.failure = errObservationStale
			}
			oldFailure := s.failure
			want := c.memory
			if want == nil {
				want = c.thermal
			}

			transition, err = s.prepareNextObservationGeneration(
				context.Background(), started.Add(time.Second+time.Nanosecond),
			)
			if transition != observationGenerationRetained || err != want {
				t.Fatalf("Q38B_GROUP_FAILURE_REPLACED: transition=%v error=%v", transition, err)
			}
			if s.observation != original || s.generation != 1 ||
				s.failure != oldFailure || !s.attempted ||
				s.acquired != observationMemoryDependency|observationThermalDependency ||
				original.memoryFailure != c.memory || original.thermalFailure != c.thermal ||
				!original.snapshot.started.Equal(started) ||
				!original.snapshot.completed.Equal(started.Add(time.Millisecond)) {
				t.Fatal("retained acquisition state mutated")
			}
		})
	}
}

func TestMetadataMigrationGroupFailurePrecedence(t *testing.T) {
	started := time.Unix(2000, 0)
	now := started.Add(2 * time.Second)
	for _, c := range []struct {
		name      string
		change    func(*observationScope)
		cancelled bool
		want      error
	}{
		{"cancelled", func(s *observationScope) {}, true, context.Canceled},
		{"authority", func(s *observationScope) { s.authorization = nil }, false, errObservationUnavailable},
		{"scope_failure", func(s *observationScope) { s.failure = errObservationInvalid }, false, errObservationInvalid},
		{"incomplete", func(s *observationScope) { s.observation.snapshot.completed = time.Time{} }, false, errObservationStale},
		{"overflow", func(s *observationScope) { s.generation = ^uint64(0) }, false, errObservationUnavailable},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := metadataGenerationScope(started)
			s.observation.memoryFailure = errors.New("group failure")
			c.change(s)
			original, generation := s.observation, s.generation
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if c.cancelled {
				cancel()
			}
			transition, err := s.prepareNextObservationGeneration(ctx, now)
			if transition != observationGenerationRetained || err != c.want ||
				s.observation != original || s.generation != generation {
				t.Fatalf("existing precedence changed: %v", err)
			}
		})
	}
}

func TestMetadataMigrationGroupFailureProvider(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		name, failed, healthy string
		invalid               bool
	}{
		{"memory_unavailable", "memory.available", "cpu.temperature.maximum", false},
		{"memory_invalid", "memory.available", "cpu.temperature.maximum", true},
		{"thermal_unavailable", "cpu.temperature.maximum", "memory.available", false},
		{"thermal_invalid", "cpu.temperature.maximum", "memory.available", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			s, fs := metadataLiveObservationScope(t)
			s.authorization.maximumAge = time.Hour
			fixture := observationFixture()
			path := "proc/meminfo"
			if c.failed != "memory.available" {
				path = "sys/class/thermal/thermal_zone1/temp"
			}
			wantKind := errObservationUnavailable
			if c.invalid {
				fixture[path].Data = []byte("INVALID\n")
				if c.failed == "memory.available" {
					fixture[path].Data = []byte("MemTotal: unknown kB\nMemAvailable: 1 kB\n")
				}
				wantKind = errObservationInvalid
			} else {
				delete(fixture, path)
			}
			fs.FS = fixture

			_, err := s.generationValueFor(ctx, c.failed)
			if !errors.Is(err, wantKind) {
				t.Fatalf("expected real provider failure, got %v", err)
			}
			original := s.observation
			want := original.memoryFailure
			if c.failed != "memory.available" {
				want = original.thermalFailure
			}
			if want == nil || s.failure != nil {
				t.Fatal("provider group failure not independently retained")
			}
			healthy, err := s.generationValueFor(ctx, c.healthy)
			if err != nil || healthy.observation == nil {
				t.Fatalf("unrelated fresh group rejected: %v", err)
			}

			// Deterministic expiration: no mutation of returned metadata.
			metadataExpireAcquisition(t, s)
			started, completed := original.snapshot.started, original.snapshot.completed
			opens := fs.opens.Load()
			fs.FS = observationFixture()
			for _, identity := range []string{c.failed, c.healthy} {
				_, err := s.generationValueFor(ctx, identity)
				if err != want {
					t.Fatalf("expired generation erased provider failure: %v", err)
				}
			}
			if s.generation != 1 || s.observation != original ||
				s.failure != errObservationStale ||
				fs.opens.Load() != opens ||
				!original.snapshot.started.Equal(started) ||
				!original.snapshot.completed.Equal(completed) {
				t.Fatal("failed generation reacquired or mutated")
			}

			// Legacy acquisition remains subject to the historical gate.
			if _, err := s.valueFor(ctx, c.healthy); err != errObservationStale {
				t.Fatalf("legacy acquisition changed: %v", err)
			}
		})
	}
}

func TestMetadataMigrationGroupFailureNaturalConcurrent(t *testing.T) {
	s, fs := metadataLiveObservationScope(t)
	ctx := context.Background()
	fixture := observationFixture()
	delete(fixture, "proc/meminfo")
	fs.FS = fixture
	if _, err := s.generationValueFor(ctx, "memory.available"); !errors.Is(err, errObservationUnavailable) {
		t.Fatalf("expected missing memory: %v", err)
	}
	old, err := s.generationValueFor(ctx, "cpu.temperature.maximum")
	if err != nil {
		t.Fatal(err)
	}
	original := s.observation
	want := original.memoryFailure
	if want == nil {
		t.Fatal("missing group failure")
	}
	started, completed := original.snapshot.started, original.snapshot.completed
	opens := fs.opens.Load()
	metadataWaitForNaturalExpiry(t, old.observation)
	fs.FS = observationFixture()

	const workers = 32
	var group sync.WaitGroup
	start := make(chan struct{})
	failures := make([]error, workers)
	for index := range failures {
		group.Add(1)
		go func(index int) {
			defer group.Done()
			<-start
			identity := "memory.available"
			if index%2 != 0 {
				identity = "cpu.temperature.maximum"
			}
			_, failures[index] = s.generationValueFor(ctx, identity)
		}(index)
	}
	close(start)
	group.Wait()
	for index, failure := range failures {
		if failure != want {
			t.Fatalf("worker %d lost retained provider failure: %v", index, failure)
		}
	}
	if s.observation != original || s.generation != 1 || s.failure != nil ||
		fs.opens.Load() != opens || original.memoryFailure != want ||
		!original.snapshot.started.Equal(started) ||
		!original.snapshot.completed.Equal(completed) ||
		old.observation.freshnessAt(time.Now()) == nil {
		t.Fatal("concurrent expiry altered failed generation or renewed value")
	}
}
