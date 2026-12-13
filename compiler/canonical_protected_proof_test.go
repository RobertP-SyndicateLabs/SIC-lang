package compiler

import (
	"bytes"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func protectedProofAtom(
	kind canonical.ExpressionKind,
	value string,
) *canonical.Expression {
	return &canonical.Expression{
		Kind:  kind,
		Value: value,
	}
}

func protectedProofReference(
	name string,
) *canonical.Expression {
	return protectedProofAtom(
		canonical.ReferenceExpression,
		name,
	)
}

func protectedProofMutation(
	name string,
	kind canonical.ExpressionKind,
	value string,
) canonical.Instruction {
	return canonical.Instruction{
		Kind: canonical.Mutation,
		Name: name,
		Expression: protectedProofAtom(
			kind, value,
		),
	}
}

func protectedProofCompare(
	operator string,
	left, right *canonical.Expression,
) *canonical.Expression {
	return &canonical.Expression{
		Kind:     canonical.BinaryExpression,
		Operator: operator,
		Left:     left,
		Right:    right,
	}
}

func protectedProofConditional(
	condition *canonical.Expression,
	first, second []canonical.Instruction,
) canonical.Instruction {
	return canonical.Instruction{
		Kind: canonical.Conditional,
		Branches: []canonical.Branch{
			{
				Condition: condition,
				Body:      first,
			},
			{
				Body: second,
			},
		},
	}
}

func protectedProofInteger(
	t *testing.T,
	raw string,
) sicValue {
	t.Helper()

	value, err := parseInteger(raw)

	if err != nil {
		t.Fatal(err)
	}

	return valueFromInteger(value)
}

func protectedProofCheck(
	t *testing.T,
	frame *canonicalFrame,
	name string,
	want sicValue,
) {
	t.Helper()

	binding := captureSigilBinding(
		frame.sigils, name,
	)

	if !binding.existed ||
		!binding.hadInvisible ||
		binding.entry.canonical == nil ||
		!binding.entry.canonical.identical(want) {
		t.Fatalf(
			"incorrect protected binding: %s",
			name,
		)
	}
}

func TestCanonicalProtectedProofDomains(t *testing.T) {
	for _, tc := range []struct {
		name     string
		input    sicValue
		operand  *canonical.Expression
		operator string
		selected bool
	}{
		{
			"boolean false",
			valueFromBoolean(false),
			nil, "", false,
		},
		{
			"boolean true",
			valueFromBoolean(true),
			nil, "", true,
		},
		{
			"boolean equal false",
			valueFromBoolean(false),
			protectedProofAtom(
				canonical.BooleanExpression, "TRUE",
			),
			canonical.OpEqual, false,
		},
		{
			"boolean equal true",
			valueFromBoolean(true),
			protectedProofAtom(
				canonical.BooleanExpression, "TRUE",
			),
			canonical.OpEqual, true,
		},
		{
			"boolean unequal false",
			valueFromBoolean(true),
			protectedProofAtom(
				canonical.BooleanExpression, "TRUE",
			),
			canonical.OpNotEqual, false,
		},
		{
			"boolean unequal true",
			valueFromBoolean(false),
			protectedProofAtom(
				canonical.BooleanExpression, "TRUE",
			),
			canonical.OpNotEqual, true,
		},
		{
			"empty text equal",
			valueFromText(""),
			protectedProofAtom(
				canonical.TextExpression, "",
			),
			canonical.OpEqual, true,
		},
		{
			"nonempty text unequal",
			valueFromText("SIC"),
			protectedProofAtom(
				canonical.TextExpression, "",
			),
			canonical.OpEqual, false,
		},
		{
			"text inequality false",
			valueFromText("SIC"),
			protectedProofAtom(
				canonical.TextExpression, "SIC",
			),
			canonical.OpNotEqual, false,
		},
		{
			"text inequality true",
			valueFromText("SIC"),
			protectedProofAtom(
				canonical.TextExpression, "other",
			),
			canonical.OpNotEqual, true,
		},
		{
			"expanded integer greater",
			protectedProofInteger(
				t, "18446744073709551617",
			),
			protectedProofAtom(
				canonical.IntegerExpression,
				"18446744073709551616",
			),
			canonical.OpGreater, true,
		},
		{
			"expanded integer less",
			protectedProofInteger(
				t, "18446744073709551617",
			),
			protectedProofAtom(
				canonical.IntegerExpression,
				"18446744073709551618",
			),
			canonical.OpLess, true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame := newCanonicalFrame(nil)

			storeSigilBinding(
				frame.sigils, "input",
				canonicalEntry(tc.input),
				true,
			)

			storeSigilBinding(
				frame.sigils, "decision",
				canonicalEntry(valueFromBoolean(false)),
				true,
			)

			storeSigilBinding(
				frame.sigils, "description",
				canonicalEntry(valueFromText("initial")),
				true,
			)

			storeSigilBinding(
				frame.sigils, "quantity",
				canonicalEntry(
					protectedProofInteger(t, "0"),
				),
				true,
			)

			inputBefore := captureSigilBinding(
				frame.sigils, "input",
			)

			condition := protectedProofReference("input")

			conditionCost := 1

			if tc.operand != nil {
				condition = protectedProofCompare(
					tc.operator,
					condition,
					tc.operand,
				)

				conditionCost = 3
			}

			instruction := protectedProofConditional(
				condition,
				[]canonical.Instruction{
					protectedProofMutation(
						"decision",
						canonical.BooleanExpression,
						"TRUE",
					),
					protectedProofMutation(
						"description",
						canonical.TextExpression,
						"accepted",
					),
					protectedProofMutation(
						"quantity",
						canonical.IntegerExpression,
						"18446744073709551619",
					),
				},
				[]canonical.Instruction{
					protectedProofMutation(
						"decision",
						canonical.BooleanExpression,
						"FALSE",
					),
					protectedProofMutation(
						"description",
						canonical.TextExpression,
						"",
					),
					protectedProofMutation(
						"quantity",
						canonical.IntegerExpression,
						"18446744073709551620",
					),
				},
			)

			cost, ok := canonicalProtectedConditionalCost(
				instruction, frame,
			)

			if !ok || cost != conditionCost+6 {
				t.Fatalf(
					"admission proof mismatch: %d %v",
					cost, ok,
				)
			}

			var output bytes.Buffer

			e := &canonicalExecutor{
				output: &output,
			}

			e.instruction(instruction, frame)

			if e.steps != conditionCost+7 {
				t.Fatal("execution accounting mismatch")
			}

			protectedProofCheck(
				t, frame, "decision",
				valueFromBoolean(tc.selected),
			)

			wantText := ""
			wantQuantity := "18446744073709551620"

			if tc.selected {
				wantText = "accepted"
				wantQuantity = "18446744073709551619"
			}

			protectedProofCheck(
				t, frame, "description",
				valueFromText(wantText),
			)

			protectedProofCheck(
				t, frame, "quantity",
				protectedProofInteger(t, wantQuantity),
			)

			if captureSigilBinding(
				frame.sigils, "input",
			) != inputBefore {
				t.Fatal("protected input identity changed")
			}

			if output.Len() != 0 {
				t.Fatal("protected branch emitted output")
			}

			for _, name := range []string{
				"decision", "description", "quantity",
			} {
				e.instruction(
					canonical.Instruction{
						Kind:       canonical.Communication,
						Expression: protectedProofReference(name),
					},
					frame,
				)
			}

			wantOutput :=
				sicRedacted + "\n" +
					sicRedacted + "\n" +
					sicRedacted + "\n"

			if output.String() != wantOutput ||
				e.steps != conditionCost+13 {
				t.Fatal("public trace differs")
			}
		})
	}
}

