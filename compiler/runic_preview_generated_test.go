package compiler

import (
	"context"
	"crypto/sha256"
	"fmt"
	"math/big"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// The generator's grammar is deliberately small: bounded INTEGER expressions,
// fresh locals, mutation, two nested loops, and all six comparison operators.
// The model evaluates its own expression tree with math/big; it does not use
// compiler parsing, lowering, arithmetic or execution. Every evaluated
// intermediate is checked, even if a later computation would discard it.
type generatedExpr struct {
	op        byte
	atom      string
	left, rhs *generatedExpr
}

func genExpr(r *rand.Rand, vars []string, depth int) *generatedExpr {
	if depth == 0 || r.Intn(4) == 0 {
		atoms := append(append([]string(nil), vars...), "0", "1", "2", "7", "9223372036854775808")
		return &generatedExpr{atom: atoms[r.Intn(len(atoms))]}
	}
	l := genExpr(r, vars, depth-1)
	op := "+-*~"[r.Intn(4)]
	if op == '~' {
		return &generatedExpr{op: op, left: l}
	}
	return &generatedExpr{op: op, left: l, rhs: genExpr(r, vars, depth-1)}
}

func (e *generatedExpr) source() string {
	if e.op == 0 {
		return e.atom
	}
	if e.op == '~' {
		return "(-" + e.left.source() + ")"
	}
	return "(" + e.left.source() + " " + string(e.op) + " " + e.rhs.source() + ")"
}

func (e *generatedExpr) eval(vars map[string]*big.Int) (*big.Int, bool) {
	if e.op == 0 {
		if n, ok := vars[e.atom]; ok {
			return new(big.Int).Set(n), true
		}
		n, ok := new(big.Int).SetString(e.atom, 10)
		if !ok {
			panic("generator atom")
		}
		return n, n.BitLen() <= 65536
	}
	l, ok := e.left.eval(vars)
	if !ok {
		return nil, false
	}
	if e.op == '~' {
		l.Neg(l)
	} else {
		r, ok := e.rhs.eval(vars)
		if !ok {
			return nil, false
		}
		switch e.op {
		case '+':
			l.Add(l, r)
		case '-':
			l.Sub(l, r)
		case '*':
			l.Mul(l, r)
		default:
			panic("generator operator")
		}
	}
	return l, l.BitLen() <= 65536
}

type generatedWork struct {
	init, local, yes, no, result *generatedExpr
	cmp                          int
	outer, inner                 int
}

var generatedComparisons = [...]string{"==", "!=", "<", "<=", ">", ">="}

func genWork(seed uint64) generatedWork {
	// The seed is the entire reproducible input to this version of the grammar.
	r := rand.New(rand.NewSource(int64(seed)))
	params := []string{"a", "b"}
	loop := []string{"a", "b", "x", "i", "j"}
	locals := append(append([]string(nil), loop...), "local")
	return generatedWork{
		init: genExpr(r, params, 2), local: genExpr(r, loop, 2),
		yes: genExpr(r, locals, 2), no: genExpr(r, locals, 2),
		result: genExpr(r, []string{"a", "b", "x"}, 2),
		cmp:    r.Intn(6), outer: r.Intn(5), inner: r.Intn(4),
	}
}

func (w generatedWork) source() string {
	return r1Source(fmt.Sprintf(`// generated αβ
SIGIL x AS INTEGER BE %s
SIGIL i AS INTEGER BE 0
REPEAT WHILE i < %d:
SIGIL j AS INTEGER BE 0
REPEAT WHILE j < %d:
SIGIL local AS INTEGER BE %s
DISCERN local %s b:
x BECOMES %s
OTHERWISE:
x BECOMES %s
CEASE DISCERN
j BECOMES j + 1
CEASE REPEAT
i BECOMES i + 1
CEASE REPEAT
BESTOW %s`, w.init.source(), w.outer, w.inner, w.local.source(),
		generatedComparisons[w.cmp], w.yes.source(), w.no.source(), w.result.source()))
}

func (w generatedWork) model(a, b *big.Int) (string, bool) {
	vars := map[string]*big.Int{"a": a, "b": b}
	var ok bool
	if vars["x"], ok = w.init.eval(vars); !ok {
		return "", false
	}
	for i := 0; i < w.outer; i++ {
		vars["i"] = big.NewInt(int64(i))
		for j := 0; j < w.inner; j++ {
			vars["j"] = big.NewInt(int64(j))
			if vars["local"], ok = w.local.eval(vars); !ok {
				return "", false
			}
			c := vars["local"].Cmp(b)
			condition := [...]bool{c == 0, c != 0, c < 0, c <= 0, c > 0, c >= 0}[w.cmp]
			e := w.no
			if condition {
				e = w.yes
			}
			if vars["x"], ok = e.eval(vars); !ok {
				return "", false
			}
			delete(vars, "local")
		}
		delete(vars, "j")
	}
	delete(vars, "i")
	v, ok := w.result.eval(vars)
	if !ok {
		return "", false
	}
	return v.String(), true
}

func genArgs(seed uint64) (*big.Int, *big.Int) {
	r := rand.New(rand.NewSource(int64(seed ^ 0x5752495445)))
	a, b := big.NewInt(int64(r.Intn(33)-16)), big.NewInt(int64(r.Intn(17)-8))
	switch seed % 12 {
	case 0:
		a.Lsh(big.NewInt(1), 63)
		a.Sub(a, big.NewInt(1))
	case 1:
		a.Neg(a.Lsh(big.NewInt(1), 63))
	case 2:
		a.Lsh(big.NewInt(1), 1024)
	case 3:
		a.Neg(a.Lsh(big.NewInt(1), 4096))
	case 4:
		a.Lsh(big.NewInt(1), 65535)
		a.Sub(a, big.NewInt(1))
	case 5:
		a.Lsh(big.NewInt(1), 65536)
		a.Sub(a, big.NewInt(1))
		b.SetInt64(1)
	}
	return a, b
}

func genCheck(t *testing.T, seed uint64) (compares int, refused bool) {
	t.Helper()
	w := genWork(seed)
	src := w.source()
	a, b := genArgs(seed)
	args := []string{a.String(), b.String()}
	// Print the seed and source only on failure. Source reconstruction is
	// independent of the Go fuzz input corpus.
	defer func() {
		if t.Failed() {
			t.Logf("generated seed=%d args bit sizes=%d,%d source:\n%s", seed, a.BitLen(), b.BitLen(), src)
		}
	}()
	p, err := PrepareRunicPreview(src, previewFile, "Compute")
	if err != nil {
		t.Fatalf("grammar-valid witness refused: %v", err)
	}
	ref := previewReference(t, src)
	want, ok := w.model(a, b)
	f := previewCompare(t, p, ref, args, canonicalMaxSteps, 0)
	compares++
	if ok {
		if !f.returned || f.err != "" || f.value != want {
			t.Fatalf("independent mathematical model disagrees (result bit length %d): %+v", a.BitLen(), f)
		}
	} else if !f.limit || f.code != "C1-R001" || f.value != "" || f.returned {
		t.Fatalf("independent model requires INTEGER ceiling refusal: %+v", f)
	}
	// Also exercise the public full-budget entry point; the bounded test entry
	// is the identical implementation at a controlled resource budget.
	v, publicErr := p.Invoke(context.Background(), args)
	if v != f.value || fmt.Sprint(publicErr) != fmt.Sprint(errText(f.err)) {
		t.Fatalf("public result mismatch %q %v vs %+v", v, publicErr, f)
	}
	// Sample initial, middle, last and one-past resource/poll boundaries.
	// Coincident limits use budget=1, so refusal precedence is compared too.
	for _, n := range []int{0, 1, f.steps / 2, f.steps, f.steps + 1} {
		previewCompare(t, p, ref, args, n, 0)
		compares++
	}
	for _, n := range []int{1, max(1, f.polls/2), max(1, f.polls), f.polls + 1} {
		previewCompare(t, p, ref, args, canonicalMaxSteps, n)
		previewCompare(t, p, ref, args, 1, n)
		compares += 2
	}
	return compares, !ok
}

func errText(s string) error {
	if s == "" {
		return nil
	}
	return fmt.Errorf("%s", s)
}

func TestRunicGeneratedDifferential(t *testing.T) {
	start, count := uint64(0), uint64(256)
	for _, field := range []struct {
		name string
		dst  *uint64
	}{{"SIC_RUNIC_GENERATED_START", &start}, {"SIC_RUNIC_GENERATED_COUNT", &count}} {
		if s := os.Getenv(field.name); s != "" {
			n, err := strconv.ParseUint(s, 10, 64)
			if err != nil {
				t.Fatalf("%s: %v", field.name, err)
			}
			*field.dst = n
		}
	}
	if count == 0 || count > 120000 || start > ^uint64(0)-count {
		t.Fatal("invalid generated seed range")
	}
	total, refusals := 0, 0
	digest := make(map[[32]byte]struct{})
	comparisons := [6]int{}
	loopWitnesses := 0
	for seed := start; seed < start+count; seed++ {
		w := genWork(seed)
		digest[sha256.Sum256([]byte(w.source()))] = struct{}{}
		comparisons[w.cmp]++
		if w.outer > 0 && w.inner > 0 {
			loopWitnesses++
		}
		t.Run(fmt.Sprintf("seed-%d", seed), func(t *testing.T) {
			n, limit := genCheck(t, seed)
			total += n
			if limit {
				refusals++
			}
		})
	}
	if start == 0 && count >= 256 {
		if refusals == 0 || refusals == int(count) || loopWitnesses == 0 {
			t.Fatal("generated success/refusal/loop coverage collapsed")
		}
		for _, n := range comparisons {
			if n == 0 {
				t.Fatal("generated comparison coverage collapsed")
			}
		}
	}
	t.Logf("GENERATED_DIFFERENTIAL start=%d seeds=%d distinct_manuscripts=%d full_outcomes_ceiling_refusals=%d fingerprint_and_API_comparisons=%d nested_nonempty=%d comparisons=%v", start, count, len(digest), refusals, total, loopWitnesses, comparisons)
}

// Go's fuzz engine can vary the same bounded grammar by seed; the explicit
// deterministic test above remains the main CI gate, not a wall-clock fuzz run.
func FuzzRunicGeneratedDifferential(f *testing.F) {
	for _, seed := range []uint64{0, 1, 4, 5, 19, 27, 52, 127} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, seed uint64) { genCheck(t, seed) })
}

