package compiler

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
	"math"
	"math/big"
	"sync"
	"testing"
)

const previewFile = "runic-differential-α.sic"

type previewPoll struct {
	context.Context
	at, n int
}

func (c *previewPoll) Err() error {
	c.n++
	if c.at > 0 && c.n >= c.at {
		return context.Canceled
	}
	return nil
}

type previewFingerprint struct {
	value, err, code, cause, causeType, source, output string
	span                                               canonical.Span
	steps, polls, calls                                int
	returned, cancelled, limit, observation            bool
}

func previewRun(p *r3bPrivate, w *canonical.Undertaking, args []string, budget, at int, runic bool) (f previewFingerprint) {
	ctx := &previewPoll{Context: context.Background(), at: at}
	life := newExecutionLifetime(ctx)
	var out bytes.Buffer
	e := &canonicalExecutor{ownsCheckedTree: true, name: previewFile, output: &out, lifetime: life, boundedSteps: true, stepAllowance: budget}
	if runic {
		e.runicPreview = p
	}
	var err error
	defer func() {
		if x := recover(); x != nil {
			if a, ok := x.(canonicalAbort); ok {
				err = a.err
				f.value = ""
				f.returned = false
			} else {
				panic(x)
			}
		}
		if err != nil {
			f.err = err.Error()
			f.cancelled = errors.Is(err, context.Canceled)
			f.limit = errors.Is(err, errIntegerLimit)
			var a *CanonicalRuntimeError
			if errors.As(err, &a) {
				f.code = a.Code
				f.cause = fmt.Sprint(a.Cause)
				f.causeType = fmt.Sprintf("%T", a.Cause)
				f.source = a.Source
				f.span = a.Span
				f.observation = a.observation != nil
			}
		}
		f.output = out.String()
		f.steps = e.steps
		f.polls = ctx.n
		f.calls = e.calls
	}()
	if err = life.err(); err != nil {
		return
	}
	typed := make([]canonicalArgument, len(args))
	for i, s := range args {
		v, x := parseInteger(s)
		if x != nil {
			panic(x)
		}
		typed[i] = canonicalArgument{value: valueFromInteger(v)}
	}
	r := e.invoke(w, typed, w.Span)
	if !r.returned {
		panic("missing result")
	}
	n, ok := r.typedValue().asInteger()
	if !ok {
		panic("domain")
	}
	e.checkLifetime(w.Span)
	f.value = n.String()
	f.returned = true
	f.observation = r.typedValue().observation != nil
	return
}
func previewReference(t testing.TB, src string) *canonical.Undertaking {
	t.Helper()
	m, e := canonical.Check(src, previewFile)
	if e != nil {
		t.Fatal(e)
	}
	for i := range m.Works {
		if m.Works[i].Name == "Compute" {
			return &m.Works[i]
		}
	}
	t.Fatal("missing Compute")
	return nil
}
func previewCompare(t testing.TB, p *RunicPreview, w *canonical.Undertaking, args []string, budget, at int) previewFingerprint {
	t.Helper()
	a := previewRun(p.plan, w, args, budget, at, false)
	b := previewRun(p.plan, p.plan.work, args, budget, at, true)
	if a != b {
		t.Fatalf("differential budget=%d poll=%d ref=%+v preview=%+v", budget, at, a, b)
	}
	ctx := &previewPoll{Context: context.Background(), at: at}
	v, e := p.invoke(ctx, args, budget)
	msg := ""
	if e != nil {
		msg = e.Error()
	}
	if v != b.value || msg != b.err || ctx.n != b.polls || b.output != "" {
		t.Fatalf("API parity value=%q err=%q polls=%d vs %+v", v, msg, ctx.n, b)
	}
	if b.code != "" && b.source != previewFile {
		t.Fatal("source provenance lost")
	}
	return b
}
func TestRunicPreviewDifferential(t *testing.T) {
	count := 0
	seen := map[uint16]bool{}
	fixtures := r3bFixtures()
	if len(fixtures) != 60 {
		t.Fatal(len(fixtures))
	}
	for _, v := range fixtures {
		p, e := PrepareRunicPreview(v.source, previewFile, "Compute")
		if e != nil {
			t.Fatal(v.name, e)
		}
		w := previewReference(t, v.source)
		for _, op := range p.plan.stream.Code {
			seen[op.Kind] = true
		}
		for _, args := range [][]string{{"2", "0"}, {"2", "3"}} {
			budget := 1000
			if v.name == "empty" {
				budget = 64
			}
			f := previewCompare(t, p, w, args, budget, 0)
			if v.name == "counter" && f.value != args[1] {
				t.Fatal("closed form counter")
			}
			for i := 0; i <= f.steps; i++ {
				previewCompare(t, p, w, args, i, 0)
				count++
			}
			for i := 1; i <= f.polls+1; i++ {
				previewCompare(t, p, w, args, budget, i)
				previewCompare(t, p, w, args, 1, i)
				count += 2
			}
		}
	}
	if len(seen) != 23 {
		t.Fatal(seen)
	}
	t.Logf("MAINTAINED_DIRECT %d cutoff/cancellation comparisons over 60 fixtures with all 23 kinds; each also exercised API", count)
}
func TestRunicPreviewWide(t *testing.T) {
	src := r1Source("SIGIL x AS INTEGER BE a\nx BECOMES x + b\nx BECOMES x - b\nBESTOW x")
	p, e := PrepareRunicPreview(src, previewFile, "Compute")
	if e != nil {
		t.Fatal(e)
	}
	w := previewReference(t, src)
	pairs := [][2]*big.Int{{big.NewInt(math.MaxInt64), big.NewInt(1)}, {big.NewInt(math.MinInt64), big.NewInt(-1)}, {new(big.Int).Lsh(big.NewInt(1), 63), big.NewInt(-1)}, {new(big.Int).Neg(new(big.Int).Lsh(big.NewInt(1), 1024)), big.NewInt(3)}, {new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 65536), big.NewInt(1)), big.NewInt(1)}}
	count := 0
	for _, ab := range pairs {
		args := []string{ab[0].String(), ab[1].String()}
		f := previewCompare(t, p, w, args, 1000, 0)
		if new(big.Int).Add(ab[0], ab[1]).BitLen() > 65536 {
			if !f.limit || f.code != "C1-R001" {
				t.Fatal("ceiling not preserved")
			}
		} else if f.value != ab[0].String() {
			t.Fatal("independent wide result")
		}
		for i := 0; i <= f.steps; i++ {
			previewCompare(t, p, w, args, i, 0)
			count++
		}
		for i := 1; i <= f.polls+1; i++ {
			previewCompare(t, p, w, args, 1000, i)
			previewCompare(t, p, w, args, 1, i)
			count += 2
		}
	}
	t.Logf("MAINTAINED_WIDE %d prefix comparisons", count)
}
func TestRunicPreviewAPI(t *testing.T) {
	p, e := PrepareRunicPreview(r1CaptureSource, previewFile, "Compute")
	if e != nil {
		t.Fatal(e)
	}
	var canonicalOut bytes.Buffer
	if e = ExecuteCanonical(r1CaptureSource, previewFile, &canonicalOut); e != nil || canonicalOut.String() != "8\n" {
		t.Fatal(e, canonicalOut.String())
	}
	got, e := p.Invoke(context.Background(), []string{"3", "5"})
	if e != nil || got != "8" {
		t.Fatal(got, e)
	}
	for _, args := range [][]string{nil, {"1"}, {"1", "2", "3"}, {"x", "2"}, {"1.0", "2"}, {" 1", "2"}, {new(big.Int).Lsh(big.NewInt(1), 65536).String(), "1"}} {
		got, e = p.Invoke(context.Background(), args)
		if e == nil || got != "" {
			t.Fatal("bad input accepted", args)
		}
	}
	var zero RunicPreview
	if got, e = zero.Invoke(context.Background(), nil); e == nil || got != "" {
		t.Fatal("zero admitted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if got, e = p.Invoke(ctx, []string{"3", "5"}); !errors.Is(e, context.Canceled) || got != "" {
		t.Fatal("pre-cancel", got, e)
	}
	for _, src := range []string{r1Source("SAY: a\nBESTOW a"), r1Source("BESTOW a / b"), r1Source("BESTOW missing"), r1Source("BESTOW a") + "WORK Invalid MUST YIELD INTEGER:\nBESTOW undefined\nCEASE WORK.\n"} {
		if x, e := PrepareRunicPreview(src, previewFile, "Compute"); e == nil || x != nil {
			t.Fatal("unsupported/invalid admitted")
		}
	}
	if x, e := PrepareRunicPreview(r1CaptureSource, previewFile, "MAIN"); e == nil || x != nil {
		t.Fatal("MAIN admitted")
	}
	var wg sync.WaitGroup
	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 4; j++ {
				v, e := p.Invoke(context.Background(), []string{fmt.Sprint(i), fmt.Sprint(j)})
				if e != nil || v != fmt.Sprint(i+j) {
					t.Errorf("concurrent %d/%d %q %v", i, j, v, e)
				}
			}
		}(i)
	}
	wg.Wait()
	t.Log("256 concurrent public API calls; input and canonical capture analog qualified")
}

