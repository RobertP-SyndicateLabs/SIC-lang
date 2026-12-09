package compiler

import (
	"io"
	"net/http"
	"testing"
	"time"
)

func TestAltarLifetimeLiveDeadline(t *testing.T) {
	routeLegacyIsolation(t)

	parent := newSigilTable()

	if err := routeLegacyDeclaration(
		t, "127.0.0.1:0", "",
		`ROUTE GET "/slow" TO WORK OBSERVE.
         ROUTE GET "/health" TO SEND BACK "ALIVE".`,
		`WORK OBSERVE WITH SIGIL UNUSED AS TEXT:
             SLEEP FOR 60 SECONDS.
             SEND BACK "UNEXPECTED".
         ENDWORK.`,
		parent,
	); err != nil {
		t.Fatal(err)
	}

	service := routeLegacyCurrent()

	if service == nil {
		t.Fatal("service activation missing")
	}

	transport := &http.Transport{
		DisableKeepAlives: true,
	}

	defer transport.CloseIdleConnections()

	client := &http.Client{
		Transport: transport,
		Timeout:   20 * time.Second,
	}

	started := time.Now()

	response, err := client.Get(
		"http://" + service.boundAddress() + "/slow",
	)

	elapsed := time.Since(started)

	if err != nil {
		t.Fatal(err)
	}

	body, err := io.ReadAll(response.Body)
	response.Body.Close()

	if err != nil {
		t.Fatal(err)
	}

	if response.StatusCode != http.StatusGatewayTimeout ||
		string(body) != "request deadline exceeded\n" {
		t.Fatalf(
			"unexpected deadline response: %d %q",
			response.StatusCode,
			body,
		)
	}

	if elapsed < altarDefaultExecutionTimeout {
		t.Fatalf(
			"premature deadline: %v",
			elapsed,
		)
	}

	admission, ok :=
		service.server.Handler.(*altarAdmission)

	if !ok {
		t.Fatal("production admission missing")
	}

	deadline := time.Now().Add(3 * time.Second)

	for len(admission.slots) != 0 {
		if time.Now().After(deadline) {
			t.Fatal("expired request retained capacity")
		}

		time.Sleep(time.Millisecond)
	}

	routeActualHTTP(
		t, service.boundAddress(),
		"GET", "/health",
		200, "ALIVE\n",
	)

	t.Logf(
		"Live SIC deadline: elapsed=%v status=%d capacity_restored=true",
		elapsed,
		response.StatusCode,
	)
}
