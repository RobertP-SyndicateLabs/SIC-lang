package compiler

import (
	"context"
	"io"
	"testing"
	"time"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func metadataLocalReturnWork() *canonical.Undertaking {
	return &canonical.Undertaking{
		Name: "Assess", ReturnType: "TEXT",
		Parameters: []canonical.Parameter{{Name: "decision", Type: "BOOLEAN"}},
		Body: []canonical.Instruction{
			{
				Kind: canonical.Conditional,
				Branches: []canonical.Branch{{
					Condition: &canonical.Expression{Kind: canonical.ReferenceExpression, Value: "decision"},
					Body: []canonical.Instruction{{
						Kind:       canonical.Return,
						Expression: &canonical.Expression{Kind: canonical.TextExpression, Value: "BEYOND POLICY"},
					}},
				}},
			},
			{
				Kind:       canonical.Return,
				Expression: &canonical.Expression{Kind: canonical.TextExpression, Value: "WITHIN POLICY"},
			},
		},
	}
}

func TestMetadataControlWorkBoundary(t *testing.T) {
	for _, selected := range []bool{false, true} {
		for _, enclosing := range []*observationMetadata{
			nil, newObservationMetadata("MEASURED", time.Time{}, 0, false),
		} {
			condition := valueFromBoolean(selected)
			condition.observation = newObservationMetadata("SIMULATED", time.Now(), time.Hour, true)
			e := &canonicalExecutor{
				lifetime: newExecutionLifetime(context.Background()),
				output:   io.Discard, controlObservation: enclosing, observation: enclosing,
			}
			result := e.invoke(metadataLocalReturnWork(), []canonicalArgument{{value: condition}}, canonical.Span{})
			want := combineObservationMetadata(enclosing, condition.observation)
			if !result.returned || result.typedValue().observation == nil ||
				*result.typedValue().observation != *want {
				t.Fatal("WORK result lost control dependencies")
			}
			if e.controlObservation != enclosing {
				t.Fatal("WORK convergence changed enclosing control")
			}
			if e.observation == nil || *e.observation != *want {
				t.Fatal("WORK convergence lost publication history")
			}
		}
	}
}

func TestMetadataControlNestedConvergence(t *testing.T) {
	frame := newCanonicalFrame(nil)
	outer := valueFromBoolean(true)
	outer.observation = newObservationMetadata("MEASURED", time.Time{}, 0, false)
	inner := valueFromBoolean(false)
	inner.observation = newObservationMetadata("SIMULATED", time.Now(), time.Hour, true)
	storeSigilBinding(frame.sigils, "outer", canonicalEntry(outer), false)
	storeSigilBinding(frame.sigils, "inner", canonicalEntry(inner), false)
	storeSigilBinding(frame.sigils, "verdict", canonicalEntry(valueFromText("WITHIN POLICY")), false)
	storeSigilBinding(frame.sigils, "status", canonicalEntry(valueFromText("PENDING")), false)
	e := &canonicalExecutor{}
	e.instruction(canonical.Instruction{
		Kind: canonical.Conditional,
		Branches: []canonical.Branch{{
			Condition: &canonical.Expression{Kind: canonical.ReferenceExpression, Value: "outer"},
			Body: []canonical.Instruction{
				{
					Kind: canonical.Conditional,
					Branches: []canonical.Branch{{
						Condition: &canonical.Expression{Kind: canonical.ReferenceExpression, Value: "inner"},
						Body: []canonical.Instruction{{
							Kind: canonical.Mutation, Name: "verdict",
							Expression: &canonical.Expression{Kind: canonical.TextExpression, Value: "BEYOND POLICY"},
						}},
					}},
				},
				{
					Kind: canonical.Mutation, Name: "status",
					Expression: &canonical.Expression{Kind: canonical.TextExpression, Value: "SERVICE READY"},
				},
			},
		}},
	}, frame)
	verdict, _ := captureSigilEntry(frame.sigils, "verdict")
	status, _ := captureSigilEntry(frame.sigils, "status")
	want := combineObservationMetadata(outer.observation, inner.observation)
	if verdict.canonical == nil || verdict.canonical.observation == nil || *verdict.canonical.observation != *want {
		t.Fatal("nested destination lost combined dependencies")
	}
	if status.canonical == nil || status.canonical.observation != outer.observation {
		t.Fatal("inner convergence failed to preserve only enclosing control")
	}
	if e.controlObservation != nil {
		t.Fatal("outer control did not converge")
	}
}

func TestMetadataControlIndependentChoir(t *testing.T) {
	frame := newCanonicalFrame(nil)
	decision := valueFromBoolean(true)
	decision.observation = newObservationMetadata("SIMULATED", time.Now(), time.Hour, true)
	storeSigilBinding(frame.sigils, "decision", canonicalEntry(decision), false)
	independent := &canonical.Undertaking{
		Name: "Status", ReturnType: "TEXT",
		Body: []canonical.Instruction{{
			Kind:       canonical.Return,
			Expression: &canonical.Expression{Kind: canonical.TextExpression, Value: "SERVICE READY"},
		}},
	}
	e := &canonicalExecutor{
		lifetime: newExecutionLifetime(context.Background()), output: io.Discard,
		works: map[string]*canonical.Undertaking{"Assess": metadataLocalReturnWork(), "Status": independent},
	}
	e.instruction(canonical.Instruction{
		Kind: canonical.ChoirBlock,
		Body: []canonical.Instruction{
			{
				Kind: canonical.Invocation, Name: "Assess", Capture: "verdict",
				Arguments: []*canonical.Expression{{Kind: canonical.ReferenceExpression, Value: "decision"}},
			},
			{Kind: canonical.Invocation, Name: "Status", Capture: "status"},
		},
	}, frame)
	verdict, _ := captureSigilEntry(frame.sigils, "verdict")
	status, _ := captureSigilEntry(frame.sigils, "status")
	if verdict.canonical == nil || verdict.canonical.observation != decision.observation {
		t.Fatal("dependent worker result lost observation")
	}
	if status.canonical == nil || status.canonical.observation != nil {
		t.Fatal("independent worker inherited observation")
	}
	if e.controlObservation != nil || e.observation != decision.observation {
		t.Fatal("collective completion changed control or publication obligations")
	}
}

func TestMetadataControlWorkAdmission(t *testing.T) {
	for _, kind := range []canonical.InstructionKind{
		canonical.Failure, canonical.Invocation, canonical.ChoirBlock,
		canonical.OmenBlock, canonical.LifetimeBlock, canonical.ChamberBlock,
	} {
		work := metadataLocalReturnWork()
		work.Body = append(work.Body, canonical.Instruction{Kind: kind})
		if observationWorkConverges(work) {
			t.Fatalf("unsupported WORK convergence admitted: %s", kind)
		}
	}
	work := metadataLocalReturnWork()
	work.Sealed = true
	if observationWorkConverges(work) {
		t.Fatal("sealed WORK convergence admitted")
	}
}
