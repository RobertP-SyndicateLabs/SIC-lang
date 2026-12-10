package compiler

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

const canonicalRouteSpecimen = `LANGUAGE "SIC 1.0".
GRAMMAR CANONICAL.
SCROLL RouteExecution.
MODE CHANT.
PROFILE CIVIL.

WORK MAIN:
    SIGIL reading AS TEXT BE "VISIBLE"
    SIGIL secret AS TEXT BE "PROTECTED"

    ALTAR AT "127.0.0.1:0":
        ROUTE GET "/health" TO ANSWER "ALIVE"
        ROUTE GET "/reading" TO ANSWER reading
        ROUTE GET "/protected" TO ANSWER secret
        ROUTE GET "/observe" TO WORK Observe
        ROUTE GET "/failure" TO WORK Failure
        ROUTE GET "/confidential" TO WORK Confidential
        ROUTE GET "/empty" TO ANSWER ""
    CEASE ALTAR
CEASE WORK.

WORK Observe MUST YIELD TEXT:
    SIGIL capacity AS INTEGER BE 120
    SIGIL demand AS INTEGER BE 85
    SIGIL reserve BE capacity - demand

    DISCERN reserve IS GREATER THAN 0:
        BESTOW "STABLE"
    OTHERWISE:
        BESTOW "CRITICAL"
    CEASE DISCERN
CEASE WORK.

WORK Failure MUST YIELD TEXT:
    RAISE OMEN "PRIVATE CONSEQUENCE"
CEASE WORK.

WORK Confidential MUST YIELD TEXT:
    INVISIBLE SIGIL value AS TEXT BE "PROTECTED"
    BESTOW value
CEASE WORK.
`

func canonicalRouteFixture(
	t *testing.T,
) (
	*canonical.AltarDeclaration,
	map[string]*canonical.Undertaking,
	sigilTable,
) {
	t.Helper()

	manuscript, err := canonical.Check(
		canonicalRouteSpecimen,
		"route_execution.sic",
	)

	if err != nil {
		t.Fatal(err)
	}

	works := make(
		map[string]*canonical.Undertaking,
	)

	for i := range manuscript.Works {
		work := &manuscript.Works[i]
		works[work.Name] = work
	}

	declaration :=
		works["MAIN"].Body[2].Altar

	if declaration == nil {
		t.Fatal("ALTAR representation missing")
	}

	parent := newSigilTable()

	storeSigilBinding(
		parent,
		"reading",
		canonicalEntry(valueFromText("VISIBLE")),
		false,
	)

	storeSigilBinding(
		parent,
		"secret",
		canonicalEntry(valueFromText("PROTECTED")),
		true,
	)

	// Inherited controls must never establish
	// response authority for independent requests.
	writeSigilEntry(
		parent, "RESPONSE_STATUS", "202",
	)

	writeSigilEntry(
		parent, "RESPONSE_BODY", "INHERITED",
	)

	return declaration, works, parent
}

func TestCanonicalRouteExecutionHTTP(t *testing.T) {
	declaration, works, parent :=
		canonicalRouteFixture(t)

	mux := http.NewServeMux()

	for _, route := range declaration.Routes {
		mux.HandleFunc(
			route.Path,
			newCanonicalRouteHandler(
				"route_execution.sic",
				works, route, parent,
			),
		)
	}

	server := httptest.NewServer(mux)
	defer server.Close()

	client := &http.Client{
		Timeout: 3 * time.Second,
	}

	cases := []struct {
		path   string
		status int
		body   string
	}{
		{"/health", 200, "ALIVE\n"},
		{"/reading", 200, "VISIBLE\n"},
		{"/protected", 500, "internal error\n"},
		{"/observe", 200, "STABLE\n"},
		{"/failure", 500, "internal error\n"},
		{"/confidential", 500, "internal error\n"},
		{"/empty", 200, ""},
	}

	probe := func(
		path string,
		status int,
		expected string,
	) {
		response, err := client.Get(
			server.URL + path,
		)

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

		if response.StatusCode != status ||
			string(body) != expected {
			t.Errorf(
				"%s status=%d body=%q",
				path,
				response.StatusCode,
				body,
			)
		}

		if response.Header.Get("Content-Type") !=
			"text/plain; charset=utf-8" {
			t.Error("unexpected response content type")
		}
	}

	for _, tc := range cases {
		probe(tc.path, tc.status, tc.body)
	}

	// Qualify independent executor state under
	// simultaneous actual HTTP requests.
	const workers = 8
	const rounds = 16

	var group sync.WaitGroup

	for worker := 0; worker < workers; worker++ {
		group.Add(1)

		go func(worker int) {
			defer group.Done()

			for i := 0; i < rounds; i++ {
				tc := cases[(worker+i)%len(cases)]

				probe(
					tc.path, tc.status, tc.body,
				)
			}
		}(worker)
	}

	group.Wait()

	if got, _ := lookupSigilEntry(
		parent, "RESPONSE_BODY",
	); got != "INHERITED" {
		t.Fatal("request modified registration state")
	}

	if got, _ := lookupSigilEntry(
		parent, "reading",
	); got != "VISIBLE" {
		t.Fatal("request changed visible parent")
	}

	t.Logf(
		"Actual canonical HTTP probes: %d",
		len(cases)+workers*rounds,
	)
}

func TestCanonicalRouteExecutionCancellation(t *testing.T) {
	declaration, works, parent :=
		canonicalRouteFixture(t)

	handler := newCanonicalRouteHandler(
		"route_execution.sic",
		works,
		declaration.Routes[0],
		parent,
	)

	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	request := httptest.NewRequest(
		"GET", "/health", nil,
	).WithContext(ctx)

	writer := &altarDeliveryFailingWriter{
		headers: make(http.Header),
	}

	handler(writer, request)

	if writer.commitments != 0 ||
		writer.writes != 0 ||
		len(writer.headers) != 0 {
		t.Fatal("cancelled request published response")
	}
}

func TestCanonicalRouteExecutionTypedIdentity(t *testing.T) {
	declaration, works, parent :=
		canonicalRouteFixture(t)

	environment := newAltarRequestEnvironment(
		parent,
		httptest.NewRequest(
			"GET", "/reading", nil,
		),
	)

	original, exists :=
		captureSigilEntry(parent, "reading")

	if !exists || original.canonical == nil {
		t.Fatal("typed source identity missing")
	}

	copied, exists :=
		captureSigilEntry(environment, "reading")

	if !exists || copied != original {
		t.Fatal("typed snapshot identity changed")
	}

	executor := &canonicalExecutor{
		name:   "route_execution.sic",
		works:  works,
		output: io.Discard,
	}

	body, err := canonicalRouteComputation(
		executor,
		declaration.Routes[1],
		environment,
	)

	if err != nil || body != "VISIBLE" {
		t.Fatalf(
			"typed route execution: %q %v",
			body, err,
		)
	}
}
