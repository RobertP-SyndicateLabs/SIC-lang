package compiler

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
	"strings"
	"testing"
	"time"
)

func grammar9Pairs() [][2]string {
	pairs := [][2]string{
		{`(INSCRIBE ((DRAW FROM ((MANIFEST ("01") AS HEX TO YIELD BYTES)) FIRST (1/0) OCTETS)) AS HEX)`, `INSCRIBE (DRAW FROM (MANIFEST "01" AS HEX TO YIELD BYTES) FIRST (1/0) OCTETS) AS HEX`},
		{`(INSCRIBE ((DRAW FROM ((MANIFEST ("z") AS HEX TO YIELD BYTES)) FIRST (1/0) OCTETS)) AS HEX)`, `INSCRIBE (DRAW FROM (MANIFEST "z" AS HEX TO YIELD BYTES) FIRST (1/0) OCTETS) AS HEX`},
		{`(INSCRIBE ((SHED FROM ((MANIFEST ("z") AS HEX TO YIELD BYTES)) FIRST (1/0) OCTETS)) AS HEX)`, `INSCRIBE (SHED FROM (MANIFEST "z" AS HEX TO YIELD BYTES) FIRST (1/0) OCTETS) AS HEX`},
		{`(INSCRIBE ((SHED FROM ((MANIFEST ("01") AS HEX TO YIELD BYTES)) FIRST (1/0) OCTETS)) AS HEX)`, `INSCRIBE (SHED FROM (MANIFEST "01" AS HEX TO YIELD BYTES) FIRST (1/0) OCTETS) AS HEX`},
		{`(INSCRIBE ((MANIFEST ("0102") AS HEX TO YIELD BYTES)) AS HEX)`, `INSCRIBE (MANIFEST "0102" AS HEX TO YIELD BYTES) AS HEX`},
		{`TEXT((COUNT OCTETS IN ((MANIFEST ("0102") AS HEX TO YIELD BYTES))))`, `TEXT(COUNT OCTETS IN (MANIFEST "0102" AS HEX TO YIELD BYTES))`},
		{`(INSCRIBE ((DRAW FROM ((MANIFEST ("0102") AS HEX TO YIELD BYTES)) FIRST (1) OCTETS)) AS HEX)`, `INSCRIBE (DRAW FROM (MANIFEST "0102" AS HEX TO YIELD BYTES) FIRST 1 OCTETS) AS HEX`},
		{`(INSCRIBE ((SHED FROM ((MANIFEST ("0102") AS HEX TO YIELD BYTES)) FIRST (1) OCTETS)) AS HEX)`, `INSCRIBE (SHED FROM (MANIFEST "0102" AS HEX TO YIELD BYTES) FIRST 1 OCTETS) AS HEX`},
		{`(INSCRIBE ((CONJOIN ((MANIFEST ("01") AS HEX TO YIELD BYTES)) WITH ((MANIFEST ("02") AS HEX TO YIELD BYTES)))) AS HEX)`, `INSCRIBE (CONJOIN (MANIFEST "01" AS HEX TO YIELD BYTES) WITH (MANIFEST "02" AS HEX TO YIELD BYTES)) AS HEX`},
		{`(MATCH OCTETS ((MANIFEST ("01") AS HEX TO YIELD BYTES)) WITH ((MANIFEST ("02") AS HEX TO YIELD BYTES)))`, `MATCH OCTETS (MANIFEST "01" AS HEX TO YIELD BYTES) WITH (MANIFEST "02" AS HEX TO YIELD BYTES)`},
		{`INSCRIBE (MERGE (ENSHRINE ("a") WITH (1)) WITH (ENSHRINE ("b") WITH (2))) AS JSON`, `INSCRIBE (MERGE (ENSHRINE "a" WITH 1) WITH (ENSHRINE "b" WITH 2)) AS JSON`},
		{`INSCRIBE (ENSHRINE ("key") WITH (7)) AS JSON`, `INSCRIBE (ENSHRINE "key" WITH 7) AS JSON`},
		{`INSCRIBE (AUGMENT ((SUNDER ("a|b") AT ("|"))) WITH ("c")) AS JSON`, `INSCRIBE (AUGMENT (SUNDER "a|b" AT "|") WITH "c") AS JSON`},
		{`INSCRIBE (SUNDER ("a||b") AT ("|")) AS JSON`, `INSCRIBE (SUNDER "a||b" AT "|") AS JSON`},
		{`TEXT((MANIFEST ("-12.50") AS DECIMAL TO YIELD FRACTION))`, `TEXT(MANIFEST "-12.50" AS DECIMAL TO YIELD FRACTION)`},
		{`TEXT((MANIFEST ("bad") AS DECIMAL TO YIELD FRACTION))`, `TEXT(MANIFEST "bad" AS DECIMAL TO YIELD FRACTION)`},
		{`(INSCRIBE ((INSCRIBE (INTEGER((MANIFEST ("258.00") AS DECIMAL TO YIELD FRACTION))) AS UNSIGNED 16 BIT BIG ENDIAN)) AS HEX)`, `(INSCRIBE (INSCRIBE (INTEGER(MANIFEST "258.00" AS DECIMAL TO YIELD FRACTION)) AS UNSIGNED 16 BIT BIG ENDIAN) AS HEX)`},
		{`(INSCRIBE ((INSCRIBE (256) AS UNSIGNED 8 BIT)) AS HEX)`, `(INSCRIBE (INSCRIBE 256 AS UNSIGNED 8 BIT) AS HEX)`},
		{`TEXT((MANIFEST ((DRAW FROM ((SHED FROM ((MANIFEST ("4d31002afeffffff") AS HEX TO YIELD BYTES)) FIRST (4) OCTETS)) FIRST (4) OCTETS)) AS SIGNED 32 BIT LITTLE ENDIAN TO YIELD INTEGER))`, `TEXT(MANIFEST ((DRAW FROM ((SHED FROM ((MANIFEST ("4d31002afeffffff") AS HEX TO YIELD BYTES)) FIRST (4) OCTETS)) FIRST (4) OCTETS)) AS SIGNED 32 BIT LITTLE ENDIAN TO YIELD INTEGER)`},
		{`(INSCRIBE ((INSCRIBE (1 + 257) AS UNSIGNED 16 BIT BIG ENDIAN)) AS HEX)`, `(INSCRIBE (INSCRIBE (1 + 257) AS UNSIGNED 16 BIT BIG ENDIAN) AS HEX)`},
		{`TEXT(FRACTION (MANIFEST ((MANIFEST ("08") AS HEX TO YIELD BYTES)) AS UNSIGNED 8 BIT TO YIELD INTEGER) OVER 2)`, `TEXT(FRACTION (MANIFEST ((MANIFEST ("08") AS HEX TO YIELD BYTES)) AS UNSIGNED 8 BIT TO YIELD INTEGER) OVER 2)`},
	}
	for _, sig := range []string{"I", "U"} {
		sign := "SIGNED"
		if sig == "U" {
			sign = "UNSIGNED"
		}
		for _, w := range []string{"8", "16", "32", "64"} {
			for _, en := range []string{"BE", "LE"} {
				suffix, phrase := en, " BIG ENDIAN"
				if en == "LE" {
					phrase = " LITTLE ENDIAN"
				}
				if w == "8" {
					if en == "LE" {
						continue
					}
					suffix, phrase = "", ""
				}
				_ = suffix
				packed := fmt.Sprintf("INSCRIBE 7 AS %s %s BIT%s", sign, w, phrase)
				literary := fmt.Sprintf("INSCRIBE 7 AS %s %s BIT%s", sign, w, phrase)
				pairs = append(pairs, [2]string{"(INSCRIBE (" + packed + ") AS HEX)", "(INSCRIBE (" + literary + ") AS HEX)"}, [2]string{fmt.Sprintf("TEXT(MANIFEST (%s) AS %s %s BIT%s TO YIELD INTEGER)", packed, sign, w, phrase), fmt.Sprintf("TEXT(MANIFEST (%s) AS %s %s BIT%s TO YIELD INTEGER)", literary, sign, w, phrase)})
			}
		}
	}
	return pairs
}
func TestGrammar9Parity(t *testing.T) {
	n := 0
	h := sha256.New()
	for _, pair := range grammar9Pairs() {
		xs := make([]*canonical.Expression, 2)
		for i, expr := range pair {
			m, e := canonical.Check(canonicalFixture("SAY: "+expr), "grammar9.sic")
			if e != nil {
				t.Fatalf("%s: %v", expr, e)
			}
			xs[i] = m.Works[0].Body[0].Expression
		}
		type result struct {
			v, code      string
			steps, polls int
		}
		run := func(x *canonical.Expression, cap, at int) result {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			poll := &app3PollingContext{Context: ctx, cancel: cancel, at: at}
			e := &canonicalExecutor{boundedSteps: true, stepAllowance: cap, lifetime: newExecutionLifetime(poll)}
			o, f := q36Run(e, x, newCanonicalFrame(nil))
			r := result{steps: e.steps, polls: poll.calls}
			if f != nil {
				r.code = f.Code
			} else {
				v, ve := o.value.render()
				if ve != nil {
					t.Fatal(ve)
				}
				r.v = v
			}
			return r
		}
		base := run(xs[0], 1000, 0)
		fmt.Fprintf(h, "%+v\n", base)
		if got := run(xs[1], 1000, 0); got != base {
			t.Fatalf("%q: %+v %+v", pair, base, got)
		}
		for cap := 0; cap <= base.steps; cap++ {
			if a, b := run(xs[0], cap, 0), run(xs[1], cap, 0); a != b {
				t.Fatalf("budget %d %q: %+v %+v", cap, pair, a, b)
			}
			fmt.Fprintf(h, "%+v\n", run(xs[0], cap, 0))
			n++
		}
		for at := 1; at <= base.polls; at++ {
			if a, b := run(xs[0], 1000, at), run(xs[1], 1000, at); a != b {
				t.Fatalf("poll %d %q: %+v %+v", at, pair, a, b)
			}
			fmt.Fprintf(h, "%+v\n", run(xs[0], 1000, at))
			n++
		}
	}
	if got := fmt.Sprintf("%x", h.Sum(nil)); got != "0658b8e9647f86b68a9dadb0e3b2c503d3d3c0a914b8f89f86bde57875135757" {
		t.Fatal("compact reference digest mismatch", got)
	}
	t.Logf("GRAMMAR9_PARITY pairs=%d prefixes=%d", len(grammar9Pairs()), n)
}
func TestGrammar9Names(t *testing.T) {
	names := []string{"enshrine", "augment", "sunder", "conjoin", "draw", "shed", "first", "octets", "match", "count", "in", "hex", "pack", "unpack", "signed", "unsigned", "bit", "big", "little", "endian", "decimal", "manifest", "interpret"}
	n := 0
	for _, name := range names {
		for _, s := range []string{name, strings.ToUpper(name), strings.ToUpper(name[:1]) + name[1:]} {
			for _, gap := range []string{"\n", "\n\n", "\n \n"} {
				src := canonicalTestHeader + "WORK P:\n SAY: 7\nCEASE WORK.\nWORK MAIN:\n SIGIL " + s + " BE 7\n SUMMON WORK P" + gap + " " + s + " BECOMES 8\n SAY: TEXT(FRACTION (" + s + ") OVER 2)\n SAY: " + s + "\nCEASE WORK.\n"
				var out bytes.Buffer
				if e := ExecuteCanonical(src, "legacy.sic", &out); e != nil || out.String() != "7\n4/1\n8\n" {
					t.Fatalf("%s: %q %v", s, out.String(), e)
				}
				n++
			}
		}
	}
	t.Logf("GRAMMAR9_NAMES %d", n)
}
func TestGrammar9Malformed(t *testing.T) {
	for _, s := range []string{`ENSHRINE "key" WITH`, `AUGMENT ((SUNDER ("a") AT ("|"))) WITH`, `SUNDER "a" FROM "|"`, `INSCRIBE 1 AS SIGNED 7 BIT`, `INSCRIBE 1 AS SIGNED 16 BIT`, `INSCRIBE 1 AS SIGNED 8 BIT BIG ENDIAN`, `INSCRIBE 1 AS 8 BIT`, `INSCRIBE (1 + 2) AS UNSIGNED 16 BIT BIG`, `MANIFEST "1" AS DECIMAL TO YIELD INTEGER`, `MANIFEST ((MANIFEST ("01") AS HEX TO YIELD BYTES)) AS UNSIGNED 8`} {
		if _, e := canonical.Check(canonicalFixture("SIGIL result BE "+s), "bad.sic"); e == nil {
			t.Fatal("accepted", s)
		}
	}
	t.Log("GRAMMAR9_MALFORMED 10 refused")
}
func TestGrammar9Protected(t *testing.T) {
	pairs := [][2]string{
		{`TEXT((MANIFEST (secret) AS DECIMAL TO YIELD FRACTION))`, `TEXT(MANIFEST secret AS DECIMAL TO YIELD FRACTION)`},
		{`(ENSHRINE (secret) WITH (1/0))`, `ENSHRINE secret WITH (1/0)`},
		{`(ENSHRINE ("k") WITH (secret))`, `ENSHRINE "k" WITH secret`},
		{`(AUGMENT ((SUNDER ("a") AT ("|"))) WITH (secret))`, `AUGMENT (SUNDER "a" AT "|") WITH secret`},
		{`(SUNDER (secret) AT ("|"))`, `SUNDER secret AT "|"`},
		{`(SUNDER ("a") AT (secret))`, `SUNDER "a" AT secret`},
		{`(INSCRIBE (INTEGER((MANIFEST (secret) AS DECIMAL TO YIELD FRACTION))) AS UNSIGNED 8 BIT)`, `INSCRIBE (INTEGER(MANIFEST secret AS DECIMAL TO YIELD FRACTION)) AS UNSIGNED 8 BIT`},
		{`(MANIFEST ((MANIFEST (secret) AS HEX TO YIELD BYTES)) AS UNSIGNED 8 BIT TO YIELD INTEGER)`, `MANIFEST ((MANIFEST (secret) AS HEX TO YIELD BYTES)) AS UNSIGNED 8 BIT TO YIELD INTEGER`},
	}
	n := 0
	for _, p := range pairs {
		for _, v := range []string{"12", "bad"} {
			for _, x := range p {
				src := canonicalFixture(fmt.Sprintf("INVISIBLE SIGIL secret BE %q\nSIGIL result BE %s\nSAY: 1", v, x))
				var out bytes.Buffer
				e := ExecuteCanonical(src, "protected.sic", &out)
				rt, ok := e.(*CanonicalRuntimeError)
				if !ok || rt.Code != "C1-R021" || out.Len() != 0 {
					t.Fatalf("%s: %v %q", x, e, out.String())
				}
				n++
			}
		}
	}
	t.Logf("GRAMMAR9_PROTECTED %d refusals", n)
}

