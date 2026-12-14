package compiler

import (
	"errors"
	"testing"
	"time"
)

func TestObservationMetadataCombination(t *testing.T) {
	now := time.Unix(1000, 0)
	a := newObservationMetadata("MEASURED", now, 5*time.Second, true)
	b := newObservationMetadata("SIMULATED", now.Add(time.Second), 10*time.Second, true)
	m := combineObservationMetadata(a, b)
	if m.origins != metadataMeasured|metadataSimulated || !m.expires.Equal(a.expires) || !m.started.Equal(b.started) {
		t.Fatal("metadata obligations lost")
	}
	if m.freshnessAt(now.Add(2*time.Second)) != nil || !errors.Is(m.freshnessAt(now.Add(6*time.Second)), errObservationStale) {
		t.Fatal("freshness interval changed")
	}
	if combineObservationMetadata(nil, a) != a || combineObservationMetadata(a, a) != a {
		t.Fatal("identity or idempotence changed")
	}
	if *combineObservationMetadata(b, a) != *m {
		t.Fatal("combination order changed obligations")
	}
	if !errors.Is(combineObservationMetadata(a, newObservationMetadata("UNKNOWN", now, time.Second, true)).freshnessAt(now), errObservationStale) {
		t.Fatal("invalid provenance admitted")
	}
}
