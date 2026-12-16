package compiler

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func metadataAcquisitionWriteMemory(
	t *testing.T,
	root string,
	available int,
) {
	t.Helper()

	content := fmt.Sprintf(
		"MemTotal: 8192 kB\nMemAvailable: %d kB\n",
		available,
	)

	err := os.WriteFile(
		filepath.Join(root, "proc", "meminfo"),
		[]byte(content),
		0600,
	)

	if err != nil {
		t.Fatal(err)
	}
}

func metadataAcquisitionScope(
	t *testing.T,
) (*observationScope, string) {
	t.Helper()

	root := t.TempDir()

	err := os.MkdirAll(
		filepath.Join(root, "proc"),
		0700,
	)

	if err != nil {
		t.Fatal(err)
	}

	metadataAcquisitionWriteMemory(
		t,
		root,
		4096,
	)

	scope := &observationScope{
		authorization: &observationAuthorization{
			provider: observationProvider{
				filesystem: os.DirFS(root),
			},
			provenance: "SIMULATED",
			maximumAge: time.Hour,
		},
	}

	return scope, root
}

// Expire the retained acquisition under its existing
// mutex without adding sleeps to repeated regressions.
//
// Previously returned metadata is not modified.
func metadataExpireAcquisition(
	t *testing.T,
	scope *observationScope,
) {
	t.Helper()

	scope.mu.Lock()
	defer scope.mu.Unlock()

	if scope.observation == nil ||
		!scope.attempted ||
		scope.acquired == 0 {
		t.Fatal("missing accepted acquisition")
	}

	started := time.Now().Add(
		-2 * scope.authorization.maximumAge,
	)

	scope.observation.snapshot.started = started

	scope.observation.snapshot.completed =
		started.Add(time.Millisecond)

	scope.failure = errObservationStale
}

func TestMetadataGenerationAcquisitionInitialAssignment(t *testing.T) {
	scope, _ := metadataAcquisitionScope(t)

	value, err := scope.generationValueFor(
		context.Background(),
		"memory.available",
	)

	if err != nil {
		t.Fatal(err)
	}

	if _, ok := value.asInteger(); !ok {
		t.Fatal("provider returned incorrect measurement type")
	}

	if scope.generation != 1 ||
		scope.acquired != observationMemoryDependency ||
		!scope.attempted ||
		scope.observation == nil {
		t.Fatal("initial generation was not assigned")
	}

	if value.observation == nil ||
		value.observation.freshnessAt(time.Now()) != nil {
		t.Fatal("initial measurement lost validity")
	}

	if !value.observation.expires.Equal(
		scope.observation.snapshot.started.Add(
			scope.authorization.maximumAge,
		),
	) {
		t.Fatal("measurement deadline differs from generation")
	}
}

func TestMetadataGenerationAcquisitionFreshReuse(t *testing.T) {
	scope, root := metadataAcquisitionScope(t)

	ctx := context.Background()

	first, err := scope.generationValueFor(
		ctx,
		"memory.available",
	)

	if err != nil {
		t.Fatal(err)
	}

	original := scope.observation

	metadataAcquisitionWriteMemory(
		t,
		root,
		2048,
	)

	second, err := scope.generationValueFor(
		ctx,
		"memory.available",
	)

	if err != nil {
		t.Fatal(err)
	}

	if !first.identical(second) ||
		scope.observation != original ||
		scope.generation != 1 {
		t.Fatal("fresh generation was unnecessarily replaced")
	}

	if !first.observation.expires.Equal(
		second.observation.expires,
	) {
		t.Fatal("reusing a measurement renewed its deadline")
	}
}

func TestMetadataGenerationAcquisitionActualReplacement(t *testing.T) {
	scope, root := metadataAcquisitionScope(t)

	ctx := context.Background()

	old, err := scope.generationValueFor(
		ctx,
		"memory.available",
	)

	if err != nil {
		t.Fatal(err)
	}

	original := scope.observation
	originalMetadata := old.observation

	metadataAcquisitionWriteMemory(
		t,
		root,
		2048,
	)

	metadataExpireAcquisition(t, scope)

	retiredStarted := original.snapshot.started
	retiredCompleted := original.snapshot.completed

	fresh, err := scope.generationValueFor(
		ctx,
		"memory.available",
	)

	if err != nil {
		t.Fatal(err)
	}

	if scope.generation != 2 ||
		scope.observation == original ||
		scope.failure != nil {
		t.Fatal("expired generation was not replaced")
	}

	if old.identical(fresh) {
		t.Fatal("replacement did not reacquire changed measurement")
	}

	if old.observation != originalMetadata {
		t.Fatal("previous value metadata was modified")
	}

	if !original.snapshot.started.Equal(retiredStarted) ||
		!original.snapshot.completed.Equal(retiredCompleted) {
		t.Fatal("retired snapshot changed during replacement")
	}

	if !fresh.observation.expires.Equal(
		scope.observation.snapshot.started.Add(
			scope.authorization.maximumAge,
		),
	) {
		t.Fatal("new measurement has incorrect deadline")
	}
}

