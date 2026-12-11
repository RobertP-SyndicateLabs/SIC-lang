package compiler

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

func TestObservationDependenciesEconomy(t *testing.T) {
	cases := []struct {
		name        string
		identities  []string
		expected    []string
		opens       int64
		memoryReads int64
	}{
		{
			"Metadata",
			[]string{"source", "provenance"},
			[]string{"linux-proc-sysfs-v1", "SIMULATED"},
			0, 0,
		},
		{
			"Memory",
			[]string{"memory.availability", "memory.available", "memory.total"},
			[]string{"AVAILABLE", "2427712", "11351444"},
			1, 1,
		},
		{
			"Thermal",
			[]string{"cpu.availability", "cpu.temperature.maximum",
				"cpu.temperature.minimum", "cpu.sensor.count"},
			[]string{"AVAILABLE", "48200", "42800", "2"},
			8, 0,
		},
		{
			"MemoryThenThermal",
			[]string{"memory.available", "cpu.temperature.maximum"},
			[]string{"2427712", "48200"},
			9, 1,
		},
		{
			"ThermalThenMemory",
			[]string{"cpu.temperature.maximum", "memory.available"},
			[]string{"48200", "2427712"},
			9, 1,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for trial := 0; trial < 128; trial++ {
				filesystem := &observationCountingFS{
					FS: observationFixture(),
				}

				ctx := withObservationScope(
					context.Background(),
					testObservationAuthorization(filesystem),
				)

				scope := activeObservationScope(ctx)

				var group sync.WaitGroup

				for worker := 0; worker < 8; worker++ {
					group.Add(1)

					go func() {
						defer group.Done()

						for i, identity := range tc.identities {
							value, err := scope.valueFor(ctx, identity)

							if err != nil {
								t.Error(err)
								return
							}

							actual, ok := value.asText()

							if !ok {
								integer, valid := value.asInteger()
								if !valid {
									t.Error("incorrect value type")
									return
								}
								actual = integer.String()
							}

							if actual != tc.expected[i] {
								t.Errorf("%s: %q", identity, actual)
							}
						}
					}()
				}

				group.Wait()

				if filesystem.opens.Load() != tc.opens ||
					filesystem.memoryReads.Load() != tc.memoryReads {
					t.Fatal("unexpected acquisition count",
						filesystem.opens.Load(),
						filesystem.memoryReads.Load())
				}
			}

			t.Logf("SCOPES=128 OPENS_PER_SCOPE=%d", tc.opens)
		})
	}
}

func TestObservationDependenciesFreshness(t *testing.T) {
	filesystem := &observationCountingFS{
		FS: observationFixture(),
	}

	ctx := withObservationScope(
		context.Background(),
		testObservationAuthorization(filesystem),
	)

	scope := activeObservationScope(ctx)

	if _, err := scope.valueFor(ctx, "source"); err != nil {
		t.Fatal(err)
	}

	if scope.attempted || filesystem.opens.Load() != 0 {
		t.Fatal("metadata started acquisition")
	}

	if _, err := scope.valueFor(ctx, "memory.available"); err != nil {
		t.Fatal(err)
	}

	scope.mu.Lock()
	scope.observation.snapshot.started =
		time.Now().Add(-10 * time.Second)
	scope.mu.Unlock()

	for i := 0; i < 16; i++ {
		_, err := scope.valueFor(ctx, "cpu.temperature.maximum")

		if !errors.Is(err, errObservationStale) {
			t.Fatal("expired scope extended", err)
		}
	}

	if filesystem.opens.Load() != 1 {
		t.Fatal("expired scope initiated thermal acquisition")
	}

	if !errors.Is(
		observationPublicationError(ctx),
		errObservationStale,
	) {
		t.Fatal("stale publication accepted")
	}
}

func TestObservationDependenciesFailureRetention(t *testing.T) {
	fixture := observationFixture()
	delete(fixture, "proc/meminfo")

	filesystem := &observationCountingFS{FS: fixture}

	ctx := withObservationScope(
		context.Background(),
		testObservationAuthorization(filesystem),
	)

	scope := activeObservationScope(ctx)

	for i := 0; i < 16; i++ {
		value, err := scope.valueFor(ctx, "memory.availability")

		if err != nil {
			t.Fatal(err)
		}

		state, ok := value.asText()

		if !ok || state != "UNAVAILABLE" {
			t.Fatal("missing memory misclassified")
		}

		_, err = scope.valueFor(ctx, "memory.available")

		if !errors.Is(err, errObservationUnavailable) {
			t.Fatal("missing value accepted")
		}
	}

	if filesystem.opens.Load() != 1 {
		t.Fatal("unnecessary or repeated acquisition")
	}

	value, err := scope.valueFor(ctx, "cpu.temperature.maximum")

	if err != nil {
		t.Fatal(err)
	}

	integer, ok := value.asInteger()

	if !ok || integer.String() != "48200" {
		t.Fatal("valid thermal value lost")
	}

	if filesystem.opens.Load() != 9 {
		t.Fatal("incorrect combined acquisition count")
	}
}

func TestObservationDependenciesCancellation(t *testing.T) {
	filesystem := &observationCountingFS{
		FS: observationFixture(),
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ctx = withObservationScope(
		ctx, testObservationAuthorization(filesystem),
	)

	scope := activeObservationScope(ctx)

	cancel()

	_, err := scope.valueFor(ctx, "memory.available")

	if !errors.Is(err, context.Canceled) ||
		filesystem.opens.Load() != 0 {
		t.Fatal("cancelled acquisition proceeded")
	}
}
