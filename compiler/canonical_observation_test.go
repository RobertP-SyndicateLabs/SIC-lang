package compiler

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

const observedManuscript = `LANGUAGE "SIC 1.0".
GRAMMAR CANONICAL.
SCROLL ObservationQualification.
MODE CHANT.
PROFILE CIVIL.

WORK MemoryUsed MUST YIELD INTEGER:
    SIGIL total BE OBSERVE "memory.total"
    SIGIL available BE OBSERVE "memory.available"
    BESTOW total - available
CEASE WORK.

WORK HighestTemperature MUST YIELD INTEGER:
    BESTOW OBSERVE "cpu.temperature.maximum"
CEASE WORK.

WORK LowestTemperature MUST YIELD INTEGER:
    BESTOW OBSERVE "cpu.temperature.minimum"
CEASE WORK.

WORK MAIN:
    CHOIR:
        SUMMON WORK MemoryUsed TO YIELD SIGIL occupied
        SUMMON WORK HighestTemperature TO YIELD SIGIL maximum
        SUMMON WORK LowestTemperature TO YIELD SIGIL minimum
    CEASE CHOIR

    SAY: OBSERVE "source"
    SAY: OBSERVE "provenance"
    SAY: occupied
    SAY: maximum
    SAY: minimum
    SAY: OBSERVE "cpu.sensor.count"
CEASE WORK.
`

type observationCountingFS struct {
	fs.FS
	memoryReads atomic.Int64
	opens       atomic.Int64
}

func (f *observationCountingFS) Open(name string) (fs.File, error) {
	f.opens.Add(1)

	if name == "proc/meminfo" {
		f.memoryReads.Add(1)
	}

	return f.FS.Open(name)
}

func verifyObservedFixture(t *testing.T, expanded bool) {
	t.Helper()

	fixture := observationFixture()
	occupied := "8923732"

	if expanded {
		fixture["proc/meminfo"].Data = []byte(
			"MemTotal: 18446744073709551617 kB\n" +
				"MemAvailable: 18446744073709551616 kB\n",
		)

		occupied = "1"
	}

	filesystem := &observationCountingFS{FS: fixture}
	provider := observationProvider{filesystem: filesystem}

	var output bytes.Buffer

	err := executeCanonicalObserved(
		context.Background(),
		observedManuscript,
		"observed.sic",
		&output,
		provider,
		"SIMULATED",
	)

	if err != nil {
		t.Error(err)
		return
	}

	expected := "linux-proc-sysfs-v1\nSIMULATED\n" +
		occupied + "\n48200\n42800\n2\n"

	if output.String() != expected {
		t.Errorf(
			"observation mismatch: got %q expected %q",
			output.String(), expected,
		)
	}

	if filesystem.memoryReads.Load() != 1 ||
		filesystem.opens.Load() != 9 {
		t.Errorf(
			"acquisition count: memory=%d total=%d",
			filesystem.memoryReads.Load(),
			filesystem.opens.Load(),
		)
	}
}

func TestCanonicalObservedComputation(t *testing.T) {
	verifyObservedFixture(t, false)
}

func TestCanonicalObservedExactInteger(t *testing.T) {
	verifyObservedFixture(t, true)
}

func TestCanonicalObservedUnauthorized(t *testing.T) {
	var output bytes.Buffer

	err := ExecuteCanonicalContext(
		context.Background(),
		observedManuscript,
		"unauthorized.sic",
		&output,
	)

	var runtimeErr *CanonicalRuntimeError

	if !errors.As(err, &runtimeErr) ||
		runtimeErr.Code != "C1-R020" ||
		output.Len() != 0 {
		t.Fatalf(
			"unexpected authorization result: %v %q",
			err, output.String(),
		)
	}
}

func TestCanonicalObservedUnavailable(t *testing.T) {
	var output bytes.Buffer
	provider := observationProvider{}

	err := executeCanonicalObserved(
		context.Background(),
		observedManuscript,
		"unavailable.sic",
		&output,
		provider,
		"SIMULATED",
	)

	if !errors.Is(err, errObservationUnavailable) ||
		output.Len() != 0 {
		t.Fatal("unavailable observation published")
	}
}

