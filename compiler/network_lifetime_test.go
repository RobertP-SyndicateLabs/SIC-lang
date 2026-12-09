package compiler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestAltarLifetimeIndependentOrigin(t *testing.T) {
	registration, stopRegistration :=
		context.WithCancel(context.Background())

	original := executionLifetimeProgram(
		&Program{},
		newExecutionLifetime(registration),
	)

	stopRegistration()

	requestCtx, stopRequest :=
		context.WithCancel(context.Background())

	defer stopRequest()

	request := httptest.NewRequest(
		"GET", "/", nil,
	).WithContext(requestCtx)

	first, cancelFirst :=
		newAltarExecutionProgram(original, request)

	defer cancelFirst()

	second, cancelSecond :=
		newAltarExecutionProgram(original, request)

	defer cancelSecond()

	if first.lifetime.err() != nil ||
		second.lifetime.err() != nil {
		t.Fatal("registration lifetime contaminated request")
	}

	deadline, ok := first.lifetime.ctx.Deadline()

	if !ok || time.Until(deadline) <= 0 ||
		time.Until(deadline) > altarDefaultExecutionTimeout {
		t.Fatal("invalid request execution deadline")
	}

	cancelFirst()

	if !errors.Is(
		first.lifetime.err(), context.Canceled,
	) {
		t.Fatal("first lifetime not cancelled")
	}

	if second.lifetime.err() != nil {
		t.Fatal("independent request lifetime cancelled")
	}

	stopRequest()

	if !errors.Is(
		second.lifetime.err(), context.Canceled,
	) {
		t.Fatal("client cancellation not inherited")
	}
}

func TestAltarLifetimeClassification(t *testing.T) {
	request := httptest.NewRequest(
		"GET", "/", nil,
	)

	response := httptest.NewRecorder()

	if altarLifetimeTerminated(
		response, request,
		executionLifetime{}, nil,
	) {
		t.Fatal("active request classified as terminated")
	}

	ordinary := errors.New("ordinary failure")

	if altarLifetimeTerminated(
		response, request,
		executionLifetime{}, ordinary,
	) {
		t.Fatal("ordinary failure reclassified")
	}

	if response.Body.Len() != 0 {
		t.Fatal("ordinary classification published response")
	}

	expired, cancel := context.WithDeadline(
		context.Background(),
		time.Now().Add(-time.Second),
	)

	defer cancel()

	response = httptest.NewRecorder()

	if !altarLifetimeTerminated(
		response, request,
		newExecutionLifetime(expired), nil,
	) {
		t.Fatal("expired lifetime accepted")
	}

	if response.Code != http.StatusGatewayTimeout ||
		response.Body.String() !=
			"request deadline exceeded\n" {
		t.Fatalf(
			"deadline response: %d %q",
			response.Code,
			response.Body.String(),
		)
	}

	client, stopClient :=
		context.WithCancel(context.Background())

	stopClient()

	response = httptest.NewRecorder()

	if !altarLifetimeTerminated(
		response,
		request.WithContext(client),
		executionLifetime{}, nil,
	) {
		t.Fatal("disconnected client not classified")
	}

	if response.Body.Len() != 0 {
		t.Fatal("cancelled client received response")
	}
}

func TestAltarLifetimeMappedCancellation(t *testing.T) {
	routeLegacyIsolation(t)

	parent := newSigilTable()

	if err := routeLegacyDeclaration(
		t, "127.0.0.1:0", "",
		`ROUTE GET "/probe" TO WORK OBSERVE.
         ROUTE GET "/inline" TO SEND BACK "ALIVE".`,
		`WORK OBSERVE WITH SIGIL UNUSED AS TEXT:
             SEND BACK "COMPLETE".
         ENDWORK.`,
		parent,
	); err != nil {
		t.Fatal(err)
	}

	service := routeLegacyCurrent()

	if service == nil {
		t.Fatal("ALTAR activation missing")
	}

	ctx, cancel :=
		context.WithCancel(context.Background())

	cancel()

	// Direct dispatch deliberately bypasses admission
	// to test the actual route handlers themselves.
	for _, path := range []string{
		"/probe", "/inline",
	} {
		response := httptest.NewRecorder()

		request := httptest.NewRequest(
			"GET", path, nil,
		).WithContext(ctx)

		service.mux.ServeHTTP(response, request)

		if response.Body.Len() != 0 {
			t.Fatalf(
				"cancelled route %s published %q",
				path, response.Body.String(),
			)
		}
	}

	// Cancellation must not contaminate another
	// request or change route semantics.
	routeActualHTTP(
		t, service.boundAddress(),
		"GET", "/probe",
		200, "COMPLETE\n",
	)

	routeActualHTTP(
		t, service.boundAddress(),
		"GET", "/inline",
		200, "ALIVE\n",
	)
}
