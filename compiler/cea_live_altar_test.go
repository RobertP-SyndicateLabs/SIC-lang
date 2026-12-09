package compiler

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync"
	"testing"
	"time"
)

// This fixture qualifies the production request environment
// acquisition over real HTTP transport.
//
// Production route dispatch is separately exercised by the
// existing ALTAR route qualification suite.
//
// It does not introduce any production server implementation.
func TestCEALiveRequestEnvironment(t *testing.T) {
	parent := newSigilTable()

	storeSigilBinding(
		parent, "reading",
		sigilEntry{raw: "INITIAL"}, false,
	)

	storeSigilBinding(
		parent, "stable",
		sigilEntry{raw: "UNCHANGED"}, false,
	)

	public := captureSigilBinding(parent, "reading")

	listener, err := net.Listen(
		"tcp", "127.0.0.1:0",
	)
	if err != nil {
		t.Fatal(err)
	}

	server := &http.Server{
		ReadHeaderTimeout: 5 * time.Second,

		Handler: http.HandlerFunc(
			func(w http.ResponseWriter, request *http.Request) {
				child := newAltarRequestEnvironment(
					parent, request,
				)

				stable, exists := fixtureLookupSigilEntry(
					child, "stable",
				)

				if !exists || stable != "UNCHANGED" {
					http.Error(
						w, "invalid stable binding", 500,
					)
					return
				}

				value, exists := fixtureLookupSigilEntry(
					child, "reading",
				)

				if _, marked := fixtureBacking(child)[sicInvisibleMetaPrefix+"reading"]; marked {
					http.Error(
						w, "unexpected inherited metadata", 500,
					)
					return
				}

				// Mutate only the independent request environment.
				writeSigilEntry(
					child, "reading", "LOCAL",
				)

				writeSigilEntry(
					child, "stable", "LOCAL",
				)

				if !exists {
					value = "ABSENT"
				}

				w.Header().Set(
					"Content-Type", "text/plain",
				)

				_, _ = io.WriteString(w, value)
			},
		),
	}

	finished := make(chan error, 1)

	go func() {
		finished <- server.Serve(listener)
	}()

	transport := &http.Transport{
		MaxIdleConns:        16,
		MaxIdleConnsPerHost: 8,
		MaxConnsPerHost:     8,
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   5 * time.Second,
	}

	t.Cleanup(func() {
		transport.CloseIdleConnections()

		ctx, cancel := context.WithTimeout(
			context.Background(), 5*time.Second,
		)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			t.Error(err)
			_ = server.Close()
		}

		if err := <-finished; err != http.ErrServerClosed {
			t.Errorf("server termination: %v", err)
		}
	})

	url := "http://" + listener.Addr().String() + "/reading"

	observe := func() (string, error) {
		response, err := client.Get(url)

		if err != nil {
			return "", err
		}

		defer response.Body.Close()

		body, err := io.ReadAll(
			io.LimitReader(response.Body, 4096),
		)

		if err != nil {
			return "", err
		}

		if response.StatusCode != http.StatusOK {
			return "", fmt.Errorf(
				"status %d: %s",
				response.StatusCode, body,
			)
		}

		return string(body), nil
	}

	require := func(expected string) {
		t.Helper()

		got, err := observe()

		if err != nil || got != expected {
			t.Fatalf(
				"expected %q, got %q, error=%v",
				expected, got, err,
			)
		}
	}

	// Deterministic phases ensure each eligible state
	// is actually observed over HTTP.
	require("INITIAL")

	storeSigilBinding(
		parent, "reading",
		sigilEntry{raw: "TEMPORARY"}, true,
	)

	require("ABSENT")

	restoreSigilBinding(parent, "reading", public)

	require("INITIAL")

	const readers = 8
	const observations = 256
	const transitions = 2000

	start := make(chan struct{})
	failures := make(chan error, readers)
	var wg sync.WaitGroup

	wg.Add(1)

	go func() {
		defer wg.Done()

		<-start

		for i := 0; i < transitions; i++ {
			storeSigilBinding(
				parent, "reading",
				sigilEntry{raw: "TEMPORARY"}, true,
			)

			restoreSigilBinding(
				parent, "reading", public,
			)
		}

		writeSigilEntry(
			parent, "reading", "COMPLETED",
		)
	}()

	for worker := 0; worker < readers; worker++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			<-start

			for i := 0; i < observations; i++ {
				got, err := observe()

				if err != nil {
					failures <- err
					return
				}

				switch got {
				case "INITIAL", "ABSENT", "COMPLETED":
					// Valid complete observable states.
				default:
					failures <- fmt.Errorf(
						"invalid observable state: %q",
						got,
					)
					return
				}
			}
		}()
	}

	close(start)
	wg.Wait()
	close(failures)

	for err := range failures {
		t.Error(err)
	}

	// The writer has completed, so every subsequent
	// observation must contain its final committed state.
	for i := 0; i < 32; i++ {
		require("COMPLETED")
	}

	stable, exists := fixtureLookupSigilEntry(
		parent, "stable",
	)

	if !exists || stable != "UNCHANGED" {
		t.Fatal("request-local mutation changed parent")
	}

	reading, exists := fixtureLookupSigilEntry(
		parent, "reading",
	)

	if !exists || reading != "COMPLETED" {
		t.Fatal("request-local mutation changed final state")
	}

	if isInvisibleSigil(parent, "reading") {
		t.Fatal("final predecessor restoration incomplete")
	}

	t.Logf(
		"HTTP observations=%d parent transitions=%d",
		readers*observations+35,
		transitions*2+4,
	)
}
