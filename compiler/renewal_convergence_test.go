package compiler

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// Independent finite schedule oracle: logical queue capacity and retirement do
// not depend on whether the slot contained an alert. Clock and later variants
// are identical in each pair. Production retirement uses the same buffer.
func TestCONVERGENCELogicalSchedules(t *testing.T) {
	now := time.Unix(1700000000, 0)
	run := func(capacity, pattern, drains int, old bool) ([]int, []bool) {
		b := newConvergenceBuffer(capacity)
		var occupancy []int
		var admitted []bool
		for i := 0; i < 4; i++ {
			if drains&(1<<i) != 0 && len(b.pending) > 0 {
				b.retire(1)
			}
			visible := old
			if i > 0 {
				visible = pattern&(1<<(i-1)) != 0
			}
			text := ""
			if visible {
				text = strings.Repeat("z", renewalMaxEventBytes)
			}
			yes := b.reserve(convergenceSlot{RenewalEvent{Generation: uint64(i + 1), Text: text, Accepted: now.Add(time.Duration(i) * time.Second)}, visible})
			admitted = append(admitted, yes)
			occupancy = append(occupancy, len(b.pending))
			if !yes {
				break
			}
		}
		return occupancy, admitted
	}
	count := 0
	for cap := 1; cap <= 3; cap++ {
		for p := 0; p < 8; p++ {
			for d := 0; d < 16; d++ {
				a, x := run(cap, p, d, false)
				b, y := run(cap, p, d, true)
				if !reflect.DeepEqual(a, b) || !reflect.DeepEqual(x, y) {
					t.Fatalf("dependent capacity cap=%d p=%d d=%d %v %v %v %v", cap, p, d, a, b, x, y)
				}
				count++
			}
		}
	}
	for _, old := range []bool{true, false} {
		_, no := run(1, 7, 0, old)
		if !reflect.DeepEqual(no, []bool{true, false}) {
			t.Fatalf("no retirement %v", no)
		}
		_, yes := run(1, 7, 2, old)
		if len(yes) != 3 || !yes[1] || yes[2] {
			t.Fatalf("one retirement %v", yes)
		}
	}
	t.Logf("CONVERGENCE_SCHEDULE_PAIRS %d including capacity-one reserve and retire", count)
}
func fixtureConvergence(ctx context.Context, t *testing.T, src string, readings []int, quota, capacity, limit, failAt int, hook func(uint64)) (*ConvergenceSession, *renewalFixtureFS, string) {
	t.Helper()
	f := &renewalFixtureFS{readings: readings}
	dir := filepath.Join(t.TempDir(), "journal")
	s := startRenewalConvergence(ctx, src, "conv.sic", dir, quota, capacity, observationAuthorization{provider: observationProvider{filesystem: f}, provenance: "SIMULATED", maximumAge: 5 * time.Second}, limit, hook, failAt)
	return s, f, dir
}

type auditSlot struct {
	seq, gen int
	visible  bool
	text     string
}

