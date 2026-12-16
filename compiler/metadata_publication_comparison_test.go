package compiler

import (
	"errors"
	"testing"
	"time"
)

func TestMetadataPublicationComparisonMatrix(t *testing.T) {
	now := time.Unix(2000, 0)

	fresh := newObservationMetadata(
		"MEASURED",
		now.Add(-time.Second),
		time.Minute,
		true,
	)

	stale := newObservationMetadata(
		"SIMULATED",
		now.Add(-time.Hour),
		time.Second,
		true,
	)

	invalid := newObservationMetadata(
		"INVALID",
		now,
		time.Minute,
		true,
	)

	specimens := []struct {
		name         string
		history      *observationMetadata
		value        *observationMetadata
		control      *observationMetadata
		reachability *observationMetadata
		agreement    observationPublicationAgreement
	}{
		{
			name:      "independent",
			agreement: observationPublicationBothPermit,
		},
		{
			name:      "fresh history and value",
			history:   fresh,
			value:     fresh,
			agreement: observationPublicationBothPermit,
		},
		{
			name:      "expired dependent value",
			history:   stale,
			value:     stale,
			agreement: observationPublicationBothReject,
		},
		{
			name:      "unrelated expired history",
			history:   stale,
			agreement: observationPublicationHistoricalOnlyReject,
		},
		{
			name:      "fresh value with expired history",
			history:   stale,
			value:     fresh,
			agreement: observationPublicationHistoricalOnlyReject,
		},
		{
			name:      "expired inherited value",
			value:     stale,
			agreement: observationPublicationCandidateOnlyReject,
		},
		{
			name:      "expired active control",
			control:   stale,
			agreement: observationPublicationCandidateOnlyReject,
		},
		{
			name:         "expired continuation",
			reachability: stale,
			agreement:    observationPublicationCandidateOnlyReject,
		},
		{
			name:      "expired control with expired history",
			history:   stale,
			control:   stale,
			agreement: observationPublicationBothReject,
		},
		{
			name:      "mixed deadlines",
			history:   fresh,
			value:     combineObservationMetadata(fresh, stale),
			agreement: observationPublicationCandidateOnlyReject,
		},
		{
			name:      "invalid value provenance",
			value:     invalid,
			agreement: observationPublicationCandidateOnlyReject,
		},
		{
			name:         "fresh continuation",
			value:        fresh,
			reachability: fresh,
			agreement:    observationPublicationBothPermit,
		},
	}

	for _, specimen := range specimens {
		t.Run(specimen.name, func(t *testing.T) {
			e := &canonicalExecutor{
				observation:             specimen.history,
				controlObservation:      specimen.control,
				reachabilityObservation: specimen.reachability,
			}

			value := valueFromText("SERVICE READY")
			value.observation = specimen.value

			comparison := e.compareObservationPublication(
				value,
				now,
			)

			if comparison.agreement() != specimen.agreement {
				t.Fatalf(
					"unexpected agreement: %d",
					comparison.agreement(),
				)
			}

			if specimen.agreement == observationPublicationBothPermit {
				if comparison.enforcedError() != nil {
					t.Fatal("jointly permitted publication rejected")
				}
			} else if !errors.Is(
				comparison.enforcedError(),
				errObservationStale,
			) {
				t.Fatal("comparison weakened publication safeguards")
			}

			if e.observation != specimen.history ||
				e.controlObservation != specimen.control ||
				e.reachabilityObservation != specimen.reachability ||
				value.observation != specimen.value {
				t.Fatal("comparison modified associated metadata")
			}
		})
	}
}

func TestMetadataPublicationComparisonErrorPrecedence(t *testing.T) {
	historical := errors.New("historical rejection")
	candidate := errors.New("candidate rejection")

	specimens := []struct {
		historical error
		candidate  error
		want       error
	}{
		{nil, nil, nil},
		{historical, nil, historical},
		{nil, candidate, candidate},
		{historical, candidate, historical},
	}

	for _, specimen := range specimens {
		comparison := observationPublicationComparison{
			historical: specimen.historical,
			candidate:  specimen.candidate,
		}

		if comparison.enforcedError() != specimen.want {
			t.Fatal("publication error precedence changed")
		}
	}
}

func TestMetadataPublicationComparisonDeadlineBoundary(t *testing.T) {
	started := time.Unix(2000, 0)

	dependency := newObservationMetadata(
		"MEASURED",
		started,
		time.Second,
		true,
	)

	e := &canonicalExecutor{
		observation: dependency,
	}

	value := valueFromText("SERVICE READY")
	value.observation = dependency

	before := started.Add(time.Second - time.Nanosecond)
	deadline := started.Add(time.Second)
	after := deadline.Add(time.Nanosecond)

	for _, now := range []time.Time{before, deadline} {
		comparison := e.compareObservationPublication(
			value,
			now,
		)

		if comparison.agreement() != observationPublicationBothPermit {
			t.Fatal("existing deadline semantics changed")
		}
	}

	comparison := e.compareObservationPublication(
		value,
		after,
	)

	if comparison.agreement() != observationPublicationBothReject {
		t.Fatal("expired deadline permitted publication")
	}
}

func TestMetadataPublicationComparisonNoRenewal(t *testing.T) {
	now := time.Unix(2000, 0)

	old := newObservationMetadata(
		"MEASURED",
		now.Add(-time.Minute),
		time.Second,
		true,
	)

	fresh := newObservationMetadata(
		"MEASURED",
		now.Add(-time.Second),
		time.Minute,
		true,
	)

	mixed := combineObservationMetadata(old, fresh)

	e := &canonicalExecutor{
		observation: fresh,
	}

	value := valueFromText("SERVICE READY")
	value.observation = mixed

	comparison := e.compareObservationPublication(
		value,
		now,
	)

	if comparison.agreement() != observationPublicationCandidateOnlyReject {
		t.Fatal("new history renewed an expired value")
	}

	if !mixed.expires.Equal(old.expires) {
		t.Fatal("original acquisition deadline changed")
	}

	if comparison.enforcedError() == nil {
		t.Fatal("expired mixed dependency permitted publication")
	}
}