func TestGrammar9SacredBoundaries(t *testing.T) {
	for _, e := range []string{
		`MANIFEST "12.5" AS HEX TO YIELD FRACTION`,
		`INTERPRET "12.5" AS DECIMAL TO YIELD FRACTION`,
		`INTERPRET "01" AS HEX TO YIELD BYTES`,
		`INTERPRET ((MANIFEST ("01") AS HEX TO YIELD BYTES)) AS UNSIGNED 8 BIT TO YIELD INTEGER`,
		`INSCRIBE 1 AS UNSIGNED 8 BIT LITTLE ENDIAN`,
		`INSCRIBE 1 AS SIGNED 32 BIT`,
		`MANIFEST ((MANIFEST ("01") AS HEX TO YIELD BYTES)) AS UNSIGNED 8 BIT`,
		`MATCH OCTETS ((MANIFEST ("01") AS HEX TO YIELD BYTES)) WITH`,
		`DRAW FIRST 1 OCTETS`,
		`DRAW FIRST 1 OCTETS FROM ((MANIFEST ("01") AS HEX TO YIELD BYTES))`,
		`SHED FIRST 1 OCTETS FROM ((MANIFEST ("01") AS HEX TO YIELD BYTES))`,
		`DRAW FROM ((MANIFEST ("01") AS HEX TO YIELD BYTES)) FIRST 1`,
		`SHED FIRST 1 OCTETS FROM`,
		`COUNT OCTETS IN`,
		`CONJOIN ((MANIFEST ("01") AS HEX TO YIELD BYTES)) WITH`,
		`PACK 1 AS SIGNED 8 BIT`,
		`UNPACK ((MANIFEST ("01") AS HEX TO YIELD BYTES)) AS UNSIGNED 8 BIT`,
		`FIELD "x" WITH 1`,
		`EXTEND ((SUNDER ("a") AT ("|"))) WITH "x"`,
		`SPLIT "a" AT "|"`,
	} {
		if _, err := canonical.Check(canonicalFixture("SIGIL result BE "+e), "bad.sic"); err == nil {
			t.Fatal("accepted", e)
		}
	}
	for _, e := range []string{`INSCRIBE (MANIFEST "1" AS JSON TO YIELD INTEGER) AS JSON`, `INSCRIBE (INTERPRET "1" AS JSON TO YIELD INTEGER) AS JSON`} {
		var out bytes.Buffer
		if err := ExecuteCanonical(canonicalFixture("SAY: "+e), "json.sic", &out); err != nil || out.String() != "1\n" {
			t.Fatalf("%s: %v %q", e, err, out.String())
		}
	}
	t.Log("SACRED_BOUNDARIES 20 malformed/alias refusals, 2 inherited JSON forms")
}
func TestGrammar9SacredProvenance(t *testing.T) {
	for _, s := range []string{"00", "zz"} {
		for _, e := range []string{
			`COUNT OCTETS IN (MANIFEST secret AS HEX TO YIELD BYTES)`,
			`INSCRIBE (CONJOIN (MANIFEST "z" AS HEX TO YIELD BYTES) WITH (MANIFEST secret AS HEX TO YIELD BYTES)) AS HEX`,
			`INSCRIBE (DRAW FROM (MANIFEST secret AS HEX TO YIELD BYTES) FIRST 1 OCTETS) AS HEX`,
			`MATCH OCTETS (MANIFEST "z" AS HEX TO YIELD BYTES) WITH (MANIFEST secret AS HEX TO YIELD BYTES)`,
		} {
			var out bytes.Buffer
			err := ExecuteCanonical(canonicalFixture(fmt.Sprintf("INVISIBLE SIGIL secret BE %q\nSAY: %s", s, e)), "protected.sic", &out)
			rt, ok := err.(*CanonicalRuntimeError)
			if !ok || rt.Code != "C1-R021" || out.Len() != 0 {
				t.Fatalf("%s: %v %q", e, err, out.String())
			}
		}
	}
	fs := &observationCountingFS{FS: observationFixture()}
	auth := testObservationAuthorization(fs)
	auth.maximumAge = 100 * time.Millisecond
	ctx := withObservationScope(context.Background(), auth)
	source := canonicalFixture("SIGIL reading BE OBSERVE \"memory.available\"\nSIGIL wire BE INSCRIBE reading AS UNSIGNED 64 BIT BIG ENDIAN\nAWAIT 200 MILLISECONDS\nSAY: MANIFEST wire AS UNSIGNED 64 BIT BIG ENDIAN TO YIELD INTEGER")
	var out bytes.Buffer
	err := ExecuteCanonicalContext(ctx, source, "stale.sic", &out)
	rt, ok := err.(*CanonicalRuntimeError)
	if !ok || rt.Code != "C1-R020" || out.Len() != 0 {
		t.Fatalf("stale: %v %q", err, out.String())
	}
	t.Log("SACRED_PROVENANCE 8 protected, 1 stale refused")
}

