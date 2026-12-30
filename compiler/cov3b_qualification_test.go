package compiler

import (
	"context"
	"fmt"
	"math/big"
	"math/rand"
	"strings"
	"sync"
	"testing"
)

type cov3bFixture struct {
	guard string
	// The oracle does not examine source, numeric records, or the SIC AST.
	truth func(a, b int64) (bool, bool)
}

func cov3bFixtures() []cov3bFixture {
	return []cov3bFixture{
		{"a > 0 AND b > 0", func(a, b int64) (bool, bool) { return a > 0 && b > 0, true }},
		{"a > 0 OR b > 0", func(a, b int64) (bool, bool) { return a > 0 || b > 0, true }},
		{"NOT a > 0", func(a, b int64) (bool, bool) { return !(a > 0), true }},
		{"NOT (a > 0 AND b > 0)", func(a, b int64) (bool, bool) { return !(a > 0 && b > 0), true }},
		{"a > 0 AND b != 0 AND a / b > 0", func(a, b int64) (bool, bool) { return a > 0 && b != 0 && a/b > 0, true }},
		{"b EQUALS 0 OR a % b EQUALS 0", func(a, b int64) (bool, bool) { return b == 0 || a%b == 0, true }},
		{"a > 0 AND a / b > 0", func(a, b int64) (bool, bool) {
			if a <= 0 {
				return false, true
			}
			if b == 0 {
				return false, false
			}
			return a/b > 0, true
		}},
		{"a > 0 OR a / b > 0", func(a, b int64) (bool, bool) {
			if a > 0 {
				return true, true
			}
			if b == 0 {
				return false, false
			}
			return a/b > 0, true
		}},
		{"(a > 0 OR b < 0) AND NOT (b EQUALS 0 OR a EQUALS 0)", func(a, b int64) (bool, bool) { return (a > 0 || b < 0) && !(b == 0 || a == 0), true }},
		{"FALSE AND a / 0 > 1", func(a, b int64) (bool, bool) { return false, true }},
		{"TRUE OR a % 0 > 1", func(a, b int64) (bool, bool) { return true, true }},
		{"NOT FALSE AND (NOT NOT TRUE OR a / 0 > 1)", func(a, b int64) (bool, bool) { return true, true }},
		{"a > 0 OR b > 0 AND NOT a EQUALS b", func(a, b int64) (bool, bool) { return a > 0 || b > 0 && a != b, true }},
		{"a >= -3 AND b <= 3 AND a != b AND a < b", func(a, b int64) (bool, bool) { return a >= -3 && b <= 3 && a != b && a < b, true }},
	}
}

