package compiler

import (
	"context"
	"io"
	"testing"
	"time"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestMetadataPrecisionUnrelatedProtectedComputation(t *testing.T) {
	frame, instruction := protectedEffectFixture(120)
	e := &canonicalExecutor{}
	sample := valueFromInt64(42)
	sample.observation = newObservationMetadata("SIMULATED", time.Unix(1000, 0), time.Second, true)
	storeSigilBinding(frame.sigils, "measurement", canonicalEntry(sample), false)
	e.evaluateOutcome(&canonical.Expression{Kind: canonical.ReferenceExpression, Value: "measurement"}, frame)
	e.instruction(canonical.Instruction{
		Kind: canonical.Mutation, Name: "reserve",
		Expression: &canonical.Expression{Kind: canonical.IntegerExpression, Value: "120"},
	}, frame)
	if _, ok := canonicalPlanProtectedConditional(instruction, frame); !ok {
		t.Fatal("unrelated observation restricted protected computation")
	}
	e.instruction(instruction, frame)
	protectedProofCheck(t, frame, "assessment", valueFromInt64(1))
}

func TestMetadataPrecisionUntakenMutation(t *testing.T) {
	for _, selected := range []bool{false, true} {
		frame := newCanonicalFrame(nil)
		condition := valueFromBoolean(selected)
		condition.observation = newObservationMetadata("SIMULATED", time.Unix(1000, 0), time.Second, true)
		storeSigilBinding(frame.sigils, "decision", canonicalEntry(condition), false)
		storeSigilBinding(frame.sigils, "verdict", canonicalEntry(valueFromText("WITHIN POLICY")), false)
		e := &canonicalExecutor{}
		e.instruction(canonical.Instruction{
			Kind: canonical.Conditional,
			Branches: []canonical.Branch{{
				Condition: &canonical.Expression{Kind: canonical.ReferenceExpression, Value: "decision"},
				Body: []canonical.Instruction{{
					Kind: canonical.Mutation, Name: "verdict",
					Expression: &canonical.Expression{Kind: canonical.TextExpression, Value: "BEYOND POLICY"},
				}},
			}},
		}, frame)
		entry, ok := captureSigilEntry(frame.sigils, "verdict")
		if !ok || entry.canonical == nil || entry.canonical.observation != condition.observation {
			t.Fatal("conditional destination lost observation dependency")
		}
		want := "WITHIN POLICY"
		if selected {
			want = "BEYOND POLICY"
		}
		if !entry.canonical.identical(valueFromText(want)) {
			t.Fatal("conditional computation changed")
		}
	}
}

func TestMetadataPrecisionActualAltarRegistration(t *testing.T) {
	for _, measurement := range []int64{42, 120} {
		func() {
			frame := newCanonicalFrame(nil)
			value := valueFromInt64(measurement)
			value.observation = newObservationMetadata("SIMULATED", time.Unix(1000, 0), time.Second, true)
			storeSigilBinding(frame.sigils, "measurement", canonicalEntry(value), false)
			storeSigilBinding(frame.sigils, "configuration", canonicalEntry(valueFromText("SERVICE READY")), false)
			storeSigilBinding(frame.sigils, "verdict", canonicalEntry(valueFromText("WITHIN POLICY")), false)
			owner := &CanonicalAltarService{}
			defer owner.Shutdown(context.Background())
			e := &canonicalExecutor{
				altarOwner: owner, lifetime: newExecutionLifetime(context.Background()),
				calls: 1, output: io.Discard,
			}
			e.instruction(canonical.Instruction{
				Kind: canonical.Conditional,
				Branches: []canonical.Branch{{
					Condition: &canonical.Expression{
						Kind: canonical.BinaryExpression, Operator: canonical.OpGreater,
						Left:  &canonical.Expression{Kind: canonical.ReferenceExpression, Value: "measurement"},
						Right: &canonical.Expression{Kind: canonical.IntegerExpression, Value: "100"},
					},
					Body: []canonical.Instruction{{
						Kind: canonical.Mutation, Name: "verdict",
						Expression: &canonical.Expression{Kind: canonical.TextExpression, Value: "BEYOND POLICY"},
					}},
				}},
			}, frame)
			e.activateCanonicalAltar(canonical.Instruction{
				Kind: canonical.AltarBlock,
				Altar: &canonical.AltarDeclaration{
					Address: "127.0.0.1:0",
					Routes: []canonical.AltarRoute{
						{Method: "GET", Path: "/configuration", Answer: &canonical.Expression{Kind: canonical.ReferenceExpression, Value: "configuration"}},
						{Method: "GET", Path: "/verdict", Answer: &canonical.Expression{Kind: canonical.ReferenceExpression, Value: "verdict"}},
					},
				},
			}, frame)
			observationHTTP(t, owner.BoundAddress(), "/configuration", 200, "SERVICE READY\n")
			observationHTTP(t, owner.BoundAddress(), "/verdict", 500, "internal error\n")
		}()
	}
}
