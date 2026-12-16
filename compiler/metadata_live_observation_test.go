package compiler

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

// Wait for the actual deadline of an acquired value.
// Do not modify snapshot timestamps or retained metadata.
func metadataWaitForNaturalExpiry(
	t *testing.T,
	dependency *observationMetadata,
) {
	t.Helper()

	if dependency == nil ||
		dependency.expires.IsZero() {
		t.Fatal("missing natural expiration deadline")
	}

	remaining := time.Until(dependency.expires)

	if remaining > 0 {
		timer := time.NewTimer(
			remaining + time.Millisecond,
		)

		defer timer.Stop()

		<-timer.C
	}

	if dependency.freshnessAt(time.Now()) == nil {
		t.Fatal("actual acquisition did not expire")
	}
}

func metadataLiveObservationScope(
	t *testing.T,
) (*observationScope, *observationCountingFS) {
	t.Helper()

	filesystem := &observationCountingFS{
		FS: observationFixture(),
	}

	authorization := testObservationAuthorization(
		filesystem,
	)

	authorization.maximumAge = time.Second

	ctx := withObservationScope(
		context.Background(),
		authorization,
	)

	scope := activeObservationScope(ctx)

	if scope == nil {
		t.Fatal("observation scope unavailable")
	}

	return scope, filesystem
}

func TestMetadataLiveObservationNaturalReplacement(t *testing.T) {
	scope, filesystem :=
		metadataLiveObservationScope(t)

	ctx := context.Background()

	first, err := scope.generationValueFor(
		ctx,
		"memory.available",
	)

	if err != nil {
		t.Fatal(err)
	}

	original := scope.observation
	originalMetadata := first.observation

	started := original.snapshot.started
	completed := original.snapshot.completed

	if scope.generation != 1 {
		t.Fatal("incorrect initial generation")
	}

	metadataWaitForNaturalExpiry(
		t,
		first.observation,
	)

	fixture := observationFixture()

	fixture["proc/meminfo"].Data = []byte(
		"MemTotal: 11351444 kB\n" +
			"MemAvailable: 1024 kB\n",
	)

	// No concurrent consumers exist during fixture
	// replacement. Subsequent acquisition uses the
	// same authorized provider wrapper.
	filesystem.FS = fixture

	second, err := scope.generationValueFor(
		ctx,
		"memory.available",
	)

	if err != nil {
		t.Fatal(err)
	}

	integer, valid := second.asInteger()

	if !valid || integer.String() != "1024" {
		t.Fatal("provider was not actually reacquired")
	}

	if scope.generation != 2 ||
		scope.observation == original {
		t.Fatal("natural expiry did not replace generation")
	}

	if filesystem.memoryReads.Load() != 2 {
		t.Fatal("unexpected provider acquisition count")
	}

	if first.observation != originalMetadata ||
		first.observation.freshnessAt(time.Now()) == nil {
		t.Fatal("old value was renewed")
	}

	if second.observation.freshnessAt(
		time.Now(),
	) != nil {
		t.Fatal("refreshed measurement is stale")
	}

	if !original.snapshot.started.Equal(started) ||
		!original.snapshot.completed.Equal(completed) {
		t.Fatal("retired snapshot was modified")
	}

	mixed := combineObservationMetadata(
		first.observation,
		second.observation,
	)

	if mixed.freshnessAt(time.Now()) == nil ||
		!mixed.expires.Equal(
			originalMetadata.expires,
		) {
		t.Fatal("mixed generations lost old expiry")
	}

	t.Logf(
		"GENERATION=%d PROVIDER_MEMORY_READS=%d",
		scope.generation,
		filesystem.memoryReads.Load(),
	)
}

