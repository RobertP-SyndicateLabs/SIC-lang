package compiler

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestCanonicalProtectedLogicalAccounting(t *testing.T) {
	for _, op := range []string{canonical.OpAnd, canonical.OpOr} {
		for _, left := range []bool{false, true} {
			for _, right := range []bool{false, true} {
				for budget := 0; budget <= 5; budget++ {
					t.Run(fmt.Sprintf("%s/%v/%v/%d", op, left, right, budget), func(t *testing.T) {
						frame := newCanonicalFrame(nil)
						storeSigilBinding(frame.sigils, "flag", canonicalEntry(valueFromBoolean(left)), true)
						storeSigilBinding(frame.sigils, "rhs", canonicalEntry(valueFromBoolean(right)), false)
						expression := protectedProofCompare(op, protectedProofReference("flag"), protectedProofReference("rhs"))
						expression.Span.Start.Line = 1
						expression.Left.Span.Start.Line = 2
						expression.Right.Span.Start.Line = 3
						var output bytes.Buffer
						e := &canonicalExecutor{boundedSteps: true, stepAllowance: budget, output: &output}
						if budget < 3 {
							defer func() {
								abort, ok := recover().(canonicalAbort)
								if !ok || abort.err == nil || abort.err.Code != "C1-R001" ||
									abort.err.Span.Start.Line != budget+1 || e.steps != budget {
									t.Fatalf("nonuniform budget consequence: %#v, steps %d", abort, e.steps)
								}
							}()
							e.evaluateOutcome(expression, frame)
							return
						}
						got := e.evaluateOutcome(expression, frame)
						want := left && right
						if op == canonical.OpOr {
							want = left || right
						}
						if !got.tainted || !got.value.identical(valueFromBoolean(want)) || e.steps != 3 {
							t.Fatal("protected logical result or accounting mismatch")
						}
						if budget == 5 {
							storeSigilBinding(frame.sigils, "result", canonicalEntry(got.value), got.tainted)
							e.instruction(canonical.Instruction{Kind: canonical.Communication, Expression: protectedProofReference("result")}, frame)
							if output.String() != sicRedacted+"\n" || e.steps != 5 {
								t.Fatal("subsequent public trace changed")
							}
						}
					})
				}
			}
		}
	}
}

func TestCanonicalProtectedLogicalUnsupported(t *testing.T) {
	for _, flag := range []bool{false, true} {
		for _, op := range []string{canonical.OpAnd, canonical.OpOr} {
			for _, rhs := range []*canonical.Expression{
				protectedProofReference("missing"),
				protectedProofAtom(canonical.IntegerExpression, "1"),
				protectedProofCompare(canonical.OpEqual, protectedProofAtom(canonical.IntegerExpression, "1"), protectedProofAtom(canonical.IntegerExpression, "1")),
			} {
				func() {
					frame := newCanonicalFrame(nil)
					storeSigilBinding(frame.sigils, "flag", canonicalEntry(valueFromBoolean(flag)), true)
					e := &canonicalExecutor{}
					defer func() {
						abort, ok := recover().(canonicalAbort)
						if !ok || abort.err == nil || abort.err.Code != "C1-R021" ||
							abort.err.Cause.Error() != "protected short circuit requires governed admission" || e.steps != 0 {
							t.Fatalf("unsupported logical admission: %#v", abort)
						}
					}()
					e.evaluateOutcome(protectedProofCompare(op, protectedProofReference("flag"), rhs), frame)
				}()
			}
		}
	}
}

func TestCanonicalProtectedLogicalPublicPreservation(t *testing.T) {
	frame := newCanonicalFrame(nil)
	storeSigilBinding(frame.sigils, "flag", canonicalEntry(valueFromBoolean(false)), true)
	for _, tc := range []struct {
		op   string
		left string
		want bool
	}{
		{canonical.OpAnd, "FALSE", false},
		{canonical.OpOr, "TRUE", true},
	} {
		e := &canonicalExecutor{}
		got := e.evaluateOutcome(protectedProofCompare(tc.op, protectedProofAtom(canonical.BooleanExpression, tc.left), protectedProofReference("flag")), frame)
		if got.tainted || !got.value.identical(valueFromBoolean(tc.want)) || e.steps != 2 {
			t.Fatal("public short circuit changed")
		}
	}
}
