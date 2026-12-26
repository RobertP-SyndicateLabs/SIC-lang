package compiler

import (
	"errors"
	"fmt"
	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
	"math"
	"math/big"
	"reflect"
	"strings"
	"sync"
	"testing"
)

type r3bFixture struct{ name, source string }

func r3bFixtures() []r3bFixture {
	bodies := []struct{ name, body string }{
		{"counter", r2Counter}, {"accum", r2cAccum}, {"conditional", r2cConditional}, {"local", r2Local}, {"nested", r2Nested}, {"wide", r2cWide}, {"empty", r2Empty}, {"early", r2Early}, {"unary", "BESTOW -a"}, {"unicode", "// αβ rune 🙂\nSIGIL x AS INTEGER BE 0012\nBESTOW x+a"}, {"large-literal", "SIGIL x AS INTEGER BE 9223372036854775808\nBESTOW x+a"}, {"zero-literal", "BESTOW 0000"}, {"multiply-ceiling", "SIGIL x AS INTEGER BE a * b\nBESTOW x-x"},
	}
	for i, op := range []string{"==", "!=", "<", "<=", ">", ">="} {
		bodies = append(bodies, struct{ name, body string }{fmt.Sprintf("compare-%d", i), "DISCERN a " + op + " b:\nSIGIL x AS INTEGER BE -a * b\nBESTOW x\nOTHERWISE:\nSIGIL x AS INTEGER BE a-b\nBESTOW x+1\nCEASE DISCERN"})
	}
	for i := 1; i <= 24; i++ {
		body := fmt.Sprintf("SIGIL x AS INTEGER BE a + %d\nSIGIL y AS INTEGER BE b\n", i)
		for j := 0; j < 1+i%4; j++ {
			body += fmt.Sprintf("DISCERN x < y:\nSIGIL inner AS INTEGER BE x + %d\ninner BECOMES inner * 2\nx BECOMES inner - y\nOTHERWISE:\ny BECOMES y + x\nCEASE DISCERN\n", j+1)
		}
		bodies = append(bodies, struct{ name, body string }{fmt.Sprintf("mutation-%d", i), body + "BESTOW x + y"})
	}
	for i := 1; i <= 16; i++ {
		body := fmt.Sprintf("SIGIL i AS INTEGER BE 0\nSIGIL sum AS INTEGER BE a\nREPEAT WHILE i < b:\nSIGIL j AS INTEGER BE 0\nREPEAT WHILE j < %d:\nSIGIL local AS INTEGER BE i + j + %d\nsum BECOMES sum + local\nj BECOMES j + 1\nCEASE REPEAT\ni BECOMES i + 1\nCEASE REPEAT\nBESTOW sum", 1+i%3, i)
		bodies = append(bodies, struct{ name, body string }{fmt.Sprintf("loop-%d", i), body})
	}
	var out []r3bFixture
	for _, b := range bodies {
		out = append(out, r3bFixture{b.name, r1Source(b.body)})
	}
	out = append(out, r3bFixture{"caller", r1CaptureSource})
	return out
}
func r3bMustEncode(t *testing.T, src string) (*canonical.Manuscript, r1Plan, r3bStream) {
	t.Helper()
	m, p, e := r1Lower(src, "runic-qualification.sic", "Compute")
	if e != nil {
		t.Fatal(e)
	}
	q, e := r3bEncode(p)
	if e != nil {
		t.Fatal(e)
	}
	return m, p, q
}
func r3bClone(q r3bStream) r3bStream {
	out, e := r3bSnapshot(q)
	if e != nil {
		panic(e)
	}
	return out
}
func r3bError(e error) string {
	if e == nil {
		return ""
	}
	return e.Error()
}
func TestR3BQualification(t *testing.T) {
	malformed, semantic, matched, independent, structureReject, structureAccept := 0, 0, 0, 0, 0, 0
	seen := map[uint16]bool{}
	for _, c := range r3bFixtures() {
		m, p, q := r3bMustEncode(t, c.source)
		v, e := r3bAdmit(c.source, "runic-qualification.sic", "Compute", q)
		if e != nil || !r3bSame(q, p) || !r3bSame(v.stream, p) {
			t.Fatalf("%s valid stream %v", c.name, e)
		}
		if !reflect.DeepEqual(v.stream, q) {
			t.Fatal("private payload drift")
		}
		matched++
		reject := func(label string, change func(*r3bStream)) {
			t.Helper()
			x := r3bClone(q)
			change(&x)
			if reflect.DeepEqual(q, x) {
				t.Fatalf("%s unchanged %s", c.name, label)
			}
			actual, de := r3bDecode(x)
			v, ae := r3bAdmit(c.source, "runic-qualification.sic", "Compute", x)
			if ae == nil || v != nil {
				t.Fatalf("%s accepted %s", c.name, label)
			}
			var fe r3bFormatError
			if de != nil {
				if !errors.As(de, &fe) || !errors.As(ae, &fe) {
					t.Fatalf("wrong format classification %s %v %v", label, de, ae)
				}
				malformed++
				return
			}
			if reflect.DeepEqual(p, actual) {
				t.Fatalf("format corruption erased %s", label)
			}
			// Compare admission independently with unchanged generic verification,
			// including exact first rejection diagnostic. Both independent audits
			// operate on the decoded altered records, even when regeneration rejects.
			_, _, re := r1VerifyOwned(c.source, "runic-qualification.sic", "Compute", actual)
			if re == nil || r3bError(re) != r3bError(ae) {
				t.Fatalf("regeneration diagnostic drift %s %v %v", label, re, ae)
			}
			if r1Fidelity(c.source, "Compute", m, actual) == nil {
				t.Fatalf("independent matcher accepted %s", label)
			}
			independent++
			if r1Structural(c.source, m, actual) != nil {
				structureReject++
			} else {
				structureAccept++
			}
			semantic++
		}
		reject("version", func(x *r3bStream) { x.Version++ })
		reject("source digest", func(x *r3bStream) { x.Source[0] ^= 1 })
		reject("work name", func(x *r3bStream) { x.Work = "OTHER" })
		reject("extra span", func(x *r3bStream) { x.Spans = append(x.Spans, canonical.Span{}) })
		reject("missing constant", func(x *r3bStream) { x.Constants = x.Constants[:len(x.Constants)-1] })
		reject("extra constant", func(x *r3bStream) { x.Constants = append(x.Constants, sicInteger{}) })
		reject("missing operation", func(x *r3bStream) { x.Code = x.Code[:len(x.Code)-1] })
		reject("header slot count", func(x *r3bStream) { x.Slots = r3bMaxSlots + 1 })
		for i, r := range q.Code {
			seen[r.Kind] = true
			reject("unknown opcode", func(x *r3bStream) { x.Code[i].Kind = math.MaxUint16 })
			reject("reserved", func(x *r3bStream) { x.Code[i].Reserved = 1 })
			reject("invalid span index", func(x *r3bStream) { x.Code[i].Span = math.MaxUint32 })
			reject("changed location", func(x *r3bStream) { x.Spans[i].Start.Column++ })
			reject("original-width index", func(x *r3bStream) { x.Code[i].A = math.MaxUint32 })
			if r.Kind != 4 {
				reject("unused constant", func(x *r3bStream) { x.Constants[i] = integerFromInt64(1) })
			}
			switch r.Kind {
			case 4:
				reject("changed exact literal", func(x *r3bStream) { x.Constants[i] = integerFromInt64(-37) })
				reject("noncanonical wide small", func(x *r3bStream) { x.Constants[i] = sicInteger{large: big.NewInt(0)} })
				reject("over-limit literal", func(x *r3bStream) { x.Constants[i] = sicInteger{large: new(big.Int).Lsh(big.NewInt(1), 65536)} })
				if q.Constants[i].large != nil {
					reject("nonzero inactive small", func(x *r3bStream) { x.Constants[i].small = 1 })
				}
			case 5, 6, 7, 8:
				if q.Slots > 1 {
					reject("wrong slot", func(x *r3bStream) { x.Code[i].A = (r.A + 1) % q.Slots })
				}
			case 9:
				if r.B+1 < uint32(i) {
					reject("redirect back", func(x *r3bStream) { x.Code[i].B++ })
				}
				reject("skip guard", func(x *r3bStream) { x.Code[r.B].Kind = 2 })
			case 10:
				if r.B > r.A {
					reject("range truncated", func(x *r3bStream) { x.Code[i].B-- })
				}
			case 11, 12:
				if r.B < uint32(len(q.Code)) {
					reject("forward redirect", func(x *r3bStream) { x.Code[i].B++ })
				} else if r.B > uint32(i+1) {
					reject("forward redirect", func(x *r3bStream) { x.Code[i].B-- })
				}
			case 1, 2, 3, 13:
				change := uint16(1)
				if r.Kind == 1 {
					change = 2
				}
				reject("changed obligation", func(x *r3bStream) { x.Code[i].Kind = change })
			case 14, 15, 16, 17, 18, 19, 20, 21, 22, 23:
				change := uint16(15)
				if r.Kind == 15 {
					change = 16
				}
				reject("same-domain operation substitution", func(x *r3bStream) { x.Code[i].Kind = change })
			}
		}
		// Same computational structure, different byte and line provenance.
		if _, e := r3bAdmit("// Unicode α\n"+c.source, "runic-qualification.sic", "Compute", q); e == nil {
			t.Fatal("stale source accepted")
		}
	}
	if len(seen) != 23 {
		t.Fatalf("opcode coverage %v", seen)
	}
	t.Logf("QUALIFICATION valid=%d all_kinds=%d format_rejections=%d semantic_rejections=%d independent_fidelity_rejections=%d structural_reject=%d structural_accept=%d stale_source=%d", matched, len(seen), malformed, semantic, independent, structureReject, structureAccept, matched)
}
func TestR3BBounds(t *testing.T) {
	// Real, checked sources for every slot boundary; zero slots uses no parameters.
	for _, slots := range []int{0, 1, 63, 64, 65, 255, 256, 511, 512, 513} {
		head := canonicalTestHeader + "WORK Compute MUST YIELD INTEGER:\n"
		var body strings.Builder
		for i := 0; i < slots; i++ {
			fmt.Fprintf(&body, "SIGIL v%d AS INTEGER BE %d\n", i, i)
		}
		src := head + body.String() + "BESTOW 1\n" + r1Main
		m, p, e := r1Lower(src, "runic-qualification.sic", "Compute")
		if e != nil {
			t.Fatalf("slot %d source: %v", slots, e)
		}
		if p.Slots != slots {
			t.Fatal("slot fixture")
		}
		ref := r1Structural(src, m, p)
		q, e := r3bEncode(p)
		if slots == 513 {
			if ref == nil || e == nil {
				t.Fatal("slot bound accepted")
			}
			continue
		}
		if e != nil || ref != nil {
			t.Fatalf("slot bound valid %d: %v %v", slots, e, ref)
		}
		got, e := r3bAdmit(src, "runic-qualification.sic", "Compute", q)
		if e != nil || !r3bSame(got.stream, p) {
			t.Fatal(slots, e)
		}
	}
	// Construct genuine manuscripts at 4095/4096/4097 operations. Probe
	// base length with either a loop or no loop, add known mutation lengths.
	for _, want := range []int{4095, 4096, 4097} {
		var src string
		for _, prefix := range []string{"", "REPEAT WHILE a < b:\na BECOMES a\nCEASE REPEAT\n", "DISCERN a < b:\na BECOMES a\nCEASE DISCERN\n"} {
			_, p, e := r1Lower(r1Source(prefix+"BESTOW a"), "runic-qualification.sic", "Compute")
			if e != nil {
				t.Fatal(e)
			}
			_, p6, e := r1Lower(r1Source(prefix+"a BECOMES a\nBESTOW a"), "runic-qualification.sic", "Compute")
			if e != nil {
				t.Fatal(e)
			}
			_, p10, e := r1Lower(r1Source(prefix+"a BECOMES a+1\nBESTOW a"), "runic-qualification.sic", "Compute")
			if e != nil {
				t.Fatal(e)
			}
			x, y := len(p6.Code)-len(p.Code), len(p10.Code)-len(p.Code)
			for j := 0; j < 10; j++ {
				rem := want - len(p.Code) - j*y
				if rem >= 0 && rem%x == 0 {
					src = r1Source(prefix + strings.Repeat("a BECOMES a\n", rem/x) + strings.Repeat("a BECOMES a+1\n", j) + "BESTOW a")
					break
				}
			}
			if src != "" {
				break
			}
		}
		if src == "" {
			t.Fatal("unable to generate PC bound", want)
		}
		m, p, e := r1Lower(src, "runic-qualification.sic", "Compute")
		if e != nil || len(p.Code) != want {
			t.Fatal(want, e, len(p.Code))
		}
		ref := r1Structural(src, m, p)
		q, e := r3bEncode(p)
		if want > 4096 {
			if ref == nil || e == nil {
				t.Fatal("PC bound accepted")
			}
			continue
		}
		if ref != nil || e != nil {
			t.Fatal("PC valid", want, ref, e)
		}
		if got, e := r3bAdmit(src, "runic-qualification.sic", "Compute", q); e != nil || !r3bSame(got.stream, p) {
			t.Fatal(want, e)
		}
	}
	// Original-width negative and huge unused/significant fields must never narrow.
	_, p, _ := r3bMustEncode(t, r1Source(r2Nested))
	for _, field := range []int{-1, math.MaxInt, 65536} {
		for _, target := range []bool{false, true} {
			x := p
			x.Code = append([]r1Node(nil), p.Code...)
			if target {
				x.Code[0].Target = field
			} else {
				x.Code[0].Slot = field
			}
			if _, e := r3bEncode(x); e == nil {
				t.Fatal("narrowing admitted", field, target)
			}
		}
	}
	// Maximum magnitude exact literal, and negative result represented by NEG + literal.
	limit := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 65536), big.NewInt(1)).String()
	for _, str := range []string{limit, "-" + limit, "9223372036854775808", "-9223372036854775808", "0"} {
		_, p, q := r3bMustEncode(t, r1Source("BESTOW "+str))
		if got, e := r3bAdmit(r1Source("BESTOW "+str), "runic-qualification.sic", "Compute", q); e != nil || !r3bSame(got.stream, p) {
			t.Fatal("exact width", e)
		}
	}
	t.Log("BOUNDS 10 slot shapes, 3 PC edges, 6 original-width operands, 5 exact literal shapes")
}
func TestR3BOwnership(t *testing.T) {
	src := r1Source("SIGIL x AS INTEGER BE 9223372036854775808\nBESTOW x + a")
	_, p, q := r3bMustEncode(t, src)
	private, e := r3bAdmit(src, "runic-qualification.sic", "Compute", q)
	if e != nil {
		t.Fatal(e)
	}
	// Mutate every field and mutable payload of submitted input after admission.
	q.Code[0].Kind = 0
	q.Spans[0].Start.Column++
	q.Source[0] ^= 1
	for _, c := range q.Constants {
		if c.large != nil {
			c.large.SetInt64(0)
		}
	}
	if !r3bSame(private.stream, p) {
		t.Fatal("private stream aliases submitted storage")
	}
	// Independently admitted objects do not share mutable backing.
	_, _, q2 := r3bMustEncode(t, src)
	second, e := r3bAdmit(src, "runic-qualification.sic", "Compute", q2)
	if e != nil {
		t.Fatal(e)
	}
	for i, c := range second.stream.Constants {
		if c.large != nil && private.stream.Constants[i].large == c.large {
			t.Fatal("private constant alias")
		}
	}
	if &private.stream.Code[0] == &second.stream.Code[0] || &private.stream.Spans[0] == &second.stream.Spans[0] {
		t.Fatal("private array alias")
	}
	// Concurrent read-only inspection of sealed stream and concurrent admissions
	// from immutable input; arbitrary concurrent mutation of input is a Go race.
	var wg sync.WaitGroup
	for k := 0; k < 64; k++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 4; i++ {
				if !r3bSame(private.stream, p) {
					t.Error("private decode mismatch")
				}
				v, e := r3bAdmit(src, "runic-qualification.sic", "Compute", q2)
				if e != nil || !r3bSame(v.stream, p) {
					t.Error("concurrent admission mismatch", e)
				}
			}
		}()
	}
	wg.Wait()
	t.Log("OWNERSHIP submitted mutation isolated; 256 concurrent private decodes and admissions")
}