func TestMetadataLiveObservationCrossGroup(t *testing.T) {
	scope, filesystem :=
		metadataLiveObservationScope(t)

	ctx := context.Background()

	identities := []string{
		"memory.available",
		"memory.total",
		"cpu.temperature.maximum",
		"cpu.temperature.minimum",
		"cpu.sensor.count",
	}

	expected := []string{
		"2427712",
		"11351444",
		"48200",
		"42800",
		"2",
	}

	values := make([]sicValue, len(identities))
	failures := make([]error, len(identities))

	var group sync.WaitGroup

	start := make(chan struct{})

	for index := range identities {
		group.Add(1)

		go func(index int) {
			defer group.Done()

			<-start

			values[index], failures[index] =
				scope.generationValueFor(
					ctx,
					identities[index],
				)
		}(index)
	}

	close(start)
	group.Wait()

	for index, failure := range failures {
		if failure != nil {
			t.Fatalf(
				"%s: %v",
				identities[index],
				failure,
			)
		}

		integer, valid := values[index].asInteger()

		if !valid ||
			integer.String() != expected[index] {
			t.Fatalf(
				"incorrect measurement: %s",
				identities[index],
			)
		}

		if values[index].observation == nil ||
			!values[index].observation.expires.Equal(
				values[0].observation.expires,
			) {
			t.Fatal("cross-group deadline divergence")
		}
	}

	if scope.generation != 1 ||
		scope.acquired !=
			observationMemoryDependency|
				observationThermalDependency {
		t.Fatal("cross-group generation divergence")
	}

	if filesystem.memoryReads.Load() != 1 ||
		filesystem.opens.Load() != 9 {
		t.Fatal("unexpected cross-group acquisition count")
	}
}

func TestMetadataLiveObservationNaturalConcurrentReplacement(t *testing.T) {
	scope, filesystem :=
		metadataLiveObservationScope(t)

	ctx := context.Background()

	old, err := scope.generationValueFor(
		ctx,
		"memory.available",
	)

	if err != nil {
		t.Fatal(err)
	}

	metadataWaitForNaturalExpiry(
		t,
		old.observation,
	)

	fixture := observationFixture()

	fixture["proc/meminfo"].Data = []byte(
		"MemTotal: 11351444 kB\n" +
			"MemAvailable: 2048 kB\n",
	)

	fixture["sys/class/thermal/thermal_zone1/temp"].Data =
		[]byte("51000\n")

	filesystem.FS = fixture

	const workers = 32

	values := make([]sicValue, workers)
	failures := make([]error, workers)

	start := make(chan struct{})

	var group sync.WaitGroup

	for index := 0; index < workers; index++ {
		group.Add(1)

		go func(index int) {
			defer group.Done()

			<-start

			identity := "memory.available"

			if index%2 != 0 {
				identity = "cpu.temperature.maximum"
			}

			values[index], failures[index] =
				scope.generationValueFor(
					ctx,
					identity,
				)
		}(index)
	}

	close(start)
	group.Wait()

	for index, failure := range failures {
		if failure != nil {
			t.Fatalf(
				"worker %d: %v",
				index,
				failure,
			)
		}

		expected := "2048"

		if index%2 != 0 {
			expected = "51000"
		}

		value, valid := values[index].asInteger()

		if !valid || value.String() != expected {
			t.Fatal("concurrent measurement divergence")
		}

		if values[index].observation == nil ||
			!values[index].observation.expires.Equal(
				values[0].observation.expires,
			) {
			t.Fatal("concurrent generation deadline divergence")
		}
	}

	if scope.generation != 2 ||
		scope.acquired !=
			observationMemoryDependency|
				observationThermalDependency {
		t.Fatal("concurrent generation replacement diverged")
	}

	if filesystem.memoryReads.Load() != 2 ||
		filesystem.opens.Load() != 10 {
		t.Fatal("concurrent replacement repeated acquisition")
	}

	if old.observation.freshnessAt(time.Now()) == nil {
		t.Fatal("concurrent replacement renewed old value")
	}
}

func TestMetadataLiveObservationNaturalLegacyRejection(t *testing.T) {
	scope, filesystem :=
		metadataLiveObservationScope(t)

	ctx := context.Background()

	value, err := scope.valueFor(
		ctx,
		"memory.available",
	)

	if err != nil {
		t.Fatal(err)
	}

	original := scope.observation

	metadataWaitForNaturalExpiry(
		t,
		value.observation,
	)

	for _, identity := range []string{
		"memory.available",
		"memory.total",
		"cpu.temperature.maximum",
	} {
		_, err := scope.valueFor(
			ctx,
			identity,
		)

		if !errors.Is(err, errObservationStale) {
			t.Fatal("historical acquisition policy changed")
		}
	}

	if scope.observation != original ||
		filesystem.memoryReads.Load() != 1 ||
		filesystem.opens.Load() != 1 {
		t.Fatal("legacy acquisition replaced expired state")
	}

	if !errors.Is(
		scope.freshness(),
		errObservationStale,
	) {
		t.Fatal("legacy publication guard was bypassed")
	}
}