// Seeded recursive guard constructors use only safe bounded small INTEGER
// comparisons and literal truth. The independent closures use Go's native
// logical operators and never interpret SIC or its records.
func cov3bGeneratedGuard(seed int) cov3bFixture {
	rng := rand.New(rand.NewSource(int64(3017 + seed)))
	var expr func(depth int) cov3bFixture
	expr = func(depth int) cov3bFixture {
		if depth == 0 || rng.Intn(5) == 0 {
			k := int64(rng.Intn(15) - 7)
			switch rng.Intn(5) {
			case 0:
				return cov3bFixture{fmt.Sprintf("a + b < %d", k), func(a, b int64) (bool, bool) { return a+b < k, true }}
			case 1:
				return cov3bFixture{fmt.Sprintf("a * b >= %d", k), func(a, b int64) (bool, bool) { return a*b >= k, true }}
			case 2:
				return cov3bFixture{fmt.Sprintf("a - b != %d", k), func(a, b int64) (bool, bool) { return a-b != k, true }}
			case 3:
				return cov3bFixture{"TRUE", func(a, b int64) (bool, bool) { return true, true }}
			default:
				return cov3bFixture{"FALSE", func(a, b int64) (bool, bool) { return false, true }}
			}
		}
		l := expr(depth - 1)
		if rng.Intn(3) == 0 {
			return cov3bFixture{"NOT (" + l.guard + ")", func(a, b int64) (bool, bool) { x, _ := l.truth(a, b); return !x, true }}
		}
		r := expr(depth - 1)
		if rng.Intn(2) == 0 {
			return cov3bFixture{"(" + l.guard + ") AND (" + r.guard + ")", func(a, b int64) (bool, bool) {
				x, _ := l.truth(a, b)
				if !x {
					return false, true
				}
				return r.truth(a, b)
			}}
		}
		return cov3bFixture{"(" + l.guard + ") OR (" + r.guard + ")", func(a, b int64) (bool, bool) {
			x, _ := l.truth(a, b)
			if x {
				return true, true
			}
			return r.truth(a, b)
		}}
	}
	// Force at least one compound operator to ensure every seed explores
	// the extension rather than the existing simple comparison path.
	left, right := expr(2+seed%3), expr(2+seed%2)
	return cov3bFixture{"(" + left.guard + ") AND (" + right.guard + ")", func(a, b int64) (bool, bool) {
		x, _ := left.truth(a, b)
		if !x {
			return false, true
		}
		return right.truth(a, b)
	}}
}
func TestCOV3BGenerated(t *testing.T) {
	var rows []map[string]any
	seen := map[string]bool{}
	for seed := 0; seed < 128; seed++ {
		f := cov3bGeneratedGuard(seed)
		seen[f.guard] = true
		src := cov3bProgram(f.guard)
		p, e := PrepareRunicNested(src, cov2File, "Parent")
		if e != nil {
			t.Fatal(seed, f.guard, e)
		}
		_, w := cov2Checked(t, src)
		for _, a := range []int64{-3, 0, 3} {
			for _, b := range []int64{-3, 0, 3} {
				args := []string{fmt.Sprint(a), fmt.Sprint(b)}
				truth, _ := f.truth(a, b)
				want := "0"
				if truth {
					want = "1"
				}
				got := cov2cRun(t, p.plan, args, 100000, 0)
				ref := cov2Canonical(t, w, "Parent", args, 100000, 0)
				cov2Require(t, got, ref)
				actual, e := p.Invoke(context.Background(), args)
				if !got.returned || got.value != want || actual != want || e != nil {
					t.Fatal(seed, f.guard, a, b, want, got, actual, e)
				}
				row := cov2Row(fmt.Sprintf("generated/%d/%d/%d", seed, a, b), 100000, 0, got, ref)
				row["oracle"] = want
				rows = append(rows, row)
			}
		}
	}
	cov2Evidence(t, "cov3b-generated.jsonl", rows)
	t.Logf("COV3B_GENERATED seeds=128 distinct_guards=%d comparisons=%d", len(seen), len(rows))
}

func cov3bProgram(guard string) string {
	return cov2Source(fmt.Sprintf(`WORK Parent WITH SIGIL a AS INTEGER, SIGIL b AS INTEGER MUST YIELD INTEGER:
SUMMON WORK Select WITH SIGIL a, SIGIL b TO YIELD SIGIL result
BESTOW result
CEASE WORK.
WORK Select WITH SIGIL a AS INTEGER, SIGIL b AS INTEGER MUST YIELD INTEGER:
SIGIL result BE 0
DISCERN %s:
SUMMON WORK Leaf WITH 1 TO YIELD SIGIL local
result BECOMES local
OTHERWISE:
SUMMON WORK Leaf WITH 0 TO YIELD SIGIL local
result BECOMES local
CEASE DISCERN
BESTOW result
CEASE WORK.
WORK Leaf WITH SIGIL x AS INTEGER MUST YIELD INTEGER:
BESTOW x
CEASE WORK.`, guard))
}
func cov3bLoopProgram(n int) string {
	return cov2Source(fmt.Sprintf(`WORK Parent WITH SIGIL x AS INTEGER, SIGIL d AS INTEGER MUST YIELD INTEGER:
SIGIL i BE 0
SIGIL out BE 0
REPEAT WHILE i < %d AND (d != 0 OR i EQUALS 0):
DISCERN d EQUALS 0 OR (x + i) %% d EQUALS 0:
SUMMON WORK Leaf WITH SIGIL i TO YIELD SIGIL y
out BECOMES out + y
OTHERWISE DISCERN NOT (x < i AND TRUE):
out BECOMES out + 2
OTHERWISE:
out BECOMES out - 1
CEASE DISCERN
i BECOMES i + 1
CEASE REPEAT
BESTOW out
CEASE WORK.
WORK Leaf WITH SIGIL x AS INTEGER MUST YIELD INTEGER:
BESTOW x + 5
CEASE WORK.`, n))
}
func cov3bOracleLoop(n, x, d int) int {
	out := 0
	for i := 0; i < n && (d != 0 || i == 0); i++ {
		if d == 0 || (x+i)%d == 0 {
			out += i + 5
		} else if !(x < i && true) {
			out += 2
		} else {
			out--
		}
	}
	return out
}

