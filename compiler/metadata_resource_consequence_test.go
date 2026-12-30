package compiler

import (
	"bytes"
	"context"
	"errors"
	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
	"io"
	"math/big"
	"strings"
	"testing"
	"time"
)

func q36Ref(n string) *canonical.Expression {
	return &canonical.Expression{Kind: canonical.ReferenceExpression, Value: n}
}
func q36Binary(op string) *canonical.Expression {
	return &canonical.Expression{Kind: canonical.BinaryExpression, Operator: op, Left: q36Ref("a"), Right: q36Ref("b")}
}
func q36Unary(k canonical.ExpressionKind, v, op string) *canonical.Expression {
	return &canonical.Expression{Kind: k, Value: v, Operator: op, Right: q36Ref("a")}
}
func q36Extract(d string) *canonical.Expression {
	return &canonical.Expression{Kind: canonical.StructuredExtractionExpression, Value: d, Left: q36Ref("a"), Right: q36Ref("b")}
}
func q36Construct() *canonical.Expression {
	return &canonical.Expression{Kind: canonical.FractionExpression, Left: q36Ref("a"), Right: q36Ref("b")}
}
func q36Fraction(t *testing.T, a, b sicInteger) sicValue {
	t.Helper()
	f, err := fractionFromIntegers(a, b)
	if err != nil {
		t.Fatal(err)
	}
	v, err := valueFromFraction(f)
	if err != nil {
		t.Fatal(err)
	}
	return v
}
func q36JSON(t *testing.T, raw string) sicValue {
	t.Helper()
	v, err := interpretStructuredJSON(raw, nil)
	if err != nil {
		t.Fatal(err)
	}
	return v
}
func q36Same(a, b *observationMetadata) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
func q36Frame(a, b sicValue) *canonicalFrame {
	f := newCanonicalFrame(nil)
	storeSigilBinding(f.sigils, "a", canonicalEntry(a), false)
	if b.kind != valueInvalid {
		storeSigilBinding(f.sigils, "b", canonicalEntry(b), false)
	}
	return f
}
func q36Run(e *canonicalExecutor, x *canonical.Expression, f *canonicalFrame) (out expressionOutcome, failure *CanonicalRuntimeError) {
	defer func() {
		if r := recover(); r != nil {
			a, ok := r.(canonicalAbort)
			if !ok || a.err == nil {
				panic(r)
			}
			failure = a.err
		}
	}()
	return e.evaluateOutcome(x, f), nil
}

type q36Case struct {
	name string
	expr *canonical.Expression
	a, b sicValue
	code string
}

