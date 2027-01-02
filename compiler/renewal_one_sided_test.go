package compiler

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
)

func fresh8Source() string {
	return canonicalTestHeader + strings.Replace(renewalMonitorBody, " OTHERWISE:\n   SAY: \"WAIT\"", "", 1)
}
func fresh8Texts(r RenewalReport) []string {
	out := make([]string, 0, len(r.Events))
	for _, e := range r.Events {
		out = append(out, e.Text)
	}
	return out
}
func TestFRESH8Budget(t *testing.T) {
	source := fresh8Source()
	readPoints := []int{5, 24, 50, 76}
	generationPoints := []int{0, 21, 47, 73}
	// Baseline FRESH.7 costs are unchanged, including optional SAY slots.
	// Enumerate all 8 truth vectors independently, including exact threshold.
	for mask := 0; mask < 8; mask++ {
		rv := []int{100000, 300000, 300000, 300000}
		for j := 0; j < 3; j++ {
			if mask&(1<<j) != 0 {
				rv[j+1] = 300001
			}
		}
		for limit := 0; limit <= 98; limit++ {
			r, f, e := renewalFixture(context.Background(), source, rv, 5*time.Second, limit, nil)
			wantReads, wantGens := 0, 0
			for _, p := range readPoints {
				if limit >= p {
					wantReads++
				}
			}
			for _, p := range generationPoints {
				if limit >= p {
					wantGens++
				}
			}
			want := []string{}
			if limit >= 10 {
				want = append(want, "free memory (kB): 100000")
			}
			for j, p := range []int{29, 55, 81} {
				if limit >= p {
					want = append(want, fmt.Sprintf("free memory (kB): %d", rv[j+1]))
				}
				if limit >= p+6 && mask&(1<<j) != 0 {
					want = append(want, "START")
				}
			}
			if limit >= 97 {
				want = append(want, "DONE")
			}
			wantCode, wantSteps := "C1-R001", limit
			if limit >= 97 {
				wantCode, wantSteps = "success", 97
			}
			if codeForRenewal(e) != wantCode || r.Steps != wantSteps || f.reads != wantReads || int(r.Generations) != wantGens || fmt.Sprint(fresh8Texts(r)) != fmt.Sprint(want) {
				t.Fatalf("mask=%d limit=%d %v reads=%d %+v; wanted steps=%d reads=%d generations=%d events=%v code=%s", mask, limit, e, f.reads, r, wantSteps, wantReads, wantGens, want, wantCode)
			}
			for _, a := range r.Events {
				if a.Text == "DONE" {
					if a.Deadline != nil {
						t.Fatal("independent marked")
					}
				} else if a.Deadline == nil || !a.Accepted.Before(*a.Deadline) {
					t.Fatal("missing or expired authority")
				}
			}
		}
	}
	t.Log("FRESH8_BUDGET 792 exact independently derived truth/cutoff combinations")
}
func TestFRESH8EarlierChoiceDoesNotSteer(t *testing.T) {
	source := fresh8Source()
	count := 0
	values := []int{1, 299999, 300000, 300001, 9999999}
	for replaced := 0; replaced < 3; replaced++ {
		for _, a := range values {
			for _, b := range values {
				x := []int{100000, 400000, 200000, 800000}
				y := append([]int(nil), x...)
				x[replaced], y[replaced] = a, b
				for _, limit := range []int{0, 5, 29, 34, 35, 47, 55, 61, 73, 81, 87, 96, 97} {
					l, lf, le := renewalFixture(context.Background(), source, x, 5*time.Second, limit, nil)
					r, rf, re := renewalFixture(context.Background(), source, y, 5*time.Second, limit, nil)
					if l.Steps != r.Steps || l.Generations != r.Generations || lf.reads != rf.reads || codeForRenewal(le) != codeForRenewal(re) {
						t.Fatalf("changed continuation %v %v", le, re)
					}
					after := func(report RenewalReport) string {
						var res []string
						for _, e := range report.Events {
							if e.Generation > uint64(replaced+1) || e.Text == "DONE" {
								res = append(res, fmt.Sprintf("%d:%s", e.Generation, e.Text))
							}
						}
						return fmt.Sprint(res)
					}
					if after(l) != after(r) {
						t.Fatalf("changed later text %q %q", after(l), after(r))
					}
					count++
				}
			}
		}
	}
	t.Logf("FRESH8_PAIRS %d", count)
}
func TestFRESH8LifetimeCapacityAndProvider(t *testing.T) {
	source := fresh8Source()
	for _, mode := range []string{"cancel", "expire"} {
		for _, reading := range []int{300000, 300001} {
			ctx, cancel := context.WithCancel(context.Background())
			n := 0
			hook := func(g uint64) {
				n++
				if n == 3 {
					if mode == "cancel" {
						cancel()
					} else {
						time.Sleep(600 * time.Millisecond)
					}
				}
			}
			r, f, e := renewalFixture(ctx, source, []int{100000, reading, 200000, 800000}, 500*time.Millisecond, canonicalMaxSteps, hook)
			cancel()
			want := "C1-R018"
			if mode == "expire" {
				want = "C1-R020"
			}
			if codeForRenewal(e) != want || r.Steps != 35 || n != 3 || f.reads != 2 || len(r.Events) != 2 {
				t.Fatalf("%s %d %v n=%d reads=%d %+v", mode, reading, e, n, f.reads, r)
			}
		}
	}
	// Both sides consume the same bounded virtual slot. If slots were
	// counted only by visible events, the false program could continue.
	long := strings.Replace(source, "LESS THAN 3", "LESS THAN 600", 1)
	var steps int
	for _, reading := range []int{300000, 300001} {
		rv := make([]int, 601)
		for j := range rv {
			rv[j] = reading
		}
		n := 0
		r, f, e := renewalFixture(context.Background(), long, rv, 5*time.Second, canonicalMaxSteps, func(_ uint64) { n++ })
		expectedEvents := 513
		if reading > 300000 {
			expectedEvents = 1024
		}
		if codeForRenewal(e) != "C1-R001" || f.reads != 513 || r.Generations != 513 || n != 1024 || len(r.Events) != expectedEvents {
			t.Fatalf("capacity %d %v reads=%d hooks=%d events=%d", reading, e, f.reads, n, len(r.Events))
		}
		if steps == 0 {
			steps = r.Steps
		} else if steps != r.Steps {
			t.Fatal("capacity changed continuation accounting")
		}
	}
	for _, reading := range []int{300000, 300001} {
		f := &renewalFixtureFS{readings: []int{100000, reading, 200000, 800000}, failAt: 3}
		r, e := executeRenewalPreview(context.Background(), source, "fresh8.sic", observationAuthorization{provider: observationProvider{filesystem: f}, provenance: "SIMULATED", maximumAge: 5 * time.Second}, canonicalMaxSteps, nil)
		n := 2
		if reading > 300000 {
			n++
		}
		if codeForRenewal(e) != "C1-R020" || f.reads != 3 || len(r.Events) != n || r.Generations != 3 {
			t.Fatalf("provider %d %v %+v", reading, e, r)
		}
	}
	t.Logf("FRESH8_ACTION_CAPACITY_PROVIDER_PASS exact capacity steps=%d", steps)
}
func TestFRESH8MultipleActionsAndMixedSites(t *testing.T) {
	source := strings.Replace(fresh8Source(), "SAY: \"START\"", "SAY: \"START\"\n   SAY: TEXT(available / 1024) + \" MiB\"", 1)
	source = strings.Replace(source, "SUMMON WORK Assess WITH SIGIL threshold RENEWING OBSERVATIONS", "SUMMON WORK Assess WITH SIGIL threshold RENEWING OBSERVATIONS\n    SUMMON WORK Assess WITH SIGIL threshold", 1)
	var steps int
	for _, reading := range []int{300000, 300001} {
		r, f, e := renewalFixture(context.Background(), source, []int{100000, reading, reading, reading}, 5*time.Second, canonicalMaxSteps, nil)
		want := 8
		if reading > 300000 {
			want = 20
		}
		if e != nil || f.reads != 4 || r.Generations != 4 || len(r.Events) != want || r.Events[len(r.Events)-1].Text != "DONE" {
			t.Fatalf("mixed %d %v reads=%d %+v", reading, e, f.reads, r)
		}
		if steps == 0 {
			steps = r.Steps
		} else if steps != r.Steps {
			t.Fatal("mixed accounting")
		}
	}
	for _, replacement := range []string{"SAY: available + 1", "SAY: available / 0", "AWAIT 1 SECONDS", "available BECOMES 0", "SAY: 1 / available", "DISCERN available IS GREATER THAN threshold:\n SAY: \"nested\"\n CEASE DISCERN"} {
		bad := strings.Replace(fresh8Source(), "SAY: \"START\"", replacement, 1)
		r, f, e := renewalFixture(context.Background(), bad, []int{100000}, 5*time.Second, canonicalMaxSteps, nil)
		if e == nil || f.reads != 0 || len(r.Events) != 0 {
			t.Fatalf("bad admission %q %v", replacement, e)
		}
	}
	t.Logf("FRESH8_MIXED_AND_NEGATIVES_PASS steps=%d", steps)
}
