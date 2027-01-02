package compiler

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
	"math/big"
	"strings"
	"sync"
	"testing"
)

const cov4Mixed = `WORK Parent WITH SIGIL gate AS BOOLEAN, SIGIL x AS INTEGER, SIGIL divisor AS INTEGER MUST YIELD BOOLEAN:
SIGIL goOn AS BOOLEAN BE gate AND (divisor != 0 AND x / divisor > 0)
SIGIL tally BE 0
REPEAT WHILE goOn AND tally < 2:
 SUMMON WORK Child WITH SIGIL gate, SIGIL tally TO YIELD SIGIL next
 goOn BECOMES next
 tally BECOMES tally + 1
CEASE REPEAT
DISCERN tally > 0:
 SUMMON WORK Invert WITH SIGIL goOn TO YIELD SIGIL flag
 BESTOW flag
OTHERWISE:
 BESTOW goOn
CEASE DISCERN
CEASE WORK.
WORK Child WITH SIGIL enabled AS BOOLEAN, SIGIL n AS INTEGER MUST YIELD BOOLEAN:
BESTOW enabled AND n EQUALS 0
CEASE WORK.
WORK Invert WITH SIGIL x AS BOOLEAN MUST YIELD BOOLEAN:
BESTOW NOT x
CEASE WORK.`

func cov4OutcomeRun(t *testing.T, w *canonical.Undertaking, works map[string]*canonical.Undertaking, p *cov4Plan, args []string, budget, cut int) (f cov2Outcome) {
	t.Helper()
	ctx := &previewPoll{Context: context.Background(), at: cut}
	life := newExecutionLifetime(ctx)
	var output bytes.Buffer
	ex := &canonicalExecutor{ownsCheckedTree: true, name: cov2File, works: works, output: &output, lifetime: life, boundedSteps: true, stepAllowance: budget, runicTypedResearch: p}
	var failure error
	defer func() {
		if x := recover(); x != nil {
			if a, ok := x.(canonicalAbort); ok {
				failure = a.err
			} else {
				panic(x)
			}
		}
		if failure != nil {
			f.value = ""
			f.returned = false
			f.cause = failure.Error()
			var a *CanonicalRuntimeError
			if errors.As(failure, &a) {
				f.code = a.Code
				f.cause = a.Cause.Error()
				f.span = a.Span
				f.source = a.Source
			}
		}
		f.steps = ex.steps
		f.polls = ctx.n
		f.calls = ex.calls
		f.output = output.String()
	}()
	if failure = life.err(); failure != nil {
		return
	}
	typed := make([]canonicalArgument, len(args))
	for i, val := range args {
		if w.Parameters[i].Type == "BOOLEAN" {
			typed[i] = canonicalArgument{value: valueFromBoolean(val == "true")}
		} else {
			n, e := parseInteger(val)
			if e != nil {
				t.Fatal(e)
			}
			typed[i] = canonicalArgument{value: valueFromInteger(n)}
		}
	}
	result := ex.invoke(w, typed, w.Span)
	if !result.returned {
		panic("missing returned value")
	}
	ex.checkLifetime(w.Span)
	f.returned = true
	f.value, failure = result.typedValue().render()
	return
}

func TestCOV4Mixed(t *testing.T) {
	src := cov2Source(cov4Mixed)
	p, e := PrepareRunicTypedResearch(src, cov2File, "Parent")
	if e != nil {
		t.Fatal(e)
	}
	_, works := cov2Checked(t, src)
	total := 0
	for _, gate := range []bool{false, true} {
		for _, x := range []int{-3, 0, 3} {
			for _, d := range []int{-2, 0, 2} {
				args := []string{fmt.Sprint(gate), fmt.Sprint(x), fmt.Sprint(d)}
				full := cov4OutcomeRun(t, works["Parent"], works, nil, args, 10000, 0)
				got := cov4OutcomeRun(t, p.plan.root, nil, p.plan, args, 10000, 0)
				cov2Require(t, got, full)
				want := gate && d != 0 && x/d > 0
				// if admitted, two turns force false, then invert; else false
				actual, err := p.Invoke(context.Background(), args)
				if err != nil || actual != fmt.Sprint(want) {
					t.Fatal(actual, want, err)
				}
				for b := 0; b <= full.steps+1; b++ {
					for at := 0; at <= full.polls+1; at++ {
						cov2Require(t, cov4OutcomeRun(t, p.plan.root, nil, p.plan, args, b, at), cov4OutcomeRun(t, works["Parent"], works, nil, args, b, at))
						total++
					}
				}
			}
		}
	}
	t.Logf("COV4_MIXED 18 source-level cases %d exact budget+cancel prefixes", total)
	// Host Boolean spelling is deliberately strict; legacy route unchanged.
	for _, bad := range []string{"1", "0", "TRUE", "False", " true", "true ", ""} {
		if v, e := p.Invoke(context.Background(), []string{bad, "1", "1"}); v != "" || e == nil {
			t.Fatal("accepted", bad)
		}
	}
	if _, e := PrepareRunicNested(src, cov2File, "Parent"); e == nil {
		t.Fatal("v3 accepted Boolean domain")
	}
}

