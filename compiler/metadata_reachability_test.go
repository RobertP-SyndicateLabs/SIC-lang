package compiler

import (
	"context"
	"io"
	"testing"
	"time"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestMetadataReachabilityConvergedDecision(t *testing.T) {
	for _, selected := range []bool{false, true} {
		frame := newCanonicalFrame(nil)
		decision := valueFromBoolean(selected)
		decision.observation = newObservationMetadata("SIMULATED", time.Unix(1000, 0), time.Second, true)
		storeSigilBinding(frame.sigils, "decision", canonicalEntry(decision), false)
		e := &canonicalExecutor{}
		e.instruction(canonical.Instruction{
			Kind: canonical.Conditional,
			Branches: []canonical.Branch{{
				Condition: &canonical.Expression{Kind: canonical.ReferenceExpression, Value: "decision"},
			}},
		}, frame)
		value := e.evaluateOutcome(&canonical.Expression{Kind: canonical.TextExpression, Value: "SERVICE READY"}, frame).value
		if value.observation != nil || e.controlObservation != nil {
			t.Fatal("reachability accounting contaminated value or active control")
		}
		if e.reachabilityObservation != decision.observation || e.observation != decision.observation {
			t.Fatal("convergence discarded historical or reachability obligations")
		}
	}
}

func TestMetadataReachabilityWorkAndChoir(t *testing.T) {
	frame := newCanonicalFrame(nil)
	decision := valueFromBoolean(true)
	decision.observation = newObservationMetadata("SIMULATED", time.Now(), time.Hour, true)
	storeSigilBinding(frame.sigils, "decision", canonicalEntry(decision), false)
	e := &canonicalExecutor{
		lifetime: newExecutionLifetime(context.Background()), output: io.Discard,
		works: map[string]*canonical.Undertaking{"Assess": metadataLocalReturnWork()},
	}
	e.instruction(canonical.Instruction{
		Kind: canonical.ChoirBlock,
		Body: []canonical.Instruction{{
			Kind: canonical.Invocation, Name: "Assess", Capture: "verdict",
			Arguments: []*canonical.Expression{{Kind: canonical.ReferenceExpression, Value: "decision"}},
		}},
	}, frame)
	if e.controlObservation != nil || e.reachabilityObservation != decision.observation {
		t.Fatal("collective completion lost reachability or retained local control")
	}
	entry, ok := captureSigilEntry(frame.sigils, "verdict")
	if !ok || entry.canonical == nil || entry.canonical.observation != decision.observation {
		t.Fatal("collective capture lost value provenance")
	}
}