func TestMetadataGenerationAcquisitionConcurrentReplacement(t *testing.T) {
	scope, root := metadataAcquisitionScope(t)

	ctx := context.Background()

	old, err := scope.generationValueFor(
		ctx,
		"memory.available",
	)

	if err != nil {
		t.Fatal(err)
	}

	metadataAcquisitionWriteMemory(
		t,
		root,
		1024,
	)

	metadataExpireAcquisition(t, scope)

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

			values[index], failures[index] =
				scope.generationValueFor(
					ctx,
					"memory.available",
				)
		}(index)
	}

	close(start)
	group.Wait()

	if scope.generation != 2 {
		t.Fatalf(
			"concurrent replacement count incorrect: %d",
			scope.generation,
		)
	}

	for index, failure := range failures {
		if failure != nil {
			t.Fatalf(
				"worker %d failed: %v",
				index,
				failure,
			)
		}

		if !values[index].identical(values[0]) {
			t.Fatal("workers consumed inconsistent measurements")
		}

		if values[index].identical(old) {
			t.Fatal("worker consumed retired measurement")
		}

		if values[index].observation == nil ||
			!values[index].observation.expires.Equal(
				values[0].observation.expires,
			) {
			t.Fatal("workers consumed inconsistent deadlines")
		}
	}
}

func TestMetadataGenerationAcquisitionGroupCoherence(t *testing.T) {
	scope, _ := metadataAcquisitionScope(t)

	ctx := context.Background()

	available, err := scope.generationValueFor(
		ctx,
		"memory.available",
	)

	if err != nil {
		t.Fatal(err)
	}

	original := scope.observation

	total, err := scope.generationValueFor(
		ctx,
		"memory.total",
	)

	if err != nil {
		t.Fatal(err)
	}

	if scope.generation != 1 ||
		scope.observation != original ||
		scope.acquired != observationMemoryDependency {
		t.Fatal("related measurements lost generation coherence")
	}

	if !available.observation.expires.Equal(
		total.observation.expires,
	) {
		t.Fatal("related measurements have different deadlines")
	}

	if available.identical(total) {
		t.Fatal("fixture did not distinguish measurement values")
	}
}

func TestMetadataGenerationAcquisitionIdentityBoundary(t *testing.T) {
	scope, _ := metadataAcquisitionScope(t)

	ctx := context.Background()

	for _, identity := range []string{
		"source",
		"provenance",
	} {
		_, err := scope.generationValueFor(
			ctx,
			identity,
		)

		if err != nil {
			t.Fatal(err)
		}

		if scope.generation != 0 ||
			scope.attempted ||
			scope.acquired != 0 {
			t.Fatal("identity-only observation started acquisition")
		}
	}

	_, err := scope.generationValueFor(
		ctx,
		"invalid.identity",
	)

	if !errors.Is(err, errObservationInvalid) {
		t.Fatal("unknown observation identity was admitted")
	}

	if scope.generation != 0 {
		t.Fatal("invalid observation changed generation")
	}
}

func TestMetadataGenerationAcquisitionCancellation(t *testing.T) {
	scope, _ := metadataAcquisitionScope(t)

	_, err := scope.generationValueFor(
		context.Background(),
		"memory.available",
	)

	if err != nil {
		t.Fatal(err)
	}

	metadataExpireAcquisition(t, scope)

	original := scope.observation

	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	_, err = scope.generationValueFor(
		ctx,
		"memory.available",
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatal("cancelled acquisition was admitted")
	}

	if scope.observation != original ||
		scope.generation != 1 ||
		scope.failure != errObservationStale {
		t.Fatal("cancelled acquisition replaced generation")
	}
}

func TestMetadataGenerationAcquisitionPersistentFailure(t *testing.T) {
	scope, _ := metadataAcquisitionScope(t)

	_, err := scope.generationValueFor(
		context.Background(),
		"memory.available",
	)

	if err != nil {
		t.Fatal(err)
	}

	metadataExpireAcquisition(t, scope)

	failure := errors.New("persistent observation failure")

	scope.mu.Lock()
	scope.failure = failure
	original := scope.observation
	scope.mu.Unlock()

	_, err = scope.generationValueFor(
		context.Background(),
		"memory.available",
	)

	if err != failure ||
		scope.failure != failure ||
		scope.observation != original ||
		scope.generation != 1 {
		t.Fatal("persistent failure was bypassed")
	}
}

func TestMetadataGenerationAcquisitionLegacyIsolation(t *testing.T) {
	scope, _ := metadataAcquisitionScope(t)

	ctx := context.Background()

	_, err := scope.generationValueFor(
		ctx,
		"memory.available",
	)

	if err != nil {
		t.Fatal(err)
	}

	metadataExpireAcquisition(t, scope)

	original := scope.observation

	_, err = scope.valueFor(
		ctx,
		"memory.available",
	)

	if !errors.Is(err, errObservationStale) {
		t.Fatal("ordinary acquisition safeguard changed")
	}

	if scope.generation != 1 ||
		scope.observation != original {
		t.Fatal("ordinary acquisition replaced generation")
	}

	if !errors.Is(scope.freshness(), errObservationStale) {
		t.Fatal("historical scope rejection changed")
	}
}