const r1Header = canonicalTestHeader + "WORK Compute WITH SIGIL a AS INTEGER, SIGIL b AS INTEGER MUST YIELD INTEGER:\n"

const r1Main = "CEASE WORK.\nWORK MAIN:\nCEASE WORK.\n"

func r1Source(body string) string { return r1Header + body + "\n" + r1Main }

const r1CaptureSource = r1Header + "BESTOW a + b\nCEASE WORK.\nWORK MAIN:\nSIGIL left BE 3\nSIGIL right BE 5\nSUMMON WORK Compute WITH SIGIL left, SIGIL right TO YIELD SIGIL result\nSAY: result\nCEASE WORK.\n"

const r2Counter = "SIGIL i AS INTEGER BE 0\nREPEAT WHILE i < b:\ni BECOMES i + 1\nCEASE REPEAT\nBESTOW i"

const r2Local = "SIGIL i AS INTEGER BE 0\nSIGIL sum AS INTEGER BE a\nREPEAT WHILE i < b:\nSIGIL local AS INTEGER BE i + a\nlocal BECOMES local + 1\nsum BECOMES sum + local\ni BECOMES i + 1\nCEASE REPEAT\nBESTOW sum"

const r2Nested = "SIGIL i AS INTEGER BE 0\nSIGIL sum AS INTEGER BE a\nREPEAT WHILE i < b:\nSIGIL j AS INTEGER BE 0\nREPEAT WHILE j < 3:\nDISCERN j < 2:\nSIGIL local AS INTEGER BE i + j\nsum BECOMES sum + local\nOTHERWISE:\nSIGIL local AS INTEGER BE i * j\nsum BECOMES sum - local\nCEASE DISCERN\nj BECOMES j + 1\nCEASE REPEAT\ni BECOMES i + 1\nCEASE REPEAT\nBESTOW sum"

