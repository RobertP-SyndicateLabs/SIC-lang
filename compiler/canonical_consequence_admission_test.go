package compiler

import (
	"context"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestCanonicalConsequenceProtectedDivisor(t *testing.T) {
	for _, op := range []string{
		canonical.OpDivide,
		canonical.OpRemainder,
	} {
		for _, nested := range []bool{false, true} {
			for _, n := range []int64{0, 1, 7, 120} {
				func() {
					frame := newCanonicalFrame(nil)

					storeSigilBinding(
						frame.sigils, "n",
						canonicalEntry(
							valueFromInteger(integerFromInt64(n)),
						),
						true,
					)

					divisor := protectedProofReference("n")

					if nested {
						divisor = protectedProofCompare(
							canonical.OpAdd,
							divisor,
							protectedProofAtom(
								canonical.IntegerExpression,
								"1",
							),
						)
					}

					expression := protectedProofCompare(
						op,
						protectedProofAtom(
							canonical.IntegerExpression,
							"100",
						),
						divisor,
					)

					before := captureSigilBinding(
						frame.sigils, "n",
					)

					e := &canonicalExecutor{}

					defer func() {
						recovered := recover()

						abort, ok :=
							recovered.(canonicalAbort)

						if !ok ||
							abort.err == nil ||
							abort.err.Code != "C1-R021" ||
							abort.err.Cause.Error() !=
								"protected divisor requires governed admission" {
							t.Fatalf(
								"unexpected consequence: %#v",
								recovered,
							)
						}

						if e.steps != 0 {
							t.Fatal(
								"protected divisor evaluated before rejection",
							)
						}

						if captureSigilBinding(
							frame.sigils, "n",
						) != before {
							t.Fatal(
								"protected operand changed",
							)
						}
					}()

					e.evaluateOutcome(expression, frame)
				}()
			}
		}
	}
}

func TestCanonicalConsequenceArithmeticPreservation(t *testing.T) {
	for _, tc := range []struct {
		name      string
		operator  string
		protected bool
		want      int64
	}{
		{
			"public division",
			canonical.OpDivide,
			false,
			5,
		},
		{
			"public remainder",
			canonical.OpRemainder,
			false,
			1,
		},
		{
			"protected numerator division",
			canonical.OpDivide,
			true,
			5,
		},
		{
			"protected numerator remainder",
			canonical.OpRemainder,
			true,
			1,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame := newCanonicalFrame(nil)

			storeSigilBinding(
				frame.sigils, "n",
				canonicalEntry(
					valueFromInteger(integerFromInt64(11)),
				),
				tc.protected,
			)

			expression := protectedProofCompare(
				tc.operator,
				protectedProofReference("n"),
				protectedProofAtom(
					canonical.IntegerExpression,
					"2",
				),
			)

			e := &canonicalExecutor{}

			outcome := e.evaluateOutcome(
				expression, frame,
			)

			if outcome.tainted != tc.protected ||
				!outcome.value.identical(
					valueFromInteger(
						integerFromInt64(tc.want),
					),
				) ||
				e.steps != 3 {
				t.Fatal(
					"admitted arithmetic semantics changed",
				)
			}
		})
	}
}

func TestCanonicalConsequencePublicDivisionError(t *testing.T) {
	e := &canonicalExecutor{}

	expression := protectedProofCompare(
		canonical.OpDivide,
		protectedProofAtom(
			canonical.IntegerExpression,
			"100",
		),
		protectedProofAtom(
			canonical.IntegerExpression,
			"0",
		),
	)

	defer func() {
		abort, ok := recover().(canonicalAbort)

		if !ok ||
			abort.err == nil ||
			abort.err.Code != "C1-R010" {
			t.Fatal(
				"public division diagnostic changed",
			)
		}
	}()

	e.evaluateOutcome(
		expression,
		newCanonicalFrame(nil),
	)
}

func TestCanonicalConsequenceCancellationNormalization(t *testing.T) {
	outer := canonical.Span{}
	outer.Start.Line = 10
	outer.Start.Column = 1

	for _, line := range []int{11, 13} {
		func() {
			branch := canonical.Span{}
			branch.Start.Line = line
			branch.Start.Column = 5

			original := &CanonicalRuntimeError{
				Source: "specimen.sic",
				Code:   "C1-R018",
				Span:   branch,
				Cause:  context.Canceled,
			}

			defer func() {
				abort, ok :=
					recover().(canonicalAbort)

				if !ok ||
					abort.err == nil ||
					abort.err.Code != original.Code ||
					abort.err.Source != original.Source ||
					abort.err.Cause != original.Cause ||
					abort.err.Span != outer {
					t.Fatal(
						"cancellation normalization failed",
					)
				}

				if original.Span != branch {
					t.Fatal(
						"original consequence mutated",
					)
				}
			}()

			func() {
				defer normalizeProtectedCancellation(
					outer,
				)

				panic(canonicalAbort{
					err: original,
				})
			}()
		}()
	}
}

func TestCanonicalConsequenceOtherFailuresPreserved(t *testing.T) {
	original := &CanonicalRuntimeError{
		Code: "C1-R010",
	}

	defer func() {
		abort, ok := recover().(canonicalAbort)

		if !ok || abort.err != original {
			t.Fatal(
				"noncancellation consequence rewritten",
			)
		}
	}()

	func() {
		defer normalizeProtectedCancellation(
			canonical.Span{},
		)

		panic(canonicalAbort{
			err: original,
		})
	}()
}

func TestCanonicalConsequenceUnexpectedPanicPreserved(t *testing.T) {
	const marker = "unexpected implementation panic"

	defer func() {
		if recover() != marker {
			t.Fatal("unexpected panic suppressed")
		}
	}()

	func() {
		defer normalizeProtectedCancellation(
			canonical.Span{},
		)

		panic(marker)
	}()
}
