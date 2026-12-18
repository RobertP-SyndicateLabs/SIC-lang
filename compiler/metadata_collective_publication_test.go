package compiler

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestMetadataChoirPublicationContract(t *testing.T) {
	now := time.Unix(2000, 0)

	fresh := newObservationMetadata(
		"MEASURED",
		now.Add(-time.Second),
		time.Minute,
		true,
	)

	stale := newObservationMetadata(
		"SIMULATED",
		now.Add(-time.Minute),
		time.Second,
		true,
	)

	specimens := []struct {
		name         string
		first        *observationMetadata
		second       *observationMetadata
		control      *observationMetadata
		reachability *observationMetadata
		reject       bool
	}{
		{name: "independent captures"},
		{name: "fresh and independent", first: fresh},
		{name: "expired first", first: stale, reject: true},
		{name: "expired second", second: stale, reject: true},
		{
			name:    "expired collective control",
			control: stale,
			reject:  true,
		},
		{
			name:         "expired collective continuation",
			reachability: stale,
			reject:       true,
		},
		{
			name:   "mixed deadlines",
			first:  combineObservationMetadata(fresh, stale),
			second: fresh,
			reject: true,
		},
	}

	for _, specimen := range specimens {
		t.Run(specimen.name, func(t *testing.T) {
			first := valueFromText("FIRST")
			second := valueFromText("SECOND")

			first.observation = specimen.first
			second.observation = specimen.second

			e := &canonicalExecutor{
				controlObservation:      specimen.control,
				reachabilityObservation: specimen.reachability,
			}

			instruction := canonical.Instruction{
				Kind: canonical.ChoirBlock,
				Body: []canonical.Instruction{
					{
						Kind:    canonical.Invocation,
						Capture: "first",
					},
					{
						Kind:    canonical.Invocation,
						Capture: "second",
					},
				},
			}

			outcomes := []canonicalChoirOutcome{
				{
					present: true,
					result:  canonicalEntry(first),
				},
				{
					present: true,
					result:  canonicalEntry(second),
				},
			}

			func() {
				defer func() {
					failure := recover()

					if specimen.reject {
						aborted, ok := failure.(canonicalAbort)

						if !ok || aborted.err == nil ||
							aborted.err.Code != "C1-R020" {
							t.Fatalf(
								"expected collective freshness rejection: %v",
								failure,
							)
						}
					} else if failure != nil {
						t.Fatalf(
							"unexpected collective rejection: %v",
							failure,
						)
					}
				}()

				e.checkChoirPublication(
					instruction,
					outcomes,
					now,
				)
			}()

			if outcomes[0].result.canonical.observation != specimen.first ||
				outcomes[1].result.canonical.observation != specimen.second {
				t.Fatal("collective validation modified capture provenance")
			}
		})
	}
}

func TestMetadataChoirPublicationAtomicContinuation(t *testing.T) {
	stale := newObservationMetadata(
		"SIMULATED",
		time.Unix(1000, 0),
		time.Second,
		true,
	)

	frame := newCanonicalFrame(nil)

	work := &canonical.Undertaking{
		Name:       "Status",
		ReturnType: "TEXT",
		Body: []canonical.Instruction{{
			Kind: canonical.Return,
			Expression: &canonical.Expression{
				Kind:  canonical.TextExpression,
				Value: "SERVICE READY",
			},
		}},
	}

	e := &canonicalExecutor{
		lifetime:                newExecutionLifetime(context.Background()),
		output:                  io.Discard,
		reachabilityObservation: stale,
		works: map[string]*canonical.Undertaking{
			"Status": work,
		},
	}

	defer func() {
		aborted, ok := recover().(canonicalAbort)

		if !ok || aborted.err == nil ||
			aborted.err.Code != "C1-R020" {
			t.Fatal("expired undertaking was not rejected")
		}

		for _, name := range []string{"first", "second"} {
			if _, _, exists := frame.resolve(name); exists {
				t.Fatalf("partial capture committed: %s", name)
			}
		}
	}()

	e.instruction(canonical.Instruction{
		Kind: canonical.ChoirBlock,
		Body: []canonical.Instruction{
			{
				Kind:    canonical.Invocation,
				Name:    "Status",
				Capture: "first",
			},
			{
				Kind:    canonical.Invocation,
				Name:    "Status",
				Capture: "second",
			},
		},
	}, frame)
}