func auditConvergence(t *testing.T, dir string, r ConvergenceReport) []auditSlot {
	t.Helper()
	var result []auditSlot
	var head [32]byte
	for i := 1; i <= r.Chunks; i++ {
		data, e := os.ReadFile(filepath.Join(dir, fmt.Sprintf("slots-%06d.bin", i)))
		if e != nil {
			t.Fatal(e)
		}
		if len(data) < 64 || string(data[:8]) != "SICCV001" || int(binary.BigEndian.Uint64(data[8:])) != i || int(binary.BigEndian.Uint64(data[16:])) != len(result)+1 || !reflect.DeepEqual(data[32:64], head[:]) {
			t.Fatal("chunk identity")
		}
		n := int(binary.BigEndian.Uint32(data[24:]))
		if len(data) != 64+n*ConvergenceSlotBytes || n < 1 || n > ConvergenceChunkSlots {
			t.Fatal("chunk extent")
		}
		for j := 0; j < n; j++ {
			v := data[64+j*ConvergenceSlotBytes : 64+(j+1)*ConvergenceSlotBytes]
			seq := int(binary.BigEndian.Uint64(v))
			gen := int(binary.BigEndian.Uint64(v[8:]))
			accepted := int64(binary.BigEndian.Uint64(v[16:]))
			deadline := int64(binary.BigEndian.Uint64(v[24:]))
			l := int(binary.BigEndian.Uint32(v[36:]))
			show := v[33] == 1
			if seq != len(result)+1 || gen < 1 || l < 0 || l > renewalMaxEventBytes || v[32] > 1 || v[33] > 1 || (!show && l != 0) || v[32] == 1 && accepted > deadline {
				t.Fatal("invalid slot")
			}
			for _, z := range v[40+l:] {
				if z != 0 {
					t.Fatal("nonzero padding")
				}
			}
			result = append(result, auditSlot{seq, gen, show, string(v[40 : 40+l])})
		}
		head = sha256.Sum256(data)
	}
	if len(result) != r.CommittedSlots || hex.EncodeToString(head[:]) != r.HeadSHA256 {
		t.Fatal("receipt mismatch")
	}
	return result
}
func TestCONVERGENCEActualPairs(t *testing.T) {
	src := fresh8Source()
	// Vary only retired reading; fixed later observations and exact caps.
	for _, cap := range []int{1, 2, 3, 8} {
		for _, quota := range []int{1, 2, 3, 7, 8, 9} {
			for _, fail := range []int{0, 1, 2} {
				var prev ConvergenceReport
				var pa []auditSlot
				var pe string
				pr := 0
				for index, read := range []int{300000, 300001} {
					s, f, d := fixtureConvergence(context.Background(), t, src, []int{100000, read, 400000, 400000}, quota, cap, canonicalMaxSteps, fail, nil)
					r, e := s.Wait()
					a := auditConvergence(t, d, r)
					if r.AcceptedSlots != r.CommittedSlots+r.TailSlots || r.TailSlots > cap || r.AcceptedSlots > quota {
						t.Fatal("slot accounting")
					}
					if index == 0 {
						prev, pa, pe, pr = r, a, codeForRenewal(e), f.reads
						continue
					}
					if prev.Steps != r.Steps || prev.Generations != r.Generations || prev.AcceptedSlots != r.AcceptedSlots || prev.CommittedSlots != r.CommittedSlots || prev.TailSlots != r.TailSlots || prev.Chunks != r.Chunks || pe != codeForRenewal(e) || pr != f.reads {
						t.Fatalf("divergence at cap=%d quota=%d failure=%d: %+v %+v %s %v", cap, quota, fail, prev, r, pe, e)
					}
					for i, x := range a {
						if x.gen > 2 && x != pa[i] {
							t.Fatalf("later slot differs %+v %+v", x, pa[i])
						}
					}
				}
			}
		}
	}
	t.Log("CONVERGENCE_ACTUAL_PAIRS 72 source-level cap/quota/transfer-failure pairs")
}
func TestCONVERGENCEBudgetAndLong(t *testing.T) {
	for _, lim := range []int{0, 5, 10, 29, 34, 35, 36, 55, 61, 81, 87, 96, 97, 98} {
		s, f, d := fixtureConvergence(context.Background(), t, fresh8Source(), []int{100000, 300000, 300001, 300000}, 10, 3, lim, 0, nil)
		r, e := s.Wait()
		if lim < 97 && codeForRenewal(e) != "C1-R001" || lim >= 97 && e != nil {
			t.Fatalf("budget lim=%d err=%v", lim, e)
		}
		expected := 0
		for _, p := range []int{10, 29, 35, 55, 61, 81, 87, 97} {
			if lim >= p {
				expected++
			}
		}
		if r.AcceptedSlots != expected || r.CommittedSlots != expected || r.Steps != min(lim, 97) {
			t.Fatalf("budget lim=%d reads=%d %+v", lim, f.reads, r)
		}
		if expected > 0 {
			auditConvergence(t, d, r)
		}
	}
	// 600 cycles creates 1,202 logical slots even when all alerts are silent.
	for _, read := range []int{300000, 300001} {
		src := strings.Replace(fresh8Source(), "LESS THAN 3", "LESS THAN 600", 1)
		rs := make([]int, 601)
		for i := range rs {
			rs[i] = read
		}
		s, f, d := fixtureConvergence(context.Background(), t, src, rs, 1202, 128, canonicalMaxSteps, 0, nil)
		r, e := s.Wait()
		expectedVisible := 602
		if read > 300000 {
			expectedVisible = 1202
		}
		if e != nil || r.AcceptedSlots != 1202 || r.CommittedSlots != 1202 || r.Generations != 601 || r.Steps != 15619 || r.Chunks != 10 || r.VisibleEvents != expectedVisible || f.reads != 601 {
			t.Fatalf("long %+v %v", r, e)
		}
		auditConvergence(t, d, r)
		for i, v := range s.buffer.pending[:cap(s.buffer.pending)] {
			if v.visible || v.event.Text != "" || v.event.Deadline != nil {
				t.Fatalf("retained slot %d", i)
			}
		}
	}
	t.Log("CONVERGENCE_LONG 1202 fixed logical slots in 10 chunks; same 15619 charges opposite decisions")
}
func TestCONVERGENCEFixedWidthAndLifetime(t *testing.T) {
	now := time.Unix(1700000000, 0)
	deadline := now.Add(5 * time.Second)
	a, b := make([]byte, ConvergenceSlotBytes), make([]byte, ConvergenceSlotBytes)
	if err := encodeConvergenceSlot(a, convergenceSlot{RenewalEvent{1, "", now, &deadline}, false}, 1); err != nil {
		t.Fatal(err)
	}
	if err := encodeConvergenceSlot(b, convergenceSlot{RenewalEvent{1, strings.Repeat("\x00", renewalMaxEventBytes), now, &deadline}, true}, 1); err != nil {
		t.Fatal(err)
	}
	if len(a) != len(b) || a[33] != 0 || b[33] != 1 || binary.BigEndian.Uint32(a[36:]) != 0 || int(binary.BigEndian.Uint32(b[36:])) != renewalMaxEventBytes {
		t.Fatal("fixed width")
	}
	for _, reading := range []int{300000, 300001} {
		for _, mode := range []string{"cancel", "expire"} {
			ctx, stop := context.WithCancel(context.Background())
			count := 0
			f := &renewalFixtureFS{readings: []int{100000, reading, 400000, 400000}}
			age := 100 * time.Millisecond
			s := startRenewalConvergence(ctx, fresh8Source(), "conv.sic", filepath.Join(t.TempDir(), "journal"), 8, 1, observationAuthorization{provider: observationProvider{filesystem: f}, provenance: "SIMULATED", maximumAge: age}, canonicalMaxSteps, func(_ uint64) {
				count++
				if count == 4 {
					if mode == "cancel" {
						stop()
					} else {
						time.Sleep(150 * time.Millisecond)
					}
				}
			}, 0)
			r, e := s.Wait()
			stop()
			code := "C1-R020"
			if mode == "cancel" {
				code = "C1-R018"
			}
			if codeForRenewal(e) != code || r.AcceptedSlots != 3 || r.CommittedSlots != 3 || f.reads != 3 {
				t.Fatalf("mode=%s reading=%d report=%+v reads=%d err=%v", mode, reading, r, f.reads, e)
			}
		}
	}
	t.Log("CONVERGENCE_FIXED_WIDTH_LIFETIME_PASS")
}
func TestCONVERGENCEOwnedClaims(t *testing.T) {
	src := strings.Replace(fresh8Source(), "AWAIT 0 MILLISECONDS", "AWAIT 100 MILLISECONDS", 1)
	s, _, d := fixtureConvergence(context.Background(), t, src, []int{100000, 300000, 400000, 300000}, 8, 4, canonicalMaxSteps, 0, nil)
	ctx, stop := context.WithTimeout(context.Background(), time.Second)
	defer stop()
	first, e := s.Next(ctx)
	if e != nil || first.Sequence != 1 || first.Claim != "fresh-at-owned-claim" || first.Text == nil {
		t.Fatalf("first %+v %v", first, e)
	}
	select {
	case <-s.done:
		t.Fatal("first claim after completion")
	default:
	}
	r, e := s.Wait()
	if e != nil || r.VisibleEvents != 6 || r.AcceptedSlots != 8 {
		t.Fatalf("%+v %v", r, e)
	}
	gap, err := s.Next(ctx)
	if err != nil || gap.Kind != "historical-telemetry-gap" || gap.GapStart != 2 || gap.Sequence != 4 || gap.MissedVisible != 2 || gap.SilentSlots != 1 || gap.Text != nil {
		t.Fatalf("gap %+v %v", gap, err)
	}
	for i, want := range []string{"retired", "fresh-at-owned-claim", "audit-not-alert", "independent"} {
		x, err := s.Next(ctx)
		if err != nil || x.Sequence != i+5 || x.Claim != want || ((i == 0 || i == 2) != (x.Text == nil)) {
			t.Fatalf("terminal receipt %+v %v", x, err)
		}
	}
	if _, e = s.Next(ctx); !errors.Is(e, io.EOF) {
		t.Fatal("terminal queue must drain exactly once")
	}
	if s.finalPending != nil || s.buffer.retired != 8 || s.buffer.accepted != 8 {
		t.Fatal("terminal claims retained capacity or altered commit")
	}
	slots := auditConvergence(t, d, r)
	if slots[2].visible || !slots[4].visible || slots[6].visible {
		t.Fatalf("silent vs visible %+v", slots)
	}
	t.Log("CONVERGENCE_OWNED_LIVE_BEFORE_COMPLETION")
}