func TestCanonicalObservedBeforeAcquisition(t *testing.T) {
	cases := []struct {
		name       string
		source     string
		provenance string
		cancelled  bool
	}{
		{"Invalid", "INVALID MANUSCRIPT", "SIMULATED", false},
		{"Provenance", observedManuscript, "UNKNOWN", false},
		{"Cancellation", observedManuscript, "SIMULATED", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			filesystem := &observationCountingFS{
				FS: observationFixture(),
			}

			provider := observationProvider{
				filesystem: filesystem,
			}

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			if tc.cancelled {
				cancel()
			}

			var output bytes.Buffer

			err := executeCanonicalObserved(
				ctx,
				tc.source,
				"before_acquisition.sic",
				&output,
				provider,
				tc.provenance,
			)

			if err == nil ||
				filesystem.opens.Load() != 0 ||
				output.Len() != 0 {
				t.Fatal("invalid execution initiated acquisition")
			}

			if tc.cancelled && !errors.Is(err, context.Canceled) {
				t.Fatal("cancellation identity lost")
			}

			if tc.name == "Provenance" &&
				!errors.Is(err, errObservationInvalid) {
				t.Fatal("invalid provenance identity lost")
			}
		})
	}
}

func TestCanonicalObservedConcurrentIsolation(t *testing.T) {
	const workers = 8
	const rounds = 16

	var group sync.WaitGroup

	for worker := 0; worker < workers; worker++ {
		group.Add(1)

		go func(worker int) {
			defer group.Done()

			for i := 0; i < rounds; i++ {
				verifyObservedFixture(t, worker%2 != 0)
			}
		}(worker)
	}

	group.Wait()

	t.Logf(
		"INDEPENDENT OBSERVED EXECUTIONS: %d",
		workers*rounds,
	)
}

func TestCanonicalObservedRetainedIdentity(t *testing.T) {
	fixture := observationFixture()

	fixture["proc/meminfo"].Data = []byte(
		"MemTotal: 18446744073709551617 kB\n" +
			"MemAvailable: 18446744073709551616 kB\n",
	)

	provider := observationProvider{filesystem: fixture}

	snapshot, err := provider.acquire(context.Background())

	if err != nil {
		t.Fatal(err)
	}

	observation := &canonicalObservation{
		snapshot:   snapshot,
		provenance: "SIMULATED",
	}

	value, err := observation.value("memory.total")

	if err != nil {
		t.Fatal(err)
	}

	retained, ok := value.asInteger()

	if !ok ||
		retained.cmp(snapshot.memoryTotal.value) != 0 ||
		retained.large != snapshot.memoryTotal.value.large {
		t.Fatal("expanded observation representation changed")
	}
}

func TestCanonicalObservedLive(t *testing.T) {
	if os.Getenv("SIC_OBSERVATION_LIVE") != "1" {
		t.Skip("explicit live acquisition required")
	}

	provider := observationProvider{filesystem: os.DirFS("/")}

	for i := 0; i < 16; i++ {
		snapshot, err := provider.acquire(context.Background())

		if err != nil {
			t.Fatal(err)
		}

		authorized := &canonicalObservation{
			snapshot:   snapshot,
			provenance: "MEASURED",
		}

		ctx := context.WithValue(
			context.Background(),
			canonicalObservationKey{},
			authorized,
		)

		occupied, err := snapshot.memoryTotal.value.sub(
			snapshot.memoryAvailable.value,
		)

		if err != nil {
			t.Fatal(err)
		}

		maximum := snapshot.cpuTemperatures[0].value
		minimum := maximum

		for _, reading := range snapshot.cpuTemperatures {
			if reading.value.cmp(maximum) > 0 {
				maximum = reading.value
			}

			if reading.value.cmp(minimum) < 0 {
				minimum = reading.value
			}
		}

		expected := strings.Join([]string{
			snapshot.source,
			"MEASURED",
			occupied.String(),
			maximum.String(),
			minimum.String(),
			integerFromInt64(int64(len(snapshot.cpuTemperatures))).String(),
		}, "\n") + "\n"

		var output bytes.Buffer

		err = ExecuteCanonicalContext(
			ctx,
			observedManuscript,
			"live_observation.sic",
			&output,
		)

		if err != nil {
			t.Fatal(err)
		}

		if output.String() != expected {
			t.Fatalf(
				"live observation mismatch: got %q expected %q",
				output.String(), expected,
			)
		}

		t.Logf(
			"LIVE CANONICAL OBSERVATION %d\n%s",
			i+1, output.String(),
		)
	}
}
