package compiler

import (
	"context"
	"errors"
	"fmt"
	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
	"io/fs"
	"math/big"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"
)

const renewalMonitorBody = `
WORK Assess WITH SIGIL threshold AS INTEGER:
 SIGIL available BE OBSERVE "memory.available"
 SAY: "free memory (kB): " + TEXT(available)
 DISCERN available IS GREATER THAN threshold:
   SAY: "START"
 OTHERWISE:
   SAY: "WAIT"
 CEASE DISCERN
CEASE WORK.
WORK MAIN:
 SIGIL threshold BE 300000
 SIGIL free BE OBSERVE "memory.available"
 SAY: "free memory (kB): " + TEXT(free)
 SIGIL cycles BE 0
 REPEAT WHILE cycles IS LESS THAN 3:
    AWAIT 0 MILLISECONDS
    SUMMON WORK Assess WITH SIGIL threshold RENEWING OBSERVATIONS
    cycles BECOMES cycles + 1
 CEASE REPEAT
 SAY: "DONE"
CEASE WORK.
`

type renewalFixtureFS struct {
	readings []int
	reads    int
	failAt   int
	cancel   func()
}

func (f *renewalFixtureFS) Open(name string) (fs.File, error) {
	if name != "proc/meminfo" {
		return nil, fs.ErrNotExist
	}
	f.reads++
	if f.cancel != nil {
		f.cancel()
	}
	if f.reads == f.failAt || f.reads > len(f.readings) {
		return nil, fs.ErrNotExist
	}
	m := fstest.MapFS{"proc/meminfo": {Data: []byte(fmt.Sprintf("MemTotal: 10000000 kB\nMemAvailable: %d kB\n", f.readings[f.reads-1]))}}
	return m.Open(name)
}
func renewalFixture(ctx context.Context, source string, readings []int, age time.Duration, limit int, hook func(uint64)) (RenewalReport, *renewalFixtureFS, error) {
	f := &renewalFixtureFS{readings: readings}
	r, e := executeRenewalPreview(ctx, source, "fresh7.sic", observationAuthorization{provider: observationProvider{filesystem: f}, provenance: "SIMULATED", maximumAge: age}, limit, hook)
	return r, f, e
}
func codeForRenewal(e error) string {
	if e == nil {
		return "success"
	}
	var r *CanonicalRuntimeError
	if errors.As(e, &r) {
		return r.Code
	}
	var d *canonical.Diagnostic
	if errors.As(e, &d) {
		return string(d.Code)
	}
	return e.Error()
}
func TestFRESH7Budget(t *testing.T) {
	source := canonicalTestHeader + renewalMonitorBody
	readPoints := []int{5, 24, 50, 76}
	eventPoints := []int{10, 29, 35, 55, 61, 81, 87, 97}
	generationPoints := []int{0, 21, 47, 73}
	for limit := 0; limit <= 97; limit++ {
		r, f, e := renewalFixture(context.Background(), source, []int{100000, 900000, 100000, 800000}, 5*time.Second, limit, nil)
		wantReads, wantEvents, wantGens := 0, 0, 0
		for _, p := range readPoints {
			if limit >= p {
				wantReads++
			}
		}
		for _, p := range eventPoints {
			if limit >= p {
				wantEvents++
			}
		}
		for _, p := range generationPoints {
			if limit >= p {
				wantGens++
			}
		}
		wantCode := "C1-R001"
		if limit == 97 {
			wantCode = "success"
		}
		if r.Steps != limit || f.reads != wantReads || len(r.Events) != wantEvents || int(r.Generations) != wantGens || codeForRenewal(e) != wantCode {
			t.Fatalf("limit %d steps=%d reads=%d events=%d generations=%d code=%s, want reads%d events%d gens%d code%s", limit, r.Steps, f.reads, len(r.Events), r.Generations, codeForRenewal(e), wantReads, wantEvents, wantGens, wantCode)
		}
		t.Logf("FRESH7_BUDGET limit=%d steps=%d reads=%d events=%d generations=%d code=%s", limit, r.Steps, f.reads, len(r.Events), r.Generations, codeForRenewal(e))
	}
}
func TestFRESH7Pairs(t *testing.T) {
	source := canonicalTestHeader + renewalMonitorBody
	count := 0
	readings := []int{1, 299999, 300000, 300001, 900000}
	for replaced := 0; replaced < 3; replaced++ {
		for _, a := range readings {
			for _, b := range readings {
				old := []int{100000, 400000, 200000, 800000}
				next := append([]int(nil), old...)
				old[replaced], next[replaced] = a, b
				l, lf, le := renewalFixture(context.Background(), source, old, 5*time.Second, canonicalMaxSteps, nil)
				r, rf, re := renewalFixture(context.Background(), source, next, 5*time.Second, canonicalMaxSteps, nil)
				if le != nil || re != nil || lf.reads != 4 || rf.reads != 4 || l.Steps != r.Steps || l.Steps != 97 || len(l.Events) != 8 || len(r.Events) != 8 {
					t.Fatalf("bad pair %v %v %+v %+v", le, re, l, r)
				}
				for j, a := range l.Events {
					b := r.Events[j]
					if a.Generation != b.Generation {
						t.Fatal("generation")
					}
					if a.Generation > uint64(replaced+1) && a.Text != b.Text {
						t.Fatalf("retired value affected later action: %v %v", a, b)
					}
					if (j == 7) != (a.Deadline == nil) || (j == 7) != (b.Deadline == nil) {
						t.Fatal("deadline")
					}
					if a.Deadline != nil && !a.Accepted.Before(*a.Deadline) {
						t.Fatal("late action")
					}
				}
				count++
			}
		}
	}
	t.Logf("FRESH7_PAIRS %d", count)
}
func TestFRESH7StaticAdmission(t *testing.T) {
	base := canonicalTestHeader + renewalMonitorBody
	cases := []struct{ name, old, new, msg string }{
		{"unequal", "SAY: \"WAIT\"", "SAY: \"WAIT\"\n SAY: \"EXTRA\"", "equal per-action"},
		{"unequal-cost", "SAY: \"WAIT\"", "SAY: TEXT(available)", "equal per-action"},
		{"dependent-failure", "SAY: \"WAIT\"", "SAY: 1 / available", "total simulated"},
		{"dependent-overflow", "SAY: \"WAIT\"", "SAY: available + 1", "total simulated"},
		{"retired-after", "SAY: \"DONE\"", "SAY: free", "retired observation"},
		{"retired-loop", "AWAIT 0 MILLISECONDS", "SAY: free\n AWAIT 0 MILLISECONDS", "retired observation"},
		{"retired-alias", "SIGIL cycles BE 0", "SIGIL alias BE free\n SIGIL cycles BE 0", "retired observation"},
		{"dependent-duration", "AWAIT 0 MILLISECONDS", "AWAIT free MILLISECONDS", "independent"},
		{"dependent-guard", "cycles IS LESS THAN 3", "free IS LESS THAN 3", "independent"},
		{"dependent-arg", "WITH SIGIL threshold RENEWING", "WITH SIGIL free RENEWING", "independent"},
		{"protected", "SIGIL free BE OBSERVE", "INVISIBLE SIGIL free BE OBSERVE", "protected"},
		{"mutation", "cycles BECOMES cycles + 1", "free BECOMES 0", "retired observation"},
		{"target-no-observe", "SIGIL available BE OBSERVE \"memory.available\"", "SIGIL available BE 0", "begin"},
		{"target-effect", "SAY: \"START\"", "AWAIT 1 SECONDS", "total simulated"},
		{"missing-otherwise", " OTHERWISE:\n   SAY: \"WAIT\"", "", "OTHERWISE"},
		{"nested-renew", "SAY: \"START\"", "SUMMON WORK Assess WITH SIGIL threshold RENEWING OBSERVATIONS", "only directly"},
		{"target-divisor", "SAY: \"WAIT\"", "SAY: available / 0", "total simulated"},
		{"main-overflow", "SAY: \"free memory (kB): \" + TEXT(free)", "SIGIL bad BE free + 1", "must be total"},
		{"other-observation", "OBSERVE \"memory.available\"", "OBSERVE \"memory.total\"", "begin"},
	}
	for _, tc := range cases {
		source := strings.Replace(base, tc.old, tc.new, 1)
		if tc.name == "retired-alias" {
			source = strings.Replace(source, "SAY: \"DONE\"", "SAY: alias", 1)
		}
		if source == base {
			t.Fatal(tc.name)
		}
		r, f, e := renewalFixture(context.Background(), source, []int{1, 2, 3, 4}, 5*time.Second, canonicalMaxSteps, nil)
		if e == nil || f.reads != 0 || len(r.Events) != 0 || !strings.Contains(e.Error(), tc.msg) {
			t.Fatalf("%s: %v reads=%d events=%d", tc.name, e, f.reads, len(r.Events))
		}
		t.Logf("FRESH7_STATIC %s refused", tc.name)
	}
}
func TestFRESH7MixedSitesAndTotality(t *testing.T) {
	source := canonicalTestHeader + `
WORK Show:
 SIGIL reading BE OBSERVE "memory.available"
 SIGIL q BE reading / 1024
 SAY: TEXT(q) + " kB"
CEASE WORK.
WORK MAIN:
 SIGIL old BE OBSERVE "memory.available"
 SIGIL q BE old / 1024
 SAY: TEXT(old) + " kB"
 SUMMON WORK Show
 SUMMON WORK Show
 RENEWING
 OBSERVATIONS
 SUMMON WORK Show
 SAY: "DONE"
CEASE WORK.
`
	r, f, e := renewalFixture(context.Background(), source, []int{2048, 4096}, 5*time.Second, canonicalMaxSteps, nil)
	if e != nil || f.reads != 2 || r.Generations != 2 || len(r.Events) != 5 {
		t.Fatalf("%v reads%d %+v", e, f.reads, r)
	}
	want := []string{"2048 kB", "2 kB", "4 kB", "4 kB", "DONE"}
	for j, a := range r.Events {
		if a.Text != want[j] {
			t.Fatalf("event%d %+v", j, a)
		}
	}
	t.Logf("FRESH7_MIXED reads=%d generations=%d steps=%d events=%d", f.reads, r.Generations, r.Steps, len(r.Events))
}
func TestFRESH7LifetimeAndCapacity(t *testing.T) {
	source := canonicalTestHeader + renewalMonitorBody
	for _, mode := range []string{"cancel", "expire"} {
		ctx, cancel := context.WithCancel(context.Background())
		n := 0
		hook := func(g uint64) {
			n++
			if n == 3 {
				if mode == "cancel" {
					cancel()
				} else {
					time.Sleep(1300 * time.Millisecond)
				}
			}
		}
		r, f, e := renewalFixture(ctx, source, []int{100000, 900000, 100000, 800000}, 1000*time.Millisecond, canonicalMaxSteps, hook)
		cancel()
		want := "C1-R018"
		if mode == "expire" {
			want = "C1-R020"
		}
		if codeForRenewal(e) != want || f.reads != 2 || len(r.Events) != 2 {
			t.Fatalf("%s: %v reads%d %+v", mode, e, f.reads, r)
		}
		t.Logf("FRESH7_ACTION %s code=%s reads=%d events=%d", mode, want, f.reads, len(r.Events))
	}
	long := canonicalTestHeader + strings.Replace(renewalMonitorBody, "LESS THAN 3", "LESS THAN 70", 1)
	rv := make([]int, 71)
	for j := range rv {
		rv[j] = 500000
	}
	r, f, e := renewalFixture(context.Background(), long, rv, 5*time.Second, canonicalMaxSteps, nil)
	if e != nil || f.reads != 71 || r.Generations != 71 || len(r.Events) != 142 {
		t.Fatalf("long %v reads%d %+v", e, f.reads, r)
	}
	t.Logf("FRESH7_LONG reads=%d generations=%d events=%d steps=%d", f.reads, r.Generations, len(r.Events), r.Steps)
	long = canonicalTestHeader + strings.Replace(renewalMonitorBody, "LESS THAN 3", "LESS THAN 600", 1)
	rv = make([]int, 601)
	for j := range rv {
		rv[j] = 500000
	}
	r, f, e = renewalFixture(context.Background(), long, rv, 5*time.Second, canonicalMaxSteps, nil)
	if codeForRenewal(e) != "C1-R001" || len(r.Events) != RenewalMaxEvents {
		t.Fatalf("cap %v reads%d events%d", e, f.reads, len(r.Events))
	}
	t.Logf("FRESH7_CAP reads=%d generations=%d events=%d steps=%d", f.reads, r.Generations, len(r.Events), r.Steps)
}
func TestFRESH7ConcurrentAndProviderFailure(t *testing.T) {
	source := canonicalTestHeader + renewalMonitorBody
	var wg sync.WaitGroup
	for n := 0; n < 32; n++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			r, f, e := renewalFixture(context.Background(), source, []int{100000 + n, 900000 + n, 100000 + n, 800000 + n}, 5*time.Second, canonicalMaxSteps, nil)
			if e != nil || f.reads != 4 || len(r.Events) != 8 || r.Events[0].Text != fmt.Sprintf("free memory (kB): %d", 100000+n) {
				t.Errorf("owner %d %v %+v", n, e, r)
			}
		}(n)
	}
	wg.Wait()
	t.Log("FRESH7_CONCURRENT 32")
	f := &renewalFixtureFS{readings: []int{100000, 900000, 100000, 800000}, failAt: 3}
	r, e := executeRenewalPreview(context.Background(), source, "fail.sic", observationAuthorization{provider: observationProvider{filesystem: f}, provenance: "SIMULATED", maximumAge: 5 * time.Second}, canonicalMaxSteps, nil)
	if codeForRenewal(e) != "C1-R020" || f.reads != 3 || len(r.Events) != 3 {
		t.Fatalf("provider %v reads%d %+v", e, f.reads, r)
	}
	t.Log("FRESH7_PROVIDER refused and preserved 3 events")
}
func TestFRESH7Live(t *testing.T) {
	if testing.Short() {
		t.Skip("actual six-second wait")
	}
	source := canonicalTestHeader + strings.ReplaceAll(renewalMonitorBody, "0 MILLISECONDS", "6 SECONDS")
	r, e := ExecuteRenewalPreview(context.Background(), source, "fresh7-live.sic")
	if e != nil || r.Steps != 97 || r.Generations != 4 || len(r.Events) != 8 {
		t.Fatalf("live %v, steps%d generations%d events%d", e, r.Steps, r.Generations, len(r.Events))
	}
	for j, a := range r.Events {
		if j < 7 && (a.Deadline == nil || a.Accepted.After(*a.Deadline)) {
			t.Fatal("bad live deadline")
		}
	}
	if r.Events[7].Deadline != nil {
		t.Fatal("independent deadline")
	}
	if r.Events[1].Accepted.Sub(r.Events[0].Accepted) < 6*time.Second {
		t.Fatal("no actual wait")
	}
	t.Log("FRESH7_LIVE measured 3 six-second waits, 4 generations, 97 steps, 8 accepted events")
}

