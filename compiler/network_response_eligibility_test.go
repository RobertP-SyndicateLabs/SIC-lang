package compiler

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestAltarResponseEligibilityRepresentation(t *testing.T) {
	environment := newSigilTable()

	original := qualifyResponseAssignment(
		"RESPONSE_BODY",
		sigilEntry{raw: "  ORIGINAL  "},
		false,
	)

	storeSigilBinding(
		environment, "RESPONSE_BODY", original, true,
	)

	if !validateAltarResponseControls(environment) {
		t.Fatal("qualified original rejected")
	}

	before := captureSigilBinding(
		environment, "RESPONSE_BODY",
	)

	scope := make(ephemeralScope)

	scope.capture(
		environment, "RESPONSE_BODY",
	)

	replacement := qualifyResponseAssignment(
		"RESPONSE_BODY",
		sigilEntry{raw: "PROTECTED"},
		true,
	)

	storeSigilBinding(
		environment, "RESPONSE_BODY", replacement, true,
	)

	if validateAltarResponseControls(environment) {
		t.Fatal("protected replacement accepted")
	}

	scope.restore(environment)

	after := captureSigilBinding(
		environment, "RESPONSE_BODY",
	)

	if before != after {
		t.Fatal("exact eligibility predecessor not restored")
	}

	if !validateAltarResponseControls(environment) {
		t.Fatal("restored predecessor rejected")
	}

	// Ordinary raw replacement must not inherit
	// authority from a preceding eligible value.
	writeSigilEntry(
		environment, "RESPONSE_BODY", "REPLACED",
	)

	if validateAltarResponseControls(environment) {
		t.Fatal("unqualified replacement inherited eligibility")
	}
}

func TestAltarResponseEligibilityHeaderIdentity(t *testing.T) {
	environment := newSigilTable()

	for _, name := range []string{
		"RESPONSE_HEADER_X_Probe",
		"RESPONSE_HEADER_X_PROBE",
	} {
		storeSigilBinding(
			environment,
			name,
			qualifyResponseAssignment(
				name,
				sigilEntry{raw: "VALUE"},
				false,
			),
			true,
		)
	}

	if validateAltarResponseControls(environment) {
		t.Fatal("ambiguous normalized header identity accepted")
	}

	deleteSigilEntry(
		environment, "RESPONSE_HEADER_X_PROBE",
	)

	if !validateAltarResponseControls(environment) {
		t.Fatal("independent valid header rejected")
	}
}

