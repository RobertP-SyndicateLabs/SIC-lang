package compiler

import (
	"testing"
	"time"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestMetadataControlConvergence(t *testing.T) {
	for _, selected := range []bool{false, true} {
		for _, earlyExit := range []bool{false, true} {
			if selected && earlyExit {
				continue
			}
			frame := newCanonicalFrame(nil)
			condition := valueFromBoolean(selected)
			condition.observation = newObservationMetadata("SIMULATED", time.Unix(1000, 0), time.Second, true)
			storeSigilBinding(frame.sigils, "decision", canonicalEntry(condition), false)
			storeSigilBinding(frame.sigils, "verdict", canonicalEntry(valueFromText("WITHIN POLICY")), false)
			body := []canonical.Instruction{{
				Kind: canonical.Mutation, Name: "verdict",
				Expression: &canonical.Expression{Kind: canonical.TextExpression, Value: "BEYOND POLICY"},
			}}
			if earlyExit {
				body = append(body, canonical.Instruction{Kind: canonical.Return,
					Expression: &canonical.Expression{Kind: canonical.TextExpression, Value: "EXIT"}})
			}
			e := &canonicalExecutor{}
			e.instruction(canonical.Instruction{
				Kind: canonical.Conditional,
				Branches: []canonical.Branch{{
					Condition: &canonical.Expression{Kind: canonical.ReferenceExpression, Value: "decision"},
					Body:      body,
				}},
			}, frame)
			entry, ok := captureSigilEntry(frame.sigils, "verdict")
			if !ok || entry.canonical == nil || entry.canonical.observation != condition.observation {
				t.Fatal("destination dependency lost")
			}
			outcome := e.evaluateOutcome(&canonical.Expression{Kind: canonical.TextExpression, Value: "SERVICE READY"}, frame)
			if earlyExit {
				if outcome.value.observation != condition.observation {
					t.Fatal("early-exit continuation dependency lost")
				}
			} else if outcome.value.observation != nil {
				t.Fatal("normally converged control retained")
			}
			if e.observation != condition.observation {
				t.Fatal("publication history changed")
			}
		}
	}
}

func TestMetadataControlConvergenceZeroIteration(t *testing.T) {
	frame := newCanonicalFrame(nil)
	condition := valueFromBoolean(false)
	condition.observation = newObservationMetadata("SIMULATED", time.Unix(1000, 0), time.Second, true)
	storeSigilBinding(frame.sigils, "decision", canonicalEntry(condition), false)
	storeSigilBinding(frame.sigils, "verdict", canonicalEntry(valueFromText("WITHIN POLICY")), false)
	e := &canonicalExecutor{}
	e.instruction(canonical.Instruction{
		Kind:       canonical.Iteration,
		Expression: &canonical.Expression{Kind: canonical.ReferenceExpression, Value: "decision"},
		Body: []canonical.Instruction{{
			Kind: canonical.Mutation, Name: "verdict",
			Expression: &canonical.Expression{Kind: canonical.TextExpression, Value: "BEYOND POLICY"},
		}},
	}, frame)
	entry, ok := captureSigilEntry(frame.sigils, "verdict")
	if !ok || entry.canonical == nil || entry.canonical.observation != condition.observation {
		t.Fatal("zero-iteration destination dependency lost")
	}
	if e.controlObservation != nil || e.observation != condition.observation {
		t.Fatal("zero-iteration convergence changed publication history")
	}
}
