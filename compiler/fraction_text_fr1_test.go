package compiler

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math/big"
	"math/rand"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

// Independent normalization oracle deliberately does not use big.Rat, the
// fraction storage representation, compiler arithmetic, or the SAY renderer.
func fr1Oracle(n, d *big.Int) string {
	a, b := new(big.Int).Set(n), new(big.Int).Set(d)
	if b.Sign() < 0 {
		a.Neg(a)
		b.Neg(b)
	}
	g := new(big.Int).GCD(nil, nil, a, b)
	a.Quo(a, g)
	b.Quo(b, g)
	return a.String() + "/" + b.String()
}

func TestFR1ExactIndependentOracle(t *testing.T) {
	type pair struct{ n, d *big.Int }
	var cases []pair
	i := big.NewInt
	add := func(a, b *big.Int) { cases = append(cases, pair{a, b}) }
	for n := int64(-16); n <= 16; n++ {
		for d := int64(-16); d <= 16; d++ {
			if d != 0 {
				add(i(n), i(d))
			}
		}
	}
	for _, a := range []string{"-9223372036854775809", "-9223372036854775808", "-9223372036854775807", "9223372036854775807", "9223372036854775808", "9223372036854775809", "0"} {
		n, _ := new(big.Int).SetString(a, 10)
		for _, d := range []int64{-4294967297, -4294967296, -4294967295, -1, 1, 4294967295, 4294967296, 4294967297} {
			add(n, i(d))
		}
	}
	rng := rand.New(rand.NewSource(0x465231))
	for j := 0; j < 192; j++ {
		w := uint(32 + j%8*64)
		lim := new(big.Int).Lsh(i(1), w)
		a := new(big.Int).Rand(rng, lim)
		b := new(big.Int).Rand(rng, lim)
		b.Add(b, i(1))
		if j&1 != 0 {
			a.Neg(a)
		}
		if j&2 != 0 {
			b.Neg(b)
		}
		add(a, b)
	}
	m := new(big.Int).Sub(new(big.Int).Lsh(i(1), 65536), i(1))
	d := new(big.Int).Sub(m, i(1))
	add(new(big.Int).Neg(m), d)
	add(m, d)
	add(i(0), d)
	add(new(big.Int).Neg(d), m)
	inline, expanded, tight := 0, 0, 0
	for j, ab := range cases {
		want := fr1Oracle(ab.n, ab.d)
		src := canonicalFixture(fmt.Sprintf("SIGIL f AS FRACTION BE FRACTION (%s) OVER (%s)\nSIGIL txt AS TEXT BE TEXT(f)\nSAY: txt\nSAY: f", ab.n, ab.d))
		var out bytes.Buffer
		if err := ExecuteCanonical(src, "fr1-oracle.sic", &out); err != nil || out.String() != want+"\n"+want+"\n" {
			t.Fatalf("case %d independent oracle disagreement (error %v, output lengths %d/%d)", j, err, out.Len(), len(want)*2+2)
		}
		// Verify actual retained domain, representation and ownership on the
		// same normalized source components using the typed runtime boundary.
		a, err := parseInteger(ab.n.String())
		if err != nil {
			t.Fatal(err)
		}
		b, err := parseInteger(ab.d.String())
		if err != nil {
			t.Fatal(err)
		}
		f := q36Fraction(t, a, b)
		if f.inlineDenominator == 0 {
			expanded++
		} else {
			inline++
		}
		frame := q36Frame(f, sicValue{})
		before := captureSigilBinding(frame.sigils, "a")
		e := &canonicalExecutor{}
		got, fail := q36Run(e, q36Unary(canonical.TextRealizationExpression, "", ""), frame)
		if fail != nil || got.tainted || got.value.kind != valueText || got.value.s != want || e.steps != 2 || before != captureSigilBinding(frame.sigils, "a") {
			t.Fatalf("typed realization mismatch %d", j)
		}
		if len(want) > 39460 {
			t.Fatal("bound exceeded")
		}
		if len(want) == 39460 {
			tight++
		}
	}
	if inline == 0 || expanded == 0 || tight != 2 {
		t.Fatalf("missing representation/bound controls: %d %d %d", inline, expanded, tight)
	}
	t.Logf("FR1_EXACT_ORACLE cases=%d inline=%d expanded=%d max39460=%d", len(cases), inline, expanded, tight)
}

