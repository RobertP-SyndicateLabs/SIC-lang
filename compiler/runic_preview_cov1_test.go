package compiler

import (
	"bufio"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

const cov1Dir = "testdata/cov1/"

func cov1Read(t testing.TB, name string) string {
	t.Helper()
	b, e := os.ReadFile(cov1Dir + name)
	if e != nil {
		t.Fatal(e)
	}
	return string(b)
}
func cov1Prepare(t testing.TB, src string) (*RunicPreview, *canonical.Undertaking) {
	t.Helper()
	p, e := PrepareRunicPreview(src, previewFile, "Compute")
	if e != nil {
		t.Fatal(e)
	}
	return p, previewReference(t, src)
}

type cov1EvidenceRow struct {
	Case                            string
	Budget, Cutoff                  int
	ResultHash, Code, Cause, Source string
	Span                            canonical.Span
	Steps, Polls, Calls             int
	Returned                        bool
}

func cov1Log(t testing.TB, key string) func(string, int, int, previewFingerprint) {
	t.Helper()
	dir := os.Getenv("SIC_COV1_EVIDENCE")
	if dir == "" {
		return func(string, int, int, previewFingerprint) {}
	}
	f, e := os.Create(dir + "/" + key + ".jsonl")
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		if e := f.Close(); e != nil {
			t.Error(e)
		}
	})
	enc := json.NewEncoder(f)
	return func(name string, b, at int, r previewFingerprint) {
		row := cov1EvidenceRow{name, b, at, fmt.Sprintf("%x", sha256.Sum256([]byte(r.value))), r.code, r.cause, r.source, r.span, r.steps, r.polls, r.calls, r.returned}
		if e := enc.Encode(row); e != nil {
			t.Fatal(e)
		}
	}
}
func TestCOV1Oracle(t *testing.T) {
	log := cov1Log(t, "oracle")
	srcs := []string{cov1Read(t, "quotient.sic"), cov1Read(t, "remainder.sic")}
	plans := make([]*RunicPreview, 2)
	refs := make([]*canonical.Undertaking, 2)
	for i, s := range srcs {
		plans[i], refs[i] = cov1Prepare(t, s)
	}
	f, e := os.Open(cov1Dir + "pairs.jsonl.gz")
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	sc := bufio.NewScanner(z)
	sc.Buffer(make([]byte, 128*1024), 256*1024)
	matrix, random, zero, pairs := 0, 0, 0, 0
	for sc.Scan() {
		var row []*string
		if e := json.Unmarshal(sc.Bytes(), &row); e != nil || len(row) != 5 || row[0] == nil || row[1] == nil || row[2] == nil {
			t.Fatal("bad frozen pair", e)
		}
		switch *row[0] {
		case "matrix":
			matrix++
		case "random":
			random++
		default:
			t.Fatal("unknown group")
		}
		args := []string{*row[1], *row[2]}
		a, ok := new(big.Int).SetString(args[0], 10)
		if !ok {
			t.Fatal("oracle operand A")
		}
		b, ok := new(big.Int).SetString(args[1], 10)
		if !ok {
			t.Fatal("oracle operand B")
		}
		if b.Sign() == 0 {
			zero++
		}
		for i, p := range plans {
			want := row[3+i]
			got := previewCompare(t, p, refs[i], args, 1000, 0)
			if want == nil {
				span := refs[i].Body[0].Expression.Span
				if b.Sign() != 0 || got.code != "C1-R010" || got.span != span || got.value != "" || got.returned || got.cause != errIntegerZeroDivisor.Error() {
					t.Fatalf("zero divisor case %d kind %d: %+v", pairs, i, got)
				}
			} else {
				if !got.returned || got.err != "" || got.value != *want {
					t.Fatalf("oracle mismatch pair %d kind %d", pairs, i)
				}
			}
			if got.steps != 5 || got.calls != 0 {
				t.Fatalf("simple expression resource or call count drift %d %+v", pairs, got)
			}
			log(fmt.Sprintf("%d/%d", pairs, i), 1000, 0, got)
		}
		if b.Sign() != 0 {
			// Verify independently with unbounded Go big integers, without canonical arithmetic.
			q, ok := new(big.Int).SetString(*row[3], 10)
			if !ok {
				t.Fatal("q")
			}
			r, ok := new(big.Int).SetString(*row[4], 10)
			if !ok {
				t.Fatal("r")
			}
			if new(big.Int).Add(new(big.Int).Mul(b, q), r).Cmp(a) != 0 || new(big.Int).Abs(r).Cmp(new(big.Int).Abs(b)) >= 0 || r.Sign() != 0 && r.Sign() != a.Sign() || q.Sign() != 0 && q.Sign() != a.Sign()*b.Sign() {
				t.Fatal("quotient/remainder identity")
			}
		}
		pairs++
	}
	if e := sc.Err(); e != nil {
		t.Fatal(e)
	}
	if matrix != 361 || random != 2048 || zero != 202 || pairs != 2409 {
		t.Fatal(matrix, random, zero, pairs)
	}
	t.Logf("COV1_ORACLE pairs=%d matrix=%d seeded=%d zero=%d successful_operator_results=%d expected_zero_refusals=%d full_fingerprint_and_API=%d", pairs, matrix, random, zero, 2*(pairs-zero), 2*zero, 2*pairs)
}