func TestFRESH7ContextualAndOrdinary(t *testing.T) {
	ordinary := canonicalTestHeader + `
WORK Show WITH SIGIL observations AS INTEGER:
 SAY: observations
CEASE WORK.
WORK MAIN:
 SIGIL renewing BE 7
 SUMMON WORK Show WITH SIGIL renewing
CEASE WORK.
`
	var b strings.Builder
	if e := ExecuteCanonical(ordinary, "ordinary.sic", &b); e != nil || b.String() != "7\n" {
		t.Fatalf("contextual identifiers %v %q", e, b.String())
	}
	base := canonicalTestHeader + renewalMonitorBody
	for _, suffix := range []string{"RENEWING", "RENEWING OBSERVATIONS RENEWING OBSERVATIONS", "OBSERVATIONS RENEWING", "RENEWING OBSERVATIONS TO YIELD SIGIL result"} {
		src := strings.Replace(base, "RENEWING OBSERVATIONS", suffix, 1)
		if _, e := canonical.Check(src, "bad.sic"); e == nil {
			t.Fatalf("accepted invalid phrase %s", suffix)
		}
	}
	lower := strings.Replace(base, "RENEWING OBSERVATIONS", "renewing\n observations", 1)
	r, f, e := renewalFixture(context.Background(), lower, []int{1, 2, 3, 4}, 5*time.Second, canonicalMaxSteps, nil)
	if e != nil || f.reads != 4 || len(r.Events) != 8 {
		t.Fatal(e)
	}
	private := strings.ReplaceAll(base, "SIGIL free BE OBSERVE", "SIGIL PRIVATE_SENTINEL BE OBSERVE")
	private = strings.ReplaceAll(private, "TEXT(free)", "TEXT(PRIVATE_SENTINEL)")
	private = strings.Replace(private, "SAY: \"DONE\"", "SAY: PRIVATE_SENTINEL", 1)
	if _, e := canonical.Check(private, "static.sic"); e == nil || strings.Contains(e.Error(), "PRIVATE_SENTINEL") {
		t.Fatalf("retired reference privacy %v", e)
	}
	b.Reset()
	if e := ExecuteCanonical(base, "normal.sic", &b); e == nil || b.Len() != 0 {
		t.Fatalf("ordinary path silently accepted renewal %v %q", e, b.String())
	}
	t.Log("FRESH7_CONTEXTUAL ordinary identifiers preserved, 4 malformed phrases refused, lower multiline accepted")
}