func TestFR1TransportAndRefusal(t *testing.T) {
	for _, tc := range []struct{ name, body, want, code string }{
		{"identity", "SAY: TEXT(FRACTION 6 OVER 2)\nSAY: TEXT(INTEGER(FRACTION 6 OVER 2))", "3/1\n3\n", ""},
		{"arithmetic", "SAY: TEXT((FRACTION 1 OVER 3) + (FRACTION 1 OVER 6))\nSAY: TEXT(-(FRACTION 1 OVER 2))", "1/2\n-1/2\n", ""},
		{"explicit-wire", "SIGIL f AS FRACTION BE FRACTION -6 OVER 8\nSIGIL wire AS TEXT BE INSCRIBE TEXT(f) AS JSON\nSAY: wire\nSIGIL back AS TEXT BE MANIFEST wire AS JSON TO YIELD TEXT\nSAY: back", "\"-3/4\"\n-3/4\n", ""},
		{"text-not-fraction", "SIGIL f AS TEXT BE MANIFEST \"\\\"1/3\\\"\" AS JSON TO YIELD TEXT\nSAY: f", "1/3\n", ""},
		{"object-not-fraction", "SIGIL f AS CODEX BE MANIFEST \"{\\\"numerator\\\":\\\"1\\\",\\\"denominator\\\":\\\"3\\\"}\" AS JSON TO YIELD CODEX\nSAY: INSCRIBE f AS JSON", "{\"denominator\":\"3\",\"numerator\":\"1\"}\n", ""},
		{"ordinary-refine", "SAY: REFINE JSON FROM \"0.50\"", "0.50\n", ""},
		{"prior-output-zero", "SAY: \"prior\"\nSAY: TEXT(FRACTION 1 OVER 0)", "prior\n", "C1-R010"},
		{"raw-fraction-json", "SAY: INSCRIBE (FRACTION 1 OVER 3) AS JSON", "", "C1-S012"},
		{"typed-fraction-json", "SAY: MANIFEST \"\\\"1/3\\\"\" AS JSON TO YIELD FRACTION", "", "C1-S012"},
		{"typed-fraction-extract", "SIGIL f AS CODEX BE MANIFEST \"{\\\"a\\\":\\\"1/3\\\"}\" AS JSON TO YIELD CODEX\nSAY: EXTRACT \"a\" FROM f TO YIELD FRACTION", "", "C1-S012"},
		{"decimal-json", "SAY: MANIFEST \"0.5\" AS JSON TO YIELD INTEGER", "", "C1-R008"},
		{"exponent-json", "SAY: MANIFEST \"1e0\" AS JSON TO YIELD INTEGER", "", "C1-R008"},
		{"integer-nonwhole", "SAY: TEXT(INTEGER(FRACTION 1 OVER 3))", "", "C1-R003"},
		{"implicit-concat", "SAY: \"f=\" + (FRACTION 1 OVER 3)", "", "C1-S005"},
		{"truth", "SAY: TEXT(TRUE)", "", "C1-S005"},
		{"text", "SAY: TEXT(\"a\")", "", "C1-S005"},
		{"mixed-number", "SAY: TEXT((FRACTION 1 OVER 3) + 1)", "", "C1-S005"},
		{"duplicate-key", "SAY: INSCRIBE (MANIFEST \"{\\\"a\\\":1,\\\"\\\\u0061\\\":2}\" AS JSON TO YIELD CODEX) AS JSON", "", "C1-R008"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			err := ExecuteCanonical(canonicalFixture(tc.body), tc.name+".sic", &out)
			if (tc.code == "" && err != nil) || (tc.code != "" && (err == nil || !strings.Contains(err.Error(), tc.code))) || out.String() != tc.want {
				t.Fatalf("unexpected output %q error %v expected %q %s", out.String(), err, tc.want, tc.code)
			}
		})
	}
}