type cov1Prefix struct {
	Name, Source, Want, Code string
	Args                     []string
}

func cov1Prefixes(t testing.TB) []cov1Prefix {
	var rows []cov1Prefix
	if e := json.Unmarshal([]byte(cov1Read(t, "prefix.json")), &rows); e != nil {
		t.Fatal(e)
	}
	if len(rows) != 13 {
		t.Fatal(len(rows))
	}
	return rows
}
func TestCOV1Prefixes(t *testing.T) {
	log := cov1Log(t, "prefix")
	count, success, zero, limit, cancel, budgetRefuse := 0, 0, 0, 0, 0, 0
	for _, r := range cov1Prefixes(t) {
		p, w := cov1Prepare(t, r.Source)
		compare := func(b, at int) previewFingerprint {
			got := previewCompare(t, p, w, r.Args, b, at)
			count++
			log(r.Name, b, at, got)
			switch {
			case got.returned:
				success++
			case got.cancelled:
				cancel++
			case got.limit:
				limit++
			case got.code == "C1-R010":
				zero++
			case got.code == "C1-R001":
				budgetRefuse++
			}
			return got
		}
		full := compare(1000, 0)
		if full.value != r.Want || full.code != r.Code || full.cancelled || full.calls != 0 || full.returned != (r.Code == "") {
			t.Fatalf("fixture %s: %+v", r.Name, full)
		}
		for b := 0; b <= full.steps+1; b++ {
			compare(b, 0)
		}
		for at := 1; at <= full.polls+1; at++ {
			compare(1000, at)
			compare(1, at)
		}
		// Simultaneous exhaustion/cancellation around every charged prefix.
		for b := 0; b <= full.steps+1; b++ {
			for _, at := range []int{b + 1, b + 2, b + 3} {
				compare(b, at)
			}
		}
	}
	t.Logf("COV1_PREFIX comparisons=%d success=%d zero=%d numerical_limit=%d cancellation=%d budget_refusal=%d", count, success, zero, limit, cancel, budgetRefuse)
}
func TestCOV1Admission(t *testing.T) {
	rejects, structReject, fidelityReject, sites, wideOwnership := 0, 0, 0, 0, 0
	for _, r := range cov1Prefixes(t) {
		m, g, q := r3bMustEncode(t, r.Source)
		// Diagnostic filename is part of the owned source runtime identity; no stale plan survives.
		admit := func(q r3bStream) (*r3bPrivate, error) {
			return r3bAdmit(r.Source, "runic-qualification.sic", "Compute", q)
		}
		if q.Version != 2 {
			t.Fatal("wrong version")
		}
		check := func(name string, mut func(*r3bStream)) {
			t.Helper()
			x := r3bClone(q)
			mut(&x)
			if reflect.DeepEqual(q, x) {
				t.Fatal("no-op negative", name)
			}
			if y, e := admit(x); e == nil || y != nil {
				t.Fatal("accepted altered stream", r.Name, name)
			}
			rejects++
			if decoded, e := r3bDecode(x); e == nil {
				if reflect.DeepEqual(g, decoded) {
					t.Fatal("corruption erased", name)
				}
				if r1Fidelity(r.Source, "Compute", m, decoded) == nil {
					t.Fatal("independent source matcher missed", name)
				}
				fidelityReject++
				if r1Structural(r.Source, m, decoded) != nil {
					structReject++
				}
			}
		}
		check("old version", func(x *r3bStream) { x.Version = 1 })
		check("future version", func(x *r3bStream) { x.Version = 3 })
		for i, op := range q.Code {
			if op.Kind != 28 && op.Kind != 29 {
				continue
			}
			sites++
			other := uint16(28)
			if op.Kind == 28 {
				other = 29
			}
			check("other arithmetic op", func(x *r3bStream) { x.Code[i].Kind = other })
			check("unary underflow substitution", func(x *r3bStream) { x.Code[i].Kind = 14 })
			for _, k := range []uint16{24, 25, 26, 27, 30, 65535} {
				check(fmt.Sprintf("unknown %d", k), func(x *r3bStream) { x.Code[i].Kind = k })
			}
			check("reserved", func(x *r3bStream) { x.Code[i].Reserved = 1 })
			check("used A", func(x *r3bStream) { x.Code[i].A = 1 })
			check("used B", func(x *r3bStream) { x.Code[i].B = 1 })
			check("huge A", func(x *r3bStream) { x.Code[i].A = math.MaxUint32 })
			check("huge B", func(x *r3bStream) { x.Code[i].B = math.MaxUint32 })
			check("non-PC span", func(x *r3bStream) { x.Code[i].Span++ })
			check("changed actual source span", func(x *r3bStream) { x.Spans[i].Start.Column++ })
			check("unused constant", func(x *r3bStream) { x.Constants[i] = integerFromInt64(5) })
			check("unused wide constant", func(x *r3bStream) { x.Constants[i] = sicInteger{large: new(big.Int).Lsh(big.NewInt(1), 63)} })
		}
		// Branch bypass and malformed unreachable records are independently rejected.
		for i, op := range q.Code {
			if op.Kind == 11 && op.B > uint32(i+1) {
				check("branch bypass", func(x *r3bStream) { x.Code[i].B-- })
			}
		}
		old := r3bClone(q)
		priv, e := admit(old)
		if e != nil {
			t.Fatal(e)
		}
		for i := range old.Code {
			old.Code[i].Kind = 65535
			old.Spans[i].Start.Column++
		}
		if !reflect.DeepEqual(priv.stream, q) {
			t.Fatal("submitted alias")
		}
	}
	// Wide immutable literal ownership is preserved as well.
	src := r1Source("BESTOW 9223372036854775808 / b")
	_, _, q := r3bMustEncode(t, src)
	v, e := r3bAdmit(src, "runic-qualification.sic", "Compute", q)
	if e != nil {
		t.Fatal(e)
	}
	for i, c := range q.Constants {
		if c.large != nil {
			before := v.stream.Constants[i].String()
			c.large.SetInt64(1)
			if v.stream.Constants[i].String() != before {
				t.Fatal("wide constant alias")
			}
			wideOwnership++
		}
	}
	if wideOwnership != 1 {
		t.Fatal(wideOwnership)
	}
	if sites < 15 || rejects < 200 {
		t.Fatal(sites, rejects)
	}
	t.Logf("COV1_ADMISSION sites=%d malformed_or_semantic=%d independent_fidelity=%d structural_reject=%d wide_ownership=%d", sites, rejects, fidelityReject, structReject, wideOwnership)
}
func TestCOV1Exclusions(t *testing.T) {
	fraction := canonicalTestHeader + "WORK Frac WITH SIGIL a AS FRACTION, SIGIL b AS FRACTION MUST YIELD FRACTION:\nBESTOW a / b\n" + r1Main
	if _, e := canonical.Check(fraction, previewFile); e != nil {
		t.Fatal("fraction fixture", e)
	}
	if p, e := PrepareRunicPreview(fraction, previewFile, "Frac"); e == nil || p != nil {
		t.Fatal("FRACTION admitted")
	}
	unselected := strings.Replace(fraction, "WORK MAIN:\n", "WORK Compute WITH SIGIL a AS INTEGER, SIGIL b AS INTEGER MUST YIELD INTEGER:\nBESTOW a / b\nCEASE WORK.\nWORK MAIN:\n", 1)
	p, _ := cov1Prepare(t, unselected)
	if v, e := p.Invoke(context.Background(), []string{"-7", "3"}); e != nil || v != "-2" {
		t.Fatal(v, e)
	}
	validExcluded := []string{
		r1Source("INVISIBLE SIGIL hidden AS INTEGER BE b\nBESTOW a / hidden"),
		r1Source("EPHEMERAL SIGIL temp AS INTEGER BE b\nBESTOW a % temp"),
		r1Source("BESTOW a\nSAY: b\nBESTOW a / b"),
		canonicalTestHeader + "WORK Helper WITH SIGIL a AS INTEGER MUST YIELD INTEGER:\nBESTOW a\nCEASE WORK.\nWORK Compute WITH SIGIL a AS INTEGER MUST YIELD INTEGER:\nSUMMON WORK Helper WITH SIGIL a TO YIELD SIGIL result\nBESTOW result / 1\n" + r1Main,
	}
	for i, s := range validExcluded {
		if _, e := canonical.Check(s, previewFile); e != nil {
			t.Fatalf("invalid exclusion %d %v", i, e)
		}
		p, e := PrepareRunicPreview(s, previewFile, "Compute")
		var u r1Unsupported
		if p != nil || !errors.As(e, &u) {
			t.Fatalf("exclusion %d accepted or wrong refusal %v", i, e)
		}
	}
	invalid := r1Source("BESTOW a / \"bad\"")
	_, ref := canonical.Check(invalid, previewFile)
	p, e := PrepareRunicPreview(invalid, previewFile, "Compute")
	if ref == nil || p != nil || e == nil || e.Error() != ref.Error() {
		t.Fatal("canonical check precedence", ref, e)
	}
	huge := new(big.Int).Lsh(big.NewInt(1), 65536).String()
	p, _ = cov1Prepare(t, cov1Read(t, "quotient.sic"))
	if v, e := p.Invoke(context.Background(), []string{huge, "1"}); v != "" || !errors.Is(e, errIntegerLimit) {
		t.Fatal("wide argument accepted")
	}
	var wg sync.WaitGroup
	for i := 1; i <= 64; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for j := 1; j <= 4; j++ {
				want := fmt.Sprint(-i / j)
				v, e := p.Invoke(context.Background(), []string{fmt.Sprint(-i), fmt.Sprint(j)})
				if v != want || e != nil {
					t.Errorf("concurrency %d/%d %s %v", i, j, v, e)
				}
			}
		}(i)
	}
	wg.Wait()
	t.Log("COV1_EXCLUSIONS fraction, INVISIBLE, EPHEMERAL, unreachable unsupported operation, nested call; unselected FRACTION; invalid mixed CHECK; oversized input; 256 concurrent calls")
}