func TestGrammar9SacredExtraction(t *testing.T) {
	for _, name := range []string{"draw", "shed", "DRAW", "SHED", "Draw", "Shed"} {
		src := canonicalFixture("SIGIL " + name + " BE \"x\"\nSIGIL r BE (ENSHRINE (\"x\") WITH (7))\nSAY: EXTRACT " + name + " FROM r TO YIELD INTEGER")
		var out bytes.Buffer
		if err := ExecuteCanonical(src, "legacy.sic", &out); err != nil || out.String() != "7\n" {
			t.Fatalf("%s: %v %q", name, err, out.String())
		}
	}
	t.Log("SACRED_EXTRACT_DRAW_SHED 6 legacy cases")
}

func TestGrammar9CompactAliasesRefused(t *testing.T) {
	for _, name := range []string{"FIELD", "APPEND", "SPLIT", "DECIMAL", "OCTETS", "HEXTEXT", "BYTECOUNT", "TAKEBYTES", "DROPBYTES", "JOINBYTES", "BYTEEQUAL"} {
		if _, err := canonical.Check(canonicalFixture("SIGIL x BE "+name+"(1)"), "alias.sic"); err == nil {
			t.Fatal(name)
		}
	}
	for _, op := range []string{"PACK", "UNPACK"} {
		for _, sig := range []string{"I", "U"} {
			for _, w := range []string{"8", "16", "32", "64"} {
				for _, en := range []string{"BE", "LE"} {
					if w == "8" && en == "LE" {
						continue
					}
					suffix := en
					if w == "8" {
						suffix = ""
					}
					name := op + sig + w + suffix
					if _, err := canonical.Check(canonicalFixture("SIGIL x BE "+name+"(1)"), "alias.sic"); err == nil {
						t.Fatal(name)
					}
				}
			}
		}
	}
}

