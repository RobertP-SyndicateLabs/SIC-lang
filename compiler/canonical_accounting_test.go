package compiler

import (
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestCanonicalAccountingStructuralCost(t *testing.T) {
	frame := newCanonicalFrame(nil)

	storeSigilBinding(
		frame.sigils, "n",
		canonicalEntry(
			valueFromInteger(integerFromInt64(7)),
		),
		true,
	)

	for _, expression := range []*canonical.Expression{
		protectedProofReference("n"),
		protectedProofAtom(
			canonical.IntegerExpression, "100",
		),
		protectedProofAtom(
			canonical.BooleanExpression, "TRUE",
		),
		protectedProofAtom(
			canonical.TextExpression, "SIC",
		),
		protectedProofCompare(
			canonical.OpGreater,
			protectedProofReference("n"),
			protectedProofAtom(
				canonical.IntegerExpression, "5",
			),
		),
		protectedProofCompare(
			canonical.OpEqual,
			protectedProofAtom(
				canonical.TextExpression, "SIC",
			),
			protectedProofAtom(
				canonical.TextExpression, "SIC",
			),
		),
	} {
		cost, ok := canonicalFixedExpressionCost(
			expression,
		)

		if !ok {
			t.Fatal("fixed expression rejected")
		}

		e := &canonicalExecutor{}

		e.evaluateOutcome(expression, frame)

		if e.steps != cost {
			t.Fatalf(
				"declared cost %d actual %d",
				cost, e.steps,
			)
		}
	}
}

func TestCanonicalAccountingVariableCostRejected(t *testing.T) {
	for _, operator := range []string{
		canonical.OpAnd,
		canonical.OpOr,
		canonical.OpDivide,
		canonical.OpAdd,
	} {
		expression := protectedProofCompare(
			operator,
			protectedProofAtom(
				canonical.BooleanExpression, "TRUE",
			),
			protectedProofAtom(
				canonical.BooleanExpression, "FALSE",
			),
		)

		if _, ok := canonicalFixedExpressionCost(
			expression,
		); ok {
			t.Fatal(
				"unsupported expression admitted to fixed-cost subset",
			)
		}
	}
}

func TestCanonicalAccountingRepeatedProtected(t *testing.T) {
	for _, n := range []int64{0, 120} {
		frame, instruction := protectedEffectFixture(n)

		e := &canonicalExecutor{
			boundedSteps:  true,
			stepAllowance: 301,
		}

		cost, ok := canonicalProtectedConditionalCost(
			instruction, frame,
		)

		if !ok {
			t.Fatal("protected admission failed")
		}

		for i := 0; i < 50; i++ {
			before := e.steps

			e.instruction(instruction, frame)

			if e.steps-before !=
				canonicalInstructionCharge+cost {
				t.Fatal(
					"declared and actual cost diverged",
				)
			}
		}

		if e.steps != 300 {
			t.Fatal("repeated accounting changed")
		}

		e.tick(canonical.Span{})

		if e.steps != 301 {
			t.Fatal("remaining budget changed")
		}
	}
}

func TestCanonicalAccountingInvariant(t *testing.T) {
	span := canonical.Span{}
	span.Start.Line = 10
	span.Start.Column = 1

	for _, actual := range []int{4, 5, 6} {
		func() {
			e := &canonicalExecutor{
				steps: 100 + actual,
			}

			if actual == 5 {
				e.verifyProtectedAccounting(
					100, 5, span,
				)
				return
			}

			defer func() {
				abort, ok := recover().(canonicalAbort)

				if !ok ||
					abort.err == nil ||
					abort.err.Code !=
						"C1-R022" ||
					abort.err.Span != span {
					t.Fatal(
						"accounting invariant not enforced",
					)
				}
			}()

			e.verifyProtectedAccounting(
				100, 5, span,
			)
		}()
	}
}

func TestCanonicalAccountingChargeBoundaries(t *testing.T) {
	e := &canonicalExecutor{
		boundedSteps:  true,
		stepAllowance: 2,
	}

	e.charge(2, canonical.Span{})

	if e.steps != 2 {
		t.Fatal("exact charge failed")
	}

	defer func() {
		abort, ok := recover().(canonicalAbort)

		if !ok ||
			abort.err == nil ||
			abort.err.Code != "C1-R001" ||
			e.steps != 2 {
			t.Fatal("exhausted charge changed state")
		}
	}()

	e.charge(1, canonical.Span{})
}