func TestMetadataLiveObservationInheritedPublication(t *testing.T) {
	scope, filesystem :=
		metadataLiveObservationScope(t)

	ctx := context.Background()

	old, err := scope.generationValueFor(
		ctx,
		"memory.available",
	)

	if err != nil {
		t.Fatal(err)
	}

	metadataWaitForNaturalExpiry(
		t,
		old.observation,
	)

	fixture := observationFixture()

	fixture["proc/meminfo"].Data = []byte(
		"MemTotal: 11351444 kB\n" +
			"MemAvailable: 4096 kB\n",
	)

	filesystem.FS = fixture

	fresh, err := scope.generationValueFor(
		ctx,
		"memory.available",
	)

	if err != nil {
		t.Fatal(err)
	}

	specimens := []struct {
		name     string
		metadata *observationMetadata
		status   int
		body     string
	}{
		{
			name:     "old",
			metadata: old.observation,
			status:   http.StatusInternalServerError,
			body:     "internal error\n",
		},
		{
			name:     "fresh",
			metadata: fresh.observation,
			status:   http.StatusOK,
			body:     "SERVICE READY\n",
		},
		{
			name: "mixed",
			metadata: combineObservationMetadata(
				old.observation,
				fresh.observation,
			),
			status: http.StatusInternalServerError,
			body:   "internal error\n",
		},
		{
			name:   "independent",
			status: http.StatusOK,
			body:   "SERVICE READY\n",
		},
	}

	for _, specimen := range specimens {
		t.Run(specimen.name, func(t *testing.T) {
			value := valueFromText("SERVICE READY")

			value.observation = specimen.metadata

			environment := newSigilTable()

			storeSigilBinding(
				environment,
				"status",
				canonicalEntry(value),
				false,
			)

			handler := newCanonicalRouteHandler(
				"natural-expiry-publication",
				nil,
				canonical.AltarRoute{
					Answer: &canonical.Expression{
						Kind:  canonical.ReferenceExpression,
						Value: "status",
					},
				},
				environment,
			)

			recorder := httptest.NewRecorder()

			handler.ServeHTTP(
				recorder,
				httptest.NewRequest(
					http.MethodGet,
					"/status",
					nil,
				),
			)

			if recorder.Code != specimen.status ||
				recorder.Body.String() != specimen.body {
				t.Fatalf(
					"status=%d body=%q",
					recorder.Code,
					recorder.Body.String(),
				)
			}
		})
	}
}

func TestMetadataLiveObservationActualChoirAltar(t *testing.T) {
	fixture := observationFixture()

	filesystem := &observationCountingFS{
		FS: fixture,
	}

	ctx := withObservationScope(
		context.Background(),
		testObservationAuthorization(filesystem),
	)

	service, err := ExecuteCanonicalWithAltar(
		ctx,
		productionObservationSpecimen,
		"metadata_live_choir_altar.sic",
		io.Discard,
	)

	if service != nil {
		defer func() {
			shutdown, cancel := context.WithTimeout(
				context.Background(),
				5*time.Second,
			)

			defer cancel()

			if err := service.Shutdown(
				shutdown,
			); err != nil {
				t.Error(err)
			}
		}()
	}

	if err != nil || service == nil {
		t.Fatal(err)
	}

	address := service.BoundAddress()

	observationHTTP(
		t,
		address,
		"/health",
		200,
		"ALIVE\n",
	)

	if filesystem.opens.Load() != 0 {
		t.Fatal("independent health route acquired measurements")
	}

	observationHTTP(
		t,
		address,
		"/assessment",
		200,
		"WITHIN POLICY\n",
	)

	if t.Failed() {
		t.FailNow()
	}

	if filesystem.memoryReads.Load() != 1 ||
		filesystem.opens.Load() != 9 {
		t.Fatal("incorrect initial CHOIR acquisition")
	}

	// The preceding request has completed. Replace
	// provider data before initiating the next request.
	fixture["sys/class/thermal/thermal_zone1/temp"].Data =
		[]byte("51000\n")

	observationHTTP(
		t,
		address,
		"/assessment",
		200,
		"OUTSIDE POLICY\n",
	)

	observationHTTP(
		t,
		address,
		"/health",
		200,
		"ALIVE\n",
	)

	if filesystem.memoryReads.Load() != 2 ||
		filesystem.opens.Load() != 18 {
		t.Fatal("independent requests shared acquisition state")
	}
}
