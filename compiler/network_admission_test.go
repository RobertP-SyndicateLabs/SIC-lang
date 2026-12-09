package compiler

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestNetworkAdmissionBounded(t *testing.T) {
	const limit = 4

	entered := make(chan struct{}, limit)
	release := make(chan struct{})

	var releaseOnce sync.Once

	unblock := func() {
		releaseOnce.Do(func() {
			close(release)
		})
	}

	defer unblock()

	var active atomic.Int64
	var calls atomic.Int64

	admission := newAltarAdmission(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)

				count := active.Add(1)
				defer active.Add(-1)

				if count > limit {
					t.Error("admission capacity exceeded")
				}

				entered <- struct{}{}

				<-release

				_, _ = io.WriteString(w, "COMPLETE")
			},
		),
		limit,
	)

	var wg sync.WaitGroup

	responses := make(
		[]*httptest.ResponseRecorder, limit,
	)

	for i := range responses {
		responses[i] = httptest.NewRecorder()

		wg.Add(1)

		go func(index int) {
			defer wg.Done()

			admission.ServeHTTP(
				responses[index],
				httptest.NewRequest("GET", "/", nil),
			)
		}(i)
	}

	for i := 0; i < limit; i++ {
		select {
		case <-entered:
		case <-time.After(3 * time.Second):
			t.Fatal("admitted request did not enter")
		}
	}

	for i := 0; i < 64; i++ {
		response := httptest.NewRecorder()

		admission.ServeHTTP(
			response,
			httptest.NewRequest("GET", "/", nil),
		)

		if response.Code != 503 ||
			response.Body.String() != "service unavailable\n" {
			t.Fatal("incorrect overload response")
		}
	}

	if calls.Load() != limit {
		t.Fatal("rejected request reached computation")
	}

	unblock()
	wg.Wait()

	for _, response := range responses {
		if response.Code != 200 ||
			response.Body.String() != "COMPLETE" {
			t.Fatal("admitted response changed")
		}
	}

	if active.Load() != 0 ||
		len(admission.slots) != 0 {
		t.Fatal("capacity not restored")
	}

	response := httptest.NewRecorder()

	admission.ServeHTTP(
		response,
		httptest.NewRequest("GET", "/", nil),
	)

	if response.Body.String() != "COMPLETE" {
		t.Fatal("restored capacity unusable")
	}
}

func TestNetworkAdmissionCancellation(t *testing.T) {
	entered := make(chan struct{})
	cancelled := make(chan struct{})
	release := make(chan struct{})

	var releaseOnce sync.Once

	unblock := func() {
		releaseOnce.Do(func() {
			close(release)
		})
	}

	defer unblock()

	admission := newAltarAdmission(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				close(entered)

				<-r.Context().Done()

				close(cancelled)

				// Deliberately remain active after
				// receiving cancellation.
				<-release
			},
		),
		1,
	)

	ctx, cancel := context.WithCancel(
		context.Background(),
	)
	defer cancel()

	done := make(chan struct{})

	go func() {
		defer close(done)

		admission.ServeHTTP(
			httptest.NewRecorder(),
			httptest.NewRequest(
				"GET", "/", nil,
			).WithContext(ctx),
		)
	}()

	select {
	case <-entered:
	case <-time.After(3 * time.Second):
		t.Fatal("handler did not enter")
	}

	cancel()

	select {
	case <-cancelled:
	case <-time.After(3 * time.Second):
		t.Fatal("handler did not observe cancellation")
	}

	response := httptest.NewRecorder()

	admission.ServeHTTP(
		response,
		httptest.NewRequest("GET", "/", nil),
	)

	if response.Code != 503 {
		t.Fatal(
			"capacity released before execution ended",
		)
	}

	unblock()

	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("handler did not terminate")
	}

	if len(admission.slots) != 0 {
		t.Fatal("cancelled handler retained capacity")
	}

	// A request cancelled before admission must not
	// invoke the downstream handler.
	admission.ServeHTTP(
		httptest.NewRecorder(),
		httptest.NewRequest(
			"GET", "/", nil,
		).WithContext(ctx),
	)

	if len(admission.slots) != 0 {
		t.Fatal("pre-cancelled request retained capacity")
	}
}

func TestNetworkAdmissionPanic(t *testing.T) {
	sentinel := &struct{}{}

	var calls int

	admission := newAltarAdmission(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				calls++

				if calls == 1 {
					panic(sentinel)
				}

				_, _ = io.WriteString(w, "ALIVE")
			},
		),
		1,
	)

	func() {
		defer func() {
			if recover() != sentinel {
				t.Fatal("handler panic was altered")
			}
		}()

		admission.ServeHTTP(
			httptest.NewRecorder(),
			httptest.NewRequest("GET", "/", nil),
		)
	}()

	if len(admission.slots) != 0 {
		t.Fatal("panic retained admission capacity")
	}

	response := httptest.NewRecorder()

	admission.ServeHTTP(
		response,
		httptest.NewRequest("GET", "/", nil),
	)

	if response.Body.String() != "ALIVE" {
		t.Fatal("admission did not recover capacity")
	}
}

