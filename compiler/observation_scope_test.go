package compiler

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

func testObservationAuthorization(
	filesystem *observationCountingFS,
) *observationAuthorization {
	return &observationAuthorization{
		provider: observationProvider{
			filesystem: filesystem,
		},
		provenance: "SIMULATED",
		maximumAge: observationMaximumAge,
	}
}

func TestObservationScopeLazy(t *testing.T) {
	filesystem := &observationCountingFS{
		FS: observationFixture(),
	}

	ctx := withObservationScope(
		context.Background(),
		testObservationAuthorization(filesystem),
	)

	source := `LANGUAGE "SIC 1.0".
GRAMMAR CANONICAL.
SCROLL LazyObservation.
MODE CHANT.
PROFILE CIVIL.
WORK MAIN:
    SAY: "NO ACQUISITION"
CEASE WORK.
`

	var output bytes.Buffer

	err := ExecuteCanonicalContext(
		ctx, source, "lazy.sic", &output,
	)

	if err != nil ||
		output.String() != "NO ACQUISITION\n" ||
		filesystem.opens.Load() != 0 {
		t.Fatalf("lazy execution: %v %q", err, output.String())
	}
}

func TestObservationScopeFreshness(t *testing.T) {
	filesystem := &observationCountingFS{
		FS: observationFixture(),
	}

	ctx := withObservationScope(
		context.Background(),
		testObservationAuthorization(filesystem),
	)

	scope := activeObservationScope(ctx)

	first, err := scope.obtain(ctx)

	if err != nil {
		t.Fatal(err)
	}

	// Deterministic expiry without sleeping.
	// No concurrent consumer exists in this specimen.
	scope.mu.Lock()
	first.snapshot.started =
		time.Now().Add(-10 * time.Second)
	scope.mu.Unlock()

	for i := 0; i < 16; i++ {
		result, err := scope.obtain(ctx)

		if result != nil ||
			!errors.Is(err, errObservationStale) {
			t.Fatal("expired observation was replaced")
		}
	}

	if !errors.Is(
		observationPublicationError(ctx),
		errObservationStale,
	) {
		t.Fatal("expired publication accepted")
	}

	if filesystem.memoryReads.Load() != 1 {
		t.Fatal("expired scope reacquired")
	}
}