type fr1PollContext struct {
	context.Context
	count, stop int
}

func (c *fr1PollContext) Err() error {
	c.count++
	if c.stop > 0 && c.count >= c.stop {
		return context.Canceled
	}
	return nil
}

func TestFR1ChargesCancellationAndCommit(t *testing.T) {
	// This untrusted synthetic expression has distinct positions; the charge
	// and cancellation oracle follows the published existing TEXT contract.
	src := canonicalFixture("SIGIL f AS FRACTION BE FRACTION 2 OVER 6\nSIGIL result AS TEXT BE \"old\"\nresult BECOMES TEXT(f)")
	m, err := canonical.Check(src, "fr1-cutoff.sic")
	if err != nil {
		t.Fatal(err)
	}
	mut := m.Works[0].Body[2]
	x := mut.Expression
	for b := 0; b <= 3; b++ {
		f := q36Frame(q36Fraction(t, integerFromInt64(2), integerFromInt64(6)), sicValue{})
		storeSigilBinding(f.sigils, "f", canonicalEntry(q36Fraction(t, integerFromInt64(2), integerFromInt64(6))), false)
		e := &canonicalExecutor{boundedSteps: true, stepAllowance: b}
		out, fail := q36Run(e, x, f)
		if b < 2 {
			wantSpan := x.Span
			if b == 1 {
				wantSpan = x.Right.Span
			}
			if fail == nil || fail.Code != "C1-R001" || fail.Span != wantSpan || e.steps != b {
				t.Fatalf("budget %d: %v steps %d", b, fail, e.steps)
			}
		} else if fail != nil || out.value.s != "1/3" || e.steps != 2 {
			t.Fatal(b, fail, e.steps)
		}
	}
	// Retained fraction: exactly admit, outer/inner charge, reference
	// read lifetime is implementation-specific, post-format lifetime.
	frame := func() *canonicalFrame {
		f := newCanonicalFrame(nil)
		storeSigilBinding(f.sigils, "f", canonicalEntry(q36Fraction(t, integerFromInt64(2), integerFromInt64(6))), false)
		storeSigilBinding(f.sigils, "result", canonicalEntry(valueFromText("old")), false)
		return f
	}
	p := &fr1PollContext{Context: context.Background()}
	f := frame()
	e := &canonicalExecutor{lifetime: newExecutionLifetime(p)}
	fail := h6CostCapture(func() { e.instruction(mut, f) })
	if fail != nil {
		t.Fatal(fail)
	}
	polls := p.count
	if polls < 5 || e.steps != 3 {
		t.Fatalf("missing checkpoint: polls=%d steps=%d", polls, e.steps)
	}
	for at := 1; at <= polls+1; at++ {
		f = frame()
		p = &fr1PollContext{Context: context.Background(), stop: at}
		e = &canonicalExecutor{lifetime: newExecutionLifetime(p)}
		fail = h6CostCapture(func() { e.instruction(mut, f) })
		entry, ok, tainted := readSigilBinding(f.sigils, "result")
		want := "old"
		if at > polls {
			want = "1/3"
		}
		if !ok || tainted || entry.canonical == nil || entry.canonical.s != want {
			t.Fatal("partial commit", at, fail)
		}
		if at <= polls && (fail == nil || fail.Code != "C1-R018") || at > polls && fail != nil {
			t.Fatal("wrong cancellation", at, fail)
		}
	}
	// Integer TEXT baseline and fraction both evaluate a single retained
	// operand and have identical charge/lifetime chronology.
	for _, v := range []sicValue{valueFromInt64(3), q36Fraction(t, integerFromInt64(1), integerFromInt64(3))} {
		p = &fr1PollContext{Context: context.Background()}
		e = &canonicalExecutor{lifetime: newExecutionLifetime(p)}
		_, fail = q36Run(e, q36Unary(canonical.TextRealizationExpression, "", ""), q36Frame(v, sicValue{}))
		if fail != nil || p.count != 4 || e.steps != 2 {
			t.Fatalf("expression checkpoints: %v polls=%d steps=%d", fail, p.count, e.steps)
		}
	}
	p = &fr1PollContext{Context: context.Background(), stop: 1}
	e = &canonicalExecutor{lifetime: newExecutionLifetime(p), boundedSteps: true, stepAllowance: 0}
	_, fail = q36Run(e, x, frame())
	if fail == nil || fail.Code != "C1-R018" || e.steps != 0 {
		t.Fatal("cancellation precedence")
	}
	t.Logf("FR1_CUTOFF budgets=4 mutation_polls=%d cancellation_prefixes=%d", polls, polls+1)
}