const r2Early = "SIGIL i AS INTEGER BE 0\nREPEAT WHILE i < b:\nDISCERN i == a:\nBESTOW i\nCEASE DISCERN\ni BECOMES i + 1\nCEASE REPEAT\nBESTOW -1"

const r2Empty = "REPEAT WHILE a < b:\nCEASE REPEAT\nBESTOW a"

const r2cAccum = "SIGIL i AS INTEGER BE 0\nSIGIL sum AS INTEGER BE a\nREPEAT WHILE i < b:\nsum BECOMES sum + i\ni BECOMES i + 1\nCEASE REPEAT\nBESTOW sum"

const r2cConditional = "SIGIL i AS INTEGER BE 0\nSIGIL sum AS INTEGER BE 0\nREPEAT WHILE i < b:\nDISCERN i < a:\nsum BECOMES sum + i\nOTHERWISE:\nsum BECOMES sum - i\nCEASE DISCERN\ni BECOMES i + 1\nCEASE REPEAT\nBESTOW sum"

const r2cWide = "SIGIL i AS INTEGER BE 0\nSIGIL x AS INTEGER BE a\nREPEAT WHILE i < b:\nx BECOMES x + i + 1\ni BECOMES i + 1\nCEASE REPEAT\nBESTOW x"

func r3bSame(q r3bStream, p r1Plan) bool {
	actual, e := r3bDecode(q)
	return e == nil && reflect.DeepEqual(actual, p)
}