func TestCONVERGENCEClaimPredicates(t *testing.T) {
	now := time.Now()
	future := now.Add(time.Minute)
	past := now.Add(-time.Second)
	s := &ConvergenceSession{ctx: context.Background(), buffer: newConvergenceBuffer(5), generation: 3, completed: true}
	for _, x := range []convergenceSlot{
		{RenewalEvent{1, "old", now, &future}, true},
		{RenewalEvent{3, "expired", now.Add(-time.Minute), &past}, true},
		{RenewalEvent{3, "", now, &future}, false},
		{RenewalEvent{3, "fresh", now, &future}, true},
		{RenewalEvent{3, "independent", now, nil}, true},
	} {
		if !s.buffer.reserve(x) {
			t.Fatal("fixture")
		}
	}
	for i, want := range []string{"retired", "expired", "audit-not-alert", "fresh-at-owned-claim", "independent"} {
		r, e := s.Next(context.Background())
		if e != nil || r.Claim != want || r.Sequence != i+1 || ((i < 3) != (r.Text == nil)) {
			t.Fatalf("%+v %v", r, e)
		}
	}
	if s.buffer.retired != 0 || s.buffer.accepted != 5 || len(s.buffer.pending) != 5 {
		t.Fatal("claims retired capacity")
	}
	cancelCtx, cancel := context.WithCancel(context.Background())
	cancel()
	s.cursor = 0
	s.gapStart = 1
	s.gapVisible = 1
	if _, e := s.Next(cancelCtx); !errors.Is(e, context.Canceled) || s.gapStart != 1 {
		t.Fatal("cancel consumed gap")
	}
	s.gapStart = 0
	s.cursor = 2
	if _, e := s.Next(cancelCtx); !errors.Is(e, context.Canceled) || s.cursor != 2 {
		t.Fatal("cancel consumed silence")
	}
	t.Log("CONVERGENCE_CLAIM_PREDICATES retired expired silent independent no refund")
}

