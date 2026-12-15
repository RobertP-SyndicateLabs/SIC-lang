package compiler

import (
	"testing"
	"time"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestMetadataOmenPresenceProvenance(t *testing.T) {
	outer := newCanonicalFrame(nil)
	first := newObservationMetadata("MEASURED", time.Unix(1000, 0), time.Second, true)
	second := newObservationMetadata("SIMULATED", time.Unix(1001, 0), time.Second, true)
	outer.activeOmen = &CanonicalOmen{Name: "OUTER", observation: first}
	inner := newCanonicalFrame(outer)
	inner.activeOmen = &CanonicalOmen{Name: "INNER", observation: second}
	for _, specimen := range []struct {
		name       string
		frame      *canonicalFrame
		present    bool
		dependency *observationMetadata
	}{
		{"INNER", inner, true, second},
		{"OUTER", inner, true, combineObservationMetadata(first, second)},
		{"ABSENT", inner, false, combineObservationMetadata(first, second)},
		{"ABSENT", newCanonicalFrame(nil), false, nil},
	} {
		e := &canonicalExecutor{}
		value := e.evaluateOutcome(&canonical.Expression{Kind: canonical.OmenPresenceExpression, Value: specimen.name}, specimen.frame).value
		if !value.identical(valueFromBoolean(specimen.present)) {
			t.Fatalf("presence identity changed: %s", specimen.name)
		}
		if specimen.dependency == nil {
			if value.observation != nil {
				t.Fatal("empty recovery acquired provenance")
			}
		} else if value.observation == nil || *value.observation != *specimen.dependency {
			t.Fatalf("presence provenance lost: %s", specimen.name)
		}
	}
}

func TestMetadataOmenNestedRecovery(t *testing.T) {
	frame := newCanonicalFrame(nil)
	dependency := newObservationMetadata("SIMULATED", time.Unix(1000, 0), time.Second, true)
	name := valueFromText("INNER")
	name.observation = dependency
	storeSigilBinding(frame.sigils, "cause", canonicalEntry(name), false)
	storeSigilBinding(frame.sigils, "status", canonicalEntry(valueFromBoolean(false)), false)
	e := &canonicalExecutor{}
	e.instruction(canonical.Instruction{
		Kind: canonical.OmenBlock, Name: "OUTER",
		Body: []canonical.Instruction{{
			Kind: canonical.OmenBlock, Name: "INNER",
			Body: []canonical.Instruction{{
				Kind:       canonical.Failure,
				Expression: &canonical.Expression{Kind: canonical.ReferenceExpression, Value: "cause"},
			}},
			Recovery: []canonical.Instruction{{
				Kind:       canonical.Failure,
				Expression: &canonical.Expression{Kind: canonical.TextExpression, Value: "OUTER"},
			}},
		}},
		Recovery: []canonical.Instruction{{
			Kind: canonical.Mutation, Name: "status",
			Expression: &canonical.Expression{Kind: canonical.OmenPresenceExpression, Value: "OUTER"},
		}},
	}, frame)
	entry, ok := captureSigilEntry(frame.sigils, "status")
	if !ok || entry.canonical == nil || !entry.canonical.identical(valueFromBoolean(true)) {
		t.Fatal("nested recovery result changed")
	}
	if entry.canonical.observation != dependency || e.controlObservation != dependency || e.observation != dependency {
		t.Fatal("nested recovery lost consequence provenance")
	}
	if frame.activeOmen != nil {
		t.Fatal("lexical consequence escaped recovery")
	}
}
