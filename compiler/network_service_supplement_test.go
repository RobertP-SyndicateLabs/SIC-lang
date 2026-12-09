package compiler

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"testing"
	"time"
)

type lifecycleActiveProbe struct {
	service     *altarServer
	entered     chan struct{}
	release     chan struct{}
	releaseOnce sync.Once
}

func (p *lifecycleActiveProbe) unblock() {
	p.releaseOnce.Do(func() {
		close(p.release)
	})
}

func newLifecycleActiveProbe(
	t *testing.T,
) *lifecycleActiveProbe {
	t.Helper()

	p := &lifecycleActiveProbe{
		entered: make(chan struct{}, 1),
		release: make(chan struct{}),
	}

	mux := http.NewServeMux()

	mux.HandleFunc(
		"/active",
		func(w http.ResponseWriter, r *http.Request) {
			p.entered <- struct{}{}

			select {
			case <-p.release:
				writeAltarResponse(
					w, "COMPLETED", newSigilTable(),
				)
			case <-r.Context().Done():
				return
			}
		},
	)

	mux.HandleFunc(
		"/health",
		func(w http.ResponseWriter, r *http.Request) {
			writeAltarResponse(
				w, "ALIVE", newSigilTable(),
			)
		},
	)

	p.service = &altarServer{
		addr:       "127.0.0.1:0",
		mux:        mux,
		registered: make(map[string]bool),
	}

	if err := p.service.activate(); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		p.unblock()
		shutdownLifecycleProbe(t, p.service)
	})

	return p
}

func (p *lifecycleActiveProbe) request(
	t *testing.T,
) <-chan error {
	t.Helper()

	result := make(chan error, 1)

	address := p.service.boundAddress()

	go func() {
		client := &http.Client{
			Timeout: 5 * time.Second,
			Transport: &http.Transport{
				DisableKeepAlives: true,
			},
		}

		response, err := client.Get(
			"http://" + address + "/active",
		)

		if err != nil {
			result <- err
			return
		}

		defer response.Body.Close()

		body, err := io.ReadAll(response.Body)

		if err != nil {
			result <- err
			return
		}

		if response.StatusCode != 200 ||
			string(body) != "COMPLETED\n" {
			result <- fmt.Errorf(
				"active response corrupted: %d %q",
				response.StatusCode,
				string(body),
			)
			return
		}

		result <- nil
	}()

	select {
	case <-p.entered:
	case <-time.After(3 * time.Second):
		t.Fatal("request did not enter handler")
	}

	return result
}

func awaitLifecycleResult(
	t *testing.T,
	result <-chan error,
) {
	t.Helper()

	select {
	case err := <-result:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("lifecycle operation did not finish")
	}
}

func TestNetworkLifecycleSupplementGracefulShutdown(
	t *testing.T,
) {
	p := newLifecycleActiveProbe(t)

	request := p.request(t)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	shutdown := make(chan error, 1)

	// Observe the actual server shutdown boundary,
	// rather than depending on an arbitrary sleep.
	began := make(chan struct{})

	p.service.lifecycleMu.Lock()
	server := p.service.server
	p.service.lifecycleMu.Unlock()

	server.RegisterOnShutdown(func() {
		close(began)
	})

	go func() {
		shutdown <- p.service.shutdown(ctx)
	}()

	select {
	case <-began:
	case <-time.After(2 * time.Second):
		t.Fatal("shutdown did not begin")
	}

	select {
	case err := <-shutdown:
		t.Fatalf(
			"shutdown completed before active request: %v",
			err,
		)
	default:
	}

	p.unblock()

	awaitLifecycleResult(t, request)
	awaitLifecycleResult(t, shutdown)

	if p.service.boundAddress() != "" {
		t.Fatal("shutdown retained active address")
	}

	p.service.lifecycleMu.Lock()

	clean := p.service.server == nil &&
		p.service.listener == nil &&
		p.service.terminated == nil &&
		!p.service.started

	p.service.lifecycleMu.Unlock()

	if !clean {
		t.Fatal("shutdown retained lifecycle state")
	}

	if err := p.service.activate(); err != nil {
		t.Fatal("restart:", err)
	}

	readLifecycleProbe(
		t, p.service.boundAddress(),
	)
}

func TestNetworkLifecycleSupplementDeadlineRetry(
	t *testing.T,
) {
	p := newLifecycleActiveProbe(t)

	request := p.request(t)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Millisecond,
	)

	err := p.service.shutdown(ctx)
	cancel()

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf(
			"expected shutdown deadline, got %v",
			err,
		)
	}

	p.service.lifecycleMu.Lock()

	retained := p.service.server != nil &&
		p.service.listener != nil &&
		p.service.terminated != nil

	p.service.lifecycleMu.Unlock()

	if !retained {
		t.Fatal("failed shutdown discarded ownership")
	}

	select {
	case err := <-request:
		t.Fatalf(
			"active request ended prematurely: %v",
			err,
		)
	default:
	}

	p.unblock()

	awaitLifecycleResult(t, request)

	shutdownLifecycleProbe(t, p.service)

	if p.service.boundAddress() != "" {
		t.Fatal("retry failed to terminate service")
	}

	if err := p.service.activate(); err != nil {
		t.Fatal("restart after retry:", err)
	}

	readLifecycleProbe(
		t, p.service.boundAddress(),
	)
}

func TestNetworkLifecycleSupplementConcurrentActivation(
	t *testing.T,
) {
	srv := newLifecycleProbe()

	t.Cleanup(func() {
		shutdownLifecycleProbe(t, srv)
	})

	const count = 64

	results := make([]error, count)
	addresses := make([]string, count)

	start := make(chan struct{})

	var wg sync.WaitGroup
	wg.Add(count)

	for index := 0; index < count; index++ {
		go func(index int) {
			defer wg.Done()

			<-start

			results[index] = srv.activate()
			addresses[index] = srv.boundAddress()
		}(index)
	}

	close(start)
	wg.Wait()

	address := srv.boundAddress()

	if address == "" {
		t.Fatal("no active listener")
	}

	for index, err := range results {
		if err != nil {
			t.Fatalf(
				"activation %d: %v",
				index, err,
			)
		}

		if addresses[index] != address {
			t.Fatalf(
				"activation %d observed another listener",
				index,
			)
		}
	}

	readLifecycleProbe(t, address)

	shutdownLifecycleProbe(t, srv)

	t.Logf(
		"Concurrent activation attempts: %d",
		count,
	)
}