func q36Cases(t *testing.T) []q36Case {
	t.Helper()
	i, s, z := valueFromInt64, valueFromText, sicValue{}
	f := q36Fraction(t, integerFromInt64(2), integerFromInt64(3))
	whole := q36Fraction(t, integerFromInt64(6), integerFromInt64(2))
	two := q36Fraction(t, integerFromInt64(2), integerFromInt64(1))
	n := new(big.Int).Lsh(big.NewInt(1), uint(sicIntegerMaxBits))
	n.Sub(n, big.NewInt(1))
	largest, err := integerFromBig(n)
	if err != nil {
		t.Fatal(err)
	}
	largeFraction := q36Fraction(t, largest, integerFromInt64(1))
	codex, litany := q36JSON(t, `{"value":7}`), q36JSON(t, `[7,8]`)
	deep := strings.Repeat("[", structuredMaxDepth+1) + "0" + strings.Repeat("]", structuredMaxDepth+1)
	return []q36Case{
		{"integer addition", q36Binary(canonical.OpAdd), i(7), i(2), ""},
		{"integer subtraction", q36Binary(canonical.OpSubtract), i(7), i(2), ""},
		{"integer multiplication", q36Binary(canonical.OpMultiply), i(7), i(2), ""},
		{"integer division", q36Binary(canonical.OpDivide), i(7), i(2), ""},
		{"integer remainder", q36Binary(canonical.OpRemainder), i(7), i(2), ""},
		{"integer negation", q36Unary(canonical.UnaryExpression, "", canonical.OpNegate), i(7), z, ""},
		{"fraction construction", q36Construct(), i(2), i(3), ""},
		{"fraction arithmetic", q36Binary(canonical.OpMultiply), f, f, ""},
		{"exact conversion", q36Unary(canonical.ExactIntegerExpression, "", ""), whole, z, ""},
		{"text concatenation", q36Binary(canonical.OpAdd), s("SIC"), s(" LANG"), ""},
		{"text transformation", q36Unary(canonical.TextOperationExpression, "", "UPPER"), s("sic"), z, ""},
		{"text realization", q36Unary(canonical.TextRealizationExpression, "", ""), i(42), z, ""},
		{"json refinement", q36Unary(canonical.JSONRefinementExpression, "", ""), s(`{"value":7}`), z, ""},
		{"codex interpretation", q36Unary(canonical.JSONInterpretationExpression, "CODEX", ""), s(`{"value":7}`), z, ""},
		{"litany interpretation", q36Unary(canonical.JSONInterpretationExpression, "LITANY", ""), s(`[7,8]`), z, ""},
		{"codex inscription", q36Unary(canonical.JSONInscriptionExpression, "", ""), codex, z, ""},
		{"litany inscription", q36Unary(canonical.JSONInscriptionExpression, "", ""), litany, z, ""},
		{"codex extraction", q36Extract("INTEGER"), s("value"), codex, ""},
		{"litany extraction", q36Extract("INTEGER"), i(0), litany, ""},
		{"collection count", q36Unary(canonical.CollectionCountExpression, "", ""), codex, z, ""},
		{"collection keys", q36Unary(canonical.CollectionKeysExpression, "", ""), codex, z, ""},
		{"collection merge", &canonical.Expression{Kind: canonical.CollectionMergeExpression, Left: q36Ref("a"), Right: q36Ref("b")}, codex, codex, ""},

		{"integer ceiling", q36Binary(canonical.OpMultiply), valueFromInteger(largest), i(2), "C1-R001"},
		{"zero divisor", q36Binary(canonical.OpDivide), i(7), i(0), "C1-R010"},
		{"zero remainder divisor", q36Binary(canonical.OpRemainder), i(7), i(0), "C1-R010"},
		{"fraction ceiling", q36Binary(canonical.OpMultiply), largeFraction, two, "C1-R001"},
		{"fraction zero divisor", q36Construct(), i(2), i(0), "C1-R010"},
		{"inexact conversion", q36Unary(canonical.ExactIntegerExpression, "", ""), f, z, "C1-R003"},
		{"text ceiling", q36Binary(canonical.OpAdd), s(strings.Repeat("x", canonicalMaxTextBytes)), s("y"), "C1-R001"},
		{"structured depth ceiling", q36Unary(canonical.JSONInterpretationExpression, "LITANY", ""), s(deep), z, "C1-R001"},
		{"invalid json", q36Unary(canonical.JSONInterpretationExpression, "CODEX", ""), s("{"), z, "C1-R008"},
		{"missing codex member", q36Extract("INTEGER"), s("missing"), codex, "C1-R008"},
		{"litany index consequence", q36Extract("INTEGER"), i(2), litany, "C1-R008"},
		{"member domain mismatch", q36Extract("BOOLEAN"), s("value"), codex, "C1-R008"},
	}
}
func TestMetadataResourceContinuationSuccess(t *testing.T) {
	now := time.Now()
	old := newObservationMetadata("SIMULATED", now.Add(-time.Minute), time.Second, true)
	fresh := newObservationMetadata("MEASURED", now, time.Hour, true)
	for _, c := range q36Cases(t) {
		if c.code != "" {
			continue
		}
		t.Run(c.name, func(t *testing.T) {
			base := &canonicalExecutor{}
			plain, fail := q36Run(base, c.expr, q36Frame(c.a, c.b))
			if fail != nil || base.reachabilityObservation != nil {
				t.Fatalf("independent execution: %v", fail)
			}
			a, b := c.a, c.b
			a.observation = old
			want := old
			if b.kind != valueInvalid {
				b.observation = fresh
				want = combineObservationMetadata(old, fresh)
			}
			e := &canonicalExecutor{}
			out, fail := q36Run(e, c.expr, q36Frame(a, b))
			if fail != nil {
				t.Fatal(fail)
			}
			if !out.value.identical(plain.value) || out.tainted != plain.tainted || e.steps != base.steps {
				t.Fatal("identity or charge changed")
			}
			if !q36Same(out.value.observation, want) || !q36Same(e.reachabilityObservation, want) {
				t.Fatal("provenance lost")
			}
			if e.controlObservation != nil || e.expressionObservation != nil {
				t.Fatal("active scope contamination")
			}
			if !errors.Is(e.valueObservationPublicationError(valueFromText("SERVICE READY"), now), errObservationStale) {
				t.Fatal("expired continuation publishable")
			}
		})
	}
}
func TestMetadataResourceConsequenceFailure(t *testing.T) {
	dep := newObservationMetadata("SIMULATED", time.Now(), time.Hour, true)
	for _, c := range q36Cases(t) {
		if c.code == "" {
			continue
		}
		t.Run(c.name, func(t *testing.T) {
			base := &canonicalExecutor{}
			_, plain := q36Run(base, c.expr, q36Frame(c.a, c.b))
			if plain == nil || plain.Code != c.code {
				t.Fatalf("baseline consequence: %v", plain)
			}
			a := c.a
			a.observation = dep
			e := &canonicalExecutor{}
			_, fail := q36Run(e, c.expr, q36Frame(a, c.b))
			if fail == nil || fail.Code != plain.Code || fail.Error() != plain.Error() || e.steps != base.steps {
				t.Fatalf("consequence changed: %v", fail)
			}
			if !q36Same(fail.observation, dep) {
				t.Fatal("failure provenance lost")
			}
			if e.controlObservation != nil || e.expressionObservation != nil {
				t.Fatal("failed expression retained active scope")
			}
		})
	}
}
func TestMetadataResourceContinuationPrecision(t *testing.T) {
	dep := newObservationMetadata("SIMULATED", time.Now(), time.Hour, true)
	a := valueFromInt64(3)
	a.observation = dep
	frame := q36Frame(a, valueFromInt64(2))
	e := &canonicalExecutor{}
	e.evaluateOutcome(q36Ref("a"), frame)
	if e.reachabilityObservation != nil {
		t.Fatal("reference acquired continuation")
	}
	x := &canonical.Expression{Kind: canonical.BinaryExpression, Operator: canonical.OpEqual, Left: q36Ref("a"), Right: &canonical.Expression{Kind: canonical.BinaryExpression, Operator: canonical.OpAdd, Left: q36Ref("b"), Right: &canonical.Expression{Kind: canonical.IntegerExpression, Value: "1"}}}
	result := e.evaluateOutcome(x, frame).value
	if !q36Same(result.observation, dep) || !q36Same(e.observation, dep) {
		t.Fatal("comparison or history dependency lost")
	}
	if e.reachabilityObservation != nil {
		t.Fatal("sibling contaminated independent arithmetic")
	}
}
func TestMetadataResourceContinuationShortCircuit(t *testing.T) {
	l := newObservationMetadata("MEASURED", time.Now(), time.Hour, true)
	r := newObservationMetadata("SIMULATED", time.Unix(1000, 0), time.Second, true)
	for _, op := range []string{canonical.OpAnd, canonical.OpOr} {
		for _, left := range []bool{false, true} {
			a, b := valueFromBoolean(left), valueFromBoolean(true)
			a.observation = l
			b.observation = r
			e := &canonicalExecutor{}
			result := e.evaluateOutcome(q36Binary(op), q36Frame(a, b)).value
			skipped := (op == canonical.OpAnd && !left) || (op == canonical.OpOr && left)
			steps, want := 3, combineObservationMetadata(l, r)
			if skipped {
				steps = 2
				want = l
			}
			if e.steps != steps || !q36Same(result.observation, want) || !q36Same(e.reachabilityObservation, l) {
				t.Fatal("short circuit behavior changed")
			}
		}
	}
}
func TestMetadataResourceContinuationProtectedAdmission(t *testing.T) {
	frame := q36Frame(valueFromInt64(7), sicValue{})
	storeSigilBinding(frame.sigils, "b", canonicalEntry(valueFromInt64(2)), true)
	e := &canonicalExecutor{}
	_, fail := q36Run(e, q36Binary(canonical.OpDivide), frame)
	if fail == nil || fail.Code != "C1-R021" {
		t.Fatalf("admission changed: %v", fail)
	}
	if e.steps != 0 || e.reachabilityObservation != nil {
		t.Fatal("protected divisor evaluated")
	}
}
func TestMetadataResourceContinuationCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	e := &canonicalExecutor{lifetime: newExecutionLifetime(ctx)}
	_, fail := q36Run(e, q36Binary(canonical.OpMultiply), q36Frame(valueFromInt64(2), valueFromInt64(3)))
	if fail == nil || fail.Code != "C1-R018" {
		t.Fatalf("cancellation changed: %v", fail)
	}
	if e.steps != 0 || e.reachabilityObservation != nil {
		t.Fatal("cancelled expression acquired state")
	}
}
func TestMetadataResourceContinuationPublication(t *testing.T) {
	stale := newObservationMetadata("SIMULATED", time.Unix(1000, 0), time.Second, true)
	for _, kind := range []canonical.InstructionKind{canonical.Return, canonical.Communication, canonical.DiagnosticObservation} {
		a := valueFromInt64(7)
		a.observation = stale
		var output bytes.Buffer
		e := &canonicalExecutor{lifetime: newExecutionLifetime(context.Background()), output: &output}
		frame := q36Frame(a, valueFromInt64(2))
		e.evaluateOutcome(q36Binary(canonical.OpMultiply), frame)
		x := &canonical.Expression{Kind: canonical.TextExpression, Value: "SERVICE READY"}
		if e.evaluateOutcome(x, frame).value.observation != nil {
			t.Fatal("independent value contaminated")
		}
		// Fixture-only isolation of the continuation gate.
		e.observation = nil
		func() {
			defer func() {
				a, ok := recover().(canonicalAbort)
				if !ok || a.err == nil || a.err.Code != "C1-R020" {
					t.Fatal("continuation publication not rejected")
				}
			}()
			e.instruction(canonical.Instruction{Kind: kind, Expression: x}, frame)
		}()
		if output.Len() != 0 {
			t.Fatal("rejection emitted output")
		}
	}
}
func TestMetadataResourceContinuationWorkChoir(t *testing.T) {
	dep := newObservationMetadata("SIMULATED", time.Now(), time.Hour, true)
	for _, collective := range []bool{false, true} {
		a := valueFromInt64(7)
		a.observation = dep
		frame := q36Frame(a, sicValue{})
		work := &canonical.Undertaking{Name: "ResourceCompute", Parameters: []canonical.Parameter{{Name: "a", Type: "INTEGER"}}, Body: []canonical.Instruction{{Kind: canonical.Establishment, Name: "discarded", Type: "INTEGER", Expression: &canonical.Expression{Kind: canonical.BinaryExpression, Operator: canonical.OpMultiply, Left: q36Ref("a"), Right: &canonical.Expression{Kind: canonical.IntegerExpression, Value: "2"}}}}}
		e := &canonicalExecutor{lifetime: newExecutionLifetime(context.Background()), output: io.Discard, works: map[string]*canonical.Undertaking{work.Name: work}}
		call := canonical.Instruction{Kind: canonical.Invocation, Name: work.Name, Arguments: []*canonical.Expression{q36Ref("a")}}
		if collective {
			e.instruction(canonical.Instruction{Kind: canonical.ChoirBlock, Body: []canonical.Instruction{call, call}}, frame)
		} else {
			e.instruction(call, frame)
		}
		if !q36Same(e.reachabilityObservation, dep) || e.controlObservation != nil || e.expressionObservation != nil {
			t.Fatal("WORK or CHOIR boundary lost provenance")
		}
		if _, _, ok := frame.resolve("discarded"); ok {
			t.Fatal("local computation escaped")
		}
	}
}
