package compiler

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

const canonicalAltarHeader = `LANGUAGE "SIC 1.0".
GRAMMAR CANONICAL.
SCROLL Activation.
MODE CHANT.
PROFILE CIVIL.

`

func canonicalAltarSource(
	address string,
) string {
	return canonicalAltarHeader + `WORK MAIN:
    SIGIL reading AS TEXT BE "INITIAL"
    SIGIL Q_PROBE AS TEXT BE "TYPED"
    INVISIBLE SIGIL secret AS TEXT BE "PROTECTED"

    ALTAR AT "` + address + `":
        ROUTE GET "/health" TO ANSWER "ALIVE"
        ROUTE GET "/reading" TO ANSWER reading
        ROUTE GET "/query" TO ANSWER Q_PROBE
        ROUTE GET "/private" TO ANSWER secret
        ROUTE GET "/integrity" TO WORK Observe
        ROUTE POST "/integrity" TO ANSWER "ACCEPTED"
        ROUTE PUT "/integrity" TO ANSWER "UPDATED"
        ROUTE DELETE "/integrity" TO ANSWER "REMOVED"
        ROUTE GET "/confidential" TO WORK Confidential
        ROUTE GET "/failure" TO WORK Failure
    CEASE ALTAR

    reading BECOMES "UPDATED"
    SAY: "MAIN COMPLETE"
CEASE WORK.

WORK Observe MUST YIELD TEXT:
    SIGIL capacity AS INTEGER BE 120
    SIGIL demand AS INTEGER BE 85
    SIGIL temperature AS INTEGER BE 42
    SIGIL thermal_limit AS INTEGER BE 80

    SIGIL reserve BE capacity - demand
    SIGIL margin BE thermal_limit - temperature

    DISCERN reserve IS GREATER THAN 0 AND margin IS GREATER THAN 0:
        BESTOW "STABLE"
    OTHERWISE:
        BESTOW "CRITICAL"
    CEASE DISCERN
CEASE WORK.

WORK Confidential MUST YIELD TEXT:
    INVISIBLE SIGIL hidden AS TEXT BE "PROTECTED"
    BESTOW hidden
CEASE WORK.

WORK Failure MUST YIELD TEXT:
    RAISE OMEN "PRIVATE CONSEQUENCE"
CEASE WORK.
`
}

func stopCanonicalAltar(
	t *testing.T,
	service *CanonicalAltarService,
) {
	t.Helper()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)

	defer cancel()

	if err := service.Shutdown(ctx); err != nil {
		t.Error(err)
	}
}

func TestCanonicalAltarActivationProduction(t *testing.T) {
	var output bytes.Buffer

	service, err := ExecuteCanonicalWithAltar(
		context.Background(),
		canonicalAltarSource("127.0.0.1:0"),
		"production_altar.sic",
		&output,
	)

	if service != nil {
		t.Cleanup(func() {
			stopCanonicalAltar(t, service)
		})
	}

	if err != nil {
		t.Fatal(err)
	}

	if service == nil ||
		service.BoundAddress() == "" {
		t.Fatal("service activation missing")
	}

	if output.String() != "MAIN COMPLETE\n" {
		t.Fatalf(
			"MAIN continuation: %q",
			output.String(),
		)
	}

	// Authenticate actual use of the shared
	// production registry and admission boundary.
	underlying := service.service

	if underlying.routeRegistry == nil ||
		len(underlying.routeRegistry.routes) != 10 {
		t.Fatal("shared registry not established")
	}

	admission, ok :=
		underlying.server.Handler.(*altarAdmission)

	if !ok ||
		cap(admission.slots) != altarDefaultAdmissionLimit {
		t.Fatal("shared admission policy missing")
	}

	if underlying.server.ReadHeaderTimeout !=
		altarReadHeaderTimeout ||
		underlying.server.ReadTimeout != altarReadTimeout ||
		underlying.server.WriteTimeout != altarWriteTimeout ||
		underlying.server.IdleTimeout != altarIdleTimeout ||
		underlying.server.MaxHeaderBytes != altarMaxHeaderBytes {
		t.Fatal("shared transport policy changed")
	}

	address := service.BoundAddress()

	transport := &http.Transport{
		DisableKeepAlives: true,
	}

	defer transport.CloseIdleConnections()

	client := &http.Client{
		Timeout:   3 * time.Second,
		Transport: transport,
	}

	type specimen struct {
		method string
		path   string
		status int
		body   string
		allow  string
	}

	cases := []specimen{
		{"GET", "/health", 200, "ALIVE\n", ""},
		{"GET", "/reading", 200, "INITIAL\n", ""},
		{"GET", "/query?probe=UNEXPECTED", 200, "TYPED\n", ""},
		{"GET", "/private", 500, "internal error\n", ""},
		{"GET", "/integrity", 200, "STABLE\n", ""},
		{"POST", "/integrity", 200, "ACCEPTED\n", ""},
		{"PUT", "/integrity", 200, "UPDATED\n", ""},
		{"DELETE", "/integrity", 200, "REMOVED\n", ""},
		{"GET", "/confidential", 500, "internal error\n", ""},
		{"GET", "/failure", 500, "internal error\n", ""},
		{"PATCH", "/integrity", 405, "method not allowed\n",
			"DELETE, GET, POST, PUT"},
		{"GET", "/missing", 404, "404 page not found\n", ""},
	}

	probe := func(tc specimen) {
		request, err := http.NewRequest(
			tc.method,
			"http://"+address+tc.path,
			nil,
		)

		if err != nil {
			t.Error(err)
			return
		}

		response, err := client.Do(request)

		if err != nil {
			t.Error(err)
			return
		}

		defer response.Body.Close()

		body, err := io.ReadAll(response.Body)

		if err != nil {
			t.Error(err)
			return
		}

		if response.StatusCode != tc.status ||
			string(body) != tc.body ||
			response.Header.Get("Allow") != tc.allow {
			t.Errorf(
				"%s %s: status=%d body=%q allow=%q",
				tc.method, tc.path,
				response.StatusCode, body,
				response.Header.Get("Allow"),
			)
		}
	}

	for _, tc := range cases {
		probe(tc)
	}

	const workers = 8
	const rounds = 16

	var group sync.WaitGroup

	for worker := 0; worker < workers; worker++ {
		group.Add(1)

		go func(worker int) {
			defer group.Done()

			for i := 0; i < rounds; i++ {
				probe(
					cases[(worker+i)%len(cases)],
				)
			}
		}(worker)
	}

	group.Wait()

	// Explicit graceful termination uses the
	// existing service lifecycle.
	stopCanonicalAltar(t, service)

	if service.BoundAddress() != "" {
		t.Fatal("service remains active after shutdown")
	}

	// Prove release of the real listening address.
	listener, err := net.Listen("tcp", address)

	if err != nil {
		t.Fatal("listener not released:", err)
	}

	listener.Close()

	t.Logf(
		"Actual production HTTP probes: %d",
		len(cases)+workers*rounds,
	)
}

