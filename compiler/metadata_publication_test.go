package compiler

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestMetadataValuePublicationContract(t *testing.T) {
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

	invalid := newObservationMetadata(
		"INVALID",
		now,
		time.Minute,
		true,
	)

	mixed := combineObservationMetadata(fresh, stale)

	specimens := []struct {
		name         string
		value        *observationMetadata
		control      *observationMetadata
		reachability *observationMetadata
		history      *observationMetadata
		reject       bool
	}{
		{
			name: "independent",
		},
		{
			name:  "fresh value",
			value: fresh,
		},
		{
			name:   "expired value",
			value:  stale,
			reject: true,
		},
		{
			name:    "expired historical observation",
			history: stale,
		},
		{
			name:    "fresh value with historical expiry",
			value:   fresh,
			history: stale,
		},
		{
			name:    "expired active control",
			control: stale,
			reject:  true,
		},
		{
			name:         "expired continuation",
			reachability: stale,
			reject:       true,
		},
		{
			name:    "fresh control",
			control: fresh,
		},
		{
			name:         "fresh continuation",
			reachability: fresh,
		},
		{
			name:   "mixed dependencies",
			value:  mixed,
			reject: true,
		},
		{
			name:    "fresh value with expired control",
			value:   fresh,
			control: stale,
			reject:  true,
		},
		{
			name:   "invalid provenance",
			value:  invalid,
			reject: true,
		},
	}

	for _, specimen := range specimens {
		t.Run(specimen.name, func(t *testing.T) {
			value := valueFromText("SERVICE READY")
			value.observation = specimen.value

			e := &canonicalExecutor{
				observation:             specimen.history,
				controlObservation:      specimen.control,
				reachabilityObservation: specimen.reachability,
			}

			err := e.valueObservationPublicationError(
				value, now,
			)

			if specimen.reject {
				if !errors.Is(err, errObservationStale) {
					t.Fatalf("expected stale rejection: %v", err)
				}
			} else if err != nil {
				t.Fatalf("unexpected rejection: %v", err)
			}

			if value.observation != specimen.value ||
				e.observation != specimen.history ||
				e.controlObservation != specimen.control ||
				e.reachabilityObservation != specimen.reachability {
				t.Fatal("publication validation changed provenance")
			}
		})
	}
}

func TestMetadataValuePublicationHistoricalTripwire(t *testing.T) {
	stale := newObservationMetadata(
		"SIMULATED",
		time.Unix(1000, 0),
		time.Second,
		true,
	)

	for _, kind := range []canonical.InstructionKind{
		canonical.Return,
		canonical.Communication,
		canonical.DiagnosticObservation,
	} {
		var output bytes.Buffer

		e := &canonicalExecutor{
			lifetime:    newExecutionLifetime(context.Background()),
			output:      &output,
			observation: stale,
		}

		frame := newCanonicalFrame(nil)

		value := valueFromText("SERVICE READY")

		if err := e.valueObservationPublicationError(
			value, time.Now(),
		); err != nil {
			t.Fatal("independent candidate incorrectly rejected")
		}

		func() {
			defer func() {
				aborted, ok := recover().(canonicalAbort)

				if !ok || aborted.err == nil ||
					aborted.err.Code != "C1-R020" {
					t.Fatal("historical safeguard bypassed")
				}

				if output.Len() != 0 {
					t.Fatal("rejected publication emitted output")
				}
			}()

			e.instruction(canonical.Instruction{
				Kind: kind,
				Expression: &canonical.Expression{
					Kind:  canonical.TextExpression,
					Value: "SERVICE READY",
				},
			}, frame)
		}()
	}
}

func TestMetadataValuePublicationContinuationBoundary(t *testing.T) {
	stale := newObservationMetadata(
		"SIMULATED",
		time.Unix(1000, 0),
		time.Second,
		true,
	)

	// Isolate the new continuation check from historical
	// rejection so the test proves the new gate is active.
	for _, kind := range []canonical.InstructionKind{
		canonical.Return,
		canonical.Communication,
		canonical.DiagnosticObservation,
	} {
		var output bytes.Buffer

		e := &canonicalExecutor{
			lifetime:                newExecutionLifetime(context.Background()),
			output:                  &output,
			reachabilityObservation: stale,
		}

		frame := newCanonicalFrame(nil)

		func() {
			defer func() {
				aborted, ok := recover().(canonicalAbort)

				if !ok || aborted.err == nil ||
					aborted.err.Code != "C1-R020" {
					t.Fatal("continuation publication check bypassed")
				}

				if output.Len() != 0 {
					t.Fatal("rejected continuation emitted output")
				}
			}()

			e.instruction(canonical.Instruction{
				Kind: kind,
				Expression: &canonical.Expression{
					Kind:  canonical.TextExpression,
					Value: "SERVICE READY",
				},
			}, frame)
		}()
	}
}

func TestMetadataValuePublicationFreshDelivery(t *testing.T) {
	fresh := newObservationMetadata(
		"SIMULATED", time.Now(), time.Hour, true,
	)

	for _, dependency := range []*observationMetadata{
		nil,
		fresh,
	} {
		frame := newCanonicalFrame(nil)

		value := valueFromText("SERVICE READY")
		value.observation = dependency

		storeSigilBinding(
			frame.sigils,
			"status",
			canonicalEntry(value),
			false,
		)

		var output bytes.Buffer

		e := &canonicalExecutor{
			lifetime: newExecutionLifetime(context.Background()),
			output:   &output,
		}

		expression := &canonical.Expression{
			Kind:  canonical.ReferenceExpression,
			Value: "status",
		}

		result := e.instruction(canonical.Instruction{
			Kind:       canonical.Return,
			Expression: expression,
		}, frame)

		if !result.returned ||
			!result.typedValue().identical(value) ||
			result.typedValue().observation != dependency {
			t.Fatal("BESTOW delivery changed value or provenance")
		}

		e.instruction(canonical.Instruction{
			Kind:       canonical.Communication,
			Expression: expression,
		}, frame)

		if output.String() != "SERVICE READY\n" {
			t.Fatalf("SAY delivery changed: %q", output.String())
		}
	}
}