func TestCONVERGENCEFinalClaims(t *testing.T) {
	now := time.Now()
	future := now.Add(time.Minute)
	past := now.Add(-time.Second)
	for _, failure := range []bool{false, true} {
		dir := t.TempDir()
		s := &ConvergenceSession{ctx: context.Background(), buffer: newConvergenceBuffer(5), generation: 3, completed: true, journal: convergenceJournal{directory: dir}}
		if failure {
			s.journal.failAt = 1
		}
		for _, x := range []convergenceSlot{
			{RenewalEvent{1, "old", now, &future}, true},
			{RenewalEvent{3, "expired", now.Add(-time.Minute), &past}, true},
			{RenewalEvent{3, "", now, &future}, false},
			{RenewalEvent{3, "fresh", now, &future}, true},
			{RenewalEvent{3, "DONE", now, nil}, true},
		} {
			if !s.buffer.reserve(x) {
				t.Fatal("fixture")
			}
		}
		if err := s.finalTransferLocked(); (err != nil) != failure {
			t.Fatalf("transfer %v", err)
		}
		if s.buffer.accepted != 5 || (s.buffer.retired == 5) == failure {
			t.Fatal("history accounting")
		}
		cancelCtx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := s.Next(cancelCtx); !errors.Is(err, context.Canceled) || s.cursor != 0 {
			t.Fatal("cancel consumed terminal claim")
		}
		for i, want := range []string{"retired", "expired", "audit-not-alert", "fresh-at-owned-claim", "independent"} {
			r, e := s.Next(context.Background())
			if e != nil || r.Sequence != i+1 || r.Claim != want || ((i < 3) != (r.Text == nil)) {
				t.Fatalf("failure=%v receipt %+v %v", failure, r, e)
			}
		}
		if _, e := s.Next(context.Background()); !errors.Is(e, io.EOF) {
			t.Fatal("duplicate terminal claim")
		}
		if len(s.finalPending) != 0 || s.buffer.accepted != 5 {
			t.Fatal("terminal drain mutated history")
		}
	}
	t.Log("CONVERGENCE_TERMINAL_CLAIMS_COMMIT_FAILURE_CANCEL_EXPIRY_PASS")
}
