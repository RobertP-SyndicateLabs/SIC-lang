package compiler

import (
	"bytes"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func protectedEffectFixture(
	n int64,
) (*canonicalFrame, canonical.Instruction) {
	frame := newCanonicalFrame(nil)

	storeSigilBinding(
		frame.sigils, "reserve",
		canonicalEntry(
			valueFromInteger(integerFromInt64(n)),
		),
		true,
	)

	storeSigilBinding(
		frame.sigils, "assessment",
		canonicalEntry(
			valueFromInteger(integerFromInt64(0)),
		),
		true,
	)

	mutation := func(value string) canonical.Instruction {
		return canonical.Instruction{
			Kind: canonical.Mutation,
			Name: "assessment",
			Expression: &canonical.Expression{
				Kind:  canonical.IntegerExpression,
				Value: value,
			},
		}
	}

	instruction := canonical.Instruction{
		Kind: canonical.Conditional,
		Branches: []canonical.Branch{
			{
				Condition: &canonical.Expression{
					Kind:     canonical.BinaryExpression,
					Operator: canonical.OpGreater,
					Left: &canonical.Expression{
						Kind:  canonical.ReferenceExpression,
						Value: "reserve",
					},
					Right: &canonical.Expression{
						Kind:  canonical.IntegerExpression,
						Value: "100",
					},
				},
				Body: []canonical.Instruction{
					mutation("1"),
				},
			},
			{
				Body: []canonical.Instruction{
					mutation("0"),
				},
			},
		},
	}

	return frame, instruction
}

func TestCanonicalProtectedEffectDifferential(t *testing.T) {
	for _, n := range []int64{
		0, 7, 100, 101, 120, 200,
	} {
		frame, instruction := protectedEffectFixture(n)

		original := captureSigilBinding(
			frame.sigils, "reserve",
		)

		var output bytes.Buffer

		e := &canonicalExecutor{
			output: &output,
		}

		cost, ok := canonicalProtectedConditionalCost(
			instruction, frame,
		)

		if !ok || cost != 5 {
			t.Fatalf("valid protected proof rejected: %d", n)
		}

		result := e.instruction(instruction, frame)

		if result.returned || e.steps != 6 {
			t.Fatal("protected execution accounting changed")
		}

		got := captureSigilBinding(
			frame.sigils, "assessment",
		)

		want := int64(0)

		if n > 100 {
			want = 1
		}

		if !got.hadInvisible ||
			got.entry.canonical == nil ||
			!got.entry.canonical.identical(
				valueFromInteger(integerFromInt64(want)),
			) {
			t.Fatal("protected computation incorrect")
		}

		if captureSigilBinding(
			frame.sigils, "reserve",
		) != original {
			t.Fatal("protected source changed")
		}

		if output.Len() != 0 {
			t.Fatal("protected conditional emitted output")
		}

		e.instruction(
			canonical.Instruction{
				Kind: canonical.Communication,
				Expression: &canonical.Expression{
					Kind:  canonical.ReferenceExpression,
					Value: "assessment",
				},
			},
			frame,
		)

		if output.String() != sicRedacted+"\n" ||
			e.steps != 8 {
			t.Fatal("public protected-result trace differs")
		}
	}
}

func TestCanonicalProtectedEffectRejection(t *testing.T) {
	for _, scenario := range []string{
		"response eligible destination",
		"readonly destination",
		"missing destination",
		"type mismatch",
		"unequal effects",
		"missing alternative",
		"public output",
		"diagnostic output",
		"suspension",
		"fraction construction",
		"exact conversion",
		"omen presence",
		"division condition",
		"division assignment",
		"invocation",
		"lifetime",
		"budget",
	} {
		t.Run(scenario, func(t *testing.T) {
			for _, n := range []int64{0, 120} {
				func() {
					frame, instruction :=
						protectedEffectFixture(n)

					var output bytes.Buffer

					e := &canonicalExecutor{
						output: &output,
					}

					wantCode := "C1-R021"

					switch scenario {
					case "response eligible destination":
						entry := canonicalEntry(valueFromInt64(0))
						entry.responseEligible = true
						storeSigilBinding(frame.sigils, "publicResult", entry, false)

						instruction.Branches[0].
							Body[0].Name = "publicResult"

					case "readonly destination":
						frame.context = map[string]bool{
							"assessment": true,
						}

					case "missing destination":
						instruction.Branches[0].
							Body[0].Name = "missing"

					case "type mismatch":
						instruction.Branches[0].
							Body[0].Expression =
							&canonical.Expression{
								Kind:  canonical.TextExpression,
								Value: "wrong",
							}

					case "unequal effects":
						instruction.Branches[1].Body = nil

					case "missing alternative":
						instruction.Branches =
							instruction.Branches[:1]

					case "public output":
						instruction.Branches[0].
							Body[0].Kind =
							canonical.Communication

					case "diagnostic output":
						instruction.Branches[0].Body[0].Kind = canonical.DiagnosticObservation

					case "suspension":
						instruction.Branches[0].Body[0].Kind = canonical.Suspension

					case "fraction construction":
						instruction.Branches[0].Body[0].Expression = &canonical.Expression{
							Kind:  canonical.FractionExpression,
							Left:  &canonical.Expression{Kind: canonical.IntegerExpression, Value: "1"},
							Right: &canonical.Expression{Kind: canonical.IntegerExpression, Value: "2"},
						}

					case "exact conversion":
						instruction.Branches[0].Body[0].Expression = &canonical.Expression{
							Kind: canonical.ExactIntegerExpression,
							Right: &canonical.Expression{
								Kind:  canonical.FractionExpression,
								Left:  &canonical.Expression{Kind: canonical.IntegerExpression, Value: "2"},
								Right: &canonical.Expression{Kind: canonical.IntegerExpression, Value: "2"},
							},
						}

					case "omen presence":
						instruction.Branches[0].Condition = &canonical.Expression{
							Kind:     canonical.BinaryExpression,
							Operator: canonical.OpEqual,
							Left:     &canonical.Expression{Kind: canonical.OmenPresenceExpression, Value: "probe"},
							Right:    &canonical.Expression{Kind: canonical.BooleanExpression, Value: "TRUE"},
						}
						// Exercise the planner directly: this public condition
						// is not itself a protected control dependency.
						if _, ok := canonicalPlanProtectedConditional(instruction, frame); ok {
							t.Fatal("OMEN presence admitted to fixed-cost subset")
						}
						return

					case "division condition":
						instruction.Branches[0].
							Condition.Left =
							&canonical.Expression{
								Kind:     canonical.BinaryExpression,
								Operator: canonical.OpDivide,
								Left: &canonical.Expression{
									Kind:  canonical.IntegerExpression,
									Value: "100",
								},
								Right: &canonical.Expression{
									Kind:  canonical.ReferenceExpression,
									Value: "reserve",
								},
							}

					case "division assignment":
						instruction.Branches[0].
							Body[0].Expression =
							&canonical.Expression{
								Kind:     canonical.BinaryExpression,
								Operator: canonical.OpDivide,
								Left: &canonical.Expression{
									Kind:  canonical.IntegerExpression,
									Value: "100",
								},
								Right: &canonical.Expression{
									Kind:  canonical.ReferenceExpression,
									Value: "reserve",
								},
							}

					case "invocation":
						instruction.Branches[0].
							Body[0].Kind =
							canonical.Invocation

					case "lifetime":
						instruction.Branches[0].
							Body[0].Kind =
							canonical.LifetimeBlock

					case "budget":
						e.boundedSteps = true
						e.stepAllowance = 5
						wantCode = "C1-R001"
					}

					names := []string{
						"assessment", "reserve",
						"publicResult", "missing",
					}

					before := make(
						[]bindingSnapshot,
						len(names),
					)

					for i, name := range names {
						before[i] = captureSigilBinding(
							frame.sigils, name,
						)
					}

					defer func() {
						recovered := recover()

						abort, ok :=
							recovered.(canonicalAbort)

						if !ok || abort.err == nil ||
							abort.err.Code != wantCode {
							t.Fatalf(
								"unexpected rejection: %#v",
								recovered,
							)
						}

						if e.steps != 1 ||
							output.Len() != 0 {
							t.Fatal(
								"rejection occurred after protected execution",
							)
						}

						for i, name := range names {
							if captureSigilBinding(
								frame.sigils, name,
							) != before[i] {
								t.Fatal(
									"rejected instruction changed binding",
								)
							}
						}
					}()

					e.instruction(instruction, frame)
				}()
			}
		})
	}
}

func TestCanonicalProtectedEffectExactBudget(t *testing.T) {
	for _, n := range []int64{0, 120} {
		frame, instruction := protectedEffectFixture(n)

		e := &canonicalExecutor{
			boundedSteps:  true,
			stepAllowance: 6,
		}

		e.instruction(instruction, frame)

		if e.steps != 6 {
			t.Fatal("exact protected budget not preserved")
		}
	}
}

func TestCanonicalProtectedEffectManuscript(t *testing.T) {
	canonicalExecuteFixture(
		t,
		canonicalFixture(`
INVISIBLE SIGIL reserve BE 120
INVISIBLE SIGIL assessment BE 0
DISCERN reserve > 100:
    assessment BECOMES 1
OTHERWISE:
    assessment BECOMES 0
CEASE DISCERN
SAY: assessment
SAY: "complete"`),
		sicRedacted+"\ncomplete\n",
	)
}
