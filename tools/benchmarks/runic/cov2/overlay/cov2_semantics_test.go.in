// Test-only canonical witnesses and independent abstract event-coordinate
// schedules. The descriptor table is NEVER interpreted to compute a result.
package compiler

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

// Serialize full observed and independently predicted fingerprints without
// locally identifying paths. No artifact write is enabled in ordinary tests.
func cov2JSONOutcome(f cov2Outcome) map[string]any {
	return map[string]any{"value": f.value, "code": f.code, "cause": f.cause, "source": f.source, "output": f.output, "span": f.span, "steps": f.steps, "polls": f.polls, "calls": f.calls, "returned": f.returned}
}
func cov2Evidence(t testing.TB, name string, rows []map[string]any) {
	t.Helper()
	d := os.Getenv("SIC_COV2_EVIDENCE")
	if d == "" {
		return
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	for _, row := range rows {
		if err := enc.Encode(row); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(d, name), b.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}
func cov2Row(label string, budget, at int, got, want cov2Outcome) map[string]any {
	return map[string]any{"label": label, "budget": budget, "cancel_at": at, "actual": cov2JSONOutcome(got), "expected": cov2JSONOutcome(want)}
}

type cov2Outcome struct {
	value, code, cause, source, output string
	span                               canonical.Span
	steps, polls, calls                int
	returned                           bool
}

func cov2Checked(t testing.TB, src string) (*canonical.Manuscript, map[string]*canonical.Undertaking) {
	t.Helper()
	m, e := canonical.Check(src, cov2File)
	if e != nil {
		t.Fatal(e)
	}
	works := map[string]*canonical.Undertaking{}
	for i := range m.Works {
		works[m.Works[i].Name] = &m.Works[i]
	}
	return m, works
}
func cov2Canonical(t testing.TB, works map[string]*canonical.Undertaking, name string, args []string, budget, cutoff int) (f cov2Outcome) {
	t.Helper()
	ctx := &previewPoll{Context: context.Background(), at: cutoff}
	return cov2CanonicalContext(t, works, name, args, budget, ctx, func() int { return ctx.n })
}
func cov2CanonicalContext(t testing.TB, works map[string]*canonical.Undertaking, name string, args []string, budget int, ctx context.Context, polls func() int) (f cov2Outcome) {
	t.Helper()
	life := newExecutionLifetime(ctx)
	var o bytes.Buffer
	ex := &canonicalExecutor{ownsCheckedTree: true, name: cov2File, output: &o, works: works, lifetime: life, boundedSteps: true, stepAllowance: budget}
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
	w := works[name]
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

// Independent expected event sequence. These helpers enumerate expression
// entry charges, not expression values and not a new evaluator. Higher-level
// call scheduling is explicitly written per fixture below.
type cov2Event struct {
	charge bool
	span   canonical.Span
}
type cov2Schedule []cov2Event

func (s *cov2Schedule) c(sp canonical.Span) { *s = append(*s, cov2Event{true, sp}) }
func (s *cov2Schedule) p(sp canonical.Span) { *s = append(*s, cov2Event{false, sp}) }
func (s *cov2Schedule) node(e *canonical.Expression) {
	s.c(e.Span)
	if e.Kind == canonical.BinaryExpression {
		s.node(e.Left)
	}
	if e.Kind == canonical.BinaryExpression || e.Kind == canonical.UnaryExpression {
		s.node(e.Right)
	}
}
func (s *cov2Schedule) rooted(e *canonical.Expression) { s.p(e.Span); s.node(e) }
func (s *cov2Schedule) assign(in canonical.Instruction) {
	s.c(in.Span)
	s.rooted(in.Expression)
	if in.Kind == canonical.Mutation {
		s.p(in.Span)
	}
}
func (s *cov2Schedule) ret(in canonical.Instruction) {
	s.c(in.Span)
	s.p(in.Span)
	s.rooted(in.Expression)
	s.p(in.Span)
}
func (s *cov2Schedule) beginCall(in canonical.Instruction) {
	s.c(in.Span)
	for _, arg := range in.Arguments {
		s.rooted(arg)
	}
	s.c(in.Span)
}
func cov2Predicted(seq cov2Schedule, value string, budget, at, calls int, terminal *cov2Outcome) (f cov2Outcome) {
	f.calls = calls
	for _, event := range seq {
		f.polls++
		if at > 0 && f.polls >= at {
			f.cause = "context canceled"
			if event.span.Start.Line > 0 {
				f.code = "C1-R018"
				f.source = cov2File
				f.span = event.span
			}
			return
		}
		if event.charge {
			if f.steps >= budget {
				f.code = "C1-R001"
				f.cause = "execution step limit exceeded"
				f.source = cov2File
				f.span = event.span
				return
			}
			f.steps++
		}
	}
	if terminal != nil {
		f.code = terminal.code
		f.cause = terminal.cause
		f.source = terminal.source
		f.span = terminal.span
		return
	}
	f.returned = true
	f.value = value
	return
}
func cov2Require(t testing.TB, got, want cov2Outcome) {
	t.Helper()
	if got != want {
		t.Fatalf("observed %+v expected %+v", got, want)
	}
}
func TestCOV2CanonicalPrefixes(t *testing.T) {
	src := cov2Source(cov2ParentBody)
	cov2Want(t, src)
	_, w := cov2Checked(t, src)
	p, c := w["Parent"], w["Child"]
	var seq cov2Schedule
	seq.p(canonical.Span{})
	seq.c(p.Span)
	seq.assign(p.Body[0])
	seq.beginCall(p.Body[1])
	seq.assign(c.Body[0])
	seq.ret(c.Body[1])
	seq.p(p.Body[1].Span)
	seq.ret(p.Body[2])
	seq.p(p.Span)
	full := cov2Predicted(seq, "28", 1000, 0, 0, nil)
	got := cov2Canonical(t, w, "Parent", []string{"5"}, 1000, 0)
	cov2Require(t, got, full)
	comparisons := 0
	var rows []map[string]any
	for b := 0; b <= full.steps+1; b++ {
		for cutoff := 0; cutoff <= full.polls+1; cutoff++ {
			got, want := cov2Canonical(t, w, "Parent", []string{"5"}, b, cutoff), cov2Predicted(seq, "28", b, cutoff, 0, nil)
			cov2Require(t, got, want)
			rows = append(rows, cov2Row("root", b, cutoff, got, want))
			comparisons++
		}
	}
	// Canonical real instruction invocation in an actual caller frame with one
	// active caller. Probe every boundary, including the post-return lifetime
	// check. No inaccessible callee internals are inspected or fabricated.
	call := p.Body[1]
	var callseq cov2Schedule
	callseq.beginCall(call)
	callseq.assign(c.Body[0])
	callseq.ret(c.Body[1])
	callseq.p(call.Span)
	callfull := cov2Predicted(callseq, "21", 1000, 0, 1, nil)
	commits, uncommitted := 0, 0
	for b := 0; b <= callfull.steps+1; b++ {
		for cutoff := 0; cutoff <= callfull.polls+1; cutoff++ {
			want := cov2Predicted(callseq, "21", b, cutoff, 1, nil)
			got, local, capture := cov2CallerFrame(t, w, call, b, cutoff)
			cov2Require(t, got, want)
			row := cov2Row("capture", b, cutoff, got, want)
			row["caller_local"] = local
			row["caller_capture"] = capture
			rows = append(rows, row)
			if local != "7" {
				t.Fatal("callee mutated caller binding", local)
			}
			if want.returned {
				if capture != "21" {
					t.Fatal("missing/wrong committed capture", capture)
				}
				commits++
			} else {
				if capture != "" {
					t.Fatal("published failed result", capture)
				}
				uncommitted++
			}
		}
	}
	// Exactly overflow in the callee's mutation, after caller argument staging.
	// Parent input (2^65536-3) +2 remains in range, child *3 does not.
	in := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 65536), big.NewInt(3))
	var failureSeq cov2Schedule
	failureSeq.p(canonical.Span{})
	failureSeq.c(p.Span)
	failureSeq.assign(p.Body[0])
	failureSeq.beginCall(call)
	mutation := c.Body[0]
	failureSeq.c(mutation.Span)
	failureSeq.rooted(mutation.Expression)
	terminal := &cov2Outcome{code: "C1-R001", cause: errIntegerLimit.Error(), source: cov2File, span: mutation.Expression.Span}
	failureFull := cov2Predicted(failureSeq, "", 1000, 0, 0, terminal)
	overflow := 0
	for b := 0; b <= failureFull.steps+1; b++ {
		for cutoff := 0; cutoff <= failureFull.polls+1; cutoff++ {
			got, want := cov2Canonical(t, w, "Parent", []string{in.String()}, b, cutoff), cov2Predicted(failureSeq, "", b, cutoff, 0, terminal)
			cov2Require(t, got, want)
			rows = append(rows, cov2Row("callee-overflow", b, cutoff, got, want))
			overflow++
		}
	}
	cov2Evidence(t, "prefixes.jsonl", rows)
	t.Logf("COV2_CANONICAL_PREFIX success_steps=%d polls=%d full_cross_prefixes=%d caller_commit_prefixes=%d captured=%d unpublished=%d overflow_prefixes=%d", full.steps, full.polls, comparisons, commits+uncommitted, commits, uncommitted, overflow)
}
func cov2CallerFrame(t testing.TB, w map[string]*canonical.Undertaking, in canonical.Instruction, budget, cutoff int, duplicate ...bool) (f cov2Outcome, local, capture string) {
	t.Helper()
	ctx := &previewPoll{Context: context.Background(), at: cutoff}
	var o bytes.Buffer
	ex := &canonicalExecutor{ownsCheckedTree: true, name: cov2File, output: &o, works: w, lifetime: newExecutionLifetime(ctx), calls: 1, boundedSteps: true, stepAllowance: budget}
	frame := newCanonicalFrame(nil)
	seven, e := parseInteger("7")
	if e != nil {
		panic(e)
	}
	ex.establish(frame, "local", valueFromInteger(seven), in.Span, false)
	if len(duplicate) > 0 && duplicate[0] {
		ex.establish(frame, "result", valueFromInteger(seven), in.Span, false)
	}
	read := func(name string) string {
		_, entry, exists := frame.resolve(name)
		if !exists {
			return ""
		}
		n, ok := entry.canonical.asInteger()
		if !ok {
			panic("wrong domain")
		}
		return n.String()
	}
	defer func() {
		if x := recover(); x != nil {
			if a, ok := x.(canonicalAbort); ok {
				f.code = a.err.Code
				f.cause = a.err.Cause.Error()
				f.span = a.err.Span
				f.source = a.err.Source
			} else {
				panic(x)
			}
		}
		f.steps = ex.steps
		f.polls = ctx.n
		f.calls = ex.calls
		f.output = o.String()
		local = read("local")
		capture = read("result")
		if f.code == "" {
			f.returned = true
			f.value = capture
		}
	}()
	ex.instruction(in, frame)
	return
}

type cov2GeneratedNode struct {
	add      int
	children []int
}

func cov2Generated(seed int) (string, *big.Int, int) {
	rng := rand.New(rand.NewSource(int64(seed) ^ 0xC021))
	n := 2 + rng.Intn(3)
	nodes := make([]cov2GeneratedNode, n)
	names := make([]string, n)
	names[0] = "Parent"
	for i := 1; i < n; i++ {
		names[i] = fmt.Sprintf("Member%d", i)
	}
	for i := 0; i < n; i++ {
		nodes[i].add = seed + 1 + i
		if i+1 < n {
			nodes[i].children = append(nodes[i].children, i+1)
			if i+2 < n && rng.Intn(2) == 0 {
				nodes[i].children = append(nodes[i].children, i+2+rng.Intn(n-i-2))
			}
		}
	}
	var graph func(int, *big.Int) *big.Int
	graph = func(i int, x *big.Int) *big.Int {
		local := new(big.Int).Add(x, big.NewInt(int64(nodes[i].add)))
		sum := new(big.Int).Set(local)
		for _, child := range nodes[i].children {
			sum.Add(sum, graph(child, local))
		}
		return sum
	}
	parts := make([]string, n)
	for i, node := range nodes {
		var b strings.Builder
		fmt.Fprintf(&b, "WORK %s\nWITH SIGIL x AS INTEGER\nMUST YIELD INTEGER:\nSIGIL local AS INTEGER BE x + %d\n", names[i], node.add)
		if i != 0 {
			b.WriteString("local BECOMES local + 0\n")
		}
		for j, c := range node.children {
			fmt.Fprintf(&b, "SUMMON WORK %s WITH SIGIL local TO YIELD SIGIL r%d\n", names[c], j)
		}
		b.WriteString("BESTOW local")
		for j := range node.children {
			fmt.Fprintf(&b, " + r%d", j)
		}
		b.WriteString("\nCEASE WORK.")
		parts[i] = b.String()
	}
	if seed%2 == 0 {
		for i, j := 0, len(parts)-1; i < j; i, j = i+1, j-1 {
			parts[i], parts[j] = parts[j], parts[i]
		}
	}
	// Unselected canonical-valid unsupported WORK remains validated but not admitted.
	parts = append(parts, "WORK Unselected MUST YIELD TEXT:\nBESTOW \"unused\"\nCEASE WORK.")
	return cov2Source(strings.Join(parts, "\n")), graph(0, big.NewInt(int64(seed-256))), n
}
func TestCOV2GeneratedGraphs(t *testing.T) {
	count, works, sites, nodes := 0, 0, 0, 0
	var rows []map[string]any
	for i := 0; i < 512; i++ {
		src, want, n := cov2Generated(i)
		b := cov2Want(t, src)
		if len(b.Works) != n {
			t.Fatal("reachable closure", i, len(b.Works), n)
		}
		_, m := cov2Checked(t, src)
		got := cov2Canonical(t, m, "Parent", []string{fmt.Sprint(i - 256)}, 1000000, 0)
		if !got.returned || got.value != want.String() || got.calls != 0 || got.output != "" {
			t.Fatal(i, got, want)
		}
		descriptorBytes, e := json.Marshal(b)
		if e != nil {
			t.Fatal(e)
		}
		rows = append(rows, map[string]any{"seed": i, "source_sha256": fmt.Sprintf("%x", sha256.Sum256([]byte(src))), "descriptor_sha256": fmt.Sprintf("%x", sha256.Sum256(descriptorBytes)), "input": fmt.Sprint(i - 256), "oracle": want.String(), "observed": cov2JSONOutcome(got), "closure": len(b.Works)})
		count++
		works += len(b.Works)
		for _, w := range b.Works {
			sites += len(w.Sites)
			nodes += len(w.Records)
		}
		// For each actual source's first call, change the argument root to a
		// different valid index; reject even if another record has identical value.
		bad := cov2Own(b)
		for j := range bad.Works {
			if len(bad.Works[j].Sites) > 0 {
				bad.Works[j].Sites[0].Arguments[0] = 0
				break
			}
		}
		if _, e := cov2Admit(src, cov2File, "Parent", bad); e == nil {
			t.Fatal("accepted corrupted argument root", i)
		}
	}
	cov2Evidence(t, "generated.jsonl", rows)
	t.Logf("COV2_GENERATED seed_range=0..511 graphs=%d reached_works=%d static_calls=%d descriptors=%d oracle_matches=%d modified_argument_rejections=%d", count, works, sites, nodes, count, count)
}

func TestCOV2SourceAndClosure(t *testing.T) {
	cases := []struct {
		name, source   string
		canonicalValid bool
	}{
		{"unknown", strings.Replace(cov2ParentBody, "SUMMON WORK Child", "SUMMON WORK Absent", 1), false},
		{"arity", strings.Replace(cov2ParentBody, "WITH SIGIL local TO YIELD", "WITH SIGIL local, SIGIL x TO YIELD", 1), false},
		{"capture collision", strings.Replace(cov2ParentBody, "YIELD SIGIL result", "YIELD SIGIL local", 1), false},
		{"cyclic self", strings.Replace(cov2ParentBody, "SUMMON WORK Child", "SUMMON WORK Parent", 1), true},
		{"cyclic mutual", strings.Replace(cov2ParentBody, "local BECOMES local * 3", "SUMMON WORK Parent WITH SIGIL local TO YIELD SIGIL r\nlocal BECOMES r", 1), true},
		{"unsupported callee", strings.Replace(cov2ParentBody, "local BECOMES local * 3", "SAY: local\nlocal BECOMES local * 3", 1), true},
		{"unsupported dead callee", strings.Replace(cov2ParentBody, "BESTOW local + result", "BESTOW local + result\nSUMMON WORK Other WITH SIGIL local\n", 1) + "\nWORK Other WITH SIGIL q AS INTEGER MUST YIELD INTEGER:\nSAY: q\nBESTOW q\nCEASE WORK.", true},
		{"division not combined", strings.Replace(cov2ParentBody, "local * 3", "local / 3", 1), true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			src := cov2Source(c.source)
			_, ce := canonical.Check(src, cov2File)
			if (ce == nil) != c.canonicalValid {
				t.Fatalf("unexpected canonical CHECK %v", ce)
			}
			b, e := cov2Produce(src, cov2File, "Parent")
			if e == nil {
				_, e = cov2Admit(src, cov2File, "Parent", b)
			}
			if e == nil {
				t.Fatal("admitted exclusion")
			}
			// Error precedence on invalid manuscript even with corrupt header.
			if !c.canonicalValid {
				_, e2 := cov2Admit(src, cov2File, "Parent", cov2Bundle{})
				if e2 == nil || e2.Error() != ce.Error() {
					t.Fatal("CHECK precedence", e2, ce)
				}
			}
		})
	}
	src := cov2Source("WORK Parent MUST YIELD INTEGER:\nSUMMON WORK First TO YIELD SIGIL first\nSUMMON WORK Second TO YIELD SIGIL second\nBESTOW first + second\nCEASE WORK.\nWORK First MUST YIELD INTEGER:\nBESTOW 1\nCEASE WORK.\nWORK Second MUST YIELD INTEGER:\nBESTOW 2\nCEASE WORK.")
	b := cov2Want(t, src)
	for i := range b.Works {
		if b.Works[i].Name == "Parent" {
			q := cov2Own(b)
			a, z := &q.Works[i].Sites[0], &q.Works[i].Sites[1]
			a.Target = z.Target
			a.TargetSpan = z.TargetSpan
			a.TargetName = z.TargetName
			if _, e := cov2Admit(src, cov2File, "Parent", q); e == nil {
				t.Fatal("same-signature substituted target")
			}
			break
		}
	}
	// A separately well-formed extra WORK plan, outside the selected closure.
	src = cov2Source(cov2ParentBody + "\nWORK Extra MUST YIELD INTEGER:\nBESTOW 0\nCEASE WORK.")
	b = cov2Want(t, src)
	extra, e := cov2Produce(src, cov2File, "Extra")
	if e != nil {
		t.Fatal(e)
	}
	b.Works = append(b.Works, extra.Works...)
	if _, e := cov2Admit(src, cov2File, "Parent", b); e == nil {
		t.Fatal("unreferenced plan")
	}
	t.Logf("COV2_EXCLUSIONS source_and_graph_cases=%d same_signature_target=PASS unreferenced_member=PASS", len(cases))
}