func TestGrammar9AdjacentFirstIdentifier(t *testing.T) {
	n := 0
	for _, name := range []string{"draw", "Draw", "DRAW", "dRaW", "shed", "Shed", "SHED", "sHeD"} {
		for _, first := range []string{"first", "First", "FIRST", "fIrSt"} {
			for _, merge := range []string{"MERGE", "merge", "MeRgE"} {
				for _, from := range []string{"FROM", "from", "FrOm"} {
					for _, selector := range []string{name, "(" + name + ")"} {
						src := canonicalFixture(fmt.Sprintf("SIGIL %s BE \"a\"\nSIGIL %s BE MANIFEST \"{\\\"a\\\":1}\" AS JSON TO YIELD CODEX\nSIGIL second BE MANIFEST \"{}\" AS JSON TO YIELD CODEX\nSAY: EXTRACT %s %s %s %s WITH second TO YIELD INTEGER", name, first, selector, from, merge, first))
						var out bytes.Buffer
						if err := ExecuteCanonical(src, "compat.sic", &out); err != nil || out.String() != "1\n" {
							t.Fatalf("%s: %v %q", src, err, out.String())
						}
						n++
					}
				}
			}
		}
	}
	t.Logf("GRAMMAR9_ADJACENT_FIRST_COMPAT %d", n)
}

func TestGrammar9RepairedDiagnostics(t *testing.T) {
	for _, c := range []struct{ statement, diagnostic string }{
		{`SAY: MANIFEST "01" AS HEX TO YIELD BYTES`, "INSCRIBE ... AS HEX"},
		{`SIGIL x BE MANIFEST "01" AS HEX TO YIELD BYTES
SAY: x EQUALS x`, "MATCH OCTETS ... WITH ..."},
	} {
		_, err := canonical.Check(canonicalFixture(c.statement), "diag.sic")
		if err == nil || !strings.Contains(err.Error(), c.diagnostic) {
			t.Fatalf("%s: %v", c.statement, err)
		}
	}
}
