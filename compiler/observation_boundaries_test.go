package compiler

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
)

func TestObservationBoundariesExactDomain(t *testing.T) {
	cases := []struct {
		raw      string
		expected string
	}{
		{"0", "0"},
		{"1", "1"},
		{"-1", "-1"},
		{"9223372036854775807",
			"9223372036854775807"},
		{"9223372036854775808",
			"9223372036854775808"},
		{"-9223372036854775809",
			"-9223372036854775809"},
		{"18446744073709551615",
			"18446744073709551615"},
		{"18446744073709551616",
			"18446744073709551616"},
		{"18446744073709551617",
			"18446744073709551617"},
	}

	for _, tc := range cases {
		t.Run(tc.raw, func(t *testing.T) {
			acquired, err := observationInteger(
				tc.raw,
			)

			if err != nil {
				t.Fatal(err)
			}

			// Transfer into the existing canonical
			// value domain without textual conversion.
			value := valueFromInteger(acquired)

			retained, ok := value.asInteger()

			if !ok ||
				retained.String() != tc.expected ||
				retained.cmp(acquired) != 0 {
				t.Fatal(
					"canonical numerical identity changed",
				)
			}

			if retained.large != acquired.large {
				t.Fatal(
					"expanded representation reconstructed",
				)
			}
		})
	}
}

func TestObservationBoundariesAcceptedLimits(t *testing.T) {
	for _, raw := range []string{
		"0",
		"1",
		"149999",
		"150000",
	} {
		value, err := observationTemperature(raw)

		if err != nil || value.String() != raw {
			t.Fatalf(
				"accepted boundary %s: %v",
				raw, err,
			)
		}
	}

	for _, raw := range []string{
		"0",
		"10",
	} {
		total, available, err :=
			observationMemory(
				"MemTotal: 10 kB\n" +
					"MemAvailable: " + raw + " kB\n",
			)

		if err != nil ||
			total.value.String() != "10" ||
			available.value.String() != raw {
			t.Fatal(
				"valid memory boundary rejected",
				raw, err,
			)
		}
	}
}

func TestObservationBoundariesAbsentProvider(t *testing.T) {
	provider := observationProvider{}

	snapshot, err := provider.acquire(
		context.Background(),
	)

	if !errors.Is(
		err, errObservationUnavailable,
	) {
		t.Fatal(err)
	}

	if snapshot.source != "" ||
		!snapshot.started.IsZero() ||
		!snapshot.completed.IsZero() ||
		len(snapshot.cpuTemperatures) != 0 {
		t.Fatal("absent provider published observation")
	}
}

func TestObservationBoundariesConcurrentSnapshots(t *testing.T) {
	const workers = 16
	const rounds = 32

	// The fixture is immutable throughout concurrent
	// acquisition. This does not qualify concurrent
	// mutation of a provider's filesystem.
	fixture := observationFixture()

	provider := observationProvider{
		filesystem: fixture,
	}

	var group sync.WaitGroup

	failures := make(
		chan error,
		workers*rounds,
	)

	for worker := 0; worker < workers; worker++ {
		group.Add(1)

		go func() {
			defer group.Done()

			for round := 0; round < rounds; round++ {
				snapshot, err := provider.acquire(
					context.Background(),
				)

				if err != nil {
					failures <- err
					continue
				}

				if snapshot.memoryTotal.value.String() !=
					"11351444" ||
					snapshot.memoryAvailable.value.String() !=
						"2427712" ||
					len(snapshot.cpuTemperatures) != 2 ||
					snapshot.cpuTemperatures[0].identity !=
						"cpu-0-0-0" ||
					snapshot.cpuTemperatures[1].identity !=
						"cpu-0-2-1" ||
					snapshot.cpuTemperatures[0].value.String() !=
						"42800" ||
					snapshot.cpuTemperatures[1].value.String() !=
						"48200" ||
					snapshot.completed.Before(snapshot.started) {
					failures <- fmt.Errorf(
						"inconsistent acquisition snapshot",
					)
					continue
				}

				// Mutate only the returned snapshot's
				// independently owned slice.
				snapshot.cpuTemperatures[0].identity =
					"LOCAL MUTATION"
			}
		}()
	}

	group.Wait()
	close(failures)

	for err := range failures {
		t.Error(err)
	}

	final, err := provider.acquire(
		context.Background(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if final.cpuTemperatures[0].identity !=
		"cpu-0-0-0" {
		t.Fatal("snapshot mutation escaped")
	}

	t.Logf(
		"INDEPENDENT SNAPSHOTS: %d",
		workers*rounds+1,
	)
}

func TestObservationBoundariesTypedSnapshot(t *testing.T) {
	provider := observationProvider{
		filesystem: observationFixture(),
	}

	snapshot, err := provider.acquire(
		context.Background(),
	)

	if err != nil {
		t.Fatal(err)
	}

	parent := newSigilTable()

	storeSigilBinding(
		parent,
		"memory_total",
		canonicalEntry(
			valueFromInteger(
				snapshot.memoryTotal.value,
			),
		),
		false,
	)

	storeSigilBinding(
		parent,
		"memory_available",
		canonicalEntry(
			valueFromInteger(
				snapshot.memoryAvailable.value,
			),
		),
		false,
	)

	storeSigilBinding(
		parent,
		"private_observation",
		canonicalEntry(
			valueFromInteger(
				snapshot.cpuTemperatures[0].value,
			),
		),
		true,
	)

	visible := newVisibleSigilSnapshot(parent)

	for _, name := range []string{
		"memory_total",
		"memory_available",
	} {
		original, exists :=
			captureSigilEntry(parent, name)

		if !exists || original.canonical == nil {
			t.Fatal("typed observation missing")
		}

		copied, exists :=
			captureSigilEntry(visible, name)

		if !exists || copied != original {
			t.Fatal("retained identity changed")
		}
	}

	if _, exists := captureSigilEntry(
		visible, "private_observation",
	); exists {
		t.Fatal(
			"protected observation entered visible snapshot",
		)
	}

	writeSigilEntry(
		visible, "memory_total", "0",
	)

	original, exists :=
		captureSigilEntry(parent, "memory_total")

	if !exists || original.canonical == nil {
		t.Fatal("original observation lost")
	}

	retained, ok := original.canonical.asInteger()

	if !ok || retained.String() != "11351444" {
		t.Fatal("snapshot mutation changed source")
	}
}
