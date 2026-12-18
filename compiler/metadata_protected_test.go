package compiler

import (
	"testing"
	"time"
)

func TestAssociatedMetadataProtectedProofBoundary(t *testing.T) {
	for _, n := range []int64{0, 120} {
		frame, instruction := protectedEffectFixture(n)
		value := valueFromInt64(n)
		value.observation = newObservationMetadata("SIMULATED", time.Unix(1000, 0), time.Second, true)
		storeSigilBinding(frame.sigils, "reserve", canonicalEntry(value), true)
		before := captureSigilBinding(frame.sigils, "assessment")
		if _, ok := canonicalPlanProtectedConditional(instruction, frame); ok {
			t.Fatal("observation-dependent condition admitted to fixed-cost proof")
		}
		if captureSigilBinding(frame.sigils, "assessment") != before {
			t.Fatal("rejected proof changed destination")
		}
	}
}