func TestCanonicalAltarActivationBindFailure(t *testing.T) {
	listener, err := net.Listen(
		"tcp", "127.0.0.1:0",
	)

	if err != nil {
		t.Fatal(err)
	}

	defer listener.Close()

	var output bytes.Buffer

	service, err := ExecuteCanonicalWithAltar(
		context.Background(),
		canonicalAltarSource(
			listener.Addr().String(),
		),
		"occupied_altar.sic",
		&output,
	)

	if service != nil {
		t.Cleanup(func() {
			stopCanonicalAltar(t, service)
		})
	}

	var runtimeErr *CanonicalRuntimeError

	if service != nil ||
		!errors.As(err, &runtimeErr) ||
		runtimeErr.Code != "C1-R019" {
		t.Fatalf(
			"unexpected bind result: %v %v",
			service, err,
		)
	}

	if output.Len() != 0 {
		t.Fatal("MAIN continued after failed activation")
	}
}

func TestCanonicalAltarActivationOwnership(t *testing.T) {
	var output bytes.Buffer

	source := canonicalAltarSource("127.0.0.1:0")

	err := ExecuteCanonical(
		source,
		"missing_owner.sic",
		&output,
	)

	var runtimeErr *CanonicalRuntimeError

	if !errors.As(err, &runtimeErr) ||
		runtimeErr.Code != "C1-R019" ||
		output.Len() != 0 {
		t.Fatalf(
			"missing ownership result: %v %q",
			err, output.String(),
		)
	}

	// Failure after activation must not lose
	// the host's service ownership handle.
	source = strings.Replace(
		source,
		`SAY: "MAIN COMPLETE"`,
		`RAISE OMEN "AFTER ACTIVATION"`,
		1,
	)

	service, err := ExecuteCanonicalWithAltar(
		context.Background(),
		source,
		"post_activation_failure.sic",
		io.Discard,
	)

	if service != nil {
		t.Cleanup(func() {
			stopCanonicalAltar(t, service)
		})
	}

	if err == nil ||
		service == nil ||
		service.BoundAddress() == "" {
		t.Fatal("host lost activated service ownership")
	}

	stopCanonicalAltar(t, service)
}

func TestCanonicalAltarActivationPlacement(t *testing.T) {
	declaration := `ALTAR AT "127.0.0.1:0":
    ROUTE GET "/" TO ANSWER "ALIVE"
CEASE ALTAR`

	cases := []string{
		"WORK MAIN:\n" +
			declaration + "\n" +
			declaration + "\nCEASE WORK.\n",

		"WORK MAIN:\nDISCERN TRUE:\n" +
			declaration +
			"\nCEASE DISCERN\nCEASE WORK.\n",

		"WORK MAIN:\nSUMMON WORK Nested\nCEASE WORK.\n" +
			"WORK Nested:\n" +
			declaration + "\nCEASE WORK.\n",
	}

	for _, body := range cases {
		source := canonicalAltarHeader + body

		parsed, err := canonical.Parse(
			source, "placement.sic",
		)

		if err != nil || parsed == nil {
			t.Fatalf(
				"invalid structural fixture: %v",
				err,
			)
		}

		var output bytes.Buffer

		service, err := ExecuteCanonicalWithAltar(
			context.Background(),
			source,
			"placement.sic",
			&output,
		)

		if service != nil {
			stopCanonicalAltar(t, service)
		}

		var diagnostic *canonical.Diagnostic

		if service != nil ||
			!errors.As(err, &diagnostic) ||
			diagnostic.Code != canonical.InvalidAltar ||
			output.Len() != 0 {
			t.Fatalf(
				"invalid placement result: %v",
				err,
			)
		}
	}
}

func TestCanonicalAltarActivationCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	service, err := ExecuteCanonicalWithAltar(
		ctx,
		canonicalAltarSource("127.0.0.1:0"),
		"cancelled_altar.sic",
		io.Discard,
	)

	if service != nil {
		stopCanonicalAltar(t, service)
	}

	if service != nil ||
		!errors.Is(err, context.Canceled) {
		t.Fatalf(
			"cancelled activation result: %v",
			err,
		)
	}
}