func TestRunicPreviewExplicitExclusions(t *testing.T) {
	cases := map[string]string{
		"sealed":            canonicalTestHeader + "WORK Compute WITH SIGIL a AS INTEGER SEALED BY \"key\" MUST YIELD INTEGER:\nBESTOW a\n" + r1Main,
		"noninteger":        canonicalTestHeader + "WORK Compute WITH SIGIL a AS TEXT MUST YIELD INTEGER:\nBESTOW 1\n" + r1Main,
		"invisible":         r1Source("INVISIBLE SIGIL hidden AS INTEGER BE a\nBESTOW hidden"),
		"ephemeral":         r1Source("EPHEMERAL SIGIL local AS INTEGER BE a\nBESTOW local"),
		"output":            r1Source("SAY: a\nBESTOW a"),
		"compound":          r1Source("DISCERN a < b AND b > 0:\nBESTOW a\nOTHERWISE:\nBESTOW b\nCEASE DISCERN"),
		"nested-invocation": canonicalTestHeader + "WORK Helper WITH SIGIL a AS INTEGER MUST YIELD INTEGER:\nBESTOW a\nCEASE WORK.\nWORK Compute WITH SIGIL a AS INTEGER MUST YIELD INTEGER:\nSUMMON WORK Helper WITH SIGIL a TO YIELD SIGIL result\nBESTOW result\n" + r1Main,
	}
	for name, src := range cases {
		t.Run(name, func(t *testing.T) {
			if _, e := canonical.Check(src, previewFile); e != nil {
				t.Fatalf("exclusion must be valid canonical source: %v", e)
			}
			p, e := PrepareRunicPreview(src, previewFile, "Compute")
			var unsupported r1Unsupported
			if p != nil || !errors.As(e, &unsupported) {
				t.Fatalf("wrong refusal %v %v", p, e)
			}
		})
	}
}

