package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
	"math/big"
	"reflect"
	"strings"
	"sync"
	"testing"
)

func cov2bWant(t *testing.T, src string) cov2bBundle {
	t.Helper()
	b, e := cov2bProduce(src, cov2File, "Parent")
	if e != nil {
		t.Fatal(e)
	}
	owned, e := cov2bAdmit(src, cov2File, "Parent", b)
	if e != nil || !reflect.DeepEqual(owned, b) {
		t.Fatal("owned admission", e)
	}
	return b
}
func TestCOV2BGenerated(t *testing.T) {
	var rows []map[string]any
	works, records, calls, changed, events := 0, 0, 0, 0, 0
	for seed := 0; seed < 512; seed++ {
		src, want, _ := cov2Generated(seed)
		b := cov2bWant(t, src)
		_, m := cov2Checked(t, src)
		got := cov2Canonical(t, m, "Parent", []string{fmt.Sprint(seed - 256)}, 1000000, 0)
		if !got.returned || got.value != want.String() || got.calls != 0 || got.output != "" {
			t.Fatal(seed, got, want)
		}
		schedule, e := cov2bStraightSchedule(b)
		if e != nil {
			t.Fatal(seed, e)
		}
		expected := cov2Predicted(schedule, want.String(), 1000000, 0, 0, nil)
		cov2Require(t, got, expected)
		events += len(schedule)
		works += len(b.Works)
		n, k := 0, 0
		for _, w := range b.Works {
			n += len(w.Code)
			for _, r := range w.Code {
				if r.Kind == 32 {
					k++
				}
			}
		}
		records += n
		calls += k
		q := cov2bOwn(b)
		done := false
		for i := range q.Works {
			for j, r := range q.Works[i].Code {
				if r.Kind == 32 {
					q.Works[i].Code[j].B++
					done = true
					break
				}
			}
			if done {
				break
			}
		}
		if !done {
			t.Fatal("missing call")
		}
		if _, e := cov2bAdmit(src, cov2File, "Parent", q); e == nil {
			t.Fatal("accepted wrong continuation", seed)
		}
		changed++
		raw, e := json.Marshal(b)
		if e != nil {
			t.Fatal(e)
		}
		rows = append(rows, map[string]any{"seed": seed, "source_sha256": fmt.Sprintf("%x", sha256.Sum256([]byte(src))), "record_sha256": fmt.Sprintf("%x", sha256.Sum256(raw)), "works": len(b.Works), "records": n, "calls": k, "canonical": cov2JSONOutcome(got), "oracle": want.String(), "record_schedule_events": len(schedule), "record_schedule_expected": cov2JSONOutcome(expected)})
	}
	cov2Evidence(t, "executable-generated.jsonl", rows)
	t.Logf("COV2B_GENERATED sources=512 works=%d records=%d calls=%d changed_continuations=%d canonical_oracle_matches=512 schedule_events=%d", works, records, calls, changed, events)
}
func TestCOV2BAdversarial(t *testing.T) {
	src := cov2Source(cov2ParentBody)
	b := cov2bWant(t, src)
	count := 0
	for wi, w := range b.Works {
		for pc := range w.Code {
			for field := 0; field < 6; field++ {
				q := cov2bOwn(b)
				r := &q.Works[wi].Code[pc]
				switch field {
				case 0:
					r.Kind ^= 1
				case 1:
					r.Reserved = 1
				case 2:
					r.A++
				case 3:
					r.B++
				case 4:
					r.Span++
				case 5:
					q.Works[wi].Spans[pc].End.Column++
				}
				if _, e := cov2bAdmit(src, cov2File, "Parent", q); e == nil {
					t.Fatal("accepted changed actual record", wi, pc, field)
				}
				count++
			}
		}
	}
	controls := []func(*cov2bBundle){
		func(q *cov2bBundle) { q.Version++ }, func(q *cov2bBundle) { q.Policy += "!" }, func(q *cov2bBundle) { q.Root++ }, func(q *cov2bBundle) { q.Source[0] ^= 1 }, func(q *cov2bBundle) { q.File += "!" }, func(q *cov2bBundle) { q.RootName += "!" },
		func(q *cov2bBundle) { q.Works[0].Name += "!" }, func(q *cov2bBundle) { q.Works[0].Span.End.Offset++ }, func(q *cov2bBundle) { q.Works[0].Slots++ }, func(q *cov2bBundle) { q.Works[0].Parameters++ }, func(q *cov2bBundle) { q.Works[0].Constants[0] = "1" }, func(q *cov2bBundle) { q.Works[0].Code = q.Works[0].Code[:1] }, func(q *cov2bBundle) { q.Works = q.Works[1:] }, func(q *cov2bBundle) { q.Works = append(q.Works, q.Works[0]) },
	}
	for i, f := range controls {
		q := cov2bOwn(b)
		f(&q)
		if _, e := cov2bAdmit(src, cov2File, "Parent", q); e == nil {
			t.Fatal("header control", i)
		}
	}
	// Additional independently malformed flow, without the source matcher.
	arities := map[int]int{}
	for _, w := range b.Works {
		arities[w.ID] = w.Parameters
	}
	p, e := cov2bDecode(b, b.Works[0])
	if e != nil {
		t.Fatal(e)
	}
	flowCount := 0
	for pc, n := range p.Code {
		if n.Op == cov2bStage || n.Op == cov2bEnter || n.Op == cov2bFinish || n.Op == cov2bPost || n.Op == cov2bRestore {
			q := p
			q.Code = append([]r1Node(nil), p.Code...)
			q.Code[pc] = r1Node{Op: r1Jump, Target: pc + 1}
			if e := cov2bFlow(q, arities); e == nil {
				t.Fatal("direct flow bypass", pc)
			}
			flowCount++
		}
	}
	q, e := cov2bAdmit(src, cov2File, "Parent", b)
	if e != nil {
		t.Fatal(e)
	}
	old := cov2bOwn(b)
	b.Works[0].Code[0].Kind = 0
	b.Works[0].Constants[0] = "corruption"
	b.Works[0].Spans[0].Start.Line++
	if !reflect.DeepEqual(q, old) {
		t.Fatal("ownership alias")
	}
	if _, e := cov2bAdmit(strings.Replace(src, "local * 3", "local * 4", 1), cov2File, "Parent", old); e == nil {
		t.Fatal("stale source")
	}
	if _, e := cov2bAdmit(src, "other.sic", "Parent", old); e == nil {
		t.Fatal("stale filename")
	}
	t.Logf("COV2B_ADVERSARIAL actual_record_mutations=%d header_mutations=%d direct_flow_bypass=%d stale_and_ownership=PASS", count, len(controls), flowCount)
}
func TestCOV2BShapes(t *testing.T) {
	hand := []string{
		"WORK Parent MUST YIELD INTEGER:\nSUMMON WORK Pair WITH 11, 3 TO YIELD SIGIL r\nBESTOW r\nCEASE WORK.\nWORK Pair WITH SIGIL a AS INTEGER, SIGIL b AS INTEGER MUST YIELD INTEGER:\nBESTOW a - b\nCEASE WORK.",
		"WORK Parent MUST YIELD INTEGER:\nSUMMON WORK Child\nBESTOW 7\nCEASE WORK.\nWORK Child MUST YIELD INTEGER:\nBESTOW 11\nCEASE WORK.",
		"WORK Parent MUST YIELD INTEGER:\nSIGIL i BE 0\nSIGIL acc BE 0\nREPEAT WHILE i < 4:\nSUMMON WORK Child WITH SIGIL i TO YIELD SIGIL r\nacc BECOMES acc + r\ni BECOMES i + 1\nCEASE REPEAT\nBESTOW acc\nCEASE WORK.\nWORK Child WITH SIGIL a AS INTEGER MUST YIELD INTEGER:\nBESTOW a + 2\nCEASE WORK.",
		"WORK Parent WITH SIGIL x AS INTEGER MUST YIELD INTEGER:\nSIGIL acc BE 0\nDISCERN x > 1:\nSUMMON WORK High TO YIELD SIGIL local\nacc BECOMES local\nOTHERWISE:\nSUMMON WORK Low TO YIELD SIGIL local\nacc BECOMES local\nCEASE DISCERN\nBESTOW acc\nCEASE WORK.\nWORK Low MUST YIELD INTEGER:\nBESTOW 4\nCEASE WORK.\nWORK High MUST YIELD INTEGER:\nBESTOW 9\nCEASE WORK.",
		"WORK Parent MUST YIELD INTEGER:\nSUMMON WORK Child TO YIELD SIGIL r\nBESTOW r\nCEASE WORK.\nWORK Child MUST YIELD INTEGER:\nBESTOW 5\nSUMMON WORK Later\nCEASE WORK.\nWORK Later MUST YIELD INTEGER:\nBESTOW 9\nCEASE WORK.",
		cov2ParentBody,
	}
	for _, s := range hand {
		cov2bWant(t, cov2Source(s))
	}
	// Direct branch-to-interior and wrong target with same arity.
	src := cov2Source(hand[3])
	b := cov2bWant(t, src)
	arities := map[int]int{}
	for _, w := range b.Works {
		arities[w.ID] = w.Parameters
	}
	p, e := cov2bDecode(b, b.Works[0])
	if e != nil {
		t.Fatal(e)
	}
	branch, inner, call := -1, -1, -1
	for i, n := range p.Code {
		if n.Op == r1JumpFalse {
			branch = i
		}
		if n.Op == cov2bPost {
			inner = i
		}
		if n.Op == cov2bEnter && call < 0 {
			call = i
		}
	}
	if branch < 0 || inner < 0 || call < 0 {
		t.Fatal("shape")
	}
	copyP := p
	copyP.Code = append([]r1Node(nil), p.Code...)
	copyP.Code[branch].Target = inner
	if e := cov2bFlow(copyP, arities); e == nil {
		t.Fatal("direct interior entry")
	}
	bad := cov2bOwn(b)
	a := &bad.Works[0].Code[call]
	for i, arity := range arities {
		if i != int(a.A) && arity == arities[int(a.A)] {
			a.A = uint32(i)
			break
		}
	}
	if _, e := cov2bAdmit(src, cov2File, "Parent", bad); e == nil {
		t.Fatal("same-arity target substitution")
	}
	// Verify swapped arguments (not merely stage order), using distinct literal values.
	src = cov2Source(hand[0])
	b = cov2bWant(t, src)
	q := cov2bOwn(b)
	var lits []int
	for i, x := range q.Works[0].Code {
		if x.Kind == 4 {
			lits = append(lits, i)
		}
	}
	if len(lits) != 2 {
		t.Fatal(lits)
	}
	w := &q.Works[0]
	w.Constants[lits[0]], w.Constants[lits[1]] = w.Constants[lits[1]], w.Constants[lits[0]]
	if _, e := cov2bAdmit(src, cov2File, "Parent", q); e == nil {
		t.Fatal("swapped actual argument values")
	}
	// Source-level exclusions and independently submitted stale/malformed bundle.
	for _, s := range []string{strings.Replace(cov2ParentBody, "SUMMON WORK Child", "SUMMON WORK Parent", 1)} {
		if _, e := canonical.Check(cov2Source(s), cov2File); e != nil {
			t.Fatal("invalid exclusion fixture", e)
		}
		if _, e := cov2bProduce(cov2Source(s), cov2File, "Parent"); e == nil {
			t.Fatal("out-of-scope source")
		}
	}
	for _, op := range []string{"/", "%"} {
		src = cov2Source(strings.Replace(cov2ParentBody, "local * 3", "local "+op+" 3", 1))
		_ = cov2bWant(t, src)
	}
	src = cov2Source(cov2ParentBody)
	b = cov2bWant(t, src)
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, e := cov2bAdmit(src, cov2File, "Parent", b); e != nil {
				t.Error(e)
			}
		}()
	}
	wg.Wait()
	t.Log("COV2B_SHAPES hand=6 same_arity_target_swap=PASS swapped_literals=PASS independent_interior_edge=PASS exclusions=1 concurrent_admissions=32")
}