func TestCOV2CanonicalCallShapes(t *testing.T) {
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
			cov2Want(t, src)
			_, w := cov2Checked(t, src)
			got := cov2Canonical(t, w, "Parent", h.args, 10000, 0)
			if !got.returned || got.value != h.want || got.calls != 0 || got.output != "" {
				t.Fatal(got, h.want)
			}
		})
	}
	src := cov2Source(cov2ParentBody)
	b := cov2Want(t, src)
	_, m := cov2Checked(t, src)
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			owned, e := cov2Admit(src, cov2File, "Parent", b)
			if e != nil || len(owned.Works) != 2 {
				t.Error("concurrent admission", e)
				return
			}
			got := cov2Canonical(t, m, "Parent", []string{fmt.Sprint(i - 16)}, 1000, 0)
			if !got.returned || got.value != fmt.Sprint(4*(i-16+2)) || got.calls != 0 {
				t.Error(got)
			}
		}(i)
	}
	wg.Wait()
	t.Logf("COV2_CALL_SHAPES hand=%d concurrent_shared_descriptor_and_checked_source=32", len(hand))
}

// Bound the graph independently of dynamic recursive semantics. The 129th
// entry is a canonical runtime refusal, not a change to the public grammar.
func TestCOV2BoundsAndDepth(t *testing.T) {
	for _, n := range []int{127, 128, 129} {
		names := make([]string, n)
		names[0] = "Parent"
		for i := 1; i < n; i++ {
			names[i] = fmt.Sprintf("Depth%d", i)
		}
		var b strings.Builder
		for i, name := range names {
			fmt.Fprintf(&b, "WORK %s MUST YIELD INTEGER:\n", name)
			if i+1 < n {
				fmt.Fprintf(&b, "SUMMON WORK %s TO YIELD SIGIL r\nBESTOW r\n", names[i+1])
			} else {
				b.WriteString("BESTOW 1\n")
			}
			b.WriteString("CEASE WORK.\n")
		}
		src := cov2Source(b.String())
		_, w := cov2Checked(t, src)
		plan, e := cov2Produce(src, cov2File, "Parent")
		if e == nil {
			_, e = cov2Admit(src, cov2File, "Parent", plan)
		}
		if (e == nil) != (n <= 128) {
			t.Fatal(n, e)
		}
		f := cov2Canonical(t, w, "Parent", nil, 1000000, 0)
		if n <= 128 {
			if !f.returned || f.value != "1" || f.calls != 0 {
				t.Fatal(n, f)
			}
		} else {
			in := w[names[127]].Body[0]
			if f.code != "C1-R001" || f.cause != "invocation depth limit exceeded" || f.span != in.Span || f.calls != 0 || f.steps != 257 {
				t.Fatal("depth", f)
			}
			// A failed charge never increments steps or performs the depth check.
			budget := cov2Canonical(t, w, "Parent", nil, 256, 0)
			if budget.code != "C1-R001" || budget.cause != "execution step limit exceeded" || budget.span != in.Span || budget.steps != 256 || budget.calls != 0 {
				t.Fatal("budget precedence", budget)
			}
			cancel := cov2Canonical(t, w, "Parent", nil, 256, 258)
			if cancel.code != "C1-R018" || cancel.span != in.Span || cancel.steps != 256 || cancel.calls != 0 {
				t.Fatal("cancel precedence", cancel)
			}
		}
	}
	for _, n := range []int{511, 512, 513} {
		var b strings.Builder
		b.WriteString("WORK Parent MUST YIELD INTEGER:\n")
		for i := 0; i < n; i++ {
			fmt.Fprintf(&b, "SIGIL s%d BE %d\n", i, i)
		}
		b.WriteString("BESTOW 1\nCEASE WORK.")
		src := cov2Source(b.String())
		_, _ = cov2Checked(t, src)
		q, e := cov2Produce(src, cov2File, "Parent")
		if e == nil {
			_, e = cov2Admit(src, cov2File, "Parent", q)
		}
		if (e == nil) != (n <= 512) {
			t.Fatal("slot bound", n, e)
		}
	}
	for _, count := range []int{4095, 4096, 4097} {
		// PARAM(1) + 1023 mutation(4 nodes each) + return(2..4), exact bound.
		suffix := "x"
		if count == 4096 {
			suffix = "-x"
		}
		if count == 4097 {
			suffix = "--x"
		}
		buf := "WORK Parent WITH SIGIL x AS INTEGER MUST YIELD INTEGER:\n" + strings.Repeat("x BECOMES x + 1\n", 1023) + "BESTOW " + suffix + "\nCEASE WORK."
		src := cov2Source(buf)
		_, _ = cov2Checked(t, src)
		q, e := cov2Produce(src, cov2File, "Parent")
		if e == nil {
			if len(q.Works[0].Records) != count {
				t.Fatal("wrong scalar count", len(q.Works[0].Records), count)
			}
			_, e = cov2Admit(src, cov2File, "Parent", q)
		}
		if (e == nil) != (count <= 4096) {
			t.Fatal("record bound", count, e)
		}
	}
	t.Log("COV2_BOUNDS works=127/128/129 slots=511/512/513 descriptors=4095/4096/4097 depth_charge_cancel_precedence=PASS")
}

