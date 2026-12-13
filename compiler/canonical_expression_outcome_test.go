package compiler

import (
	"context"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestCanonicalExpressionOutcomeIdentity(t *testing.T) {
	outer := newCanonicalFrame(nil)
	inner := newCanonicalFrame(outer)
	n, err := parseInteger("18446744073709551617")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name  string
		value sicValue
	}{
		{"integer", valueFromInteger(n)},
		{"text", valueFromText("")},
		{"boolean", valueFromBoolean(false)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			storeSigilBinding(outer.sigils, tc.name, canonicalEntry(tc.value), false)
			storeSigilBinding(inner.sigils, tc.name, canonicalEntry(tc.value), true)
			before := captureSigilBinding(inner.sigils, tc.name)
			e := &canonicalExecutor{}
			got := e.evaluateOutcome(&canonical.Expression{Kind: canonical.ReferenceExpression, Value: tc.name}, inner)
			if !got.tainted || !got.value.identical(tc.value) || e.steps != 1 {
				t.Fatal("protected reference outcome changed")
			}
			if tc.name == "integer" {
				i, ok := got.value.asInteger()
				if !ok || i.large != n.large {
					t.Fatal("retained expanded integer reconstructed")
				}
			}
			var argument canonicalArgument = got
			if !argument.tainted || !argument.value.identical(got.value) ||
				captureSigilBinding(inner.sigils, tc.name) != before {
				t.Fatal("argument transfer or storage identity changed")
			}
			public := e.evaluateOutcome(&canonical.Expression{Kind: canonical.ReferenceExpression, Value: tc.name}, outer)
			if public.tainted || !public.value.identical(tc.value) {
				t.Fatal("public reference classification changed")
			}
		})
	}
}

func TestCanonicalExpressionOutcomePropagation(t *testing.T) {
	frame := newCanonicalFrame(nil)
	storeSigilBinding(frame.sigils, "n", canonicalEntry(valueFromInteger(integerFromInt64(7))), true)
	storeSigilBinding(frame.sigils, "flag", canonicalEntry(valueFromBoolean(true)), true)
	storeSigilBinding(frame.sigils, "text", canonicalEntry(valueFromText("a")), true)
	ref := func(name string) *canonical.Expression {
		return &canonical.Expression{Kind: canonical.ReferenceExpression, Value: name}
	}
	lit := func(kind canonical.ExpressionKind, value string) *canonical.Expression {
		return &canonical.Expression{Kind: kind, Value: value}
	}
	binary := func(op string, left, right *canonical.Expression) *canonical.Expression {
		return &canonical.Expression{Kind: canonical.BinaryExpression, Operator: op, Left: left, Right: right}
	}
	for _, tc := range []struct {
		name    string
		expr    *canonical.Expression
		want    sicValue
		tainted bool
		steps   int
	}{
		{"add", binary(canonical.OpAdd, ref("n"), lit(canonical.IntegerExpression, "3")), valueFromInteger(integerFromInt64(10)), true, 3},
		{"compare", binary(canonical.OpGreater, ref("n"), lit(canonical.IntegerExpression, "3")), valueFromBoolean(true), true, 3},
		{"concat", binary(canonical.OpAdd, ref("text"), lit(canonical.TextExpression, "b")), valueFromText("ab"), true, 3},
		{"negate", &canonical.Expression{Kind: canonical.UnaryExpression, Operator: canonical.OpNegate, Right: ref("n")}, valueFromInteger(integerFromInt64(-7)), true, 2},
		{"not", &canonical.Expression{Kind: canonical.UnaryExpression, Operator: canonical.OpNot, Right: ref("flag")}, valueFromBoolean(false), true, 2},
		{"text realization", &canonical.Expression{Kind: canonical.TextRealizationExpression, Right: ref("n")}, valueFromText("7"), true, 2},
		{"protected short circuit", binary(canonical.OpOr, ref("flag"), lit(canonical.BooleanExpression, "FALSE")), valueFromBoolean(true), true, 3},
		{"public short circuit", binary(canonical.OpAnd, lit(canonical.BooleanExpression, "FALSE"), ref("flag")), valueFromBoolean(false), false, 2},
		{"evaluated right", binary(canonical.OpAnd, lit(canonical.BooleanExpression, "TRUE"), ref("flag")), valueFromBoolean(true), true, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := &canonicalExecutor{}
			got := e.evaluateOutcome(tc.expr, frame)
			if !got.value.identical(tc.want) || got.tainted != tc.tainted || e.steps != tc.steps {
				t.Fatalf("outcome or evaluation accounting changed: tainted=%v steps=%d", got.tainted, e.steps)
			}
		})
	}
}

func TestCanonicalExpressionOutcomeRejection(t *testing.T) {
	for _, tc := range []struct {
		name string
		code string
	}{
		{"invalid shadow", "C1-R004"},
		{"missing", "C1-R004"},
		{"budget", "C1-R001"},
		{"cancelled", "C1-R018"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			outer := newCanonicalFrame(nil)
			inner := newCanonicalFrame(outer)
			writeSigilInteger(outer.sigils, "n", integerFromInt64(7))
			e := &canonicalExecutor{}
			expr := &canonical.Expression{Kind: canonical.ReferenceExpression, Value: "n"}
			switch tc.name {
			case "invalid shadow":
				writeSigilEntry(inner.sigils, "n", "7")
			case "missing":
				expr.Value = "missing"
			case "budget":
				e.boundedSteps = true
				e.stepAllowance = 1
				e.steps = 1
			case "cancelled":
				ctx, cancel := context.WithCancel(context.Background())
				cancel()
				e.lifetime = newExecutionLifetime(ctx)
			}
			defer func() {
				abort, ok := recover().(canonicalAbort)
				if !ok || abort.err.Code != tc.code {
					t.Fatalf("expected %s, got %#v", tc.code, abort)
				}
			}()
			e.evaluateOutcome(expr, inner)
		})
	}
}

func TestCanonicalExpressionOutcomePublication(t *testing.T) {
	source := canonicalTestHeader + `
WORK Inspect WITH SIGIL n AS INTEGER:
    SAY: n + 3
CEASE WORK.
WORK MAIN:
    INVISIBLE SIGIL n BE 7
    SIGIL derived BE n + 3
    SAY: derived
    SUMMON WORK Inspect WITH SIGIL derived
    SAY: 10
CEASE WORK.
`
	canonicalExecuteFixture(t, source, sicRedacted+"\n"+sicRedacted+"\n10\n")
}
