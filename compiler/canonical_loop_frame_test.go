package compiler

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestCanonicalLoopFrameEligibility(t *testing.T) {
	if canonicalLoopNeedsFrame(nil) || canonicalLoopNeedsFrame([]canonical.Instruction{{Kind: canonical.Mutation}}) {
		t.Fatal("empty and mutation-only bodies must qualify")
	}
	for _, other := range []canonical.Instruction{
		{Kind: canonical.Establishment}, {Kind: canonical.Establishment, Ephemeral: true},
		{Kind: canonical.Invocation}, {Kind: canonical.Conditional}, {Kind: canonical.Iteration},
		{Kind: canonical.AltarBlock}, {Kind: canonical.ClaimCore}, {},
	} {
		if !canonicalLoopNeedsFrame([]canonical.Instruction{{Kind: canonical.Mutation}, other}) {
			t.Fatalf("non-mutation instructions must retain their frame: %v", other.Kind)
		}
	}
}

func TestCanonicalMutationLoopMatchesFreshFrames(t *testing.T) {
	ref := &canonical.Expression{Kind: canonical.ReferenceExpression, Value: "i"}
	lit := func(v string) *canonical.Expression {
		return &canonical.Expression{Kind: canonical.IntegerExpression, Value: v}
	}
	span := canonical.Span{}
	span.Start.Line = 12
	loop := canonical.Instruction{
		Kind: canonical.Iteration, Span: span,
		Expression: &canonical.Expression{Kind: canonical.BinaryExpression, Operator: canonical.OpLess, Left: ref, Right: lit("4")},
		Body: []canonical.Instruction{{
			Kind: canonical.Mutation, Name: "i", Span: span,
			Expression: &canonical.Expression{Kind: canonical.BinaryExpression, Operator: canonical.OpAdd, Left: ref, Right: lit("1")},
		}},
	}
	dep := newObservationMetadata("MEASURED", time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), time.Hour, true)
	for _, tc := range []struct {
		name                            string
		protected, contextual, observed bool
		allowance                       int
		cancelAt                        int64
		code                            string
	}{
		{name: "ordinary"},
		{name: "observation continuity", observed: true},
		{name: "protected control refusal", protected: true, code: "C1-R021"},
		{name: "contextual mutation refusal", contextual: true, code: "C1-R003"},
		{name: "exact execution quota", allowance: 13, code: "C1-R001"},
		{name: "deterministic cancellation", cancelAt: 15, code: "C1-R018"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			type outcome struct {
				value, steps, checks                                 int64
				code                                                 string
				span                                                 canonical.Span
				errorObservation, reachability, control, observation *observationMetadata
			}
			execute := func(useFreshFrames bool) (out outcome) {
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				lim := tc.cancelAt
				if lim == 0 {
					lim = 1000000
				}
				checkpoint := &lifetimeCheckpointContext{Context: ctx, limit: lim, cancel: cancel}
				e := &canonicalExecutor{
					lifetime:     newExecutionLifetime(checkpoint),
					boundedSteps: tc.allowance > 0, stepAllowance: tc.allowance,
				}
				parent := newCanonicalFrame(nil)
				start := valueFromInt64(0)
				if tc.observed {
					start.observation = dep
				}
				storeSigilBinding(parent.sigils, "i", canonicalEntry(start), tc.protected)
				if tc.contextual {
					parent.context = map[string]bool{"i": true}
				}
				defer func() {
					if raw := recover(); raw != nil {
						abort, ok := raw.(canonicalAbort)
						if !ok {
							panic(raw)
						}
						out.code, out.span, out.errorObservation = abort.err.Code, abort.err.Span, abort.err.observation
					}
					entry, _ := captureSigilEntry(parent.sigils, "i")
					out.value, out.steps, out.checks = entry.canonical.i.small, int64(e.steps), checkpoint.checks.Load()
					out.reachability, out.control, out.observation = e.reachabilityObservation, e.controlObservation, e.observation
				}()
				if !useFreshFrames {
					e.instruction(loop, parent)
					return
				}
				// Reference path: the previous iteration retained a fresh
				// frame on every entry, despite there being no local binding.
				e.charge(canonicalInstructionCharge, loop.Span)
				incoming := e.controlObservation
				converges := observationPassageConverges(loop.Body)
				for {
					e.tick(loop.Span)
					condition := e.evaluateCanonicalControl(loop.Expression, parent, loop.Span)
					e.controlObservation = combineObservationMetadata(e.controlObservation, condition.value.observation)
					e.retainObservationReachability(condition.value.observation)
					markObservationDestinations(parent, loop.Body, e.controlObservation)
					if !e.boolean(condition.value, loop.Span) {
						if converges {
							e.controlObservation = incoming
						}
						return
					}
					if result := e.passage(loop.Body, newCanonicalFrame(parent)); result.returned {
						return
					}
				}
			}
			got, want := execute(false), execute(true)
			if !reflect.DeepEqual(got, want) || got.code != tc.code || (tc.code == "" && got.value != 4) {
				t.Fatalf("frame reuse = %+v, reference = %+v, want diagnostic %q", got, want, tc.code)
			}
		})
	}
}