type cov2Handshake struct {
	context.Context
	at, n    int
	hit, ack chan struct{}
}

func (c *cov2Handshake) Err() error {
	c.n++
	if c.n == c.at {
		close(c.hit)
		<-c.ack
	}
	return c.Context.Err()
}
func TestCOV2RealContextAndPrecheck(t *testing.T) {
	src := cov2Source(cov2ParentBody)
	_, w := cov2Checked(t, src)
	p, c := w["Parent"], w["Child"]
	var seq cov2Schedule
	seq.p(canonical.Span{})
	seq.c(p.Span)
	seq.assign(p.Body[0])
	seq.beginCall(p.Body[1])
	seq.assign(c.Body[0])
	seq.ret(c.Body[1])
	seq.p(p.Body[1].Span)
	seq.ret(p.Body[2])
	seq.p(p.Span)
	count := 0
	for _, at := range []int{1, 3, 8, 11, 17, 23, 26, len(seq)} {
		ctx, cancel := context.WithCancel(context.Background())
		h := &cov2Handshake{Context: ctx, at: at, hit: make(chan struct{}), ack: make(chan struct{})}
		go func() { <-h.hit; cancel(); close(h.ack) }()
		want := cov2Predicted(seq, "28", 1000, at, 0, nil)
		got := cov2CanonicalContext(t, w, "Parent", []string{"5"}, 1000, h, func() int { return h.n })
		cov2Require(t, got, want)
		count++
	}
	in := p.Body[1]
	for _, pair := range [][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}, {1, 2}} {
		b, at := pair[0], pair[1]
		got, local, capture := cov2CallerFrame(t, w, in, b, at, true)
		terminal := &cov2Outcome{code: "C1-R002", cause: "duplicate result capture", source: cov2File, span: in.Span}
		want := cov2Predicted(cov2Schedule{{true, in.Span}}, "", b, at, 1, terminal)
		cov2Require(t, got, want)
		if local != "7" || capture != "7" {
			t.Fatal("duplicate overwritten caller")
		}
	}
	t.Logf("COV2_REAL_CONTEXT cancels=%d precheck_priority_cases=5", count)
}