func TestFRESH7ExpiryBeforeOrdinary(t *testing.T) {
	source := canonicalTestHeader + `
WORK Show:
 SIGIL reading BE OBSERVE "memory.available"
 SAY: reading
CEASE WORK.
WORK MAIN:
 SIGIL old BE OBSERVE "memory.available"
 SAY: old
 AWAIT 1500 MILLISECONDS
 SUMMON WORK Show
 SUMMON WORK Show RENEWING OBSERVATIONS
CEASE WORK.
`
	r, f, e := renewalFixture(context.Background(), source, []int{2, 3}, time.Second, canonicalMaxSteps, nil)
	if codeForRenewal(e) != "C1-R020" || f.reads != 1 || len(r.Events) != 1 {
		t.Fatalf("%v reads%d %+v", e, f.reads, r)
	}
	source = strings.Replace(source, "SUMMON WORK Show\n", "SUMMON WORK Show RENEWING OBSERVATIONS\n", 1)
	r, f, e = renewalFixture(context.Background(), source, []int{2, 3, 4}, time.Second, canonicalMaxSteps, nil)
	if e != nil || f.reads != 3 || len(r.Events) != 3 {
		t.Fatalf("%v reads%d %+v", e, f.reads, r)
	}
	t.Log("FRESH7_ORDINARY_EXPIRED refused, explicit renewed and repeated")
}

