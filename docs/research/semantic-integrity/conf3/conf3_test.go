package compiler

import (
	"context"
	"fmt"
	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
	"math/big"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
)

type conf3Hook func(*canonicalExecutor, *canonical.Undertaking, *canonicalFrame) func()

var conf3Hooks sync.Map

func conf3ObserveInvocation(e *canonicalExecutor, w *canonical.Undertaking, f *canonicalFrame) func() {
	if h, ok := conf3Hooks.Load(e); ok {
		return h.(conf3Hook)(e, w, f)
	}
	return func() {}
}

var conf3IDs atomic.Uint64

type conf3Owner struct {
	mu             sync.Mutex
	e              *canonicalExecutor
	w              *canonical.Undertaking
	f              *canonicalFrame
	table          sigilTable
	generation     *visibleGeneration
	id, src, file  string
	live, consumed bool
}
type conf3Ticket struct {
	owner      *conf3Owner
	generation *visibleGeneration
	proof      conf2Certificate
}

func conf3Mint(e *canonicalExecutor, w *canonical.Undertaking, f *canonicalFrame, src, file string) (*conf3Owner, conf3Ticket, bool) {
	m, err := canonical.Check(src, file)
	if err != nil || f == nil || f.parent != nil || f.sigils == nil || e.lifetime.err() != nil {
		return nil, conf3Ticket{}, false
	}
	var checked *canonical.Undertaking
	for i := range m.Works {
		if m.Works[i].Name == w.Name {
			checked = &m.Works[i]
			break
		}
	}
	if checked == nil || !reflect.DeepEqual(checked, w) {
		return nil, conf3Ticket{}, false
	}
	g := acquireVisibleGeneration(f.sigils)
	o := &conf3Owner{e: e, w: w, f: f, table: f.sigils, generation: g, id: fmt.Sprintf("runtime-%d", conf3IDs.Add(1)), src: src, file: file, live: true}
	c, ok := conf2Produce(src, file, w.Name, o.id)
	if !ok {
		o.close()
		return o, conf3Ticket{}, false
	}
	return o, conf3Ticket{o, g, c}, true
}
func (o *conf3Owner) close() { o.mu.Lock(); defer o.mu.Unlock(); o.live = false }
func (o *conf3Owner) consume(e *canonicalExecutor, w *canonical.Undertaking, f *canonicalFrame, t conf3Ticket) bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	if !o.live || o.consumed || o.e != e || o.w != w || o.f != f || f.sigils != o.table || t.owner != o || t.generation != o.generation || e.lifetime.err() != nil {
		return false
	}
	if !conf2Verify(o.src, o.file, w.Name, o.id, t.proof) {
		return false
	}
	o.table.mu.RLock()
	defer o.table.mu.RUnlock()
	if o.table.generation.Load() != o.generation || e.lifetime.err() != nil {
		return false
	}
	o.consumed = true
	return true
}
func conf3Run(t *testing.T, src, a, b string, hook conf3Hook) (r canonicalResult, refused bool) {
	t.Helper()
	_, works := cov2Checked(t, src)
	e := &canonicalExecutor{ownsCheckedTree: true, name: cov2File, works: works, lifetime: newExecutionLifetime(context.Background()), boundedSteps: true, stepAllowance: 10000}
	conf3Hooks.Store(e, hook)
	defer conf3Hooks.Delete(e)
	args := []canonicalArgument{{value: protectedProofInteger(t, a), tainted: true}, {value: protectedProofInteger(t, b), tainted: true}}
	defer func() {
		if x := recover(); x != nil {
			a, ok := x.(canonicalAbort)
			if !ok || a.err.Code != "C1-R012" {
				panic(x)
			}
			refused = true
		}
	}()
	r = e.invoke(works["Pure"], args, works["Pure"].Span)
	return r, false
}
func TestCONF3RuntimeOwnership(t *testing.T) {
	exprs := []string{"x", "-x", "x/100", "x%100", "(x%100)+3", "(x%100)*(y%100)"}
	full := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 65536), big.NewInt(1))
	vals := []string{"0", "1", "-1", "9223372036854775808", "-9223372036854775809", full.String(), new(big.Int).Neg(full).String()}
	accepted, controls := 0, 0
	for i, expr := range exprs {
		for j, a := range vals {
			b := vals[len(vals)-j-1]
			src := conf2Manuscript(expr)
			av, _ := new(big.Int).SetString(a, 10)
			bv, _ := new(big.Int).SetString(b, 10)
			want := new(big.Int)
			switch i {
			case 0:
				want.Set(av)
			case 1:
				want.Neg(av)
			case 2:
				want.Quo(av, big.NewInt(100))
			case 3:
				want.Rem(av, big.NewInt(100))
			case 4:
				want.Add(new(big.Int).Rem(av, big.NewInt(100)), big.NewInt(3))
			case 5:
				want.Mul(new(big.Int).Rem(av, big.NewInt(100)), new(big.Int).Rem(bv, big.NewInt(100)))
			}
			var saved *conf3Owner
			var ticket conf3Ticket
			r, ok := conf3Run(t, src, a, b, func(e *canonicalExecutor, w *canonical.Undertaking, f *canonicalFrame) func() {
				o, k, yes := conf3Mint(e, w, f, src, cov2File)
				if !yes {
					t.Fatal("mint refused")
				}
				saved, ticket = o, k
				fail := func(ee *canonicalExecutor, ww *canonical.Undertaking, ff *canonicalFrame, kk conf3Ticket) {
					if o.consume(ee, ww, ff, kk) {
						t.Fatal("invalid accepted")
					}
					controls++
				}
				fail(&canonicalExecutor{}, w, f, k)
				cw := *w
				fail(e, &cw, f, k)
				cf := *f
				fail(e, w, &cf, k)
				foreign := newCanonicalFrame(nil)
				foreign.sigils = f.sigils
				fail(e, w, foreign, k)
				z := k
				z.generation = &visibleGeneration{}
				fail(e, w, f, z)
				z = k
				z.owner = &conf3Owner{}
				fail(e, w, f, z)
				z = k
				z.proof = conf2Copy(k.proof)
				z.proof.Generation = "forged"
				fail(e, w, f, z)
				z = k
				z.proof = conf2Copy(k.proof)
				z.proof.Records[0].Atom += "!"
				fail(e, w, f, z)
				z = k
				z.proof = conf2Copy(k.proof)
				z.proof.Records = nil
				fail(e, w, f, z)
				if !o.consume(e, w, f, k) {
					t.Fatal("valid refused")
				}
				accepted++
				obs := (&canonicalExecutor{}).evaluateOutcome(w.Body[0].Expression, f)
				n, nok := obs.value.asInteger()
				if !nok || !obs.tainted || n.String() != want.String() {
					t.Fatal("internal oracle mismatch", i, j)
				}
				fail(e, w, f, k)
				return o.close
			})
			if !ok || r.returned {
				t.Fatal("protected publication", i, j)
			}
			if saved.live || saved.consume(saved.e, saved.w, saved.f, ticket) {
				t.Fatal("expired accepted")
			}
			controls++
		}
	}
	t.Logf("CONF3_OWNERSHIP actual_invocations=%d oracle_matches=%d rejected_controls=%d", accepted, accepted, controls)
}
func TestCONF3Generation(t *testing.T) {
	src := conf2Manuscript("x%100")
	rejected := 0
	for mode := 0; mode < 4; mode++ {
		_, _ = conf3Run(t, src, "7", "3", func(e *canonicalExecutor, w *canonical.Undertaking, f *canonicalFrame) func() {
			o, k, ok := conf3Mint(e, w, f, src, cov2File)
			if !ok {
				t.Fatal("mint")
			}
			switch mode {
			case 0:
				storeSigilBinding(f.sigils, "x", canonicalEntry(protectedProofInteger(t, "7")), true)
				acquireVisibleGeneration(f.sigils)
			case 1:
				writeSigilEntry(f.sigils, "extra", "x")
				deleteSigilEntry(f.sigils, "extra")
				acquireVisibleGeneration(f.sigils)
			case 2:
				old := f.sigils
				f.sigils = snapshotSigilEntries(old)
				defer func() { f.sigils = old }()
			case 3:
				o.close()
			}
			if o.consume(e, w, f, k) {
				t.Fatal("stale generation accepted", mode)
			}
			rejected++
			return o.close
		})
	}
	t.Logf("CONF3_GENERATION rejected=%d", rejected)
}
func TestCONF3SingleConsume(t *testing.T) {
	src := conf2Manuscript("x%100")
	for i := 0; i < 32; i++ {
		_, _ = conf3Run(t, src, "7", "3", func(e *canonicalExecutor, w *canonical.Undertaking, f *canonicalFrame) func() {
			o, k, ok := conf3Mint(e, w, f, src, cov2File)
			if !ok {
				t.Fatal("mint")
			}
			var wins atomic.Int32
			var wg sync.WaitGroup
			for j := 0; j < 8; j++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					if o.consume(e, w, f, k) {
						wins.Add(1)
					}
				}()
			}
			wg.Wait()
			if wins.Load() != 1 {
				t.Fatal("nonlinear consumption", wins.Load())
			}
			return o.close
		})
	}
	t.Log("CONF3_CONCURRENT rounds=32 contenders=256 accepted=32 rejected=224")
}
func TestCONF3Cancellation(t *testing.T) {
	src := conf2Manuscript("x%100")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	_, works := cov2Checked(t, src)
	e := &canonicalExecutor{ownsCheckedTree: true, name: cov2File, works: works, lifetime: newExecutionLifetime(ctx), boundedSteps: true, stepAllowance: 10000}
	var saved *conf3Owner
	var ticket conf3Ticket
	defer func() {
		x := recover()
		a, ok := x.(canonicalAbort)
		if !ok || a.err.Code != "C1-R018" || saved == nil || saved.live || saved.consume(e, saved.w, saved.f, ticket) {
			t.Fatal("cancelled invocation failed to expire")
		}
		t.Log("CONF3_CANCEL actual_context=1 rejected=1 cleanup=1")
	}()
	conf3Hooks.Store(e, conf3Hook(func(e *canonicalExecutor, w *canonical.Undertaking, f *canonicalFrame) func() {
		o, k, ok := conf3Mint(e, w, f, src, cov2File)
		if !ok {
			t.Fatal("mint")
		}
		saved, ticket = o, k
		cancel()
		if o.consume(e, w, f, k) {
			t.Fatal("cancelled ticket accepted")
		}
		return o.close
	}))
	defer conf3Hooks.Delete(e)
	e.invoke(works["Pure"], []canonicalArgument{{value: protectedProofInteger(t, "7"), tainted: true}, {value: protectedProofInteger(t, "3"), tainted: true}}, works["Pure"].Span)
}
func TestCONF3ForeignInvocation(t *testing.T) {
	src := conf2Manuscript("x%100")
	var prior *conf3Owner
	var old conf3Ticket
	_, _ = conf3Run(t, src, "7", "3", func(e *canonicalExecutor, w *canonical.Undertaking, f *canonicalFrame) func() {
		o, k, ok := conf3Mint(e, w, f, src, cov2File)
		if !ok {
			t.Fatal("mint")
		}
		prior, old = o, k
		if !o.consume(e, w, f, k) {
			t.Fatal("first consume")
		}
		return o.close
	})
	_, _ = conf3Run(t, src, "7", "3", func(e *canonicalExecutor, w *canonical.Undertaking, f *canonicalFrame) func() {
		o, k, ok := conf3Mint(e, w, f, src, cov2File)
		if !ok {
			t.Fatal("mint")
		}
		if prior == o || prior.table == o.table || prior.generation == o.generation || prior.id == o.id {
			t.Fatal("identity reuse")
		}
		if prior.consume(e, w, f, old) || o.consume(e, w, f, old) {
			t.Fatal("foreign ticket")
		}
		z := k
		z.proof = old.proof
		if o.consume(e, w, f, z) {
			t.Fatal("foreign proof splice")
		}
		if !o.consume(e, w, f, k) {
			t.Fatal("fresh ticket refused")
		}
		return o.close
	})
	t.Log("CONF3_FOREIGN actual_invocations=2 rejected=3 accepted=2")
}
