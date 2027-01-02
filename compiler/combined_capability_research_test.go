package compiler

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

// Contextual spellings are not reserved words: test every proposed operation,
// type spelling, and the renewal suffix as legacy identifiers at enclosing
// delimiters and immediately after ordinary calls. Vary case, blank lines,
// argument presence, and nesting; retain old interpretation and output.
func TestCombinedCapabilityContextual(t *testing.T) {
	names := []string{"field", "append", "split", "decimal", "bytes", "octets", "hextext", "bytecount", "takebytes", "dropbytes", "joinbytes", "byteequal", "renewing", "observations"}
	for _, op := range []string{"pack", "unpack"} {
		for _, sign := range []string{"i", "u"} {
			for _, width := range []string{"8", "16be", "16le", "32be", "32le", "64be", "64le"} {
				names = append(names, op+sign+width)
			}
		}
	}
	n := 0
	for _, name := range names {
		for _, s := range []string{name, strings.ToUpper(name), strings.ToUpper(name[:1]) + name[1:]} {
			for _, gap := range []string{"\n", "\n\n", "\n \n"} {
				for _, args := range []bool{false, true} {
					for _, loop := range []bool{false, true} {
						work := "WORK P:\n SAY: 7\nCEASE WORK.\n"
						call := " SUMMON WORK P"
						if args {
							work = "WORK P WITH SIGIL value AS INTEGER:\n SAY: value\nCEASE WORK.\n"
							call += " WITH SIGIL " + s
						}
						body := call + gap + " " + s + " BECOMES 8\n"
						if loop {
							body = " REPEAT WHILE " + s + " IS LESS THAN 8:\n" + body + " CEASE REPEAT\n"
						}
						body += " SAY: TEXT(FRACTION " + s + " OVER 2)\n SAY: " + s + "\n"
						source := canonicalTestHeader + work + "WORK MAIN:\n SIGIL " + s + " BE 7\n" + body + "CEASE WORK.\n"
						var out bytes.Buffer
						if err := ExecuteCanonical(source, "coexist.sic", &out); err != nil || out.String() != "7\n4/1\n8\n" {
							t.Fatalf("%s %q %t %t: %v %q", s, gap, args, loop, err, out.String())
						}
						n++
					}
				}
			}
		}
	}
	t.Logf("COMBINED_CONTEXTUAL_CASES %d", n)
}

func TestCombinedCapabilityComposition(t *testing.T) {
	// Actual cross-capability composition on the canonical path; conversion
	// boundaries remain explicit. BYTES cannot enter JSON without HEXTEXT.
	canonicalExecuteFixture(t, canonicalFixture(`
SIGIL packed BE (INSCRIBE (INTEGER((MANIFEST ("258.00") AS DECIMAL TO YIELD FRACTION))) AS UNSIGNED 16 BIT BIG ENDIAN)
SIGIL payload BE (AUGMENT ((SUNDER ((INSCRIBE (packed) AS HEX)) AT ("0"))) WITH ((ENSHRINE ("size") WITH ((COUNT OCTETS IN (packed))))))
SAY: INSCRIBE payload AS JSON
SAY: (MANIFEST (packed) AS UNSIGNED 16 BIT BIG ENDIAN TO YIELD INTEGER)
SAY: (MATCH OCTETS (packed) WITH ((MANIFEST ("0102") AS HEX TO YIELD BYTES)))
`), "[\"\",\"1\",\"2\",{\"size\":2}]\n258\ntrue\n")
	for _, s := range []string{`(ENSHRINE ("x") WITH ((MANIFEST ("00") AS HEX TO YIELD BYTES)))`, `(AUGMENT ((SUNDER ("a") AT ("|"))) WITH ((INSCRIBE (1) AS UNSIGNED 8 BIT)))`, `(MANIFEST ((MANIFEST ("31") AS HEX TO YIELD BYTES)) AS DECIMAL TO YIELD FRACTION)`, `(MANIFEST ((MANIFEST ("1") AS DECIMAL TO YIELD FRACTION)) AS HEX TO YIELD BYTES)`, `(COUNT OCTETS IN ((SUNDER ("a") AT ("|"))))`, `(SUNDER ((INSCRIBE ((INSCRIBE (1) AS UNSIGNED 8 BIT)) AS HEX)) AT ((MANIFEST ("31") AS HEX TO YIELD BYTES)))`, `(INSCRIBE ((ENSHRINE ("a") WITH (1))) AS UNSIGNED 8 BIT)`} {
		if _, err := canonical.Check(canonicalFixture("SIGIL result BE "+s), "coexist.sic"); err == nil {
			t.Fatal("cross-domain checked", s)
		}
	}
	// A later protected operand must dominate malformed earlier payloads
	// even across family boundaries. These cases try both nesting directions.
	for _, value := range []string{"00", "zz"} {
		for _, expr := range []string{`(ENSHRINE ("x") WITH ((COUNT OCTETS IN ((MANIFEST (secret) AS HEX TO YIELD BYTES)))))`, `(MANIFEST (TEXT((MANIFEST (secret) AS DECIMAL TO YIELD FRACTION))) AS HEX TO YIELD BYTES)`, `(ENSHRINE ((INSCRIBE ((MANIFEST ("zz") AS HEX TO YIELD BYTES)) AS HEX)) WITH ((COUNT OCTETS IN ((MANIFEST (secret) AS HEX TO YIELD BYTES)))))`, `(CONJOIN ((MANIFEST ("zz") AS HEX TO YIELD BYTES)) WITH ((MANIFEST (TEXT((MANIFEST (secret) AS DECIMAL TO YIELD FRACTION))) AS HEX TO YIELD BYTES)))`} {
			src := canonicalFixture(fmt.Sprintf("INVISIBLE SIGIL secret BE %q\nSIGIL result BE %s\nSAY: 1", value, expr))
			var out bytes.Buffer
			err := ExecuteCanonical(src, "coexist.sic", &out)
			var rt *CanonicalRuntimeError
			if !errors.As(err, &rt) || rt.Code != "C1-R021" || out.Len() != 0 {
				t.Fatalf("protected cross-family %s: %v %q", expr, err, out.String())
			}
		}
	}
	t.Log("COMBINED_COMPOSITION_PASS one positive, seven domain negatives, eight protected precedence probes")
}