func TestFR1ProtectedAndOwnership(t *testing.T) {
	for _, val := range []string{"1", "18446744073709551617"} {
		for _, body := range []string{
			"INVISIBLE SIGIL n BE " + val + "\nSAY: TEXT(FRACTION n OVER 3)",
			"INVISIBLE SIGIL f AS FRACTION BE FRACTION " + val + " OVER 3\nSAY: TEXT(f)",
			"INVISIBLE SIGIL n BE " + val + "\nSAY: TEXT(FRACTION 1 OVER n)",
			"INVISIBLE SIGIL n BE " + val + "\nSAY: TEXT(FRACTION 1 OVER 3) + TEXT(n)",
			"INVISIBLE SIGIL n BE " + val + "\nSAY: FALSE AND (TEXT(FRACTION n OVER 3) EQUALS \"1/3\")",
		} {
			var out bytes.Buffer
			err := ExecuteCanonical(canonicalFixture(body), "fr1-protected.sic", &out)
			if err == nil || !strings.Contains(err.Error(), "C1-R021") || out.Len() != 0 {
				t.Fatalf("protected refusal: %v", err)
			}
		}
	}
	// A stale CHECK metadata annotation on a caller-owned tree cannot
	// confer authority; a forced direct runtime path also rejects taint.
	m, err := canonical.Check(canonicalFixture("SIGIL a BE 1\nSAY: TEXT(1)"), "fr1-stale.sic")
	if err != nil {
		t.Fatal(err)
	}
	x := m.Works[0].Body[1].Expression
	x.Right = q36Ref("f")
	f := newCanonicalFrame(nil)
	v := q36Fraction(t, integerFromInt64(2), integerFromInt64(3))
	storeSigilBinding(f.sigils, "f", canonicalEntry(v), true)
	e := &canonicalExecutor{}
	_, fail := q36Run(e, x, f)
	if fail == nil || fail.Code != "C1-R021" || e.steps != 0 {
		t.Fatal("stale metadata bypass", fail)
	}
	e = &canonicalExecutor{}
	taint := false
	fail = h6CostCapture(func() { e.expressionValue(x, f, &taint) })
	if fail == nil || fail.Code != "C1-R021" || !taint {
		t.Fatal("runtime taint defense failed", fail)
	}
	// Positive shadow uses the nearest ordinary binding; the reverse fails.
	for _, protected := range []bool{true, false} {
		outer := newCanonicalFrame(nil)
		inner := newCanonicalFrame(outer)
		storeSigilBinding(outer.sigils, "f", canonicalEntry(v), !protected)
		storeSigilBinding(inner.sigils, "f", canonicalEntry(v), protected)
		e = &canonicalExecutor{}
		out, fail := q36Run(e, x, inner)
		if protected {
			if fail == nil || fail.Code != "C1-R021" || e.steps != 0 {
				t.Fatal("nearest protected binding lost")
			}
		} else if fail != nil || out.value.s != "2/3" {
			t.Fatal("ordinary shadow refused", fail)
		}
	}
	// Reject missing and negative denominator descriptors when passed through
	// an internal malformed frame. Such raw descriptors are not a public API;
	// no assertion that asFraction proves arbitrary raw gcd/size.
	for _, bad := range []sicValue{{kind: valueFraction}, {kind: valueFraction, fraction: &sicFraction{numerator: integerFromInt64(1), denominator: integerFromInt64(-3)}}} {
		e = &canonicalExecutor{}
		_, fail = q36Run(e, q36Unary(canonical.TextRealizationExpression, "", ""), q36Frame(bad, sicValue{}))
		if fail == nil || fail.Code != "C1-R003" {
			t.Fatal("invalid descriptor accepted")
		}
	}
	if _, ok := canonicalBoundedExpression(x, f); ok {
		t.Fatal("protected fixed-cost fraction widened")
	}
	t.Log("FR1_PROTECTION 10 source refusals; stale route and direct runtime negative; two shadow controls; two malformed descriptor refusals")
}