// Manufacture a source-corresponding but never producer-approved cyclic
// bundle, to prove the independent verifier detects recursion itself.
func TestCOV2BIndependentGraph(t *testing.T) {
	src := cov2Source(strings.Replace(cov2ParentBody, "SUMMON WORK Child", "SUMMON WORK Parent", 1))
	m, e := canonical.Check(src, cov2File)
	if e != nil {
		t.Fatal(e)
	}
	targets := map[string]int{}
	for i, w := range m.Works {
		targets[w.Name] = i
	}
	id := targets["Parent"]
	w, e := cov2bEncodeWork(src, m, id, targets)
	if e != nil {
		t.Fatal(e)
	}
	b := cov2bBundle{Version: cov2bVersion, Source: sha256.Sum256([]byte(src)), File: cov2File, RootName: "Parent", Policy: cov2bPolicy, Root: id, Works: []cov2bWork{w}}
	if _, e := cov2bAdmit(src, cov2File, "Parent", b); e == nil || !strings.Contains(e.Error(), "cycle") {
		t.Fatal("independent graph cycle", e)
	}
	// Extra independently source-matched executable member not in main closure.
	src = cov2Source(cov2ParentBody + "\nWORK Extra MUST YIELD INTEGER:\nBESTOW 0\nCEASE WORK.")
	b = cov2bWant(t, src)
	x, e := cov2bProduce(src, cov2File, "Extra")
	if e != nil {
		t.Fatal(e)
	}
	b.Works = append(b.Works, x.Works...)
	if _, e := cov2bAdmit(src, cov2File, "Parent", b); e == nil || !strings.Contains(e.Error(), "unreferenced") {
		t.Fatal("independent graph reach", e)
	}
	t.Log("COV2B_INDEPENDENT_GRAPH exact_source_cycle=REJECTED exact_source_extra_member=REJECTED")
}
func TestCOV2BActualBounds(t *testing.T) {
	for _, n := range []int{4095, 4096, 4097} {
		// Actual PC inventory: establishment=5, mutation=6(+2 negation),
		// literal return=6. Construct exact adjacent numeric record counts.
		est := 2 - n%2
		remain := n - 5*est - 6
		mut := remain / 6
		unary := (remain % 6) / 2
		var s strings.Builder
		s.WriteString("WORK Parent MUST YIELD INTEGER:\nSIGIL data BE 0\n")
		if est == 2 {
			s.WriteString("SIGIL extra BE 0\n")
		}
		for i := 0; i < mut; i++ {
			if i < unary {
				s.WriteString("data BECOMES -data\n")
			} else {
				s.WriteString("data BECOMES data\n")
			}
		}
		s.WriteString("BESTOW data\nCEASE WORK.")
		src := cov2Source(s.String())
		m, e := canonical.Check(src, cov2File)
		if e != nil {
			t.Fatal(e)
		}
		targets := map[string]int{"Parent": 0}
		w, e := cov2bEncodeWork(src, m, 0, targets)
		if e != nil || len(w.Code) != n {
			t.Fatal("constructed actual records", n, len(w.Code), e)
		}
		b := cov2bBundle{Version: cov2bVersion, Source: sha256.Sum256([]byte(src)), File: cov2File, RootName: "Parent", Policy: cov2bPolicy, Root: 0, Works: []cov2bWork{w}}
		_, e = cov2bAdmit(src, cov2File, "Parent", b)
		if (e == nil) != (n <= 4096) {
			t.Fatal(n, e)
		}
		_, e = cov2bProduce(src, cov2File, "Parent")
		if (e == nil) != (n <= 4096) {
			t.Fatal("producer", n, e)
		}
	}
	// Shape-only adjacent aggregate storage tests, not claims of source validity.
	for _, n := range []int{16383, 16384, 16385} {
		q := cov2bBundle{Version: cov2bVersion, Policy: cov2bPolicy}
		remain := n
		for i := 0; remain > 0; i++ {
			k := min(4096, remain)
			q.Works = append(q.Works, cov2bWork{ID: i, Code: make([]cov2bRecord, k), Spans: make([]canonical.Span, k), Constants: make([]string, k)})
			remain -= k
		}
		if e := cov2bShape(q); (e == nil) != (n <= 16384) {
			t.Fatal(n, e)
		}
	}
	for _, n := range []int{8191, 8192, 8193} {
		q := cov2bBundle{Version: cov2bVersion, Policy: cov2bPolicy}
		remain := n
		for i := 0; remain > 0; i++ {
			k := min(512, remain)
			q.Works = append(q.Works, cov2bWork{ID: i, Slots: k, Code: make([]cov2bRecord, 1), Spans: make([]canonical.Span, 1), Constants: make([]string, 1)})
			remain -= k
		}
		if e := cov2bShape(q); (e == nil) != (n <= 8192) {
			t.Fatal(n, e)
		}
	}
	t.Log("COV2B_BOUNDS actual_per_work_PC=4095/4096/4097 aggregate_PC_shape=16383/16384/16385 aggregate_slots_shape=8191/8192/8193")
}

