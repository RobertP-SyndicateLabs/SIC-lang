package compiler

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"sync"
	"testing"
)

func cov2cContext(t testing.TB, plan *cov2cPlan, args []string, budget int, ctx context.Context, polls func() int) (f cov2Outcome) {
	t.Helper()
	life := newExecutionLifetime(ctx)
	var o bytes.Buffer
	ex := &canonicalExecutor{ownsCheckedTree: true, name: cov2File, output: &o, lifetime: life, boundedSteps: true, stepAllowance: budget}
	var failure error
	defer func() {
		if p := recover(); p != nil {
			if a, ok := p.(canonicalAbort); ok {
				failure = a.err
			} else {
				panic(p)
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
		f.polls = polls()
		f.calls = ex.calls
		f.output = o.String()
	}()
	if failure = life.err(); failure != nil {
		return
	}
	a := make([]canonicalArgument, len(args))
	for i, s := range args {
		v, e := parseInteger(s)
		if e != nil {
			panic(e)
		}
		a[i] = canonicalArgument{value: valueFromInteger(v)}
	}
	w := plan.root
	ex.runicNested = plan
	r := ex.invoke(w, a, w.Span)
	n, ok := r.typedValue().asInteger()
	if !ok || !r.returned {
		panic("missing typed result")
	}
	ex.checkLifetime(w.Span)
	f.returned = true
	f.value = n.String()
	return
}

func cov2cRun(t testing.TB, p *cov2cPlan, args []string, budget, at int) cov2Outcome {
	c := &previewPoll{Context: context.Background(), at: at}
	return cov2cContext(t, p, args, budget, c, func() int { return c.n })
}
func TestCOV2CGenerated(t *testing.T) {
	var rows []map[string]any
	for seed := 0; seed < 512; seed++ {
		src, want, _ := cov2Generated(seed)
		p, e := cov2cPrepare(src, cov2File, "Parent")
		if e != nil {
			t.Fatal(e)
		}
		_, m := cov2Checked(t, src)
		args := []string{fmt.Sprint(seed - 256)}
		got := cov2cRun(t, p, args, 1000000, 0)
		ref := cov2Canonical(t, m, "Parent", args, 1000000, 0)
		cov2Require(t, got, ref)
		if got.value != want.String() {
			t.Fatal(seed, got, want)
		}
		rows = append(rows, cov2Row(fmt.Sprint(seed), 1000000, 0, got, ref))
	}
	cov2Evidence(t, "cov2c-generated.jsonl", rows)
	t.Log("COV2C_GENERATED 512")
}
func TestCOV2CPrefix(t *testing.T) {
	src := cov2Source(cov2ParentBody)
	p, e := cov2cPrepare(src, cov2File, "Parent")
	if e != nil {
		t.Fatal(e)
	}
	_, m := cov2Checked(t, src)
	args := []string{"5"}
	full := cov2Canonical(t, m, "Parent", args, 1000, 0)
	var rows []map[string]any
	for b := 0; b <= full.steps+1; b++ {
		for at := 0; at <= full.polls+1; at++ {
			got := cov2cRun(t, p, args, b, at)
			ref := cov2Canonical(t, m, "Parent", args, b, at)
			cov2Require(t, got, ref)
			rows = append(rows, cov2Row("prefix", b, at, got, ref))
		}
	}
	cov2Evidence(t, "cov2c-prefix.jsonl", rows)
	t.Logf("COV2C_PREFIX %d", len(rows))
}
func TestCOV2CShapes(t *testing.T) {
	hand := []struct {
		name, body string
		args       []string
		want       string
	}{
		{"two-argument", "WORK Parent MUST YIELD INTEGER:\nSUMMON WORK Pair WITH 11, 3 TO YIELD SIGIL r\nBESTOW r\nCEASE WORK.\nWORK Pair WITH SIGIL a AS INTEGER, SIGIL b AS INTEGER MUST YIELD INTEGER:\nBESTOW a - b\nCEASE WORK.", nil, "8"},
		{"discard", "WORK Parent MUST YIELD INTEGER:\nSUMMON WORK Child\nBESTOW 7\nCEASE WORK.\nWORK Child MUST YIELD INTEGER:\nBESTOW 11\nCEASE WORK.", nil, "7"},
		{"loop-capture", "WORK Parent MUST YIELD INTEGER:\nSIGIL i BE 0\nSIGIL acc BE 0\nREPEAT WHILE i < 4:\nSUMMON WORK Child WITH SIGIL i TO YIELD SIGIL r\nacc BECOMES acc + r\ni BECOMES i + 1\nCEASE REPEAT\nBESTOW acc\nCEASE WORK.\nWORK Child WITH SIGIL a AS INTEGER MUST YIELD INTEGER:\nBESTOW a + 2\nCEASE WORK.", nil, "14"},
		{"conditional-capture", "WORK Parent WITH SIGIL x AS INTEGER MUST YIELD INTEGER:\nSIGIL acc BE 0\nDISCERN x > 1:\nSUMMON WORK High TO YIELD SIGIL local\nacc BECOMES local\nOTHERWISE:\nSUMMON WORK Low TO YIELD SIGIL local\nacc BECOMES local\nCEASE DISCERN\nBESTOW acc\nCEASE WORK.\nWORK Low MUST YIELD INTEGER:\nBESTOW 4\nCEASE WORK.\nWORK High MUST YIELD INTEGER:\nBESTOW 9\nCEASE WORK.", []string{"0"}, "4"},
		{"conditional-high", "WORK Parent WITH SIGIL x AS INTEGER MUST YIELD INTEGER:\nDISCERN x > 1:\nSUMMON WORK High TO YIELD SIGIL r\nBESTOW r\nOTHERWISE:\nBESTOW 3\nCEASE DISCERN\nCEASE WORK.\nWORK High MUST YIELD INTEGER:\nBESTOW 9\nCEASE WORK.", []string{"2"}, "9"},
		{"early-callee-return", "WORK Parent MUST YIELD INTEGER:\nSUMMON WORK Child TO YIELD SIGIL r\nBESTOW r\nCEASE WORK.\nWORK Child MUST YIELD INTEGER:\nBESTOW 5\nSUMMON WORK Later\nCEASE WORK.\nWORK Later MUST YIELD INTEGER:\nBESTOW 9\nCEASE WORK.", nil, "5"},
		{"wide-by-value", cov2ParentBody, []string{"9223372036854775808"}, "36893488147419103240"},
	}
	for _, h := range hand {
		t.Run(h.name, func(t *testing.T) {
			src := cov2Source(h.body)
			plan, e := cov2cPrepare(src, cov2File, "Parent")
			if e != nil {
				t.Fatal(e)
			}
			_, w := cov2Checked(t, src)
			got := cov2cRun(t, plan, h.args, 10000, 0)
			cov2Require(t, got, cov2Canonical(t, w, "Parent", h.args, 10000, 0))
			count := 0
			for b := 0; b <= got.steps+1; b++ {
				for at := 0; at <= got.polls+1; at++ {
					cov2Require(t, cov2cRun(t, plan, h.args, b, at), cov2Canonical(t, w, "Parent", h.args, b, at))
					count++
				}
			}
			t.Logf("COV2C_SHAPE %s cutoffs=%d", h.name, count)
			if !got.returned || got.value != h.want || got.calls != 0 || got.output != "" {
				t.Fatal(got, h.want)
			}
		})
	}
}

func TestCOV2CFailuresAndConcurrent(t *testing.T) {
	src := cov2Source(cov2ParentBody)
	p, e := cov2cPrepare(src, cov2File, "Parent")
	if e != nil {
		t.Fatal(e)
	}
	_, m := cov2Checked(t, src)
	in := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 65536), big.NewInt(3))
	args := []string{in.String()}
	full := cov2Canonical(t, m, "Parent", args, 1000, 0)
	if full.returned || full.code != "C1-R001" {
		t.Fatal(full)
	}
	var rows []map[string]any
	for b := 0; b <= full.steps+1; b++ {
		for at := 0; at <= full.polls+1; at++ {
			got := cov2cRun(t, p, args, b, at)
			ref := cov2Canonical(t, m, "Parent", args, b, at)
			cov2Require(t, got, ref)
			rows = append(rows, cov2Row("callee-overflow", b, at, got, ref))
		}
	}
	cov2Evidence(t, "cov2c-overflow.jsonl", rows)
	for _, at := range []int{1, 3, 8, 11, 17, 23, 26, 31} {
		ctx, cancel := context.WithCancel(context.Background())
		h := &cov2Handshake{Context: ctx, at: at, hit: make(chan struct{}), ack: make(chan struct{})}
		go func() { <-h.hit; cancel(); close(h.ack) }()
		got := cov2cContext(t, p, []string{"5"}, 1000, h, func() int { return h.n })
		cov2Require(t, got, cov2Canonical(t, m, "Parent", []string{"5"}, 1000, at))
	}
	var wg sync.WaitGroup
	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			args := []string{fmt.Sprint(i - 32)}
			cov2Require(t, cov2cRun(t, p, args, 1000, 0), cov2Canonical(t, m, "Parent", args, 1000, 0))
		}(i)
	}
	wg.Wait()
	t.Logf("COV2C_FAILURE overflow=%d live_cancel=8 shared_invocations=64", len(rows))
}
func TestCOV2CDepth(t *testing.T) {
	for _, n := range []int{127, 128, 129} {
		var b strings.Builder
		for i := 0; i < n; i++ {
			name := fmt.Sprintf("Depth%d", i)
			if i == 0 {
				name = "Parent"
			}
			fmt.Fprintf(&b, "WORK %s MUST YIELD INTEGER:\n", name)
			if i+1 < n {
				fmt.Fprintf(&b, "SUMMON WORK Depth%d TO YIELD SIGIL r\nBESTOW r\n", i+1)
			} else {
				b.WriteString("BESTOW 1\n")
			}
			b.WriteString("CEASE WORK.\n")
		}
		src := cov2Source(b.String())
		p, e := cov2cPrepare(src, cov2File, "Parent")
		if (e == nil) != (n <= 128) {
			t.Fatal(n, e)
		}
		if e != nil {
			continue
		}
		_, m := cov2Checked(t, src)
		for _, v := range [][2]int{{1000000, 0}, {256, 0}, {256, 258}, {100000, 500}} {
			cov2Require(t, cov2cRun(t, p, nil, v[0], v[1]), cov2Canonical(t, m, "Parent", nil, v[0], v[1]))
		}
	}
	t.Log("COV2C_DEPTH 127/128 accepted 129 refusal")
}
