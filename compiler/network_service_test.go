package compiler

import (
	"context"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

func newLifecycleProbe() *altarServer {
	mux := http.NewServeMux()

	mux.HandleFunc(
		"/health",
		func(w http.ResponseWriter, r *http.Request) {
			writeAltarResponse(
				w, "ALIVE", newSigilTable(),
			)
		},
	)

	return &altarServer{
		addr:       "127.0.0.1:0",
		mux:        mux,
		registered: make(map[string]bool),
	}
}

func shutdownLifecycleProbe(
	t *testing.T,
	srv *altarServer,
) {
	t.Helper()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	if err := srv.shutdown(ctx); err != nil {
		t.Errorf("shutdown: %v", err)
	}
}

func readLifecycleProbe(
	t *testing.T,
	address string,
) {
	t.Helper()

	client := &http.Client{
		Timeout: 3 * time.Second,
		Transport: &http.Transport{
			DisableKeepAlives: true,
		},
	}

	response, err := client.Get(
		"http://" + address + "/health",
	)

	if err != nil {
		t.Fatal(err)
	}

	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)

	if err != nil {
		t.Fatal(err)
	}

	if response.StatusCode != 200 ||
		string(body) != "ALIVE\n" {
		t.Fatalf(
			"response: %d %q",
			response.StatusCode, string(body),
		)
	}
}

func TestNetworkLifecycleActivation(t *testing.T) {
	srv := newLifecycleProbe()

	if srv.boundAddress() != "" {
		t.Fatal("inactive service reported a listener")
	}

	if err := srv.activate(); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		shutdownLifecycleProbe(t, srv)
	})

	address := srv.boundAddress()

	if address == "" ||
		strings.HasSuffix(address, ":0") {
		t.Fatalf("invalid actual address: %q", address)
	}

	readLifecycleProbe(t, address)

	if err := srv.activate(); err != nil {
		t.Fatal(err)
	}

	if srv.boundAddress() != address {
		t.Fatal("duplicate activation rebound listener")
	}

	shutdownLifecycleProbe(t, srv)

	if srv.boundAddress() != "" {
		t.Fatal("terminated listener remains active")
	}

	// Successful shutdown permits another bind.
	if err := srv.activate(); err != nil {
		t.Fatal(err)
	}

	readLifecycleProbe(t, srv.boundAddress())
}

func TestNetworkLifecycleBindFailure(t *testing.T) {
	occupied, err := net.Listen(
		"tcp", "127.0.0.1:0",
	)

	if err != nil {
		t.Fatal(err)
	}

	defer occupied.Close()

	srv := newLifecycleProbe()
	srv.addr = occupied.Addr().String()

	if err := srv.activate(); err == nil {
		t.Fatal("occupied address activation succeeded")
	}

	if srv.started ||
		srv.server != nil ||
		srv.listener != nil ||
		srv.boundAddress() != "" {
		t.Fatal("failed activation published service state")
	}

	if err := occupied.Close(); err != nil {
		t.Fatal(err)
	}

	if err := srv.activate(); err != nil {
		t.Fatal("activation retry:", err)
	}

	t.Cleanup(func() {
		shutdownLifecycleProbe(t, srv)
	})

	readLifecycleProbe(t, srv.boundAddress())
}

func TestNetworkLifecycleIndependentServices(t *testing.T) {
	first := newLifecycleProbe()
	second := newLifecycleProbe()

	for _, srv := range []*altarServer{first, second} {
		if err := srv.activate(); err != nil {
			t.Fatal(err)
		}

		t.Cleanup(func() {
			shutdownLifecycleProbe(t, srv)
		})
	}

	if first.boundAddress() ==
		second.boundAddress() {
		t.Fatal("independent services share a listener")
	}

	readLifecycleProbe(t, first.boundAddress())
	readLifecycleProbe(t, second.boundAddress())

	shutdownLifecycleProbe(t, first)

	if first.boundAddress() != "" {
		t.Fatal("first service remains active")
	}

	readLifecycleProbe(t, second.boundAddress())
}

func TestNetworkLifecycleImmediateShutdown(t *testing.T) {
	for index := 0; index < 64; index++ {
		srv := newLifecycleProbe()

		if err := srv.activate(); err != nil {
			t.Fatal(err)
		}

		shutdownLifecycleProbe(t, srv)

		if srv.boundAddress() != "" {
			t.Fatal("immediate shutdown leaked listener")
		}

		shutdownLifecycleProbe(t, srv)
	}

	t.Log("Immediate lifecycle campaigns: 64")
}

func TestNetworkLifecycleInactiveShutdown(t *testing.T) {
	srv := newLifecycleProbe()

	shutdownLifecycleProbe(t, srv)
	shutdownLifecycleProbe(t, srv)

	if srv.boundAddress() != "" {
		t.Fatal("inactive shutdown activated service")
	}
}

func TestNetworkLifecycleRegistrationOnly(t *testing.T) {
	// Preserve the established in-process ALTAR
	// fixture convention without opening a listener.
	srv := newLifecycleProbe()
	srv.started = true

	if err := srv.activate(); err != nil {
		t.Fatal(err)
	}

	if srv.listener != nil ||
		srv.server != nil ||
		srv.boundAddress() != "" {
		t.Fatal("registration fixture opened listener")
	}
}

func TestNetworkLifecycleLegacyActivation(t *testing.T) {
	// Exercise actual legacy ALTAR activation rather
	// than the registration-only fixture.

	altarMu.Lock()
	previous := globalAltar
	globalAltar = nil
	altarMu.Unlock()

	t.Cleanup(func() {
		altarMu.Lock()
		current := globalAltar
		globalAltar = previous
		altarMu.Unlock()

		if current != nil {
			shutdownLifecycleProbe(t, current)
		}
	})

	source := `LANGUAGE "SIC 1.0".
SCROLL lifecycle_probe
MODE CHANT.

WORK MAIN WITH SIGIL UNUSED AS TEXT:
    ALTAR AT "127.0.0.1:0":
        ROUTE GET "/health" TO SEND BACK "ALIVE".
    ENDALTAR.
ENDWORK.
`

	lexer := NewLexer(source, "lifecycle_probe.sic")
	parser := NewParser(lexer)
	prog := parser.ParseProgram()

	if len(parser.Errors()) != 0 {
		t.Fatal(parser.Errors())
	}

	main := findWork(prog, "MAIN")

	if main == nil {
		t.Fatal("MAIN not found")
	}

	if _, err := execWork(
		prog, main, newSigilTable(), true,
	); err != nil {
		t.Fatal(err)
	}

	altarMu.Lock()
	srv := globalAltar
	altarMu.Unlock()

	if srv == nil {
		t.Fatal("legacy activation did not create service")
	}

	readLifecycleProbe(t, srv.boundAddress())
}