// Finite event-coordinate projection of admitted *actual numeric records*.
// No integer is evaluated, no branch is guessed, no runtime frame is allocated,
// no result is published. Caller supplies the independent mathematical oracle.
func cov2bStraightSchedule(b cov2bBundle) (cov2Schedule, error) {
	works := map[int]cov2bWork{}
	for _, w := range b.Works {
		works[w.ID] = w
	}
	var seq cov2Schedule
	active := map[int]bool{}
	var expand func(int) error
	expand = func(id int) error {
		w, ok := works[id]
		if !ok || active[id] {
			return cov2bBad("schedule graph")
		}
		active[id] = true
		defer delete(active, id)
		for pc, r := range w.Code {
			if len(seq) > 1000000 {
				return cov2bBad("witness event limit")
			}
			sp := w.Spans[r.Span]
			switch r.Kind {
			case 1:
				seq.c(sp)
			case 2, 3, 8, 34:
				seq.p(sp)
			case 32:
				seq.c(sp)
				if r.B != uint32(pc+1) {
					return cov2bBad("witness continuation")
				}
				if e := expand(int(r.A)); e != nil {
					return e
				}
			case 13:
				seq.p(sp)
				return nil
			case 9, 10, 11, 12:
				return cov2bBad("not a straight-line witness")
			case 4, 5, 6, 7, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 30, 31, 33, 35:
			default:
				return cov2bBad("witness opcode")
			}
		}
		return cov2bBad("missing return")
	}
	root, ok := works[b.Root]
	if !ok {
		return nil, cov2bBad("witness root")
	}
	seq.p(canonical.Span{})
	seq.c(root.Span)
	if e := expand(b.Root); e != nil {
		return nil, e
	}
	seq.p(root.Span)
	return seq, nil
}
func TestCOV2BRecordPrefixSchedule(t *testing.T) {
	src := cov2Source(cov2ParentBody)
	b := cov2bWant(t, src)
	_, w := cov2Checked(t, src)
	p, c := w["Parent"], w["Child"]
	var oracle cov2Schedule
	oracle.p(canonical.Span{})
	oracle.c(p.Span)
	oracle.assign(p.Body[0])
	oracle.beginCall(p.Body[1])
	oracle.assign(c.Body[0])
	oracle.ret(c.Body[1])
	oracle.p(p.Body[1].Span)
	oracle.ret(p.Body[2])
	oracle.p(p.Span)
	seq, e := cov2bStraightSchedule(b)
	if e != nil || !reflect.DeepEqual(seq, oracle) {
		t.Fatal("actual record event projection does not match source schedule", e, seq, oracle)
	}
	full := cov2Predicted(seq, "28", 1000, 0, 0, nil)
	count := 0
	var rows []map[string]any
	for budget := 0; budget <= full.steps+1; budget++ {
		for cutoff := 0; cutoff <= full.polls+1; cutoff++ {
			got, want := cov2Canonical(t, w, "Parent", []string{"5"}, budget, cutoff), cov2Predicted(seq, "28", budget, cutoff, 0, nil)
			cov2Require(t, got, want)
			rows = append(rows, cov2Row("actual-record-schedule", budget, cutoff, got, want))
			count++
		}
	}
	// Wrong actual record checkpoint is rejected by admission; its unadmitted
	// event projection also distinguishes the corrupted schedule.
	q := cov2bOwn(b)
	for wi := range q.Works {
		for pc, r := range q.Works[wi].Code {
			if r.Kind == 34 {
				q.Works[wi].Code[pc].Kind = 33
			}
		}
	}
	if _, e := cov2bAdmit(src, cov2File, "Parent", q); e == nil {
		t.Fatal("post checkpoint omitted")
	}
	wrong, e := cov2bStraightSchedule(q)
	if e != nil || reflect.DeepEqual(wrong, seq) {
		t.Fatal("schedule detector did not distinguish omitted post checkpoint", e)
	}
	cov2Evidence(t, "executable-prefixes.jsonl", rows)
	t.Logf("COV2B_RECORD_SCHEDULE charge_count=%d poll_count=%d cross_prefixes=%d omitted_post_detected=PASS", full.steps, full.polls, count)
}
func TestCOV2BWideConstantsAndPendingAliases(t *testing.T) {
	// Wide literal remains exact in the executable constant side table.
	z := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 65536), big.NewInt(1))
	src := cov2Source("WORK Parent MUST YIELD INTEGER:\nSUMMON WORK Child TO YIELD SIGIL r\nBESTOW r\nCEASE WORK.\nWORK Child MUST YIELD INTEGER:\nBESTOW " + z.String() + "\nCEASE WORK.")
	b := cov2bWant(t, src)
	_, m := cov2Checked(t, src)
	got := cov2Canonical(t, m, "Parent", nil, 1000, 0)
	if !got.returned || got.value != z.String() {
		t.Fatal("wide canonical result")
	}
	constCount := 0
	for wi, w := range b.Works {
		for pc, c := range w.Constants {
			if c == z.String() {
				constCount++
				for _, bad := range []string{"0" + c, new(big.Int).Lsh(big.NewInt(1), 65536).String(), new(big.Int).Sub(z, big.NewInt(1)).String()} {
					q := cov2bOwn(b)
					q.Works[wi].Constants[pc] = bad
					if _, e := cov2bAdmit(src, cov2File, "Parent", q); e == nil {
						t.Fatal("accepted malformed or changed wide constant")
					}
				}
			}
		}
	}
	if constCount != 1 {
		t.Fatal("wrong wide inventory")
	}
	src = cov2Source(cov2ParentBody)
	b = cov2bWant(t, src)
	arities := map[int]int{}
	for _, w := range b.Works {
		arities[w.ID] = w.Parameters
	}
	p, e := cov2bDecode(b, b.Works[0])
	if e != nil {
		t.Fatal(e)
	}
	pre, stage, enter, finish := -1, -1, -1, -1
	for i, n := range p.Code {
		switch n.Op {
		case cov2bPrecheck:
			pre = i
		case cov2bStage:
			stage = i
		case cov2bEnter:
			enter = i
		case cov2bFinish:
			finish = i
		}
	}
	if min(pre, stage, enter, finish) < 0 {
		t.Fatal("call phases")
	}
	copyPlan := func() r1Plan { q := p; q.Code = append([]r1Node(nil), p.Code...); return q }
	faults := []func(*r1Plan){
		func(q *r1Plan) { q.Code[pre].Slot = 1; q.Code[finish].Target = 1 }, // actively bound caller parameter
		func(q *r1Plan) { q.Code[stage].Target++ },
		func(q *r1Plan) { q.Code[enter].Target++ },
		func(q *r1Plan) { q.Code[pre-1].Op = r1Poll },
		func(q *r1Plan) { q.Code[finish].Target = 0 }, // silent discard
	}
	for i, f := range faults {
		q := copyPlan()
		f(&q)
		if e := cov2bFlow(q, arities); e == nil {
			t.Fatal("independent flow fault", i)
		}
	}
	t.Log("COV2B_WIDE exact_65536_bit_constant=PASS altered_wide_controls=3 direct_pending_controls=5")
}
