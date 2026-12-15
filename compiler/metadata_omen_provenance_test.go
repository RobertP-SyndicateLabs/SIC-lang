package compiler

import (
	"testing"
	"time"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestMetadataOmenDirectProvenance(t *testing.T) {
	for _, dependent := range []bool{false, true} {
		frame := newCanonicalFrame(nil)
		history := newObservationMetadata("SIMULATED", time.Unix(1000, 0), time.Second, true)
		name := valueFromText("RECOVER")
		name.observation = history
		storeSigilBinding(frame.sigils, "cause", canonicalEntry(name), false)
		storeSigilBinding(frame.sigils, "status", canonicalEntry(valueFromText("PENDING")), false)
		e := &canonicalExecutor{observation: history}
		expression := &canonical.Expression{Kind: canonical.TextExpression, Value: "RECOVER"}
		if dependent {
			expression = &canonical.Expression{Kind: canonical.ReferenceExpression, Value: "cause"}
		}
		e.instruction(canonical.Instruction{
			Kind: canonical.OmenBlock, Name: "RECOVER",
			Body: []canonical.Instruction{{Kind: canonical.Failure, Expression: expression}},
			Recovery: []canonical.Instruction{{
				Kind: canonical.Mutation, Name: "status",
				Expression: &canonical.Expression{Kind: canonical.TextExpression, Value: "SERVICE READY"},
			}},
		}, frame)
		entry, ok := captureSigilEntry(frame.sigils, "status")
		if !ok || entry.canonical == nil || !entry.canonical.identical(valueFromText("SERVICE READY")) {
			t.Fatal("recovery did not execute")
		}
		var want *observationMetadata
		if dependent {
			want = history
		}
		if entry.canonical.observation != want || e.controlObservation != want {
			t.Fatal("recovery provenance differs from explicit cause")
		}
		if e.observation != history {
			t.Fatal("historical publication safeguard changed")
		}
	}
}