func TestCOV1LiveCancellation(t *testing.T) {
	// Real context cancellation in a separate goroutine, synchronized with
	// the selected production Err observation rather than wall-clock timing.
	p, _ := cov1Prepare(t, r1Source("REPEAT WHILE b > 0:\na BECOMES a / 1\nb BECOMES b - 1\nCEASE REPEAT\nBESTOW a"))
	for _, at := range []int{1, 9, 24, 80} {
		ctx, stop := context.WithCancel(context.Background())
		reached, ack, abort := make(chan struct{}), make(chan struct{}), make(chan struct{})
		go func() {
			defer close(ack)
			select {
			case <-reached:
				stop()
			case <-abort:
			}
		}()
		c := &cov1CancelContext{Context: ctx, reached: reached, ack: ack, at: at}
		value, e := p.Invoke(c, []string{"1024", "10000"})
		close(abort)
		<-ack
		stop()
		if value != "" || !errors.Is(e, context.Canceled) || c.n < at {
			t.Fatal("real cancellation", at, c.n, value, e)
		}
	}
	t.Log("COV1_REAL_CANCEL 4 synchronized real context cancellations")
}

type cov1CancelContext struct {
	context.Context
	reached, ack chan struct{}
	at, n        int
}

func (c *cov1CancelContext) Err() error {
	c.n++
	if c.n == c.at {
		close(c.reached)
		<-c.ack
	}
	return c.Context.Err()
}