func TestRunicGeneratedOwnership(t *testing.T) {
	// Submit actual valid generated records through admission, then modify
	// caller-owned arrays. Already admitted results must remain stable.
	w := genWork(19)
	src := w.source()
	_, lowered, err := r1Lower(src, previewFile, "Compute")
	if err != nil {
		t.Fatal(err)
	}
	stream, err := r3bEncode(lowered)
	if err != nil {
		t.Fatal(err)
	}
	p, err := r3bAdmit(src, previewFile, "Compute", stream)
	if err != nil {
		t.Fatal(err)
	}
	ref := previewReference(t, src)
	preview := &RunicPreview{plan: p, name: previewFile}
	// A separately submitted malformed stream must reject before publication.
	stream.Code[0].Reserved = 1
	if rejected, err := r3bAdmit(src, previewFile, "Compute", stream); rejected != nil || err == nil {
		t.Fatal("malformed generated stream admitted")
	}
	stream.Code[0].Kind = 0
	stream.Spans[0] = p.stream.Spans[len(p.stream.Spans)-1]
	stream.Constants[0] = sicInteger{}
	args := []string{"3", "5"}
	want, ok := w.model(big.NewInt(3), big.NewInt(5))
	if !ok {
		t.Fatal("ownership test model must succeed")
	}
	if f := previewCompare(t, preview, ref, args, canonicalMaxSteps, 0); f.value != want {
		t.Fatal("admission retained caller aliases")
	}
	// One admitted instance, different inputs and actual public invocations.
	// Values are rechecked by the model rather than expected from Runic.
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			args := []string{strconv.Itoa(i), "5"}
			want, ok := w.model(big.NewInt(int64(i)), big.NewInt(5))
			got, e := preview.Invoke(context.Background(), args)
			if !ok || e != nil || got != want {
				t.Errorf("shared invocation %d mismatch %q %v", i, got, e)
			}
		}(i)
	}
	wg.Wait()
	t.Log("GENERATED_OWNERSHIP malformed admission rejected; submitted mutation isolated; 16 shared invocations")
}

// A source must contain no hidden MAIN effects: generated named WORK only.
func TestRunicGeneratedGrammarBound(t *testing.T) {
	for seed := uint64(0); seed < 128; seed++ {
		if s := genWork(seed).source(); len(s) > 4096 || strings.Count(s, "REPEAT WHILE") != 2 {
			t.Fatal("generator exceeded grammar bound", seed)
		}
	}
}