func TestCOV4TypedShapes(t *testing.T) {
	cases := []struct {
		body string
		args []string
		want string
	}{
		{`WORK Parent WITH SIGIL a AS BOOLEAN, SIGIL b AS BOOLEAN MUST YIELD BOOLEAN:
SIGIL eq BE a EQUALS b
SIGIL xor BE a DOES NOT EQUAL b
eq BECOMES NOT eq
BESTOW eq AND xor
CEASE WORK.`, []string{"true", "false"}, "true"},
		{`WORK Parent WITH SIGIL n AS INTEGER MUST YIELD INTEGER:
SIGIL b AS BOOLEAN BE FALSE AND n / 0 > 0
b BECOMES TRUE OR n % 0 > 0
SUMMON WORK Select WITH SIGIL b, SIGIL n TO YIELD SIGIL result
BESTOW result
CEASE WORK.
WORK Select WITH SIGIL b AS BOOLEAN, SIGIL n AS INTEGER MUST YIELD INTEGER:
DISCERN b:
 BESTOW n + 1
OTHERWISE:
 BESTOW n - 1
CEASE DISCERN
CEASE WORK.`, []string{"-7"}, "-6"},
		{`WORK Parent MUST YIELD BOOLEAN:
SUMMON WORK Child WITH TRUE TO YIELD SIGIL flag
BESTOW flag
CEASE WORK.
WORK Child WITH SIGIL x AS BOOLEAN MUST YIELD BOOLEAN:
BESTOW x
CEASE WORK.`, nil, "true"},
		{`WORK Parent MUST YIELD BOOLEAN:
SIGIL a BE TRUE
DISCERN a:
 SIGIL local BE FALSE
 a BECOMES local
OTHERWISE:
 SIGIL local BE TRUE
 a BECOMES local
CEASE DISCERN
BESTOW a
CEASE WORK.`, nil, "false"},
	}
	for j, c := range cases {
		src := cov2Source(c.body)
		p, e := PrepareRunicTypedResearch(src, cov2File, "Parent")
		if e != nil {
			t.Fatal(j, e)
		}
		_, works := cov2Checked(t, src)
		full := cov4OutcomeRun(t, works["Parent"], works, nil, c.args, 10000, 0)
		actual, err := p.Invoke(context.Background(), c.args)
		if err != nil || actual != c.want {
			t.Fatal(j, actual, c.want, err)
		}
		for b := 0; b <= full.steps+1; b++ {
			for at := 0; at <= full.polls+1; at++ {
				cov2Require(t, cov4OutcomeRun(t, p.plan.root, nil, p.plan, c.args, b, at), cov4OutcomeRun(t, works["Parent"], works, nil, c.args, b, at))
			}
		}
	}
	t.Log("COV4_TYPED_SHAPES Boolean equality/negation/branch local scope/Boolean literal argument and INTEGER result")
}

