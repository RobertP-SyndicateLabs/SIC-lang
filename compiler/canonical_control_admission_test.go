package compiler

import (
	"bytes"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestCanonicalControlAdmissionDifferential(t *testing.T) {
	lit := func(
		kind canonical.ExpressionKind,
		value string,
	) *canonical.Expression {
		return &canonical.Expression{
			Kind:  kind,
			Value: value,
		}
	}

	ref := func(name string) *canonical.Expression {
		return lit(canonical.ReferenceExpression, name)
	}

	binary := func(
		op string,
		left, right *canonical.Expression,
	) *canonical.Expression {
		return &canonical.Expression{
			Kind:     canonical.BinaryExpression,
			Operator: op,
			Left:     left,
			Right:    right,
		}
	}

	for _, scenario := range []string{
		"conditional",
		"division",
		"later alternative",
		"short circuit",
		"iteration",
		"consequence",
	} {
		t.Run(scenario, func(t *testing.T) {
			for index, n := range []int64{0, 1, 7, 120} {
				func() {
					frame := newCanonicalFrame(nil)

					storeSigilBinding(
						frame.sigils, "n",
						canonicalEntry(
							valueFromInteger(integerFromInt64(n)),
						),
						true,
					)

					storeSigilBinding(
						frame.sigils, "status",
						canonicalEntry(
							valueFromInteger(integerFromInt64(0)),
						),
						false,
					)

					message := []string{
						"Alpha", "Beta", "Gamma", "Delta",
					}[index]

					storeSigilBinding(
						frame.sigils, "message",
						canonicalEntry(valueFromText(message)),
						true,
					)

					before := captureSigilBinding(
						frame.sigils, "status",
					)

					nBefore := captureSigilBinding(
						frame.sigils, "n",
					)

					messageBefore := captureSigilBinding(
						frame.sigils, "message",
					)

					var output bytes.Buffer

					e := &canonicalExecutor{
						output: &output,
					}

					condition := binary(
						canonical.OpGreater,
						ref("n"),
						lit(canonical.IntegerExpression, "5"),
					)

					body := []canonical.Instruction{
						{
							Kind: canonical.Mutation,
							Name: "status",
							Expression: lit(
								canonical.IntegerExpression, "1",
							),
						},
						{
							Kind: canonical.Communication,
							Expression: lit(
								canonical.TextExpression, "effect",
							),
						},
					}

					ins := canonical.Instruction{
						Kind: canonical.Conditional,
						Branches: []canonical.Branch{
							{
								Condition: condition,
								Body:      body,
							},
						},
					}

					wantSteps := 1

					switch scenario {
					case "division":
						ins.Branches[0].Condition = binary(
							canonical.OpGreater,
							binary(
								canonical.OpDivide,
								lit(canonical.IntegerExpression, "100"),
								ref("n"),
							),
							lit(canonical.IntegerExpression, "5"),
						)

					case "later alternative":
						ins.Branches = append(
							[]canonical.Branch{
								{
									Condition: lit(
										canonical.BooleanExpression, "TRUE",
									),
									Body: body,
								},
							},
							ins.Branches...,
						)

					case "short circuit":
						ins.Branches[0].Condition = binary(
							canonical.OpOr,
							lit(canonical.BooleanExpression, "TRUE"),
							condition,
						)

					case "iteration":
						ins = canonical.Instruction{
							Kind:       canonical.Iteration,
							Expression: condition,
							Body:       body,
						}
						wantSteps = 2

					case "consequence":
						ins = canonical.Instruction{
							Kind:       canonical.Failure,
							Expression: ref("message"),
						}
					}

					defer func() {
						recovered := recover()

						abort, ok := recovered.(canonicalAbort)

						if !ok || abort.err == nil {
							t.Fatalf(
								"expected protected rejection: %#v",
								recovered,
							)
						}

						if abort.err.Code != "C1-R021" {
							t.Fatalf(
								"unexpected diagnostic: %s",
								abort.err.Code,
							)
						}

						if abort.err.Cause.Error() !=
							"protected control requires governed admission" {
							t.Fatal("nonuniform consequence")
						}

						if e.steps != wantSteps {
							t.Fatalf(
								"premature evaluation: %d",
								e.steps,
							)
						}

						if output.Len() != 0 {
							t.Fatal("rejected control emitted output")
						}

						if captureSigilBinding(
							frame.sigils, "status",
						) != before ||
							captureSigilBinding(
								frame.sigils, "n",
							) != nBefore ||
							captureSigilBinding(
								frame.sigils, "message",
							) != messageBefore {
							t.Fatal("rejected control changed bindings")
						}
					}()

					e.instruction(ins, frame)
				}()
			}
		})
	}
}

func TestCanonicalControlAdmissionLexicalIdentity(t *testing.T) {
	outer := newCanonicalFrame(nil)
	inner := newCanonicalFrame(outer)

	value := canonicalEntry(
		valueFromInteger(integerFromInt64(7)),
	)

	storeSigilBinding(outer.sigils, "n", value, true)

	expr := &canonical.Expression{
		Kind:  canonical.ReferenceExpression,
		Value: "n",
	}

	if !canonicalProtectedDependency(expr, inner) {
		t.Fatal("protected outer binding missed")
	}

	storeSigilBinding(inner.sigils, "n", value, false)

	if canonicalProtectedDependency(expr, inner) {
		t.Fatal("nearest public binding not respected")
	}
}

func TestCanonicalControlAdmissionPublicPreservation(t *testing.T) {
	frame := newCanonicalFrame(nil)

	storeSigilBinding(
		frame.sigils, "status",
		canonicalEntry(
			valueFromInteger(integerFromInt64(0)),
		),
		false,
	)

	e := &canonicalExecutor{}

	e.instruction(
		canonical.Instruction{
			Kind: canonical.Conditional,
			Branches: []canonical.Branch{
				{
					Condition: &canonical.Expression{
						Kind:     canonical.BinaryExpression,
						Operator: canonical.OpOr,
						Left: &canonical.Expression{
							Kind:  canonical.BooleanExpression,
							Value: "TRUE",
						},
						Right: &canonical.Expression{
							Kind:  canonical.ReferenceExpression,
							Value: "missing",
						},
					},
					Body: []canonical.Instruction{
						{
							Kind: canonical.Mutation,
							Name: "status",
							Expression: &canonical.Expression{
								Kind:  canonical.IntegerExpression,
								Value: "1",
							},
						},
					},
				},
			},
		},
		frame,
	)

	got := captureSigilBinding(frame.sigils, "status")

	if got.hadInvisible ||
		got.entry.canonical == nil ||
		!got.entry.canonical.identical(
			valueFromInteger(integerFromInt64(1)),
		) {
		t.Fatal("public computation changed")
	}

	if e.steps != 5 {
		t.Fatalf("public accounting changed: %d", e.steps)
	}
}