func TestCOV3BOracle(t *testing.T) {
	var rows []map[string]any
	good, zero := 0, 0
	inputs := []int64{-9, -3, -1, 0, 1, 3, 9}
	for k, f := range cov3bFixtures() {
		src := cov3bProgram(f.guard)
		p, e := PrepareRunicNested(src, cov2File, "Parent")
		if e != nil {
			t.Fatal(k, f.guard, e)
		}
		_, w := cov2Checked(t, src)
		for _, a := range inputs {
			for _, b := range inputs {
				args := []string{fmt.Sprint(a), fmt.Sprint(b)}
				expected, ok := f.truth(a, b)
				got := cov2cRun(t, p.plan, args, 100000, 0)
				ref := cov2Canonical(t, w, "Parent", args, 100000, 0)
				cov2Require(t, got, ref)
				s, e := p.Invoke(context.Background(), args)
				row := cov2Row(fmt.Sprintf("guard/%d/%d/%d", k, a, b), 100000, 0, got, ref)
				if !ok {
					if got.returned || got.code != "C1-R010" || s != "" || e == nil {
						t.Fatal(k, a, b, got, s, e)
					}
					row["oracle"] = nil
					zero++
				} else {
					want := "0"
					if expected {
						want = "1"
					}
					if !got.returned || got.value != want || s != want || e != nil {
						t.Fatal(k, a, b, want, got, s, e)
					}
					row["oracle"] = want
					good++
				}
				rows = append(rows, row)
			}
		}
	}
	for n := 1; n <= 8; n++ {
		src := cov3bLoopProgram(n)
		p, e := PrepareRunicNested(src, cov2File, "Parent")
		if e != nil {
			t.Fatal(n, e)
		}
		_, w := cov2Checked(t, src)
		for x := -3; x <= 5; x++ {
			for d := -3; d <= 3; d++ {
				args := []string{fmt.Sprint(x), fmt.Sprint(d)}
				want := fmt.Sprint(cov3bOracleLoop(n, x, d))
				got := cov2cRun(t, p.plan, args, 100000, 0)
				ref := cov2Canonical(t, w, "Parent", args, 100000, 0)
				cov2Require(t, got, ref)
				s, e := p.Invoke(context.Background(), args)
				if !got.returned || got.value != want || s != want || e != nil {
					t.Fatal(n, x, d, want, got, s, e)
				}
				row := cov2Row(fmt.Sprintf("loop/%d/%d/%d", n, x, d), 100000, 0, got, ref)
				row["oracle"] = want
				rows = append(rows, row)
				good++
			}
		}
	}
	cov2Evidence(t, "cov3b-oracle.jsonl", rows)
	t.Logf("COV3B_ORACLE cases=%d successes=%d zero_divisor=%d", len(rows), good, zero)
}

type cov3bCase struct {
	label, src string
	args       []string
}

