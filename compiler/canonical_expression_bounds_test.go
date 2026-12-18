package compiler

import (
	"math/big"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestCanonicalResourceBoundProtectedComputation(t *testing.T) {
	maximum := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), sicIntegerMaxBits), big.NewInt(1))
	for _, raw := range []string{"0", "7", "120", maximum.String(), new(big.Int).Neg(maximum).String()} {
		frame := newCanonicalFrame(nil)
		value := protectedProofInteger(t, raw)
		storeSigilBinding(frame.sigils, "n", canonicalEntry(value), true)
		storeSigilBinding(frame.sigils, "result", canonicalEntry(valueFromInt64(0)), true)
		literal := func(s string) *canonical.Expression {
			return protectedProofAtom(canonical.IntegerExpression, s)
		}
		remainder := func() *canonical.Expression {
			return protectedProofCompare(canonical.OpRemainder, protectedProofReference("n"), literal("100"))
		}
		condition := protectedProofCompare(canonical.OpGreater, remainder(), literal("50"))
		mutation := func(s string) canonical.Instruction {
			return canonical.Instruction{
				Kind:       canonical.Mutation,
				Name:       "result",
				Expression: protectedProofCompare(canonical.OpAdd, remainder(), literal(s)),
			}
		}
		instruction := protectedProofConditional(condition, []canonical.Instruction{mutation("3")}, []canonical.Instruction{mutation("4")})
		bound, ok := canonicalBoundedExpression(remainder(), frame)
		if !ok || bound != (canonicalExpressionBound{valueInteger, 7}) {
			t.Fatal("payload-independent remainder bound changed")
		}
		cost, ok := canonicalProtectedConditionalCost(instruction, frame)
		if !ok || cost != 11 {
			t.Fatalf("admission cost %d, admitted %v", cost, ok)
		}
		e := &canonicalExecutor{boundedSteps: true, stepAllowance: 12}
		e.instruction(instruction, frame)
		n, _ := value.asInteger()
		rem, err := n.rem(integerFromInt64(100))
		if err != nil {
			t.Fatal(err)
		}
		offset := int64(4)
		if rem.cmp(integerFromInt64(50)) > 0 {
			offset = 3
		}
		want, err := rem.add(integerFromInt64(offset))
		if err != nil {
			t.Fatal(err)
		}
		protectedProofCheck(t, frame, "result", valueFromInteger(want))
		if e.steps != 12 {
			t.Fatal("computed protected accounting mismatch")
		}
	}
}

func TestCanonicalResourceBoundRejectsUnprovenShapes(t *testing.T) {
	frame := newCanonicalFrame(nil)
	storeSigilBinding(frame.sigils, "n", canonicalEntry(valueFromInt64(7)), true)
	storeSigilBinding(frame.sigils, "text", canonicalEntry(valueFromText("")), true)
	literal := func(s string) *canonical.Expression {
		return protectedProofAtom(canonical.IntegerExpression, s)
	}
	for _, expression := range []*canonical.Expression{
		protectedProofCompare(canonical.OpAdd, protectedProofReference("n"), literal("1")),
		protectedProofCompare(canonical.OpSubtract, protectedProofReference("n"), literal("1")),
		protectedProofCompare(canonical.OpMultiply, protectedProofReference("n"), literal("2")),
		protectedProofCompare(canonical.OpDivide, literal("100"), protectedProofReference("n")),
		protectedProofCompare(canonical.OpRemainder, protectedProofReference("n"), literal("0")),
		protectedProofCompare(canonical.OpAdd, protectedProofReference("text"), protectedProofAtom(canonical.TextExpression, "a")),
		protectedProofCompare(canonical.OpAnd, protectedProofAtom(canonical.BooleanExpression, "TRUE"), protectedProofAtom(canonical.BooleanExpression, "FALSE")),
	} {
		if _, ok := canonicalBoundedExpression(expression, frame); ok {
			t.Fatalf("unproven expression admitted: %s", expression.Operator)
		}
	}
}

func TestCanonicalResourceBoundTotalShapes(t *testing.T) {
	frame := newCanonicalFrame(nil)
	storeSigilBinding(frame.sigils, "n", canonicalEntry(valueFromInt64(7)), true)
	storeSigilBinding(frame.sigils, "text", canonicalEntry(valueFromText("SIC")), true)
	storeSigilBinding(frame.sigils, "flag", canonicalEntry(valueFromBoolean(true)), true)
	literal := func(s string) *canonical.Expression {
		return protectedProofAtom(canonical.IntegerExpression, s)
	}
	for _, expression := range []*canonical.Expression{
		protectedProofReference("n"),
		protectedProofCompare(canonical.OpAdd, protectedProofReference("n"), literal("0")),
		protectedProofCompare(canonical.OpSubtract, literal("0"), protectedProofReference("n")),
		protectedProofCompare(canonical.OpMultiply, protectedProofReference("n"), literal("0")),
		protectedProofCompare(canonical.OpDivide, protectedProofReference("n"), literal("2")),
		protectedProofCompare(canonical.OpAdd, protectedProofReference("text"), protectedProofAtom(canonical.TextExpression, "")),
		{Kind: canonical.UnaryExpression, Operator: canonical.OpNegate, Right: protectedProofReference("n")},
		{Kind: canonical.UnaryExpression, Operator: canonical.OpNot, Right: protectedProofReference("flag")},
		{Kind: canonical.TextRealizationExpression, Right: protectedProofReference("n")},
	} {
		bound, ok := canonicalBoundedExpression(expression, frame)
		if !ok {
			t.Fatal("total expression proof failed")
		}
		cost, ok := canonicalFixedExpressionCost(expression)
		if !ok {
			t.Fatal("fixed cost proof failed")
		}
		e := &canonicalExecutor{}
		got := e.evaluateOutcome(expression, frame)
		if got.value.kind != bound.kind || !got.tainted || e.steps != cost {
			t.Fatal("bound, protection or accounting disagrees with execution")
		}
		if n, ok := got.value.asInteger(); ok && n.bitLen() > bound.size {
			t.Fatal("integer bound violated")
		}
		if s, ok := got.value.asText(); ok && len(s) > bound.size {
			t.Fatal("text bound violated")
		}
	}
}
