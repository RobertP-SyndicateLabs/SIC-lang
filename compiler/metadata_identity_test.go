package compiler

import (
	"testing"
	"time"
)

func TestAssociatedMetadataDoesNotChangeValueIdentity(t *testing.T) {
	public := valueFromInt64(42)
	observed := public
	observed.observation = newObservationMetadata("SIMULATED", time.Unix(1000, 0), time.Second, true)
	if !public.identical(observed) {
		t.Fatal("associated metadata changed numerical identity")
	}
	if a, _ := public.render(); a != "42" {
		t.Fatal("rendering changed")
	}
	if b, _ := observed.render(); b != "42" {
		t.Fatal("metadata leaked into rendering")
	}
}