func TestMetadataAltarAssociatedAnswer(t *testing.T) {
	fresh := newObservationMetadata(
		"MEASURED", time.Now(), time.Hour, true,
	)

	value := valueFromText("SERVICE READY")
	value.observation = fresh

	environment := newSigilTable()

	storeSigilBinding(
		environment,
		"status",
		canonicalEntry(value),
		false,
	)

	e := &canonicalExecutor{
		lifetime: newExecutionLifetime(context.Background()),
		output:   io.Discard,
	}

	route := canonical.AltarRoute{
		Answer: &canonical.Expression{
			Kind:  canonical.ReferenceExpression,
			Value: "status",
		},
	}

	body, dependency, err := canonicalRouteComputationAssociated(
		e,
		route,
		environment,
	)

	if err != nil || body != "SERVICE READY" ||
		dependency != fresh {
		t.Fatalf("ANSWER lost associated metadata: %v", err)
	}
}

func TestMetadataAltarAssociatedWork(t *testing.T) {
	fresh := newObservationMetadata(
		"SIMULATED", time.Now(), time.Hour, true,
	)

	work := &canonical.Undertaking{
		Name:       "Status",
		ReturnType: "TEXT",
		Body: []canonical.Instruction{{
			Kind: canonical.Return,
			Expression: &canonical.Expression{
				Kind:  canonical.TextExpression,
				Value: "SERVICE READY",
			},
		}},
	}

	e := &canonicalExecutor{
		lifetime:                newExecutionLifetime(context.Background()),
		output:                  io.Discard,
		reachabilityObservation: fresh,
		works: map[string]*canonical.Undertaking{
			"Status": work,
		},
	}

	body, dependency, err := canonicalRouteComputationAssociated(
		e,
		canonical.AltarRoute{Work: "Status"},
		newSigilTable(),
	)

	if err != nil || body != "SERVICE READY" ||
		dependency != fresh {
		t.Fatalf("routed WORK lost continuation metadata: %v", err)
	}
}

func TestMetadataAltarAssociatedFailure(t *testing.T) {
	dependency := newObservationMetadata(
		"SIMULATED", time.Now(), time.Hour, true,
	)

	work := &canonical.Undertaking{
		Name:       "Status",
		ReturnType: "TEXT",
		Body: []canonical.Instruction{{
			Kind: canonical.Failure,
			Expression: &canonical.Expression{
				Kind:  canonical.TextExpression,
				Value: "RECOVER",
			},
		}},
	}

	e := &canonicalExecutor{
		lifetime:           newExecutionLifetime(context.Background()),
		output:             io.Discard,
		controlObservation: dependency,
		works: map[string]*canonical.Undertaking{
			"Status": work,
		},
	}

	body, actual, err := canonicalRouteComputationAssociated(
		e,
		canonical.AltarRoute{Work: "Status"},
		newSigilTable(),
	)

	failure, ok := err.(*CanonicalRuntimeError)

	if !ok || failure.Code != "C1-R008" ||
		body != "" || actual != dependency {
		t.Fatal("route failure lost consequence provenance")
	}
}

func TestMetadataAltarAssociatedHTTPDelivery(t *testing.T) {
	now := time.Now()

	fresh := newObservationMetadata(
		"MEASURED",
		now.Add(-time.Second),
		time.Hour,
		true,
	)

	stale := newObservationMetadata(
		"SIMULATED",
		now.Add(-time.Hour),
		time.Second,
		true,
	)

	for _, specimen := range []struct {
		name       string
		dependency *observationMetadata
		status     int
	}{
		{
			name:   "independent",
			status: http.StatusOK,
		},
		{
			name:       "fresh",
			dependency: fresh,
			status:     http.StatusOK,
		},
		{
			name:       "expired",
			dependency: stale,
			status:     http.StatusInternalServerError,
		},
		{
			name:       "mixed",
			dependency: combineObservationMetadata(fresh, stale),
			status:     http.StatusInternalServerError,
		},
	} {
		t.Run(specimen.name, func(t *testing.T) {
			value := valueFromText("SERVICE READY")
			value.observation = specimen.dependency

			environment := newSigilTable()

			storeSigilBinding(
				environment,
				"status",
				canonicalEntry(value),
				false,
			)

			handler := newCanonicalRouteHandler(
				"metadata-publication-test",
				nil,
				canonical.AltarRoute{
					Answer: &canonical.Expression{
						Kind:  canonical.ReferenceExpression,
						Value: "status",
					},
				},
				environment,
			)

			recorder := httptest.NewRecorder()

			request := httptest.NewRequest(
				http.MethodGet,
				"/status",
				nil,
			)

			handler.ServeHTTP(recorder, request)

			if recorder.Code != specimen.status {
				t.Fatalf(
					"expected HTTP %d, received %d: %s",
					specimen.status,
					recorder.Code,
					recorder.Body.String(),
				)
			}

			if specimen.status == http.StatusOK {
				if recorder.Body.String() != "SERVICE READY\n" {
					t.Fatal("successful response body changed")
				}
			} else if strings.Contains(recorder.Body.String(), "SERVICE READY") {
				t.Fatal("rejected response published its value")
			}
		})
	}
}