func TestCOV2ExcludedMetadata(t *testing.T) {
	for _, c := range []struct{ name, body string }{
		{"protected", strings.Replace(cov2ParentBody, "SIGIL local AS INTEGER BE", "INVISIBLE SIGIL local AS INTEGER BE", 1)},
		{"temporary", strings.Replace(cov2ParentBody, "SIGIL local AS INTEGER BE", "EPHEMERAL SIGIL local AS INTEGER BE", 1)},
		{"sealed", strings.Replace(strings.Replace(cov2ParentBody, "WITH SIGIL local AS INTEGER\nMUST YIELD INTEGER:", "WITH SIGIL local AS INTEGER\nSEALED BY \"synthetic\" MUST YIELD INTEGER:", 1), "WITH SIGIL local TO YIELD", "WITH SIGIL local WITH SEAL \"synthetic\" TO YIELD", 1)},
		{"fraction target discarded", "WORK Parent MUST YIELD INTEGER:\nSUMMON WORK Child\nBESTOW 2\nCEASE WORK.\nWORK Child MUST YIELD FRACTION:\nBESTOW FRACTION 1 OVER 2\nCEASE WORK."},
		{"contextual alter", "WORK Parent MUST YIELD INTEGER:\nSIGIL x BE 8\nSUMMON WORK Child DRAWING UPON VISIBLE SIGILS TO YIELD SIGIL r\nBESTOW r\nCEASE WORK.\nWORK Child DRAWING UPON VISIBLE SIGILS MUST KNOW SIGIL x AS INTEGER TO ALTER MUST YIELD INTEGER:\nx BECOMES x + 1\nBESTOW x\nCEASE WORK."},
	} {
		src := cov2Source(c.body)
		if _, ce := canonical.Check(src, cov2File); ce != nil {
			t.Fatal(c.name, "fixture must be canonical valid", ce)
		}
		b, e := cov2Produce(src, cov2File, "Parent")
		if e == nil {
			_, e = cov2Admit(src, cov2File, "Parent", b)
		}
		if e == nil {
			t.Fatal("metadata exclusion", c.name)
		}
		t.Logf("COV2_METADATA case=%s canonical_valid=true rejected=true", c.name)
	}
}