func TestFR1ProvenanceAndCeilings(t *testing.T) {
	now := time.Now()
	old := newObservationMetadata("SIMULATED", now.Add(-time.Minute), time.Second, true)
	fresh := newObservationMetadata("MEASURED", now, time.Hour, true)
	a, b := valueFromInt64(2), valueFromInt64(3)
	a.observation = old
	b.observation = fresh
	x := &canonical.Expression{Kind: canonical.TextRealizationExpression, Right: q36Construct()}
	for _, transport := range []bool{false, true} {
		y := x
		if transport {
			y = &canonical.Expression{Kind: canonical.JSONInscriptionExpression, Right: x}
		}
		e := &canonicalExecutor{}
		out, fail := q36Run(e, y, q36Frame(a, b))
		want := "2/3"
		if transport {
			want = "\"2/3\""
		}
		meta := combineObservationMetadata(old, fresh)
		if fail != nil || out.value.s != want || !q36Same(out.value.observation, meta) || !q36Same(e.reachabilityObservation, meta) || e.expressionObservation != nil || e.controlObservation != nil {
			t.Fatal("provenance lost", fail)
		}
		if !errors.Is(e.valueObservationPublicationError(out.value, now), errObservationStale) {
			t.Fatal("stale associated publication allowed")
		}
		fail = h6CostCapture(func() { e.checkValueObservationPublication(canonical.Span{}, out.value) })
		if fail == nil || fail.Code != "C1-R020" {
			t.Fatal("stale historical publication allowed", fail)
		}
	}
	// Bound of the new formatter is separate from downstream concat limit.
	for _, extra := range []int{0, 1} {
		s := valueFromText(strings.Repeat("x", canonicalMaxTextBytes-3+extra))
		fr := q36Fraction(t, integerFromInt64(1), integerFromInt64(3))
		x := &canonical.Expression{Kind: canonical.BinaryExpression, Operator: canonical.OpAdd, Left: q36Ref("a"), Right: &canonical.Expression{Kind: canonical.TextRealizationExpression, Right: q36Ref("b")}}
		e := &canonicalExecutor{}
		out, fail := q36Run(e, x, q36Frame(s, fr))
		if extra == 0 {
			if fail != nil || len(out.value.s) != canonicalMaxTextBytes || !strings.HasSuffix(out.value.s, "1/3") {
				t.Fatal("exact text ceiling", fail)
			}
		} else if fail == nil || fail.Code != "C1-R001" {
			t.Fatal("over ceiling accepted", fail)
		}
	}
	m := new(big.Int).Lsh(big.NewInt(1), 65535)
	n, _ := integerFromBig(m)
	a = q36Fraction(t, n, integerFromInt64(1))
	b = q36Fraction(t, integerFromInt64(2), integerFromInt64(1))
	op := &canonical.Expression{Kind: canonical.TextRealizationExpression, Right: q36Binary(canonical.OpMultiply)}
	_, fail := q36Run(&canonicalExecutor{}, op, q36Frame(a, b))
	if fail == nil || fail.Code != "C1-R001" {
		t.Fatal("operand arithmetic ceiling bypass", fail)
	}
}