func cov3bPrefixCases() []cov3bCase {
	var cases []cov3bCase
	for i, f := range cov3bFixtures() {
		for j, args := range [][]string{{"0", "0"}, {"3", "0"}, {"3", "-1"}, {"-3", "3"}} {
			cases = append(cases, cov3bCase{fmt.Sprintf("guard/%d/%d", i, j), cov3bProgram(f.guard), args})
		}
	}
	for i, args := range [][]string{{"5", "0"}, {"-2", "2"}, {"2", "-2"}} {
		cases = append(cases, cov3bCase{fmt.Sprintf("loop/%d", i), cov3bLoopProgram(3), args})
	}
	return cases
}
func TestCOV3BPrefixes(t *testing.T) {
	var rows []map[string]any
	for _, c := range cov3bPrefixCases() {
		p, e := cov2cPrepare(c.src, cov2File, "Parent")
		if e != nil {
			t.Fatal(c.label, e)
		}
		_, w := cov2Checked(t, c.src)
		full := cov2Canonical(t, w, "Parent", c.args, 100000, 0)
		// Guard fixtures exhaust the full budget x cancellation cross-product.
		// Larger loop fixtures cover all individual axes plus selected crossover.
		for b := 0; b <= full.steps+1; b++ {
			for at := 0; at <= full.polls+1; at++ {
				if strings.HasPrefix(c.label, "loop/") && b != full.steps && at != 0 && at != 1 && at != full.polls/2 && at != full.polls && at != full.polls+1 && b != 0 && b != 1 && b != full.steps/2 && b != full.steps+1 {
					continue
				}
				got := cov2cRun(t, p, c.args, b, at)
				ref := cov2Canonical(t, w, "Parent", c.args, b, at)
				cov2Require(t, got, ref)
				rows = append(rows, cov2Row(c.label, b, at, got, ref))
			}
		}
	}
	cov2Evidence(t, "cov3b-prefix.jsonl", rows)
	t.Logf("COV3B_PREFIX cases=%d comparisons=%d", len(cov3bPrefixCases()), len(rows))
}

func TestCOV3BWide(t *testing.T) {
	m := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 65536), big.NewInt(1))
	for _, guard := range []string{"TRUE OR a * 2 > 0", "FALSE AND a * 2 > 0", "FALSE OR a * 2 > 0", "TRUE AND a * 2 > 0", "a > 0 AND b < 0"} {
		src := cov3bProgram(guard)
		p, e := cov2cPrepare(src, cov2File, "Parent")
		if e != nil {
			t.Fatal(guard, e)
		}
		_, w := cov2Checked(t, src)
		for _, a := range []string{m.String(), new(big.Int).Neg(m).String()} {
			args := []string{a, "-1"}
			got := cov2cRun(t, p, args, 100000, 0)
			ref := cov2Canonical(t, w, "Parent", args, 100000, 0)
			cov2Require(t, got, ref)
			switch guard {
			case "TRUE OR a * 2 > 0":
				if !got.returned || got.value != "1" {
					t.Fatal(guard, got)
				}
			case "FALSE AND a * 2 > 0":
				if !got.returned || got.value != "0" {
					t.Fatal(guard, got)
				}
			case "a > 0 AND b < 0":
				want := "1"
				if strings.HasPrefix(a, "-") {
					want = "0"
				}
				if !got.returned || got.value != want {
					t.Fatal(guard, got)
				}
			default:
				if got.returned || got.code != "C1-R001" {
					t.Fatal(guard, got)
				}
			}
			for _, b := range []int{0, 1, got.steps / 2, got.steps, got.steps + 1} {
				for _, at := range []int{0, 1, got.polls / 2, got.polls, got.polls + 1} {
					cov2Require(t, cov2cRun(t, p, args, b, at), cov2Canonical(t, w, "Parent", args, b, at))
				}
			}
		}
	}
	t.Log("COV3B_WIDE max_positive_negative_65536_bits cases=10 prefixes=250")
}

