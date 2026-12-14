package compiler

import (
	"testing"
	"time"
)

func TestAssociatedMetadataReturnAndCapture(t *testing.T) {
	value := valueFromInt64(42)
	value.observation = newObservationMetadata("SIMULATED", time.Unix(1000, 0), time.Second, true)
	result := typedExecutionReturn(value)
	if result.typedValue().observation != value.observation || result.retainedEntry().canonical.observation != value.observation {
		t.Fatal("typed return lost observation dependency")
	}
	frame := newCanonicalFrame(nil)
	publishCanonicalBinding(frame, "capture", expressionOutcome{value: result.typedValue()}, false)
	entry, ok := captureSigilEntry(frame.sigils, "capture")
	if !ok || entry.canonical.observation != value.observation {
		t.Fatal("capture lost observation dependency")
	}
}
