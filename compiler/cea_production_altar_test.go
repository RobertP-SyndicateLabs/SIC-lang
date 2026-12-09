package compiler

import (
	"fmt"
	"io"
	"net/http"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestCEAProductionAltar(t *testing.T) {
	routeLegacyIsolation(t)

	parent := newSigilTable()

	writeSigilEntry(parent, "reading", "INITIAL")
	writeSigilEntry(parent, "stable", "UNCHANGED")

	initial := captureSigilBinding(parent, "reading")

	err := routeLegacyDeclaration(
		t,
		"127.0.0.1:0",
		"",
		`ROUTE GET "/inline" TO SEND BACK reading.
         ROUTE GET "/mapped" TO WORK OBSERVE.`,
		`WORK OBSERVE WITH SIGIL UNUSED AS TEXT:
             LET SIGIL stable BE "LOCAL".
             SEND BACK reading.
         ENDWORK.`,
		parent,
	)

	if err != nil {
		t.Fatal(err)
	}

	srv := routeLegacyCurrent()

	if srv == nil || srv.boundAddress() == "" {
		t.Fatal("production ALTAR not activated")
	}

	address := srv.boundAddress()

	transport := &http.Transport{
		MaxIdleConns:        32,
		MaxIdleConnsPerHost: 8,
		MaxConnsPerHost:     8,
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   5 * time.Second,
	}

	t.Cleanup(transport.CloseIdleConnections)

	type observation struct {
		status int
		body   string
	}

	observe := func(path string) (observation, error) {
		response, err := client.Get(
			"http://" + address + path,
		)

		if err != nil {
			return observation{}, err
		}

		defer response.Body.Close()

		body, err := io.ReadAll(
			io.LimitReader(response.Body, 4097),
		)

		if err != nil {
			return observation{}, err
		}

		if len(body) > 4096 {
			return observation{}, fmt.Errorf(
				"unexpected response size",
			)
		}

		return observation{
			status: response.StatusCode,
			body:   string(body),
		}, nil
	}

	paths := []string{"/inline", "/mapped"}

	publicStates := make(map[string]observation)
	absentStates := make(map[string]observation)
	protectedStates := make(map[string]observation)
	completedStates := make(map[string]observation)

	var requests atomic.Int64
	var mutations int

	requirePublic := func(
		path string,
		expected string,
	) observation {
		t.Helper()

		got, err := observe(path)

		if err != nil {
			t.Fatal(err)
		}

		requests.Add(1)

		if got.status != 200 ||
			got.body != expected+"\n" {
			t.Fatalf(
				"%s: expected public %q, got %+v",
				path, expected, got,
			)
		}

		return got
	}

	// Establish ordinary public behavior.
	for _, path := range paths {
		publicStates[path] = requirePublic(
			path, "INITIAL",
		)
	}

	// Establish the actual production behavior when the
	// requested binding is absent. Historical response
	// semantics must not be invented by the test.
	deleteSigilEntry(parent, "reading")
	mutations++

	for _, path := range paths {
		got, err := observe(path)

		if err != nil {
			t.Fatal(err)
		}

		requests.Add(1)
		absentStates[path] = got

		t.Logf(
			"Absent baseline %s: status=%d body=%q",
			path, got.status, got.body,
		)
	}

	// A protected parent binding must behave exactly
	// like an absent inherited binding.
	storeSigilBinding(
		parent, "reading",
		sigilEntry{raw: "TEMPORARY"}, true,
	)
	mutations++

	for _, path := range paths {
		got, err := observe(path)

		if err != nil {
			t.Fatal(err)
		}

		requests.Add(1)

		if got != absentStates[path] {
			t.Fatalf(
				"%s: protected state differs from absent state",
				path,
			)
		}

		protectedStates[path] = got
	}

	restoreSigilBinding(parent, "reading", initial)
	mutations++

	for _, path := range paths {
		requirePublic(path, "INITIAL")
	}

	writeSigilEntry(parent, "reading", "COMPLETED")
	mutations++

	for _, path := range paths {
		completedStates[path] = requirePublic(
			path, "COMPLETED",
		)
	}

	restoreSigilBinding(parent, "reading", initial)
	mutations++

	// Deterministic concurrent-reader batches.
	// Each batch observes a known parent state.
	batch := func(
		expected map[string]observation,
	) {
		t.Helper()

		const workers = 8
		const perWorker = 8

		failures := make(chan error, workers)

		var wg sync.WaitGroup

		for worker := 0; worker < workers; worker++ {
			path := paths[worker%len(paths)]

			wg.Add(1)

			go func(path string) {
				defer wg.Done()

				for i := 0; i < perWorker; i++ {
					got, err := observe(path)

					if err != nil {
						failures <- err
						return
					}

					requests.Add(1)

					if got != expected[path] {
						failures <- fmt.Errorf(
							"%s: unexpected deterministic state %+v",
							path, got,
						)
						return
					}
				}
			}(path)
		}

		wg.Wait()
		close(failures)

		for err := range failures {
			t.Error(err)
		}

		if t.Failed() {
			t.FailNow()
		}
	}

	const phases = 16

	for i := 0; i < phases; i++ {
		storeSigilBinding(
			parent, "reading",
			sigilEntry{raw: "TEMPORARY"}, true,
		)
		mutations++

		batch(protectedStates)

		restoreSigilBinding(
			parent, "reading", initial,
		)
		mutations++

		batch(publicStates)
	}

	// Concurrent writer/reader campaign.
	// Keep the writer active until the readers finish.
	// A finite transition loop could finish before the
	// first HTTP request reaches the server.
	const readers = 8
	const observations = 256

	start := make(chan struct{})
	stop := make(chan struct{})
	writerDone := make(chan int, 1)

	failures := make(chan error, readers)

	var wg sync.WaitGroup
	var transitions atomic.Int64
	var overlap atomic.Int64

	go func() {
		<-start

		count := 0

		for {
			select {
			case <-stop:
				restoreSigilBinding(
					parent, "reading", initial,
				)

				writerDone <- count + 1
				return

			default:
				storeSigilBinding(
					parent, "reading",
					sigilEntry{raw: "TEMPORARY"},
					true,
				)

				transitions.Add(1)
				runtime.Gosched()

				restoreSigilBinding(
					parent, "reading", initial,
				)

				transitions.Add(1)
				count += 2

				runtime.Gosched()
			}
		}
	}()

	for worker := 0; worker < readers; worker++ {
		path := paths[worker%len(paths)]

		wg.Add(1)

		go func(path string) {
			defer wg.Done()

			<-start

			for i := 0; i < observations; i++ {
				before := transitions.Load()

				got, err := observe(path)

				if err != nil {
					failures <- err
					return
				}

				after := transitions.Load()

				requests.Add(1)

				if after > before {
					overlap.Add(1)
				}

				if got != publicStates[path] &&
					got != protectedStates[path] {
					failures <- fmt.Errorf(
						"%s: incoherent response %+v",
						path, got,
					)
					return
				}
			}
		}(path)
	}

	close(start)

	wg.Wait()

	close(stop)

	mutations += <-writerDone

	close(failures)

	for err := range failures {
		t.Error(err)
	}

	if overlap.Load() == 0 {
		t.Fatal(
			"no observed request/mutation overlap",
		)
	}

	if t.Failed() {
		t.FailNow()
	}

	// Once mutation completes, every request must observe
	// the completed state through either route.
	writeSigilEntry(
		parent, "reading", "COMPLETED",
	)
	mutations++

	batch(completedStates)

	stable, exists := fixtureLookupSigilEntry(
		parent, "stable",
	)

	if !exists || stable != "UNCHANGED" {
		t.Fatal(
			"mapped WORK mutation affected parent",
		)
	}

	reading, exists := fixtureLookupSigilEntry(
		parent, "reading",
	)

	if !exists || reading != "COMPLETED" ||
		isInvisibleSigil(parent, "reading") {
		t.Fatal("final parent state incorrect")
	}

	const expectedRequests = 10 +
		phases*2*64 +
		readers*observations +
		64

	if requests.Load() != expectedRequests {
		t.Fatalf(
			"request accounting: got %d want %d",
			requests.Load(), expectedRequests,
		)
	}

	t.Logf(
		"Production HTTP requests=%d parent mutations=%d observed overlapping requests=%d",
		requests.Load(),
		mutations,
		overlap.Load(),
	)
}
