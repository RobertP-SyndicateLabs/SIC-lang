package compiler

import (
	"crypto/sha256"
	"fmt"
	"math/big"
	"math/rand"
	"reflect"
	"strings"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

// No executor, frame, value or protected payload is accepted. Input is
// privately reparsed source and a caller-supplied public generation identity.
type conf2Record struct {
	Kind           canonical.ExpressionKind
	Operator, Atom string
	Span           canonical.Span
	Binding, Bits  int
}
type conf2Certificate struct {
	Source                 [32]byte
	File, Work, Generation string
	Records                []conf2Record
}

const conf2Ceiling = 65536
const conf2MaxNodes = 512
const conf2MaxDepth = 64

// Shared trusted canonical parse/type-check boundary; no runtime binding reads.
// Restrict to one pure return and immutable INTEGER parameters (full domain).
func conf2Source(src, file, work, generation string) (*canonical.Expression, []canonical.Parameter, bool) {
	if len(src) > 1<<20 || len(file) > 256 || len(work) > 128 || len(generation) == 0 || len(generation) > 256 {
		return nil, nil, false
	}
	m, e := canonical.Check(src, file)
	if e != nil {
		return nil, nil, false
	}
	for _, w := range m.Works {
		if w.Name != work {
			continue
		}
		if w.Sealed || w.BroadContext || len(w.RequiredContext) != 0 || len(w.Context) != 0 || w.ReturnType != "INTEGER" || len(w.Body) != 1 || w.Body[0].Kind != canonical.Return || len(w.Parameters) > 64 {
			return nil, nil, false
		}
		for _, p := range w.Parameters {
			if p.Type != "INTEGER" || p.ToAlter {
				return nil, nil, false
			}
		}
		return w.Body[0].Expression, w.Parameters, true
	}
	return nil, nil, false
}
func conf2Produce(src, file, work, generation string) (conf2Certificate, bool) {
	c := conf2Certificate{Source: sha256.Sum256([]byte(src)), File: file, Work: work, Generation: generation}
	root, params, ok := conf2Source(src, file, work, generation)
	if !ok {
		return c, false
	}
	var nodes int
	var visit func(*canonical.Expression, int) (int, bool)
	visit = func(x *canonical.Expression, d int) (int, bool) {
		nodes++
		if x == nil || d >= conf2MaxDepth || nodes > conf2MaxNodes {
			return 0, false
		}
		r := conf2Record{Kind: x.Kind, Operator: x.Operator, Atom: x.Value, Span: x.Span, Binding: -1}
		switch x.Kind {
		case canonical.ReferenceExpression:
			for i, p := range params {
				if p.Name == x.Value {
					r.Binding = i
					break
				}
			}
			if r.Binding < 0 {
				return 0, false
			}
			r.Bits = conf2Ceiling
		case canonical.IntegerExpression:
			v, e := parseInteger(x.Value)
			if e != nil {
				return 0, false
			}
			r.Bits = v.bitLen()
		case canonical.UnaryExpression:
			if x.Operator != canonical.OpNegate {
				return 0, false
			}
			b, ok := visit(x.Right, d+1)
			if !ok {
				return 0, false
			}
			r.Bits = b
		case canonical.BinaryExpression:
			a, aok := visit(x.Left, d+1)
			b, bok := visit(x.Right, d+1)
			if !aok || !bok {
				return 0, false
			}
			switch x.Operator {
			case canonical.OpAdd, canonical.OpSubtract:
				r.Bits = max(a, b)
				if a != 0 && b != 0 {
					r.Bits++
				}
			case canonical.OpMultiply:
				if a != 0 && b != 0 {
					r.Bits = a + b
				}
			case canonical.OpDivide, canonical.OpRemainder:
				if x.Right.Kind != canonical.IntegerExpression {
					return 0, false
				}
				v, e := parseInteger(x.Right.Value)
				if e != nil || v.sign() == 0 {
					return 0, false
				}
				r.Bits = a
				if x.Operator == canonical.OpRemainder {
					r.Bits = min(a, b)
				}
			default:
				return 0, false
			}
		default:
			return 0, false
		}
		if r.Bits > conf2Ceiling {
			return 0, false
		}
		c.Records = append(c.Records, r)
		return r.Bits, true
	}
	_, ok = visit(root, 0)
	if !ok {
		c.Records = nil
	}
	return c, ok
}

// Independent checker: consume postorder certificate backward (root,right,left),
// match every actual source field, prove local bounds using exact magnitude
// radii, not producer bit rules or runtime arithmetic helpers.
func conf2Verify(src, file, work, generation string, c conf2Certificate) bool {
	if c.Source != sha256.Sum256([]byte(src)) || c.File != file || c.Work != work || c.Generation != generation || len(c.Records) == 0 || len(c.Records) > conf2MaxNodes {
		return false
	}
	root, params, ok := conf2Source(src, file, work, generation)
	if !ok {
		return false
	}
	i := len(c.Records) - 1
	radius := func(bits int) *big.Int {
		return new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), uint(bits)), big.NewInt(1))
	}
	var walk func(*canonical.Expression, int) (*big.Int, bool)
	walk = func(x *canonical.Expression, depth int) (*big.Int, bool) {
		if x == nil || depth >= conf2MaxDepth || i < 0 {
			return nil, false
		}
		r := c.Records[i]
		i--
		if r.Kind != x.Kind || r.Operator != x.Operator || r.Atom != x.Value || r.Span != x.Span || r.Bits < 0 || r.Bits > conf2Ceiling {
			return nil, false
		}
		upper := radius(r.Bits)
		var required *big.Int
		if x.Kind != canonical.ReferenceExpression && r.Binding != -1 {
			return nil, false
		}
		switch x.Kind {
		case canonical.ReferenceExpression:
			if r.Binding < 0 || r.Binding >= len(params) || params[r.Binding].Name != x.Value {
				return nil, false
			}
			required = radius(conf2Ceiling)
		case canonical.IntegerExpression:
			// Source literals are decimal by canonical grammar. Leading zeroes allowed.
			v, ok := new(big.Int).SetString(x.Value, 10)
			if !ok {
				return nil, false
			}
			required = v.Abs(v)
		case canonical.UnaryExpression:
			if x.Operator != canonical.OpNegate {
				return nil, false
			}
			var ok bool
			required, ok = walk(x.Right, depth+1)
			if !ok {
				return nil, false
			}
		case canonical.BinaryExpression:
			b, bok := walk(x.Right, depth+1)
			a, aok := walk(x.Left, depth+1)
			if !aok || !bok {
				return nil, false
			}
			switch x.Operator {
			case canonical.OpAdd, canonical.OpSubtract:
				required = new(big.Int).Add(a, b)
			case canonical.OpMultiply:
				required = new(big.Int).Mul(a, b)
			case canonical.OpDivide, canonical.OpRemainder:
				if x.Right.Kind != canonical.IntegerExpression {
					return nil, false
				}
				div, ok := new(big.Int).SetString(x.Right.Value, 10)
				if !ok || div.Sign() == 0 {
					return nil, false
				}
				div.Abs(div)
				if x.Operator == canonical.OpDivide {
					required = new(big.Int).Quo(a, div)
				} else {
					required = new(big.Int).Sub(div, big.NewInt(1))
					if required.Cmp(a) > 0 {
						required = a
					}
				}
			default:
				return nil, false
			}
		default:
			return nil, false
		}
		if required.Cmp(upper) > 0 {
			return nil, false
		}
		return upper, true
	}
	_, ok = walk(root, 0)
	return ok && i == -1
}
func conf2Manuscript(expr string) string {
	return "LANGUAGE \"SIC 1.0\".\nGRAMMAR CANONICAL.\nSCROLL ConfProof.\nMODE CHANT.\nPROFILE CIVIL.\nWORK Pure WITH SIGIL x AS INTEGER, SIGIL y AS INTEGER MUST YIELD INTEGER:\n BESTOW " + expr + "\nCEASE WORK.\nWORK MAIN:\nCEASE WORK.\n"
}
func conf2Copy(c conf2Certificate) conf2Certificate {
	c.Records = append([]conf2Record(nil), c.Records...)
	return c
}
func TestCONF2Proof(t *testing.T) {
	// Generated source, not generated runtime payloads; certificate before values exist.
	cases := []string{"x", "0", "-x", "x+0", "0-x", "x*0", "x/100", "x%100", "(x%100)+3", "(x%100)*(y%100)", "x+1", "x*2", "x/y", "x%0", "(x+1)*0", "(x%100)/(y%3)"}
	rng := rand.New(rand.NewSource(3187))
	ops := []string{"+", "-", "*", "/", "%"}
	atoms := []string{"x", "y", "0", "1", "2", "100", "(x%100)", "(y%7)", "-x"}
	for k := 0; k < 512; k++ {
		cases = append(cases, fmt.Sprintf("(%s) %s (%s)", atoms[rng.Intn(len(atoms))], ops[rng.Intn(len(ops))], atoms[rng.Intn(len(atoms))]))
	}
	good, bad, mutations, evals, parseRefused := 0, 0, 0, 0, 0
	full := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 65536), big.NewInt(1))
	cases = append(cases, full.String(), "-"+full.String(), "("+full.String()+") + 1", "("+full.String()+") % 100", "x / -2", "x % -2")
	wide := []string{"0", "1", "-1", "9223372036854775807", "9223372036854775808", "-9223372036854775809", full.String(), new(big.Int).Neg(full).String()}
	for idx, expr := range cases {
		src := conf2Manuscript(expr)
		if _, err := canonical.Check(src, "conf2.sic"); err != nil {
			parseRefused++
		}
		c, ok := conf2Produce(src, "conf2.sic", "Pure", "epoch-a")
		if !ok {
			bad++
			continue
		}
		good++
		if !conf2Verify(src, "conf2.sic", "Pure", "epoch-a", c) {
			t.Fatalf("producer/checker disagreement %d %s", idx, expr)
		}
		if conf2Verify(src, "changed.sic", "Pure", "epoch-a", c) || conf2Verify(src, "conf2.sic", "Pure", "epoch-b", c) || conf2Verify(src+"\n", "conf2.sic", "Pure", "epoch-a", c) {
			t.Fatal("stale certificate")
		}
		mutations += 3
		for j := range c.Records {
			for _, mutate := range []func(*conf2Record){
				func(r *conf2Record) { r.Bits = 65537 }, func(r *conf2Record) { r.Atom += "!" },
				func(r *conf2Record) { r.Binding = 99 }, func(r *conf2Record) { r.Operator += "!" },
				func(r *conf2Record) { r.Kind = "UNKNOWN" }, func(r *conf2Record) { r.Span.Start.Column++ },
			} {
				b := conf2Copy(c)
				mutate(&b.Records[j])
				if conf2Verify(src, "conf2.sic", "Pure", "epoch-a", b) {
					t.Fatal("corrupt record accepted")
				}
				mutations++
			}
		}
		b := conf2Copy(c)
		b.Records = append(b.Records, b.Records[0])
		if conf2Verify(src, "conf2.sic", "Pure", "epoch-a", b) {
			t.Fatal("extra record")
		}
		mutations++
		b = conf2Copy(c)
		b.Records = b.Records[:len(b.Records)-1]
		if conf2Verify(src, "conf2.sic", "Pure", "epoch-a", b) {
			t.Fatal("truncated record")
		}
		mutations++
		root, _, _ := conf2Source(src, "conf2.sic", "Pure", "epoch-a")
		for i, a := range wide {
			for _, bb := range []string{wide[i], wide[len(wide)-i-1]} {
				// Independent mathematical oracle evaluates every intermediate; no canonical evaluator.
				av, _ := new(big.Int).SetString(a, 10)
				bv, _ := new(big.Int).SetString(bb, 10)
				var eval func(*canonical.Expression) *big.Int
				eval = func(n *canonical.Expression) *big.Int {
					var v *big.Int
					switch n.Kind {
					case canonical.ReferenceExpression:
						v = new(big.Int).Set(av)
						if n.Value == "y" {
							v.Set(bv)
						}
					case canonical.IntegerExpression:
						v, _ = new(big.Int).SetString(n.Value, 10)
					case canonical.UnaryExpression:
						v = new(big.Int).Neg(eval(n.Right))
					case canonical.BinaryExpression:
						l, r := eval(n.Left), eval(n.Right)
						switch n.Operator {
						case canonical.OpAdd:
							v = l.Add(l, r)
						case canonical.OpSubtract:
							v = l.Sub(l, r)
						case canonical.OpMultiply:
							v = l.Mul(l, r)
						case canonical.OpDivide:
							v = l.Quo(l, r)
						case canonical.OpRemainder:
							v = l.Rem(l, r)
						}
					}
					if v == nil || v.BitLen() > 65536 {
						t.Fatalf("unsafe proof %s", expr)
					}
					return v
				}
				want := eval(root)
				hasRef := false
				for _, r := range c.Records {
					if r.Kind == canonical.ReferenceExpression {
						hasRef = true
					}
				}
				frame := newCanonicalFrame(nil)
				storeSigilBinding(frame.sigils, "x", canonicalEntry(protectedProofInteger(t, a)), true)
				storeSigilBinding(frame.sigils, "y", canonicalEntry(protectedProofInteger(t, bb)), true)
				exec := &canonicalExecutor{}
				actual := exec.evaluateOutcome(root, frame)
				n, ok := actual.value.asInteger()
				if !ok || actual.tainted != hasRef || n.String() != want.String() || n.bitLen() > c.Records[len(c.Records)-1].Bits {
					t.Fatalf("oracle disagreement %s", expr)
				}
				// No payload crosses the certificate boundary; repeating certificate creation is identical.
				again, ok := conf2Produce(src, "conf2.sic", "Pure", "epoch-a")
				if !ok || !reflect.DeepEqual(again, c) {
					t.Fatal("certificate instability")
				}
				evals++
			}
		}
	}
	// Known conservative refusals, including an overflow intermediate followed by zero.
	for _, expr := range cases[10:16] {
		if _, ok := conf2Produce(conf2Manuscript(expr), "conf2.sic", "Pure", "1"); ok {
			t.Fatal("unsafe shape admitted: " + expr)
		}
	}
	for _, expr := range cases[:10] {
		if _, ok := conf2Produce(conf2Manuscript(expr), "conf2.sic", "Pure", "1"); !ok {
			t.Fatal("safe shape refused: " + expr)
		}
	}
	// Explicitly underbound a full-domain reference, then change declared type.
	src := conf2Manuscript("x")
	c, _ := conf2Produce(src, "conf2.sic", "Pure", "a")
	c.Records[0].Bits = 65535
	if conf2Verify(src, "conf2.sic", "Pure", "a", c) {
		t.Fatal("underbound accepted")
	}
	mutations++
	wrong := strings.Replace(src, "SIGIL x AS INTEGER", "SIGIL x AS TEXT", 1)
	if _, ok := conf2Produce(wrong, "conf2.sic", "Pure", "a"); ok {
		t.Fatal("wrong type admitted")
	}
	for _, expr := range []string{"1", "x%100", "(x%100)+3"} {
		z, ok := conf2Produce(conf2Manuscript(expr), "conf2.sic", "Pure", "a")
		if !ok {
			t.Fatal("underbound fixture")
		}
		z.Records[len(z.Records)-1].Bits = 0
		if conf2Verify(conf2Manuscript(expr), "conf2.sic", "Pure", "a", z) {
			t.Fatal("underbound operation accepted")
		}
		mutations++
	}
	impure := strings.Replace(src, " BESTOW x", " SAY: x\n BESTOW x", 1)
	if _, ok := conf2Produce(impure, "conf2.sic", "Pure", "a"); ok {
		t.Fatal("effectful source admitted")
	}
	t.Logf("CONF2_PROOF cases=%d admitted=%d refused=%d canonical_check_refused=%d oracle_and_canonical=%d mutations=%d", len(cases), good, bad, parseRefused, evals, mutations)
}
