package compiler

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestAltarResponseOriginNamespace(t *testing.T) {
	cases := map[string]bool{
		"RESPONSE_STATUS":             true,
		"RESPONSE_BODY":               true,
		"RESPONSE_CONTENT_TYPE":       true,
		"RESPONSE_HEADER_X_Probe":     true,
		"RESPONSE_HEADER_":            true,
		"RESPONSE_HEADER":             false,
		"RESPONSE_STATUS_DESCRIPTION": false,
		"RESPONSE_BODY_TEXT":          false,
		"ordinary":                    false,
		"REQUEST_BODY":                false,
		"Q_RESPONSE_STATUS":           false,
	}

	for name, expected := range cases {
		if got := isAltarResponseControl(name); got != expected {
			t.Errorf("%s: got %v want %v", name, got, expected)
		}
	}
}

func TestAltarResponseOriginSnapshot(t *testing.T) {
	parent := newSigilTable()

	controls := map[string]string{
		"RESPONSE_STATUS":         "202",
		"RESPONSE_CONTENT_TYPE":   "application/json",
		"RESPONSE_BODY":           "",
		"RESPONSE_HEADER_X_Probe": "PARENT",
		"RESPONSE_HEADER_X_Empty": "",
	}

	for name, value := range controls {
		writeSigilEntry(parent, name, value)
	}

	setSigilInvisible(
		parent, "RESPONSE_HEADER_X_Private", "PRIVATE",
	)

	writeSigilEntry(parent, "ordinary", "VISIBLE")
	writeSigilEntry(parent, "RESPONSE_BODY_TEXT", "ORDINARY")
	setSigilInvisible(parent, "private", "HIDDEN")

	request := httptest.NewRequest(
		"POST",
		"/probe?response_status=201",
		strings.NewReader("REQUEST"),
	)

	child := newAltarRequestEnvironment(parent, request)

	for name, value := range controls {
		if _, exists := captureSigilEntry(child, name); exists {
			t.Fatalf("inherited control retained: %s", name)
		}

		if got, ok := lookupSigilEntry(parent, name); !ok || got != value {
			t.Fatalf("parent modified: %s", name)
		}
	}

	for _, name := range []string{
		"private", "RESPONSE_HEADER_X_Private",
	} {
		if _, exists := captureSigilEntry(child, name); exists {
			t.Fatalf("protected binding inherited: %s", name)
		}
	}

	for name, expected := range map[string]string{
		"ordinary":           "VISIBLE",
		"RESPONSE_BODY_TEXT": "ORDINARY",
		"REQUEST_METHOD":     "POST",
		"REQUEST_BODY":       "REQUEST",
		"Q_RESPONSE_STATUS":  "201",
	} {
		if got, ok := lookupSigilEntry(child, name); !ok || got != expected {
			t.Fatalf("%s: %q", name, got)
		}
	}

	for _, name := range []string{
		"REQUEST_METHOD",
		"REQUEST_BODY",
		"Q_RESPONSE_STATUS",
	} {
		if !isInvisibleSigil(child, name) {
			t.Fatalf("request protection lost: %s", name)
		}
	}

	if got := getResponseStatus(child); got != 200 {
		t.Fatalf("inherited status selected: %d", got)
	}

	if got := pickResponseBody("LOCAL", child); got != "LOCAL" {
		t.Fatalf("inherited body selected: %q", got)
	}

	// Local explicit response establishment remains valid.
	setSigilInvisible(child, "RESPONSE_STATUS", "201")
	setSigilInvisible(child, "RESPONSE_BODY", "")

	fallbackCalled := false

	body := pickResponseBodyDeferred(func() string {
		fallbackCalled = true
		return "FALLBACK"
	}, child)

	if body != "" || fallbackCalled {
		t.Fatal("explicit empty body override changed")
	}

	if getResponseStatus(child) != 201 {
		t.Fatal("explicit local status changed")
	}

	if getResponseStatus(parent) != 202 {
		t.Fatal("child changed parent")
	}
}