func TestCanonicalProtectedProofIntegerOperators(t *testing.T) {
	for _, tc := range []struct {
		operator string
		expected [3]bool
	}{
		{
			canonical.OpEqual,
			[3]bool{false, true, false},
		},
		{
			canonical.OpNotEqual,
			[3]bool{true, false, true},
		},
		{
			canonical.OpLess,
			[3]bool{true, false, false},
		},
		{
			canonical.OpLessEqual,
			[3]bool{true, true, false},
		},
		{
			canonical.OpGreater,
			[3]bool{false, false, true},
		},
		{
			canonical.OpGreaterEqual,
			[3]bool{false, true, true},
		},
	} {
		t.Run(tc.operator, func(t *testing.T) {
			for index, raw := range []string{
				"18446744073709551616",
				"18446744073709551617",
				"18446744073709551618",
			} {
				frame := newCanonicalFrame(nil)

				storeSigilBinding(
					frame.sigils, "n",
					canonicalEntry(
						protectedProofInteger(t, raw),
					),
					true,
				)

				storeSigilBinding(
					frame.sigils, "result",
					canonicalEntry(valueFromBoolean(false)),
					true,
				)

				instruction := protectedProofConditional(
					protectedProofCompare(
						tc.operator,
						protectedProofReference("n"),
						protectedProofAtom(
							canonical.IntegerExpression,
							"18446744073709551617",
						),
					),
					[]canonical.Instruction{
						protectedProofMutation(
							"result",
							canonical.BooleanExpression,
							"TRUE",
						),
					},
					[]canonical.Instruction{
						protectedProofMutation(
							"result",
							canonical.BooleanExpression,
							"FALSE",
						),
					},
				)

				e := &canonicalExecutor{}

				e.instruction(instruction, frame)

				protectedProofCheck(
					t, frame, "result",
					valueFromBoolean(
						tc.expected[index],
					),
				)

				if e.steps != 6 {
					t.Fatal(
						"comparison cost mismatch",
					)
				}
			}
		})
	}
}