func TestFR1CaptureAndConcurrentOwnership(t *testing.T) {
	src := canonicalTestHeader + `
WORK Realize WITH SIGIL a AS INTEGER MUST YIELD TEXT:
    BESTOW TEXT(FRACTION a OVER 3)
CEASE WORK.
WORK MAIN:
    SIGIL a BE 2
    CHOIR:
        SUMMON WORK Realize WITH SIGIL a TO YIELD SIGIL first
        SUMMON WORK Realize WITH SIGIL a TO YIELD SIGIL second
    CEASE CHOIR
    SAY: first
    SAY: second
    SAY: a
CEASE WORK.
`
	// TEXT return/capture is not a Runic INTEGER WORK; the named preview
	// must refuse before effects while the ordinary canonical route works.
	if p, err := PrepareRunicPreview(src, "fr1-capture.sic", "Realize"); p != nil || err == nil {
		t.Fatal("Runic scope widened")
	}
	var wg sync.WaitGroup
	for j := 0; j < 32; j++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var out bytes.Buffer
			if err := ExecuteCanonical(src, "fr1-capture.sic", &out); err != nil || out.String() != "2/3\n2/3\n2\n" {
				t.Errorf("capture error %v %q", err, out.String())
			}
		}()
	}
	wg.Wait()
	t.Log("FR1_CONCURRENT independent executions=32 CHOIR captures=64")
}

// Verify an admitted wide fractional value owns its components independently
// from caller-controlled big.Int storage and no result aliases those inputs.
func TestFR1ConstructorOwnershipAndCollectiveRefusal(t *testing.T) {
	a := new(big.Int).Lsh(big.NewInt(1), 90)
	a.Add(a, big.NewInt(1))
	b := new(big.Int).Lsh(big.NewInt(1), 89)
	want := fr1Oracle(a, b)
	n, err := integerFromBig(a)
	if err != nil {
		t.Fatal(err)
	}
	d, err := integerFromBig(b)
	if err != nil {
		t.Fatal(err)
	}
	v := q36Fraction(t, n, d)
	a.SetInt64(0)
	b.SetInt64(0)
	f := q36Frame(v, sicValue{})
	x := q36Unary(canonical.TextRealizationExpression, "", "")
	e := &canonicalExecutor{}
	out, fail := q36Run(e, x, f)
	if fail != nil || out.value.s != want {
		t.Fatal("host mutable alias")
	}
	src := canonicalTestHeader + `
WORK Good MUST YIELD TEXT:
    BESTOW TEXT(FRACTION 2 OVER 6)
CEASE WORK.
WORK Bad MUST YIELD TEXT:
    BESTOW TEXT(FRACTION 1 OVER 0)
CEASE WORK.
WORK MAIN:
    SIGIL predecessor AS TEXT BE "prior"
    CHOIR:
        SUMMON WORK Good TO YIELD SIGIL first
        SUMMON WORK Bad TO YIELD SIGIL failed
    CEASE CHOIR
    SAY: first
CEASE WORK.
`
	m, err := canonical.Check(src, "fr1-atomic.sic")
	if err != nil {
		t.Fatal(err)
	}
	works := make(map[string]*canonical.Undertaking)
	for j := range m.Works {
		w := &m.Works[j]
		works[w.Name] = w
	}
	for j := 0; j < 12; j++ {
		var stdout bytes.Buffer
		e := &canonicalExecutor{name: "fr1-atomic.sic", works: works, output: &stdout}
		f := newCanonicalFrame(nil)
		f.beginLifetime()
		fail := h6CostCapture(func() { e.passage(works["MAIN"].Body, f) })
		if fail == nil || fail.Code != "C1-R010" || stdout.Len() != 0 {
			t.Fatal("collective refusal lost", fail)
		}
		for _, name := range []string{"first", "failed"} {
			if _, _, ok := f.resolve(name); ok {
				t.Fatal("partial capture", name)
			}
		}
		_, prev, ok := f.resolve("predecessor")
		if !ok || prev.canonical == nil || prev.canonical.s != "prior" {
			t.Fatal("caller state lost")
		}
		f.restoreLifetime()
	}
}
