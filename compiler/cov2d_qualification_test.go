package compiler

import (
	"context"
	"fmt"
	"math/big"
	"testing"
)

func cov2dBody(seed int) string {
	n := seed%3 + 1
	if seed == 99 {
		n = 128
	}
	scale := seed%7 + 1
	return fmt.Sprintf("WORK Parent WITH SIGIL x AS INTEGER MUST YIELD INTEGER:\nSIGIL i BE 0\nSIGIL accum BE 0\nREPEAT WHILE i < %d:\nDISCERN x > i:\nSUMMON WORK High WITH SIGIL x, SIGIL i TO YIELD SIGIL a\naccum BECOMES accum + a\nOTHERWISE:\nSUMMON WORK Low WITH SIGIL x, SIGIL i TO YIELD SIGIL b\naccum BECOMES accum + b\nCEASE DISCERN\ni BECOMES i + 1\nCEASE REPEAT\nSUMMON WORK High WITH SIGIL accum, SIGIL i TO YIELD SIGIL final\nBESTOW final\nCEASE WORK.\nWORK High WITH SIGIL x AS INTEGER, SIGIL i AS INTEGER MUST YIELD INTEGER:\nSUMMON WORK Scale WITH SIGIL x TO YIELD SIGIL v\nBESTOW v - i\nCEASE WORK.\nWORK Low WITH SIGIL x AS INTEGER, SIGIL i AS INTEGER MUST YIELD INTEGER:\nSUMMON WORK Scale WITH SIGIL i TO YIELD SIGIL v\nBESTOW v + x\nCEASE WORK.\nWORK Scale WITH SIGIL x AS INTEGER MUST YIELD INTEGER:\nBESTOW x * %d\nCEASE WORK.", n, scale)
}
func TestCOV2DShapes(t *testing.T) {
	count := 0
	for seed := 0; seed < 42; seed++ {
		src := cov2Source(cov2dBody(seed))
		p, e := PrepareRunicNested(src, cov2File, "Parent")
		if e != nil {
			t.Fatal(e)
		}
		_, w := cov2Checked(t, src)
		for _, x := range []string{"-2", "1", "5"} {
			args := []string{x}
			full := cov2Canonical(t, w, "Parent", args, 1000000, 0)
			a, _ := new(big.Int).SetString(x, 10)
			acc := big.NewInt(0)
			scale := big.NewInt(int64(seed%7 + 1))
			for i := 0; i < seed%3+1; i++ {
				ii := big.NewInt(int64(i))
				v := new(big.Int)
				if a.Cmp(ii) > 0 {
					v.Sub(v.Mul(a, scale), ii)
				} else {
					v.Add(v.Mul(ii, scale), a)
				}
				acc.Add(acc, v)
			}
			acc.Sub(acc.Mul(acc, scale), big.NewInt(int64(seed%3+1)))
			got, e := p.Invoke(context.Background(), args)
			if e != nil || got != acc.String() || got != full.value {
				t.Fatal(seed, x, got, e, full, acc)
			}
			for _, b := range []int{0, 1, full.steps / 3, full.steps / 2, full.steps - 1, full.steps, full.steps + 1} {
				for _, at := range []int{0, 1, full.polls / 3, full.polls / 2, full.polls - 1, full.polls, full.polls + 1} {
					cov2Require(t, cov2cRun(t, p.plan, args, b, at), cov2Canonical(t, w, "Parent", args, b, at))
					count++
				}
			}
		}
	}
	t.Log("COV2D_HETEROGENEOUS", count)
}
func TestCOV2DAPIBoundary(t *testing.T) {
	src := cov2Source(cov2ParentBody)
	p, e := PrepareRunicNested(src, cov2File, "Parent")
	if e != nil {
		t.Fatal(e)
	}
	if s, e := p.Invoke(context.Background(), []string{"5"}); e != nil || s != "28" {
		t.Fatal(s, e)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if s, e := p.Invoke(ctx, []string{"5"}); e == nil || s != "" {
		t.Fatal(s, e)
	}
	if s, e := p.Invoke(context.Background(), nil); e == nil || s != "" {
		t.Fatal(s, e)
	}
}
func BenchmarkCOV2D(b *testing.B) {
	for _, n := range []int{0, 1, 2, 99} {
		src := cov2Source(cov2dBody(n))
		args := []string{"1"}
		p, e := PrepareRunicNested(src, cov2File, "Parent")
		if e != nil {
			b.Fatal(e)
		}
		_, w := cov2Checked(b, src)
		for _, route := range []string{"canonical-prepare", "nested-prepare", "canonical-prepared", "canonical-noise", "nested-prepared", "canonical-fresh", "nested-fresh", "canonical-batch16", "nested-batch16", "canonical-batch64", "nested-batch64"} {
			b.Run(fmt.Sprintf("%d/%s", n, route), func(b *testing.B) {
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					switch route {
					case "canonical-prepare":
						_, _ = cov2Checked(b, src)
					case "nested-prepare":
						if _, e := PrepareRunicNested(src, cov2File, "Parent"); e != nil {
							b.Fatal(e)
						}
					case "canonical-prepared", "canonical-noise":
						if !cov2Canonical(b, w, "Parent", args, 1000000, 0).returned {
							b.Fatal("ref")
						}
					case "nested-prepared":
						if !cov2cRun(b, p.plan, args, 1000000, 0).returned {
							b.Fatal("candidate")
						}
					case "canonical-batch16", "canonical-batch64":
						_, m := cov2Checked(b, src)
						count := 16
						if route == "canonical-batch64" {
							count = 64
						}
						for j := 0; j < count; j++ {
							if !cov2Canonical(b, m, "Parent", args, 1000000, 0).returned {
								b.Fatal("ref")
							}
						}
					case "nested-batch16", "nested-batch64":
						q, e := PrepareRunicNested(src, cov2File, "Parent")
						if e != nil {
							b.Fatal(e)
						}
						count := 16
						if route == "nested-batch64" {
							count = 64
						}
						for j := 0; j < count; j++ {
							if !cov2cRun(b, q.plan, args, 1000000, 0).returned {
								b.Fatal("candidate")
							}
						}
					case "canonical-fresh":
						_, m := cov2Checked(b, src)
						if !cov2Canonical(b, m, "Parent", args, 1000000, 0).returned {
							b.Fatal("ref")
						}
					case "nested-fresh":
						q, e := PrepareRunicNested(src, cov2File, "Parent")
						if e != nil {
							b.Fatal(e)
						}
						if !cov2cRun(b, q.plan, args, 1000000, 0).returned {
							b.Fatal("candidate")
						}
					}
				}
			})
		}
	}
}
func TestCOV3ADivisionRoutes(t *testing.T) {
	for _, op := range []string{"/", "%"} {
		src := cov2Source("WORK Parent MUST YIELD INTEGER:\nSUMMON WORK Child TO YIELD SIGIL r\nBESTOW r\nCEASE WORK.\nWORK Child MUST YIELD INTEGER:\nBESTOW -7 " + op + " 3\nCEASE WORK.")
		nested, e := PrepareRunicNested(src, cov2File, "Parent")
		if e != nil {
			t.Fatal(e)
		}
		p, e := PrepareRunicPreview(src, cov2File, "Child")
		if e != nil {
			t.Fatal(e)
		}
		got, e := p.Invoke(context.Background(), nil)
		want := "-2"
		if op == "%" {
			want = "-1"
		}
		if e != nil || got != want {
			t.Fatal(op, got, e)
		}
		got, e = nested.Invoke(context.Background(), nil)
		if e != nil || got != want {
			t.Fatal(op, got, e)
		}
	}
}