func TestCanonicalProtectedProofUntakenAlternative(t *testing.T) {
	for _, selected := range []bool{false, true} {
		outer := newCanonicalFrame(nil)
		frame := newCanonicalFrame(outer)

		storeSigilBinding(
			frame.sigils, "condition",
			canonicalEntry(valueFromBoolean(selected)),
			true,
		)

		for _, name := range []string{"a", "b"} {
			storeSigilBinding(
				outer.sigils, name,
				canonicalEntry(
					protectedProofInteger(t, "10"),
				),
				true,
			)
		}

		storeSigilBinding(
			frame.sigils, "a",
			canonicalEntry(
				protectedProofInteger(t, "20"),
			),
			true,
		)

		outerBefore := captureSigilBinding(
			outer.sigils, "a",
		)

		aBefore := captureSigilBinding(
			frame.sigils, "a",
		)

		bBefore := captureSigilBinding(
			outer.sigils, "b",
		)

		instruction := protectedProofConditional(
			protectedProofReference("condition"),
			[]canonical.Instruction{
				protectedProofMutation(
					"a", canonical.IntegerExpression, "30",
				),
			},
			[]canonical.Instruction{
				protectedProofMutation(
					"b", canonical.IntegerExpression, "40",
				),
			},
		)

		e := &canonicalExecutor{}

		e.instruction(instruction, frame)

		if e.steps != 4 {
			t.Fatal("unequal alternative accounting")
		}

		if captureSigilBinding(
			outer.sigils, "a",
		) != outerBefore {
			t.Fatal("shadowed outer binding changed")
		}

		if selected {
			protectedProofCheck(
				t, frame, "a",
				protectedProofInteger(t, "30"),
			)

			if captureSigilBinding(
				outer.sigils, "b",
			) != bBefore {
				t.Fatal("untaken alternative executed")
			}
		} else {
			protectedProofCheck(
				t, outer, "b",
				protectedProofInteger(t, "40"),
			)

			if captureSigilBinding(
				frame.sigils, "a",
			) != aBefore {
				t.Fatal("untaken alternative executed")
			}
		}
	}
}

func TestCanonicalProtectedProofBounds(t *testing.T) {
	for _, tc := range []struct {
		name   string
		count  int
		budget int
		code   string
	}{
		{"empty exact", 0, 2, ""},
		{"one exact", 1, 4, ""},
		{"maximum exact", 64, 130, ""},
		{"maximum insufficient", 64, 129, "C1-R001"},
		{"over maximum", 65, 132, "C1-R021"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, selected := range []bool{
				false, true,
			} {
				func() {
					frame := newCanonicalFrame(nil)

					storeSigilBinding(
						frame.sigils, "condition",
						canonicalEntry(
							valueFromBoolean(selected),
						),
						true,
					)

					storeSigilBinding(
						frame.sigils, "result",
						canonicalEntry(
							protectedProofInteger(t, "0"),
						),
						true,
					)

					first := make(
						[]canonical.Instruction,
						tc.count,
					)

					second := make(
						[]canonical.Instruction,
						tc.count,
					)

					for i := range first {
						first[i] = protectedProofMutation(
							"result",
							canonical.IntegerExpression,
							"1",
						)

						second[i] = protectedProofMutation(
							"result",
							canonical.IntegerExpression,
							"2",
						)
					}

					instruction := protectedProofConditional(
						protectedProofReference("condition"),
						first,
						second,
					)

					before := captureSigilBinding(
						frame.sigils, "result",
					)

					e := &canonicalExecutor{
						boundedSteps:  true,
						stepAllowance: tc.budget,
					}

					if tc.code != "" {
						defer func() {
							recovered := recover()

							abort, ok :=
								recovered.(canonicalAbort)

							if !ok ||
								abort.err == nil ||
								abort.err.Code != tc.code {
								t.Fatalf(
									"unexpected consequence: %#v",
									recovered,
								)
							}

							if e.steps != 1 ||
								captureSigilBinding(
									frame.sigils, "result",
								) != before {
								t.Fatal(
									"rejection was not pre-effect",
								)
							}
						}()

						e.instruction(instruction, frame)
						return
					}

					e.instruction(instruction, frame)

					if e.steps != 2+2*tc.count {
						t.Fatal("bound accounting changed")
					}

					want := "0"

					if tc.count != 0 {
						want = "2"

						if selected {
							want = "1"
						}
					}

					protectedProofCheck(
						t, frame, "result",
						protectedProofInteger(t, want),
					)
				}()
			}
		})
	}
}