func TestCOV4Admission(t *testing.T) {
	src := cov2Source(cov4Mixed)
	q, e := cov4Produce(src, cov2File, "Parent")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = cov4Admit(src, cov2File, "Parent", q); e != nil {
		t.Fatal(e)
	}
	rejected := 0
	// Exact source binding, schema and each numeric record identity.
	for _, mut := range []func(*cov4Bundle){
		func(x *cov4Bundle) { x.Version = 3 }, func(x *cov4Bundle) { x.Root++ }, func(x *cov4Bundle) { x.Source[0] ^= 1 }, func(x *cov4Bundle) { x.File += "x" },
		func(x *cov4Bundle) { x.Works[0].Types[0] = "INTEGER" }, func(x *cov4Bundle) { x.Works[0].Return = "INTEGER" },
	} {
		x := cov4Own(q)
		mut(&x)
		if _, e = cov4Admit(src, cov2File, "Parent", x); e == nil {
			t.Fatal("header/type mutant accepted")
		}
		rejected++
	}
	for i, w := range q.Works {
		for j := range w.Code {
			for a := 0; a < 5; a++ {
				x := cov4Own(q)
				r := &x.Works[i].Code[j]
				switch a {
				case 0:
					r.Kind = 65535
				case 1:
					r.A ^= 1
				case 2:
					r.B ^= 1
				case 3:
					r.Reserved = 1
				case 4:
					r.Span ^= 1
				}
				if _, e = cov4Admit(src, cov2File, "Parent", x); e == nil {
					t.Fatal("record mutation accepted", i, j, a)
				}
				rejected++
			}
		}
	}
	// Canonical rejects cross-domain source. V4 must preserve exact diagnosis.
	for _, bad := range []string{strings.Replace(src, "gate AND", "gate +", 1), strings.Replace(src, "goOn BECOMES next", "goOn BECOMES tally", 1), strings.Replace(src, "WITH SIGIL gate, SIGIL tally", "WITH SIGIL tally, SIGIL gate", 1)} {
		_, want := canonical.Check(bad, cov2File)
		_, got := PrepareRunicTypedResearch(bad, cov2File, "Parent")
		if want == nil || got == nil || want.Error() != got.Error() {
			t.Fatal(want, got)
		}
	}
	t.Logf("COV4_ADMISSION %d mutated numeric/version/type fields refused", rejected)
}

func TestCOV4Concurrent(t *testing.T) {
	p, e := PrepareRunicTypedResearch(cov2Source(cov4Mixed), cov2File, "Parent")
	if e != nil {
		t.Fatal(e)
	}
	var wg sync.WaitGroup
	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			in := fmt.Sprint(i%2 == 1)
			v, err := p.Invoke(context.Background(), []string{in, "7", "1"})
			if v != in || err != nil {
				t.Errorf("concurrent %s %v", v, err)
			}
		}(i)
	}
	wg.Wait()
}