func TestObservationScopeFailureRetention(t *testing.T) {
	fixture := observationFixture()
	delete(fixture, "proc/meminfo")

	filesystem := &observationCountingFS{FS: fixture}
	ctx := withObservationScope(
		context.Background(),
		testObservationAuthorization(filesystem),
	)
	scope := activeObservationScope(ctx)

	var accepted *canonicalObservation

	for i := 0; i < 16; i++ {
		result, err := scope.obtain(ctx)
		if err != nil || result == nil {
			t.Fatal("partial observation rejected", err)
		}
		if accepted == nil {
			accepted = result
		}
		if accepted != result {
			t.Fatal("snapshot identity changed")
		}

		_, err = result.value("memory.available")
		if !errors.Is(err, errObservationUnavailable) {
			t.Fatal("missing memory accepted")
		}

		value, err := result.value("cpu.temperature.maximum")
		if err != nil {
			t.Fatal(err)
		}
		integer, ok := value.asInteger()
		if !ok || integer.String() != "48200" {
			t.Fatal("valid thermal value lost")
		}
	}

	if filesystem.memoryReads.Load() != 1 {
		t.Fatal("acquisition repeated")
	}
	if err := observationPublicationError(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestObservationScopeSharedAcquisition(t *testing.T) {
	filesystem := &observationCountingFS{
		FS: observationFixture(),
	}

	ctx := withObservationScope(
		context.Background(),
		testObservationAuthorization(filesystem),
	)

	scope := activeObservationScope(ctx)

	const count = 64

	results := make([]*canonicalObservation, count)

	var group sync.WaitGroup

	for i := range results {
		group.Add(1)

		go func(index int) {
			defer group.Done()

			observation, err := scope.obtain(ctx)

			if err != nil {
				t.Error(err)
				return
			}

			results[index] = observation
		}(i)
	}

	group.Wait()

	for _, result := range results {
		if result == nil || result != results[0] {
			t.Fatal("scope observation identity diverged")
		}
	}

	if filesystem.memoryReads.Load() != 1 ||
		filesystem.opens.Load() != 9 {
		t.Fatal("collective acquisition repeated")
	}
}

const productionObservationSpecimen = `LANGUAGE "SIC 1.0".
GRAMMAR CANONICAL.
SCROLL ProductionObservation.
MODE CHANT.
PROFILE CIVIL.

WORK ReadMemory MUST YIELD INTEGER:
    BESTOW OBSERVE "memory.available"
CEASE WORK.

WORK ReadThermal MUST YIELD INTEGER:
    BESTOW OBSERVE "cpu.temperature.maximum"
CEASE WORK.

WORK Assess MUST YIELD TEXT:
    CHOIR:
        SUMMON WORK ReadMemory TO YIELD SIGIL available
        SUMMON WORK ReadThermal TO YIELD SIGIL maximum
    CEASE CHOIR

    DISCERN available > 100 AND maximum < 50000:
        BESTOW "WITHIN POLICY"
    OTHERWISE:
        BESTOW "OUTSIDE POLICY"
    CEASE DISCERN
CEASE WORK.

WORK MAIN:
    SAY: OBSERVE "provenance"

    ALTAR AT "127.0.0.1:0":
        ROUTE GET "/health" TO ANSWER "ALIVE"
        ROUTE GET "/source" TO ANSWER OBSERVE "provenance"
        ROUTE GET "/assessment" TO WORK Assess
    CEASE ALTAR
CEASE WORK.
`

func observationHTTP(
	t *testing.T,
	address, path string,
	status int,
	expected string,
) {
	t.Helper()

	// Each probe owns its transport and connections.
	// Do not leave speculative or idle connections
	// in the process-wide default transport.
	transport := &http.Transport{
		DisableKeepAlives: true,
	}

	defer transport.CloseIdleConnections()

	client := &http.Client{
		Transport: transport,
		Timeout:   3 * time.Second,
	}

	response, err := client.Get(
		"http://" + address + path,
	)

	if err != nil {
		t.Error(err)
		return
	}

	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)

	if err != nil ||
		response.StatusCode != status ||
		string(body) != expected {

		t.Errorf(
			"%s: status=%d body=%q error=%v",
			path, response.StatusCode, body, err,
		)
	}
}

func TestObservationScopeActualHTTP(t *testing.T) {
	fixture := observationFixture()

	filesystem := &observationCountingFS{
		FS: fixture,
	}

	ctx := withObservationScope(
		context.Background(),
		testObservationAuthorization(filesystem),
	)

	var output bytes.Buffer

	service, err := ExecuteCanonicalWithAltar(
		ctx,
		productionObservationSpecimen,
		"observed_http.sic",
		&output,
	)

	if service != nil {
		defer func() {
			shutdown, cancel := context.WithTimeout(
				context.Background(), 5*time.Second,
			)

			defer cancel()

			if err := service.Shutdown(shutdown); err != nil {
				t.Error(err)
			}
		}()
	}

	if err != nil || service == nil {
		t.Fatal(err)
	}

	if output.String() != "SIMULATED\n" ||
		filesystem.memoryReads.Load() != 0 || filesystem.opens.Load() != 0 {
		t.Fatal("incorrect startup acquisition")
	}

	address := service.BoundAddress()

	for i := 0; i < 16; i++ {
		observationHTTP(
			t, address, "/health",
			200, "ALIVE\n",
		)
	}

	if filesystem.memoryReads.Load() != 0 || filesystem.opens.Load() != 0 {
		t.Fatal("health route acquired observations")
	}

	// MAIN has consumed metadata without acquiring hardware.
	// Change the fixture before issuing observed requests.
	fixture["sys/class/thermal/thermal_zone1/temp"].Data =
		[]byte("51000\n")

	const workers = 8
	const rounds = 16

	var group sync.WaitGroup

	for i := 0; i < workers; i++ {
		group.Add(1)

		go func() {
			defer group.Done()

			for round := 0; round < rounds; round++ {
				observationHTTP(
					t, address, "/assessment",
					200, "OUTSIDE POLICY\n",
				)

				observationHTTP(
					t, address, "/source",
					200, "SIMULATED\n",
				)
			}
		}()
	}

	group.Wait()

	expected := int64(workers * rounds)

	if filesystem.memoryReads.Load() != expected {
		t.Fatalf(
			"acquisitions=%d expected=%d",
			filesystem.memoryReads.Load(), expected,
		)
	}

	t.Logf(
		"OBSERVED HTTP REQUESTS: %d",
		workers*rounds*2,
	)
}

func TestObservationScopeUnauthorizedHTTP(t *testing.T) {
	source := strings.Replace(
		productionObservationSpecimen,
		`SAY: OBSERVE "provenance"`,
		`SAY: "UNAUTHORIZED"`,
		1,
	)

	service, err := ExecuteCanonicalWithAltar(
		context.Background(),
		source,
		"unauthorized_http.sic",
		io.Discard,
	)

	if service != nil {
		defer service.Shutdown(context.Background())
	}

	if err != nil || service == nil {
		t.Fatal(err)
	}

	address := service.BoundAddress()

	observationHTTP(
		t, address, "/health",
		200, "ALIVE\n",
	)

	observationHTTP(
		t, address, "/assessment",
		500, "internal error\n",
	)
}