func TestCOV2OrderedArgumentsAndModelSensitivity(t *testing.T) {
	src := cov2Source("WORK Parent MUST YIELD INTEGER:\nSUMMON WORK Pair WITH 11, 3 TO YIELD SIGIL r\nBESTOW r\nCEASE WORK.\nWORK Pair WITH SIGIL a AS INTEGER, SIGIL b AS INTEGER MUST YIELD INTEGER:\nBESTOW a - b\nCEASE WORK.")
	b := cov2Want(t, src)
	_, w := cov2Checked(t, src)
	p, c := w["Parent"], w["Pair"]
	for i := range b.Works {
		if b.Works[i].Name == "Parent" {
			q := cov2Own(b)
			a := q.Works[i].Sites[0].Arguments
			a[0], a[1] = a[1], a[0]
			if _, e := cov2Admit(src, cov2File, "Parent", q); e == nil {
				t.Fatal("swapped actual argument roots admitted")
			}
		}
	}
	var seq cov2Schedule
	seq.p(canonical.Span{})
	seq.c(p.Span)
	seq.beginCall(p.Body[0])
	seq.ret(c.Body[0])
	seq.p(p.Body[0].Span)
	seq.ret(p.Body[1])
	seq.p(p.Span)
	full := cov2Predicted(seq, "8", 1000, 0, 0, nil)
	n := 0
	var rows []map[string]any
	for budget := 0; budget <= full.steps+1; budget++ {
		for at := 0; at <= full.polls+1; at++ {
			want := cov2Predicted(seq, "8", budget, at, 0, nil)
			got := cov2Canonical(t, w, "Parent", nil, budget, at)
			cov2Require(t, got, want)
			rows = append(rows, cov2Row("ordered-arguments", budget, at, got, want))
			n++
		}
	}
	// Model sensitivity only: deliberately wrong EXPECTED event schedules
	// (not runtime modifications) must disagree with actual canonical outcomes.
	wrong := []cov2Schedule{}
	clone := func() cov2Schedule { return append(cov2Schedule(nil), seq...) }
	q := clone()
	q = append(q[:2], q[3:]...)
	wrong = append(wrong, q) // omitted invocation charge
	q = clone()
	q[3], q[5] = q[5], q[3]
	q[4], q[6] = q[6], q[4]
	wrong = append(wrong, q) // reorder rooted arguments
	q = clone()
	idx := -1
	for j := len(q) - 2; j > 0; j-- {
		if !q[j].charge && q[j].span == p.Body[0].Span {
			idx = j
			break
		}
	}
	if idx < 0 {
		t.Fatal("post-call poll missing in fixture")
	}
	q = append(q[:idx], q[idx+1:]...)
	wrong = append(wrong, q)
	q = clone()
	q[7].span = c.Span
	wrong = append(wrong, q) // wrong callee-entry span
	for i, m := range wrong {
		detected := false
		for at := 0; at <= full.polls+1; at++ {
			if cov2Canonical(t, w, "Parent", nil, 1000, at) != cov2Predicted(m, "8", 1000, at, 0, nil) {
				detected = true
				break
			}
		}
		if !detected {
			t.Fatal("model sensitivity", i)
		}
	}
	cov2Evidence(t, "argument-prefixes.jsonl", rows)
	t.Logf("COV2_ORDERED_ARGUMENTS prefixes=%d altered_actual_argument_order_rejected=1 wrong_model_schedules_detected=%d", n, len(wrong))
}