func TestFRESH7NoOrdinaryFallback(t *testing.T) {
	source := canonicalTestHeader + renewalMonitorBody
	f := &renewalFixtureFS{readings: []int{1, 2, 3, 4}}
	var b strings.Builder
	e := executeCanonicalObserved(context.Background(), source, "normal.sic", &b, observationProvider{filesystem: f}, "SIMULATED")
	if e == nil || f.reads != 0 || b.Len() != 0 || !strings.Contains(e.Error(), "explicit renewal-preview") {
		t.Fatalf("ordinary: %v reads%d output%q", e, f.reads, b.String())
	}
	if _, e := ExecuteCanonicalJSONL(context.Background(), source, "stream.sic", strings.NewReader("{}\n"), &b); e == nil || !strings.Contains(e.Error(), "renewal manuscript") {
		t.Fatalf("stream: %v", e)
	}
	if _, _, e := r1Lower(source, "single.sic", "Assess"); e == nil || !strings.Contains(e.Error(), "renewal manuscript") {
		t.Fatalf("single: %v", e)
	}
	if _, e := cov2bProduce(source, "nested.sic", "Assess"); e == nil || !strings.Contains(e.Error(), "renewal manuscript") {
		t.Fatalf("nested: %v", e)
	}
	t.Log("FRESH7_ROUTE_REFUSALS run/stream/single/nested before effects")
}