func TestCOV4Generated(t *testing.T) {
	count := 0
	for seed := 0; seed < 128; seed++ {
		f := cov3bGeneratedGuard(seed)
		src := cov2Source(fmt.Sprintf(`WORK Parent WITH SIGIL a AS INTEGER, SIGIL b AS INTEGER MUST YIELD BOOLEAN:
SIGIL guard BE %s
SUMMON WORK Preserve WITH SIGIL guard TO YIELD SIGIL returned
BESTOW returned
CEASE WORK.
WORK Preserve WITH SIGIL t AS BOOLEAN MUST YIELD BOOLEAN:
BESTOW NOT NOT t
CEASE WORK.`, f.guard))
		p, e := PrepareRunicTypedResearch(src, cov2File, "Parent")
		if e != nil {
			t.Fatal(seed, e)
		}
		_, works := cov2Checked(t, src)
		for _, a := range []int64{-3, 0, 3} {
			for _, b := range []int64{-3, 0, 3} {
				args := []string{fmt.Sprint(a), fmt.Sprint(b)}
				want, _ := f.truth(a, b)
				got := cov4OutcomeRun(t, p.plan.root, nil, p.plan, args, 10000, 0)
				cov2Require(t, got, cov4OutcomeRun(t, works["Parent"], works, nil, args, 10000, 0))
				if v, e := p.Invoke(context.Background(), args); e != nil || v != fmt.Sprint(want) {
					t.Fatal(seed, args, v, want, e)
				}
				count++
			}
		}
	}
	t.Logf("COV4_GENERATED 128 varied manuscripts %d independent truth/model comparisons", count)
}
func TestCOV4FlowMutants(t *testing.T) {
	q, e := cov4Produce(cov2Source(cov4Mixed), cov2File, "Parent")
	if e != nil {
		t.Fatal(e)
	}
	signatures := map[int]cov4Signature{}
	for _, w := range q.Works {
		signatures[w.ID] = cov4Signature{w.Types[:w.Parameters], w.Return}
	}
	var rejected int
	for _, w := range q.Works {
		p, e := cov4Decode(q, w)
		if e != nil {
			t.Fatal(e)
		}
		if e = cov4Flow(p, w.Types, w.Return, signatures); e != nil {
			t.Fatal(e)
		}
		for i, n := range p.Code {
			for _, k := range []r1Op{cov3bFalse, r1Op(canonical.OpAdd), r1Op(canonical.OpEqual), r1Return, cov3bNot} {
				if n.Op == k {
					continue
				}
				x := p
				x.Code = append([]r1Node(nil), p.Code...)
				x.Code[i].Op = k
				if e = cov4Flow(x, w.Types, w.Return, signatures); e != nil {
					rejected++
				}
			}
		}
	}
	// Direct, source-independent adversarial join changes one RHS type.
	words := []r1Node{{Op: cov3bTrue}, {Op: cov3bAnd, Target: 3}, {Op: r1Literal, Literal: "1"}, {Op: r1Bind, Slot: 0}, {Op: r1History}, {Op: r1Load, Slot: 0}, {Op: r1Return}}
	p := r1Plan{Slots: 1, Code: words, Spans: make([]canonical.Span, len(words))}
	if e = cov4Flow(p, []string{"BOOLEAN"}, "BOOLEAN", nil); e == nil {
		t.Fatal("inconsistent typed join admitted")
	}
	p.Code[2] = r1Node{Op: cov3bFalse}
	if e = cov4Flow(p, []string{"BOOLEAN"}, "BOOLEAN", nil); e != nil {
		t.Fatal("control not admitted", e)
	}
	if e = cov4Flow(p, []string{"INTEGER"}, "INTEGER", nil); e == nil {
		t.Fatal("cross-domain binding admitted")
	}
	t.Logf("COV4_DIRECT_FLOW %d malformed flow substitutions refused; exact wrong-domain join and bind refused", rejected)
}
func TestCOV4WideAndLegacy(t *testing.T) {
	src := cov2Source(`WORK Parent WITH SIGIL gate AS BOOLEAN, SIGIL n AS INTEGER MUST YIELD BOOLEAN:
SIGIL positive BE gate AND n + 1 > 0
BESTOW positive
CEASE WORK.`)
	p, e := PrepareRunicTypedResearch(src, cov2File, "Parent")
	if e != nil {
		t.Fatal(e)
	}
	_, works := cov2Checked(t, src)
	big := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 65536), big.NewInt(1)).String()
	for _, args := range [][]string{{"false", big}, {"true", big}, {"true", "-" + big}} {
		full := cov4OutcomeRun(t, works["Parent"], works, nil, args, 1000, 0)
		for b := 0; b <= full.steps+1; b++ {
			for at := 0; at <= full.polls+1; at++ {
				cov2Require(t, cov4OutcomeRun(t, p.plan.root, nil, p.plan, args, b, at), cov4OutcomeRun(t, works["Parent"], works, nil, args, b, at))
			}
		}
	}
	// Existing v3 integer path and v4 agree on actual numeric nested source.
	source := cov2Source(cov2ParentBody)
	old, e := PrepareRunicNested(source, cov2File, "Parent")
	if e != nil {
		t.Fatal(e)
	}
	modern, e := PrepareRunicTypedResearch(source, cov2File, "Parent")
	if e != nil {
		t.Fatal(e)
	}
	for _, s := range []string{"-5", "0", "7", "9223372036854775808"} {
		args := []string{s}
		full := cov2cRun(t, old.plan, args, 1000, 0)
		for b := 0; b <= full.steps+1; b++ {
			for at := 0; at <= full.polls+1; at++ {
				cov2Require(t, cov4OutcomeRun(t, modern.plan.root, nil, modern.plan, args, b, at), cov2cRun(t, old.plan, args, b, at))
			}
		}
	}
	t.Log("COV4_WIDE_AND_V3_PARITY exact wide-ceiling, short circuit, v3 ordinary integer differential")
}
