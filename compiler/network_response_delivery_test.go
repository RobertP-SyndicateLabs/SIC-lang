package compiler

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func deliveryControl(
	env sigilTable,
	name, value string,
) {
	entry := qualifyResponseAssignment(
		name,
		sigilEntry{raw: value},
		false,
	)

	storeSigilBinding(
		env, name, entry, true,
	)
}

func TestAltarResponseDeliveryPreparation(t *testing.T) {
	cases := []struct {
		name     string
		controls map[string]string
		status   int
		body     string
		rejected bool
	}{
		{
			name:   "Ordinary",
			status: 200,
			body:   "BODY\n",
		},
		{
			name: "ExplicitStatus",
			controls: map[string]string{
				"RESPONSE_STATUS": "201",
			},
			status: 201,
			body:   "BODY\n",
		},
		{
			name: "Informational",
			controls: map[string]string{
				"RESPONSE_STATUS": "103",
			},
			status:   500,
			body:     "internal error\n",
			rejected: true,
		},
		{
			name: "NoContent",
			controls: map[string]string{
				"RESPONSE_STATUS": "204",
			},
			status: 204,
			body:   "",
		},
		{
			name: "ResetContent",
			controls: map[string]string{
				"RESPONSE_STATUS": "205",
			},
			status: 205,
			body:   "",
		},
		{
			name: "NotModified",
			controls: map[string]string{
				"RESPONSE_STATUS": "304",
			},
			status: 304,
			body:   "",
		},
		{
			name: "InvalidHeaderName",
			controls: map[string]string{
				"RESPONSE_HEADER_X Bad": "VALUE",
			},
			status:   500,
			body:     "internal error\n",
			rejected: true,
		},
		{
			name: "InvalidHeaderValue",
			controls: map[string]string{
				"RESPONSE_HEADER_X_Probe": "A\nB",
			},
			status:   500,
			body:     "internal error\n",
			rejected: true,
		},
		{
			name: "AmbiguousHeaders",
			controls: map[string]string{
				"RESPONSE_HEADER_X_Probe": "A",
				"RESPONSE_HEADER_X_PROBE": "B",
			},
			status:   500,
			body:     "internal error\n",
			rejected: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := newSigilTable()

			deliveryControl(
				env,
				"RESPONSE_HEADER_X_Control",
				"MANUSCRIPT",
			)

			for name, value := range tc.controls {
				deliveryControl(env, name, value)
			}

			request := httptest.NewRequest(
				"GET", "/", nil,
			)

			recorder := httptest.NewRecorder()

			deliverGovernedAltarResponse(
				recorder, request,
				executionLifetime{},
				"BODY", env,
			)

			if recorder.Code != tc.status ||
				recorder.Body.String() != tc.body {
				t.Fatalf(
					"status=%d body=%q",
					recorder.Code,
					recorder.Body.String(),
				)
			}

			header := recorder.Header().Get(
				"X-Control",
			)

			if tc.rejected && header != "" {
				t.Fatal("rejected response published metadata")
			}

			if !tc.rejected &&
				header != "MANUSCRIPT" {
				t.Fatal("valid response lost metadata")
			}
		})
	}
}

func TestAltarResponseDeliveryTransportOwnership(t *testing.T) {
	env := newSigilTable()

	for _, header := range []string{
		"Content_Length",
		"Transfer_Encoding",
		"Connection",
		"Trailer",
		"Upgrade",
		"Keep_Alive",
		"Proxy_Connection",
		"TE",
		"Content_Type",
	} {
		deliveryControl(
			env,
			"RESPONSE_HEADER_"+header,
			"MANUSCRIPT",
		)
	}

	deliveryControl(
		env,
		"RESPONSE_CONTENT_TYPE",
		"application/json",
	)

	response, err := prepareAltarResponse(
		"{}", env,
	)

	if err != nil {
		t.Fatal(err)
	}

	for name := range response.headers {
		if altarTransportManagedHeader(name) {
			t.Fatalf(
				"transport ownership lost: %s", name,
			)
		}
	}

	if got := response.headers.Get(
		"Content-Type",
	); got != "application/json" {
		t.Fatalf("content type changed: %q", got)
	}
}

type altarDeliveryFailingWriter struct {
	headers     http.Header
	commitments int
	writes      int
}

func (w *altarDeliveryFailingWriter) Header() http.Header {
	return w.headers
}

func (w *altarDeliveryFailingWriter) WriteHeader(
	status int,
) {
	w.commitments++
}

func (w *altarDeliveryFailingWriter) Write(
	body []byte,
) (int, error) {
	w.writes++
	return 0, fmt.Errorf("simulated transport failure")
}

func TestAltarResponseDeliveryCommitment(t *testing.T) {
	env := newSigilTable()

	writer := &altarDeliveryFailingWriter{
		headers: make(http.Header),
	}

	request := httptest.NewRequest(
		"GET", "/", nil,
	)

	deliverGovernedAltarResponse(
		writer, request,
		executionLifetime{},
		"BODY", env,
	)

	if writer.commitments != 1 ||
		writer.writes != 1 {
		t.Fatal("response committed more than once")
	}

	ctx, cancel := context.WithCancel(
		context.Background(),
	)
	cancel()

	writer = &altarDeliveryFailingWriter{
		headers: make(http.Header),
	}

	deliverGovernedAltarResponse(
		writer,
		request.WithContext(ctx),
		executionLifetime{},
		"BODY", env,
	)

	if writer.commitments != 0 ||
		writer.writes != 0 ||
		len(writer.headers) != 0 {
		t.Fatal("cancelled response committed")
	}
}

func TestAltarResponseDeliveryProduction(t *testing.T) {
	routeLegacyIsolation(t)

	err := routeLegacyDeclaration(
		t, "127.0.0.1:0", "",
		`ROUTE GET "/empty" TO WORK NoContent.
         ROUTE GET "/information" TO WORK Information.
         ROUTE GET "/health" TO SEND BACK "ALIVE".`,
		`WORK NoContent WITH SIGIL UNUSED AS TEXT:
             INVISIBLE SIGIL RESPONSE_STATUS BE "204".
             SEND BACK "SUPPRESSED".
         ENDWORK.

         WORK Information WITH SIGIL UNUSED AS TEXT:
             INVISIBLE SIGIL RESPONSE_STATUS BE "103".
             SEND BACK "UNEXPECTED".
         ENDWORK.`,
		newSigilTable(),
	)

	if err != nil {
		t.Fatal(err)
	}

	service := routeLegacyCurrent()

	if service == nil ||
		service.boundAddress() == "" {
		t.Fatal("ALTAR activation missing")
	}

	address := service.boundAddress()

	routeActualHTTP(
		t, address, "GET", "/empty",
		204, "",
	)

	routeActualHTTP(
		t, address, "GET", "/information",
		500, "internal error\n",
	)

	routeActualHTTP(
		t, address, "GET", "/health",
		200, "ALIVE\n",
	)
}