func TestNetworkAdmissionLiveServices(t *testing.T) {
	entered := make(
		chan struct{}, altarDefaultAdmissionLimit,
	)

	release := make(chan struct{})

	var releaseOnce sync.Once

	unblock := func() {
		releaseOnce.Do(func() {
			close(release)
		})
	}

	first := newLifecycleProbe()
	second := newLifecycleProbe()

	var calls atomic.Int64

	first.mux.HandleFunc(
		"/hold",
		func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			entered <- struct{}{}

			select {
			case <-release:
				_, _ = io.WriteString(w, "COMPLETE")
			case <-r.Context().Done():
				return
			}
		},
	)

	for _, service := range []*altarServer{
		first, second,
	} {
		if err := service.activate(); err != nil {
			t.Fatal(err)
		}

		srv := service

		t.Cleanup(func() {
			unblock()
			shutdownLifecycleProbe(t, srv)
		})
	}

	if first.server.ReadHeaderTimeout != altarReadHeaderTimeout ||
		first.server.ReadTimeout != altarReadTimeout ||
		first.server.WriteTimeout != altarWriteTimeout ||
		first.server.IdleTimeout != altarIdleTimeout ||
		first.server.MaxHeaderBytes != altarMaxHeaderBytes {
		t.Fatal("transport policy not installed")
	}

	firstAddress := first.boundAddress()
	secondAddress := second.boundAddress()

	transport := &http.Transport{
		DisableKeepAlives: true,
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   8 * time.Second,
	}

	defer transport.CloseIdleConnections()

	type result struct {
		status int
		body   string
		err    error
	}

	get := func(address, path string) result {
		response, err := client.Get(
			"http://" + address + path,
		)

		if err != nil {
			return result{err: err}
		}

		defer response.Body.Close()

		body, err := io.ReadAll(response.Body)

		return result{
			status: response.StatusCode,
			body:   string(body),
			err:    err,
		}
	}

	results := make(
		chan result, altarDefaultAdmissionLimit,
	)

	for i := 0; i < altarDefaultAdmissionLimit; i++ {
		go func() {
			results <- get(firstAddress, "/hold")
		}()
	}

	for i := 0; i < altarDefaultAdmissionLimit; i++ {
		select {
		case <-entered:
		case <-time.After(4 * time.Second):
			t.Fatal("service capacity not established")
		}
	}

	// All first-service capacity is now occupied.
	// A request to another route on the same service
	// must also encounter the service-wide limit.
	for i := 0; i < 16; i++ {
		got := get(firstAddress, "/health")

		if got.err != nil ||
			got.status != 503 ||
			got.body != "service unavailable\n" {
			t.Fatalf(
				"unexpected overload result: %+v", got,
			)
		}
	}

	if calls.Load() != altarDefaultAdmissionLimit {
		t.Fatal("unexpected handler invocation")
	}

	// Independent service capacity must not be
	// affected by saturation of the first service.
	got := get(secondAddress, "/health")

	if got.err != nil ||
		got.status != 200 ||
		got.body != "ALIVE\n" {
		t.Fatalf(
			"independent service unavailable: %+v", got,
		)
	}

	unblock()

	for i := 0; i < altarDefaultAdmissionLimit; i++ {
		select {
		case got := <-results:
			if got.err != nil ||
				got.status != 200 ||
				got.body != "COMPLETE" {
				t.Fatalf(
					"admitted response: %+v", got,
				)
			}
		case <-time.After(4 * time.Second):
			t.Fatal("admitted request failed to finish")
		}
	}

	// The HTTP response may complete immediately
	// before deferred admission release executes.
	admission, ok := first.server.Handler.(*altarAdmission)

	if !ok {
		t.Fatal("production admission absent")
	}

	deadline := time.Now().Add(3 * time.Second)

	for len(admission.slots) != 0 {
		if time.Now().After(deadline) {
			t.Fatal("live admission capacity leaked")
		}

		time.Sleep(time.Millisecond)
	}

	got = get(firstAddress, "/health")

	if got.err != nil ||
		got.status != 200 ||
		got.body != "ALIVE\n" {
		t.Fatalf(
			"restored service unavailable: %+v", got,
		)
	}

	t.Logf(
		"Live admission: %d admitted, 16 rejected, independent service and capacity recovery passed",
		altarDefaultAdmissionLimit,
	)
}
