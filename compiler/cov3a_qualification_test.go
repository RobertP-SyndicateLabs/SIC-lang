package compiler

import (
	"context"
	"crypto/sha256"
	"fmt"
	"math/big"
	"math/rand"
	"strings"
	"sync"
	"testing"
)

// Independent sign/absolute-value mathematical model; no SIC numeric helpers.
func cov3aOracle(a, b *big.Int, op string) *big.Int {
	if b.Sign() == 0 {
		return nil
	}
	aa, bb := new(big.Int).Abs(a), new(big.Int).Abs(b)
	q := new(big.Int).Div(aa, bb)
	if a.Sign()*b.Sign() < 0 {
		q.Neg(q)
	}
	if op == "%" {
		return new(big.Int).Sub(a, new(big.Int).Mul(q, b))
	}
	return q
}
func cov3aProgram(shape int, op string) string {
	switch shape {
	case 0:
		return cov2Source(fmt.Sprintf(`WORK Parent WITH SIGIL a AS INTEGER, SIGIL b AS INTEGER MUST YIELD INTEGER:
SUMMON WORK Child WITH SIGIL a, SIGIL b TO YIELD SIGIL result
BESTOW result
CEASE WORK.
WORK Child WITH SIGIL x AS INTEGER, SIGIL y AS INTEGER MUST YIELD INTEGER:
BESTOW x %s y
CEASE WORK.`, op))
	case 1:
		return cov2Source(fmt.Sprintf(`WORK Parent WITH SIGIL a AS INTEGER, SIGIL b AS INTEGER MUST YIELD INTEGER:
SIGIL local BE a %s b
SUMMON WORK Child WITH SIGIL local, SIGIL b TO YIELD SIGIL result
BESTOW result
CEASE WORK.
WORK Child WITH SIGIL x AS INTEGER, SIGIL y AS INTEGER MUST YIELD INTEGER:
SUMMON WORK Leaf WITH SIGIL x TO YIELD SIGIL v
BESTOW v
CEASE WORK.
WORK Leaf WITH SIGIL z AS INTEGER MUST YIELD INTEGER:
BESTOW z
CEASE WORK.`, op))
	case 2:
		return cov2Source(fmt.Sprintf(`WORK Parent WITH SIGIL a AS INTEGER, SIGIL b AS INTEGER MUST YIELD INTEGER:
SIGIL i BE 0
SIGIL out BE 0
REPEAT WHILE i < 2:
SUMMON WORK Child WITH SIGIL a, SIGIL b TO YIELD SIGIL v
out BECOMES v
i BECOMES i + 1
CEASE REPEAT
BESTOW out
CEASE WORK.
WORK Child WITH SIGIL x AS INTEGER, SIGIL y AS INTEGER MUST YIELD INTEGER:
SIGIL v BE x
v BECOMES v %s y
BESTOW v
CEASE WORK.`, op))
	case 3:
		return cov2Source(fmt.Sprintf(`WORK Parent WITH SIGIL a AS INTEGER, SIGIL b AS INTEGER MUST YIELD INTEGER:
DISCERN a < 0:
SUMMON WORK Child WITH SIGIL a, SIGIL b TO YIELD SIGIL x
BESTOW x
OTHERWISE:
SUMMON WORK Leaf WITH SIGIL a, SIGIL b TO YIELD SIGIL y
BESTOW y
CEASE DISCERN
CEASE WORK.
WORK Child WITH SIGIL x AS INTEGER, SIGIL y AS INTEGER MUST YIELD INTEGER:
SUMMON WORK Leaf WITH SIGIL x, SIGIL y TO YIELD SIGIL r
BESTOW r
CEASE WORK.
WORK Leaf WITH SIGIL x AS INTEGER, SIGIL y AS INTEGER MUST YIELD INTEGER:
BESTOW x %s y
CEASE WORK.`, op))
	default:
		panic("shape")
	}
}
func cov3aInteger(s string) *big.Int {
	n, ok := new(big.Int).SetString(s, 10)
	if !ok {
		panic(s)
	}
	return n
}
func cov3aPairs() [][2]string {
	a := []string{"0", "1", "-1", "7", "-7", "3", "-3", "9223372036854775807", "9223372036854775808", "-9223372036854775808", "-9223372036854775809"}
	var p [][2]string
	for _, x := range a {
		for _, y := range a {
			p = append(p, [2]string{x, y})
		}
	}
	m := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 65536), big.NewInt(1))
	for _, x := range []string{m.String(), new(big.Int).Neg(m).String()} {
		for _, y := range []string{"-1", "1", "3", "-3", "0", x} {
			p = append(p, [2]string{x, y})
		}
	}
	r := rand.New(rand.NewSource(3001))
	for i := 0; i < 64; i++ {
		bits := 1 + r.Intn(2048)
		x := new(big.Int).Rand(r, new(big.Int).Lsh(big.NewInt(1), uint(bits)))
		y := new(big.Int).Rand(r, new(big.Int).Lsh(big.NewInt(1), uint(1+r.Intn(1024))))
		if i%2 == 0 {
			x.Neg(x)
		}
		if i%3 == 0 {
			y.Neg(y)
		}
		p = append(p, [2]string{x.String(), y.String()})
	}
	return p
}
func TestCOV3AOracle(t *testing.T) {
	var rows []map[string]any
	success, zero := 0, 0
	for shape := 0; shape < 4; shape++ {
		for _, op := range []string{"/", "%"} {
			src := cov3aProgram(shape, op)
			p, e := PrepareRunicNested(src, cov2File, "Parent")
			if e != nil {
				t.Fatal(shape, op, e)
			}
			_, w := cov2Checked(t, src)
			for idx, ab := range cov3aPairs() {
				args := ab[:]
				want := cov3aOracle(cov3aInteger(ab[0]), cov3aInteger(ab[1]), op)
				got := cov2cRun(t, p.plan, args, 100000, 0)
				ref := cov2Canonical(t, w, "Parent", args, 100000, 0)
				cov2Require(t, got, ref)
				result, err := p.Invoke(context.Background(), args)
				if want == nil {
					zero++
					if got.code != "C1-R010" || got.returned || got.value != "" || result != "" || err == nil {
						t.Fatal(shape, op, idx, got, result, err)
					}
				} else {
					success++
					if !got.returned || got.value != want.String() || err != nil || result != want.String() {
						t.Fatal(shape, op, idx, got, result, err, want)
					}
				}
				row := cov2Row(fmt.Sprintf("%d/%s/%d", shape, op, idx), 100000, 0, got, ref)
				row["oracle"] = nil
				if want != nil {
					row["oracle"] = want.String()
				}
				row["args_sha256"] = fmt.Sprintf("%x", sha256.Sum256([]byte(ab[0]+"\n"+ab[1])))
				rows = append(rows, row)
			}
		}
	}
	cov2Evidence(t, "cov3a-oracle.jsonl", rows)
	t.Logf("COV3A_ORACLE cases=%d success=%d zero=%d", len(rows), success, zero)
}
func TestCOV3APrefix(t *testing.T) {
	var rows []map[string]any
	for shape := 0; shape < 4; shape++ {
		for _, op := range []string{"/", "%"} {
			src := cov3aProgram(shape, op)
			p, e := cov3aPrepareForTest(t, src)
			if e != nil {
				t.Fatal(e)
			}
			_, w := cov2Checked(t, src)
			for _, args := range [][]string{{"-7", "3"}, {"7", "0"}, {"7", "-3"}} {
				full := cov2Canonical(t, w, "Parent", args, 100000, 0)
				for b := 0; b <= full.steps+1; b++ {
					for at := 0; at <= full.polls+1; at++ {
						got := cov2cRun(t, p, args, b, at)
						ref := cov2Canonical(t, w, "Parent", args, b, at)
						cov2Require(t, got, ref)
						rows = append(rows, cov2Row(fmt.Sprintf("%d/%s/%s/%s", shape, op, args[0], args[1]), b, at, got, ref))
					}
				}
			}
		}
	}
	cov2Evidence(t, "cov3a-prefix.jsonl", rows)
	t.Logf("COV3A_PREFIX checks=%d", len(rows))
}
func cov3aPrepareForTest(t testing.TB, src string) (*cov2cPlan, error) {
	t.Helper()
	return cov2cPrepare(src, cov2File, "Parent")
}
func TestCOV3AAdmissionOwnership(t *testing.T) {
	mutant := 0
	for shape := 0; shape < 4; shape++ {
		for _, op := range []string{"/", "%"} {
			src := cov3aProgram(shape, op)
			b := cov2bWant(t, src)
			for i, w := range b.Works {
				for j, r := range w.Code {
					if r.Kind != 28 && r.Kind != 29 {
						continue
					}
					for _, mut := range []func(*cov2bRecord){
						func(r *cov2bRecord) {
							if r.Kind == 28 {
								r.Kind = 29
							} else {
								r.Kind = 28
							}
						}, func(r *cov2bRecord) { r.Kind = 17 }, func(r *cov2bRecord) { r.Kind = 24 }, func(r *cov2bRecord) { r.A = 1 }, func(r *cov2bRecord) { r.B = 1 }, func(r *cov2bRecord) { r.Span++ }, func(r *cov2bRecord) { r.Reserved = 1 },
					} {
						q := cov2bOwn(b)
						mut(&q.Works[i].Code[j])
						if _, e := cov2bAdmit(src, cov2File, "Parent", q); e == nil {
							t.Fatal("bad record admitted", shape, op, i, j)
						}
						mutant++
					}
				}
			}
			q := cov2bOwn(b)
			q.Version = 1
			if _, e := cov2bAdmit(src, cov2File, "Parent", q); e == nil {
				t.Fatal("old version admitted")
			}
			mutant++
		}
	}
	p, e := PrepareRunicNested(cov3aProgram(2, "/"), cov2File, "Parent")
	if e != nil {
		t.Fatal(e)
	}
	var wg sync.WaitGroup
	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			args := []string{fmt.Sprint(i - 32), "3"}
			got, e := p.Invoke(context.Background(), args)
			want := cov3aOracle(cov3aInteger(args[0]), big.NewInt(3), "/")
			if e != nil || got != want.String() {
				t.Errorf("ownership i=%d got=%s e=%v", i, got, e)
			}
		}(i)
	}
	wg.Wait()
	t.Logf("COV3A_ADMISSION mutants=%d concurrent=64", mutant)
}
func TestCOV3AOverflow(t *testing.T) {
	src := strings.Replace(cov3aProgram(0, "/"), "BESTOW x / y", "BESTOW (x * 2) / y", 1)
	p, e := cov3aPrepareForTest(t, src)
	if e != nil {
		t.Fatal(e)
	}
	_, w := cov2Checked(t, src)
	m := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 65536), big.NewInt(1))
	args := []string{m.String(), "2"}
	full := cov2Canonical(t, w, "Parent", args, 10000, 0)
	if full.code != "C1-R001" {
		t.Fatal(full)
	}
	n := 0
	for b := 0; b <= full.steps+1; b++ {
		for at := 0; at <= full.polls+1; at++ {
			cov2Require(t, cov2cRun(t, p, args, b, at), cov2Canonical(t, w, "Parent", args, b, at))
			n++
		}
	}
	t.Logf("COV3A_OVERFLOW_PREFIX checks=%d", n)
}

func TestCOV3ALiveCancellation(t *testing.T) {
	n := 0
	for shape := 0; shape < 4; shape++ {
		for _, op := range []string{"/", "%"} {
			src := cov3aProgram(shape, op)
			p, e := cov2cPrepare(src, cov2File, "Parent")
			if e != nil {
				t.Fatal(e)
			}
			_, w := cov2Checked(t, src)
			args := []string{"-7", "3"}
			full := cov2Canonical(t, w, "Parent", args, 100000, 0)
			for _, at := range []int{1, full.polls / 3, full.polls / 2, full.polls - 1, full.polls} {
				ctx, cancel := context.WithCancel(context.Background())
				h := &cov2Handshake{Context: ctx, at: at, hit: make(chan struct{}), ack: make(chan struct{})}
				go func() { <-h.hit; cancel(); close(h.ack) }()
				got := cov2cContext(t, p, args, 100000, h, func() int { return h.n })
				cov2Require(t, got, cov2Canonical(t, w, "Parent", args, 100000, at))
				if got.returned {
					t.Fatal(got)
				}
				n++
			}
		}
	}
	t.Logf("COV3A_REAL_CANCEL count=%d", n)
}