func TestFRESH7FullDomainTotality(t *testing.T) {
	max := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 65536), big.NewInt(1)).String()
	source := canonicalTestHeader + `
WORK Assess WITH SIGIL x AS INTEGER:
 SIGIL sample BE OBSERVE "memory.available"
 SIGIL q BE x / -1
 SIGIL z BE x - x
 SIGIL same BE x + 0
 SAY: TEXT(q) + " q"
 SAY: "zero " + TEXT(z)
 SAY: TEXT(same)
CEASE WORK.
WORK MAIN:
 SIGIL old BE OBSERVE "memory.available"
 SIGIL max BE ` + max + `
 SIGIL min BE -max
 SUMMON WORK Assess WITH SIGIL max RENEWING OBSERVATIONS
 SUMMON WORK Assess WITH SIGIL min RENEWING OBSERVATIONS
CEASE WORK.
`
	r, f, e := renewalFixture(context.Background(), source, []int{1, 2, 3}, 5*time.Second, canonicalMaxSteps, nil)
	if e != nil || f.reads != 3 || len(r.Events) != 6 {
		t.Fatalf("domain %v reads%d events%d", e, f.reads, len(r.Events))
	}
	want := []string{"-" + max + " q", "zero 0", max, max + " q", "zero 0", "-" + max}
	for j, a := range r.Events {
		if a.Text != want[j] {
			t.Fatalf("domain event %d differs", j)
		}
	}
	t.Log("FRESH7_DOMAIN signed full 65536-bit division -1, x-x, x+0 and suffix displays")
}