func TestAltarResponseOriginProduction(t *testing.T) {
	routeLegacyIsolation(t)

	parent := newSigilTable()

	writeSigilEntry(parent, "reading", "VISIBLE")
	writeSigilEntry(parent, "RESPONSE_STATUS", "202")
	writeSigilEntry(parent, "RESPONSE_BODY", "PARENT")
	writeSigilEntry(
		parent, "RESPONSE_CONTENT_TYPE", "application/json",
	)
	writeSigilEntry(
		parent, "RESPONSE_HEADER_X_Probe", "PARENT",
	)

	err := routeLegacyDeclaration(
		t, "127.0.0.1:0", "",
		`ROUTE GET "/inline" TO SEND BACK reading.
         ROUTE GET "/mapped" TO WORK Observe.
         ROUTE GET "/local" TO WORK LocalResponse.
         ROUTE GET "/empty" TO WORK EmptyResponse.
         ROUTE GET "/ephemeral" TO WORK TemporaryResponse.`,
		`WORK Observe WITH SIGIL UNUSED AS TEXT:
             SEND BACK reading.
         ENDWORK.

         WORK LocalResponse WITH SIGIL UNUSED AS TEXT:
             INVISIBLE SIGIL RESPONSE_STATUS BE "201".
             INVISIBLE SIGIL RESPONSE_CONTENT_TYPE BE "application/json".
             INVISIBLE SIGIL RESPONSE_HEADER_X_Probe BE "LOCAL".
             INVISIBLE SIGIL RESPONSE_BODY BE "LOCAL".
             SEND BACK "FALLBACK".
         ENDWORK.

         WORK EmptyResponse WITH SIGIL UNUSED AS TEXT:
             INVISIBLE SIGIL RESPONSE_BODY BE "".
             SEND BACK "FALLBACK".
         ENDWORK.

         WORK TemporaryResponse WITH SIGIL UNUSED AS TEXT:
             LET EPHEMERAL INVISIBLE SIGIL RESPONSE_BODY BE "TEMPORARY".
             LET EPHEMERAL INVISIBLE SIGIL RESPONSE_STATUS BE "201".
             LET EPHEMERAL INVISIBLE SIGIL RESPONSE_HEADER_X_Probe BE "TEMPORARY".
             SEND BACK "RESTORED".
         ENDWORK.`,
		parent,
	)

	if err != nil {
		t.Fatal(err)
	}

	service := routeLegacyCurrent()

	if service == nil || service.boundAddress() == "" {
		t.Fatal("ALTAR activation missing")
	}

	transport := &http.Transport{
		DisableKeepAlives: true,
	}

	defer transport.CloseIdleConnections()

	client := &http.Client{
		Timeout:   3 * time.Second,
		Transport: transport,
	}

	type responseCase struct {
		path        string
		status      int
		body        string
		contentType string
		header      string
	}

	cases := []responseCase{
		{
			"/inline", 200, "VISIBLE\n",
			"text/plain; charset=utf-8", "",
		},
		{
			"/mapped", 200, "VISIBLE\n",
			"text/plain; charset=utf-8", "",
		},
		{
			"/local", 201, "LOCAL\n",
			"application/json", "LOCAL",
		},
		{
			"/empty", 200, "",
			"text/plain; charset=utf-8", "",
		},
		{
			"/ephemeral", 200, "RESTORED\n",
			"text/plain; charset=utf-8", "",
		},
	}

	address := service.boundAddress()

	probe := func(tc responseCase) error {
		response, err := client.Get(
			"http://" + address + tc.path,
		)

		if err != nil {
			return err
		}

		defer response.Body.Close()

		body, err := io.ReadAll(response.Body)

		if err != nil {
			return err
		}

		if response.StatusCode != tc.status ||
			string(body) != tc.body ||
			response.Header.Get("Content-Type") != tc.contentType ||
			response.Header.Get("X-Probe") != tc.header {
			return fmt.Errorf(
				"%s: status=%d body=%q type=%q header=%q",
				tc.path,
				response.StatusCode,
				body,
				response.Header.Get("Content-Type"),
				response.Header.Get("X-Probe"),
			)
		}

		return nil
	}

	// Validate all response forms against the initial parent.
	for _, tc := range cases {
		if err := probe(tc); err != nil {
			t.Fatal(err)
		}
	}

	// Change parent controls after route registration.
	// Neither handler form should acquire those controls.
	writeSigilEntry(parent, "RESPONSE_STATUS", "203")
	writeSigilEntry(parent, "RESPONSE_BODY", "UPDATED")
	writeSigilEntry(
		parent, "RESPONSE_HEADER_X_Probe", "UPDATED",
	)

	for _, tc := range cases {
		if err := probe(tc); err != nil {
			t.Fatal(err)
		}
	}

	// Independent requests must retain independent
	// response-control environments.
	const workers = 8
	const rounds = 16

	failures := make(chan error, workers*rounds)
	var group sync.WaitGroup

	for worker := 0; worker < workers; worker++ {
		group.Add(1)

		go func(worker int) {
			defer group.Done()

			for index := 0; index < rounds; index++ {
				tc := cases[(worker+index)%len(cases)]

				if err := probe(tc); err != nil {
					failures <- err
				}
			}
		}(worker)
	}

	group.Wait()
	close(failures)

	for err := range failures {
		t.Error(err)
	}

	if value, _ := lookupSigilEntry(
		parent, "RESPONSE_BODY",
	); value != "UPDATED" {
		t.Fatal("request modified parent response binding")
	}

	if value, _ := lookupSigilEntry(
		parent, "RESPONSE_STATUS",
	); value != "203" {
		t.Fatal("request modified parent status binding")
	}

	t.Logf(
		"Actual HTTP probes: %d; response origin containment preserved",
		2*len(cases)+workers*rounds,
	)
}