func TestCOV3BAdmissionOwnership(t *testing.T) {
	count := 0
	for _, f := range cov3bFixtures() {
		src := cov3bProgram(f.guard)
		bundle, e := cov2bProduce(src, cov2File, "Parent")
		if e != nil {
			t.Fatal(e)
		}
		if _, e = cov2bAdmit(src, cov2File, "Parent", bundle); e != nil {
			t.Fatal(e)
		}
		for i, w := range bundle.Works {
			for j, r := range w.Code {
				if r.Kind < 36 || r.Kind > 40 {
					continue
				}
				for _, mut := range []func(*cov2bRecord){
					func(r *cov2bRecord) { r.Kind = 36 + (r.Kind-35)%5 },
					func(r *cov2bRecord) { r.Kind = 24 },
					func(r *cov2bRecord) { r.A = 1 },
					func(r *cov2bRecord) { r.B++ },
					func(r *cov2bRecord) { r.Span++ },
					func(r *cov2bRecord) { r.Reserved = 1 },
				} {
					q := cov2bOwn(bundle)
					mut(&q.Works[i].Code[j])
					if _, e := cov2bAdmit(src, cov2File, "Parent", q); e == nil {
						t.Fatal("mutant admitted", f.guard, i, j, r)
					}
					count++
				}
				if r.Kind == 39 || r.Kind == 40 {
					// Direct structural check: bypass complete RHS with a branch
					// into its expression prefix, when no BOOLEAN is live.
					p, e := cov2bDecode(bundle, w)
					if e != nil {
						t.Fatal(e)
					}
					p.Code[j].Target = j + 1
					arities := map[int]int{}
					for _, w := range bundle.Works {
						arities[w.ID] = w.Parameters
					}
					if e := cov2bFlow(p, arities); e == nil {
						t.Fatal("flow admitted inconsistent live condition")
					}
					count++
				}
			}
		}
		q := cov2bOwn(bundle)
		q.Version = 2
		if _, e := cov2bAdmit(src, cov2File, "Parent", q); e == nil {
			t.Fatal("stale version admitted")
		}
		count++
	}
	src := cov3bLoopProgram(5)
	p, e := PrepareRunicNested(src, cov2File, "Parent")
	if e != nil {
		t.Fatal(e)
	}
	var wg sync.WaitGroup
	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			x, d := i-32, i%7-3
			got, e := p.Invoke(context.Background(), []string{fmt.Sprint(x), fmt.Sprint(d)})
			want := fmt.Sprint(cov3bOracleLoop(5, x, d))
			if got != want || e != nil {
				t.Errorf("concurrent %d got=%s want=%s error=%v", i, got, want, e)
			}
		}(i)
	}
	wg.Wait()
	t.Logf("COV3B_ADMISSION rejected=%d concurrent=64", count)
}
func TestCOV3BExclusions(t *testing.T) {
	for _, g := range []string{"TRUE EQUALS FALSE", "TRUE OR (1 EQUALS 1 AND TRUE EQUALS FALSE)", `"x" EQUALS "x"`} {
		src := cov3bProgram(g)
		_, _ = cov2Checked(t, src)
		if _, e := PrepareRunicNested(src, cov2File, "Parent"); e == nil {
			t.Fatal("unsupported guard admitted", g)
		}
	}
	src := cov3bProgram("TRUE AND NOT FALSE")
	if _, e := PrepareRunicPreview(src, cov2File, "Select"); e == nil {
		t.Fatal("single preview unexpectedly admitted")
	}
	t.Log("COV3B_EXCLUSIONS unsupported Boolean equality/TEXT/dead operand excluded; single preview unchanged")
}

func TestCOV3BLiveCancellation(t *testing.T) {
	n := 0
	for _, c := range []cov3bCase{{"skip", cov3bProgram("TRUE OR a / b > 0"), []string{"1", "0"}}, {"rhs", cov3bProgram("a > 0 AND a / b > 0"), []string{"3", "1"}}, {"loop", cov3bLoopProgram(3), []string{"-1", "2"}}} {
		p, e := cov2cPrepare(c.src, cov2File, "Parent")
		if e != nil {
			t.Fatal(e)
		}
		_, w := cov2Checked(t, c.src)
		full := cov2Canonical(t, w, "Parent", c.args, 100000, 0)
		for _, at := range []int{1, full.polls / 3, full.polls / 2, full.polls - 1, full.polls} {
			ctx, cancel := context.WithCancel(context.Background())
			h := &cov2Handshake{Context: ctx, at: at, hit: make(chan struct{}), ack: make(chan struct{})}
			go func() { <-h.hit; cancel(); close(h.ack) }()
			got := cov2cContext(t, p, c.args, 100000, h, func() int { return h.n })
			cov2Require(t, got, cov2Canonical(t, w, "Parent", c.args, 100000, at))
			if got.returned {
				t.Fatal(got)
			}
			n++
		}
	}
	t.Logf("COV3B_REAL_CANCEL %d", n)
}
