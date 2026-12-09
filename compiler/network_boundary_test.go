package compiler

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestNetworkBoundaryRequestRepresentation(
	t *testing.T,
) {
	parent := newSigilTable()

	number, err := parseInteger(
		"92233720368547758081234567890",
	)

	if err != nil {
		t.Fatal(err)
	}

	value := valueFromInteger(number)

	assignSigilRepresentation(
		parent,
		"retained",
		canonicalEntry(value),
		false,
	)

	setSigilInvisible(
		parent,
		"secret",
		"protected_parent",
	)

	request := httptest.NewRequest(
		http.MethodPost,
		"/probe?name=example",
		strings.NewReader("request_body"),
	)

	child := newAltarRequestEnvironment(
		parent,
		request,
	)

	original, exists := captureSigilEntry(
		parent,
		"retained",
	)

	copied, copiedExists := captureSigilEntry(
		child,
		"retained",
	)

	if !exists || !copiedExists ||
		original.canonical == nil ||
		original.canonical != copied.canonical {
		t.Fatal("retained representation reconstructed")
	}

	if _, exists := captureSigilEntry(
		child, "secret",
	); exists {
		t.Fatal("protected parent binding inherited")
	}

	expected := map[string]string{
		"REQUEST_METHOD": "POST",
		"REQUEST_PATH":   "/probe",
		"REQUEST_QUERY":  "name=example",
		"REQUEST_BODY":   "request_body",
		"Q_NAME":         "example",
	}

	for name, want := range expected {
		got, exists := lookupSigilEntry(child, name)

		if !exists || got != want {
			t.Errorf(
				"%s: got %q, want %q",
				name, got, want,
			)
		}

		if !isInvisibleSigil(child, name) {
			t.Errorf(
				"request binding is visible: %s",
				name,
			)
		}

		if _, exists := captureSigilEntry(
			parent, name,
		); exists {
			t.Errorf(
				"request binding escaped: %s",
				name,
			)
		}
	}

	deleteSigilEntry(child, "retained")

	retained, exists := captureSigilEntry(
		parent,
		"retained",
	)

	if !exists ||
		retained.canonical != original.canonical {
		t.Fatal("child mutation escaped request boundary")
	}

	if !isInvisibleSigil(parent, "secret") {
		t.Fatal("parent visibility corrupted")
	}
}

func TestNetworkBoundaryRequestLimits(t *testing.T) {
	request := httptest.NewRequest(
		http.MethodPost,
		"/probe",
		strings.NewReader(
			strings.Repeat(
				"x",
				sicMaxRequestBodyBytes+1,
			),
		),
	)

	child := newAltarRequestEnvironment(
		newSigilTable(),
		request,
	)

	body, exists := lookupSigilEntry(
		child,
		"REQUEST_BODY",
	)

	if !exists ||
		len(body) != sicMaxSigilValLen {
		t.Fatalf(
			"stored body bound: %d",
			len(body),
		)
	}

	if !isInvisibleSigil(
		child, "REQUEST_BODY",
	) {
		t.Fatal("request body lost protection")
	}
}

func TestNetworkBoundaryResponseDelivery(
	t *testing.T,
) {
	cases := []struct {
		name string
		body string
		want string
	}{
		{"nonempty", "ALIVE", "ALIVE\n"},
		{"empty", "", ""},
		{"literal_newline", "A\nB", "A\nB\n"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sigils := newSigilTable()

			recorder := httptest.NewRecorder()

			writeAltarResponse(
				recorder,
				tc.body,
				sigils,
			)

			if recorder.Code != http.StatusOK ||
				recorder.Body.String() != tc.want {
				t.Fatalf(
					"response: %d %q",
					recorder.Code,
					recorder.Body.String(),
				)
			}

			if got := recorder.Header().Get(
				"Content-Type",
			); got != "text/plain; charset=utf-8" {
				t.Fatalf("content type: %q", got)
			}
		})
	}
}

func TestNetworkBoundaryResponseControls(
	t *testing.T,
) {
	sigils := newSigilTable()

	setSigilInvisible(
		sigils,
		"RESPONSE_STATUS",
		"201",
	)

	setSigilInvisible(
		sigils,
		"RESPONSE_CONTENT_TYPE",
		"application/json",
	)

	setSigilInvisible(
		sigils,
		"RESPONSE_HEADER_X_Probe",
		"qualified",
	)

	setSigilInvisible(
		sigils,
		"RESPONSE_BODY",
		`{"state":"stable"}`,
	)

	evaluated := false

	body := pickResponseBodyDeferred(
		func() string {
			evaluated = true
			return "unexpected"
		},
		sigils,
	)

	if evaluated {
		t.Fatal("body override evaluated fallback")
	}

	recorder := httptest.NewRecorder()

	writeAltarResponse(
		recorder,
		body,
		sigils,
	)

	if recorder.Code != 201 {
		t.Fatalf("status: %d", recorder.Code)
	}

	if recorder.Body.String() !=
		"{\"state\":\"stable\"}\n" {
		t.Fatalf(
			"body: %q",
			recorder.Body.String(),
		)
	}

	if recorder.Header().Get("Content-Type") !=
		"application/json" {
		t.Fatal("content type not preserved")
	}

	if recorder.Header().Get("X-Probe") !=
		"qualified" {
		t.Fatal("response header not preserved")
	}
}

func TestNetworkBoundaryConcurrentIsolation(
	t *testing.T,
) {
	parent := newSigilTable()

	writeSigilEntry(
		parent,
		"shared",
		"original",
	)

	const count = 256

	results := make([]error, count)

	var wg sync.WaitGroup

	wg.Add(count)

	for index := 0; index < count; index++ {
		go func(index int) {
			defer wg.Done()

			value := fmt.Sprintf("request_%d", index)

			request := httptest.NewRequest(
				http.MethodPost,
				"/probe",
				strings.NewReader(value),
			)

			child := newAltarRequestEnvironment(
				parent,
				request,
			)

			body, exists := lookupSigilEntry(
				child,
				"REQUEST_BODY",
			)

			if !exists || body != value {
				results[index] = fmt.Errorf(
					"request isolation failed",
				)
				return
			}

			writeSigilEntry(
				child,
				"shared",
				value,
			)

			recorder := httptest.NewRecorder()

			writeAltarResponse(
				recorder,
				"ALIVE",
				child,
			)

			if recorder.Code != http.StatusOK ||
				recorder.Body.String() != "ALIVE\n" {
				results[index] = fmt.Errorf(
					"response corrupted",
				)
			}
		}(index)
	}

	wg.Wait()

	for index, err := range results {
		if err != nil {
			t.Errorf("request %d: %v", index, err)
		}
	}

	shared, exists := lookupSigilEntry(
		parent,
		"shared",
	)

	if !exists || shared != "original" {
		t.Fatal("request mutated parent")
	}

	if len(fixtureBacking(parent)) != 1 {
		t.Fatal("request-local state escaped")
	}

	t.Logf(
		"Independent request environments: %d",
		count,
	)
}