func TestAltarResponseEligibilityProduction(t *testing.T) {
	routeLegacyIsolation(t)

	err := routeLegacyDeclaration(
		t, "127.0.0.1:0", "",
		`ROUTE POST "/body" TO WORK BodyControl.
         ROUTE GET "/status" TO WORK StatusControl.
         ROUTE GET "/header" TO WORK HeaderControl.
         ROUTE GET "/type" TO WORK TypeControl.
         ROUTE POST "/derived" TO WORK DerivedControl.
         ROUTE POST "/restore" TO WORK RestoreControl.
         ROUTE GET "/public" TO WORK PublicControl.
         ROUTE GET "/empty" TO WORK EmptyControl.
         ROUTE GET "/health" TO SEND BACK "ALIVE".`,
		`WORK BodyControl WITH SIGIL UNUSED AS TEXT:
             INVISIBLE SIGIL RESPONSE_BODY BE REQUEST_BODY.
             SEND BACK "FALLBACK".
         ENDWORK.

         WORK StatusControl WITH SIGIL UNUSED AS TEXT:
             INVISIBLE SIGIL RESPONSE_STATUS BE Q_STATUS.
             SEND BACK "FALLBACK".
         ENDWORK.

         WORK HeaderControl WITH SIGIL UNUSED AS TEXT:
             INVISIBLE SIGIL RESPONSE_HEADER_X_Probe BE Q_VALUE.
             SEND BACK "FALLBACK".
         ENDWORK.

         WORK TypeControl WITH SIGIL UNUSED AS TEXT:
             INVISIBLE SIGIL RESPONSE_CONTENT_TYPE BE Q_TYPE.
             SEND BACK "FALLBACK".
         ENDWORK.

         WORK DerivedControl WITH SIGIL UNUSED AS TEXT:
             LET SIGIL derived BE "prefix_" + REQUEST_BODY.
             LET SIGIL RESPONSE_BODY BE derived.
             SEND BACK "FALLBACK".
         ENDWORK.

         WORK RestoreControl WITH SIGIL UNUSED AS TEXT:
             INVISIBLE SIGIL RESPONSE_BODY BE "ORIGINAL".
             LET EPHEMERAL INVISIBLE SIGIL RESPONSE_BODY BE REQUEST_BODY.
             SEND BACK "FALLBACK".
         ENDWORK.

         WORK PublicControl WITH SIGIL UNUSED AS TEXT:
             LET SIGIL ordinary BE "PUBLIC".
             INVISIBLE SIGIL RESPONSE_BODY BE ordinary.
             INVISIBLE SIGIL RESPONSE_STATUS BE "201".
             INVISIBLE SIGIL RESPONSE_HEADER_X_Probe BE "LOCAL".
             SEND BACK "FALLBACK".
         ENDWORK.

         WORK EmptyControl WITH SIGIL UNUSED AS TEXT:
             INVISIBLE SIGIL RESPONSE_BODY BE "".
             SEND BACK "FALLBACK".
         ENDWORK.`,
		newSigilTable(),
	)

	if err != nil {
		t.Fatal(err)
	}

	service := routeLegacyCurrent()

	if service == nil ||
		service.boundAddress() == "" {
		t.Fatal("service activation missing")
	}

	transport := &http.Transport{
		DisableKeepAlives: true,
	}

	defer transport.CloseIdleConnections()

	client := &http.Client{
		Timeout:   3 * time.Second,
		Transport: transport,
	}

	cases := []struct {
		method string
		path   string
		input  string
		status int
		body   string
		header string
	}{
		{
			"POST", "/body", "PROTECTED",
			500, "internal error\n", "",
		},
		{
			"GET", "/status?status=202", "",
			500, "internal error\n", "",
		},
		{
			"GET", "/header?value=PROTECTED", "",
			500, "internal error\n", "",
		},
		{
			"GET", "/type?type=application/json", "",
			500, "internal error\n", "",
		},
		{
			"POST", "/derived", "PROTECTED",
			500, "internal error\n", "",
		},
		{
			"POST", "/restore", "PROTECTED",
			200, "ORIGINAL\n", "",
		},
		{
			"GET", "/public", "",
			201, "PUBLIC\n", "LOCAL",
		},
		{
			"GET", "/empty", "",
			200, "", "",
		},
		{
			"GET", "/health", "",
			200, "ALIVE\n", "",
		},
	}

	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			request, err := http.NewRequest(
				tc.method,
				"http://"+service.boundAddress()+tc.path,
				strings.NewReader(tc.input),
			)

			if err != nil {
				t.Fatal(err)
			}

			response, err := client.Do(request)

			if err != nil {
				t.Fatal(err)
			}

			defer response.Body.Close()

			body, err := io.ReadAll(response.Body)

			if err != nil {
				t.Fatal(err)
			}

			if response.StatusCode != tc.status ||
				string(body) != tc.body ||
				response.Header.Get("X-Probe") != tc.header {
				t.Fatalf(
					"unexpected response: status=%d body=%q header=%q",
					response.StatusCode,
					body,
					response.Header.Get("X-Probe"),
				)
			}

			if response.Header.Get("Content-Type") !=
				"text/plain; charset=utf-8" {
				t.Fatal("unexpected content type")
			}
		})
	}

	t.Logf(
		"Actual HTTP eligibility probes: %d",
		len(cases),
	)
}
