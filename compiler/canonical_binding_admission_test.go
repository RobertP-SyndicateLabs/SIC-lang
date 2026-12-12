package compiler

import (
	"context"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestCanonicalBindingAdmissionAtomicity(t *testing.T) {
	for _, tc := range []struct {
		name  string
		code  string
		steps int
	}{
		{"missing", "C1-R004", 1},
		{"invalid shadow", "C1-R004", 1},
		{"type mismatch", "C1-R003", 2},
		{"readonly", "C1-R003", 2},
		{"protected mismatch", "C1-R003", 2},
		{"zero divisor", "C1-R010", 4},
		{"budget", "C1-R001", 1},
		{"cancelled", "C1-R018", 0},
		{"temporary mismatch", "C1-R003", 2},
		{"missing lifetime", "C1-R011", 2},
		{"duplicate", "C1-R002", 2},
		{"context collision", "C1-R002", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			outer := newCanonicalFrame(nil)
			outer.context = make(map[string]bool)
			frame := newCanonicalFrame(outer)
			frame.beginLifetime()

			storeSigilBinding(
				outer.sigils, "n",
				canonicalEntry(
					valueFromInteger(integerFromInt64(120)),
				),
				true,
			)

			storeSigilBinding(
				frame.sigils, "protectedText",
				canonicalEntry(valueFromText("specimen")),
				true,
			)

			storeSigilBinding(
				frame.sigils, "protectedNumber",
				canonicalEntry(
					valueFromInteger(integerFromInt64(7)),
				),
				true,
			)

			frame.captureTemporary(frame, "existing")

			ledger := frame.temporary[frame.sigils]
			ledgerBefore := len(ledger)

			e := &canonicalExecutor{}

			ins := canonical.Instruction{
				Kind: canonical.Mutation,
				Name: "n",
				Expression: &canonical.Expression{
					Kind:  canonical.IntegerExpression,
					Value: "35",
				},
			}

			switch tc.name {
			case "missing":
				ins.Name = "missing"

			case "invalid shadow":
				writeSigilEntry(frame.sigils, "n", "raw")

			case "type mismatch":
				ins.Expression = &canonical.Expression{
					Kind:  canonical.TextExpression,
					Value: "wrong",
				}

			case "readonly":
				outer.context["n"] = true
				ins.Expression = &canonical.Expression{
					Kind:  canonical.ReferenceExpression,
					Value: "protectedNumber",
				}

			case "protected mismatch":
				storeSigilBinding(
					frame.sigils, "n",
					canonicalEntry(
						valueFromInteger(integerFromInt64(120)),
					),
					false,
				)

				ins.Expression = &canonical.Expression{
					Kind:  canonical.ReferenceExpression,
					Value: "protectedText",
				}

			case "zero divisor":
				ins.Expression = &canonical.Expression{
					Kind:     canonical.BinaryExpression,
					Operator: canonical.OpDivide,
					Left:     ins.Expression,
					Right: &canonical.Expression{
						Kind:  canonical.IntegerExpression,
						Value: "0",
					},
				}

			case "budget":
				e.boundedSteps = true
				e.stepAllowance = 1

			case "cancelled":
				ctx, cancel := context.WithCancel(
					context.Background(),
				)
				cancel()
				e.lifetime = newExecutionLifetime(ctx)

			case "temporary mismatch":
				ins.Kind = canonical.Establishment
				ins.Ephemeral = true
				ins.Expression = &canonical.Expression{
					Kind:  canonical.TextExpression,
					Value: "wrong",
				}

			case "missing lifetime":
				ins.Kind = canonical.Establishment
				ins.Ephemeral = true
				frame.temporary = nil

			case "duplicate":
				ins.Kind = canonical.Establishment

			case "context collision":
				ins.Kind = canonical.Establishment
				outer.context["n"] = true
			}

			type observedBinding struct {
				table sigilTable
				name  string
			}

			observed := []observedBinding{
				{outer.sigils, "n"},
				{frame.sigils, "n"},
				{frame.sigils, "missing"},
				{outer.sigils, "missing"},
				{frame.sigils, "protectedText"},
				{frame.sigils, "protectedNumber"},
				{frame.sigils, "existing"},
			}

			before := make([]bindingSnapshot, len(observed))

			for i, item := range observed {
				before[i] = captureSigilBinding(
					item.table, item.name,
				)
			}

			scopesBefore := len(frame.temporary)

			defer func() {
				recovered := recover()

				abort, ok := recovered.(canonicalAbort)

				if !ok || abort.err.Code != tc.code {
					t.Fatalf(
						"expected %s, got %#v",
						tc.code, recovered,
					)
				}

				if e.steps != tc.steps {
					t.Fatalf(
						"accounting: got %d want %d",
						e.steps, tc.steps,
					)
				}

				for i, item := range observed {
					after := captureSigilBinding(
						item.table, item.name,
					)

					if after != before[i] {
						t.Fatalf(
							"rejection modified binding %s",
							item.name,
						)
					}
				}

				if len(frame.temporary) != scopesBefore ||
					len(ledger) != ledgerBefore {
					t.Fatal(
						"rejection modified lifetime ledger",
					)
				}
			}()

			e.instruction(ins, frame)
		})
	}
}

func TestCanonicalBindingAdmissionRestoration(t *testing.T) {
	outer := newCanonicalFrame(nil)
	frame := newCanonicalFrame(outer)
	frame.beginLifetime()

	storeSigilBinding(
		outer.sigils, "n",
		canonicalEntry(
			valueFromInteger(integerFromInt64(120)),
		),
		true,
	)

	before := captureSigilBinding(outer.sigils, "n")

	e := &canonicalExecutor{}

	e.instruction(
		canonical.Instruction{
			Kind:      canonical.Establishment,
			Name:      "n",
			Ephemeral: true,
			Expression: &canonical.Expression{
				Kind:  canonical.IntegerExpression,
				Value: "35",
			},
		},
		frame,
	)

	got := captureSigilBinding(outer.sigils, "n")

	if !got.hadInvisible ||
		got.entry.canonical == nil ||
		!got.entry.canonical.identical(
			valueFromInteger(integerFromInt64(35)),
		) {
		t.Fatal(
			"temporary publication changed representation or protection",
		)
	}

	e.instruction(
		canonical.Instruction{
			Kind: canonical.Mutation,
			Name: "n",
			Expression: &canonical.Expression{
				Kind:  canonical.IntegerExpression,
				Value: "20",
			},
		},
		frame,
	)

	got = captureSigilBinding(outer.sigils, "n")

	if !got.hadInvisible ||
		got.entry.canonical == nil ||
		!got.entry.canonical.identical(
			valueFromInteger(integerFromInt64(20)),
		) {
		t.Fatal("temporary transformation not preserved")
	}

	frame.restoreLifetime()

	if captureSigilBinding(
		outer.sigils, "n",
	) != before {
		t.Fatal("exact predecessor was not restored")
	}
}