// Host selection occurs only after the complete source has passed CHECK.
// An absent host-selected name has no source invocation span and must not
// masquerade as either an unsupported signature or a source diagnostic.
func TestRunicWorkSelectionDiagnostics(t *testing.T) {
	source := r1CaptureSource
	for _, name := range []string{"Missing", "compute", "", "line\nbreak"} {
		p, err := PrepareRunicPreview(source, previewFile, name)
		var unsupported r1Unsupported
		var diagnostic *canonical.Diagnostic
		if p != nil || err == nil || err.Error() != fmt.Sprintf("WORK %q not found", name) ||
			errors.As(err, &unsupported) || errors.As(err, &diagnostic) {
			t.Fatalf("missing host selection %q: %v %v", name, p, err)
		}
	}
	present := canonicalTestHeader + "WORK Textual MUST YIELD TEXT:\nBESTOW \"value\"\nCEASE WORK.\nWORK MAIN:\nCEASE WORK.\n"
	for _, name := range []string{"Textual", "MAIN"} {
		p, err := PrepareRunicPreview(present, previewFile, name)
		var unsupported r1Unsupported
		if p != nil || !errors.As(err, &unsupported) || err.Error() != "R.1 unsupported: WORK signature" {
			t.Fatalf("existing unsupported signature %q: %v %v", name, p, err)
		}
	}
	// A real source SUMMON to an unknown undertaking must keep C1-S006
	// and its exact source/position, even when the selected host name is absent.
	invalid := canonicalTestHeader + "WORK MAIN:\nSUMMON WORK Ghost\nCEASE WORK.\n"
	_, want := canonical.Check(invalid, previewFile)
	var wantDiagnostic *canonical.Diagnostic
	if !errors.As(want, &wantDiagnostic) || wantDiagnostic.Code != canonical.UnknownWork {
		t.Fatalf("fixture CHECK: %v", want)
	}
	p, err := PrepareRunicPreview(invalid, previewFile, "Missing")
	var diagnostic *canonical.Diagnostic
	if p != nil || !errors.As(err, &diagnostic) || *diagnostic != *wantDiagnostic || err.Error() != want.Error() {
		t.Fatalf("source CHECK precedence: %v %v want %v", p, err, want)
	}
}
