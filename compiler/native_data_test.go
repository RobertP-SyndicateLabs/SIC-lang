package compiler

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestAPP5DataFormsAndCompatibility(t *testing.T) {
	canonicalExecuteFixture(t, canonicalFixture(`
SIGIL field BE 2
SIGIL append BE 3
SIGIL split BE 4
SIGIL decimal BE 5
field BECOMES field + 1
append BECOMES append + 1
split BECOMES split + 1
decimal BECOMES decimal + 1
SAY: field + append + split + decimal
SAY: TEXT(FRACTION decimal OVER 2)
SAY: TEXT((MANIFEST ("+000.0100") AS DECIMAL TO YIELD FRACTION))
SAY: TEXT((MANIFEST ("-0.00") AS DECIMAL TO YIELD FRACTION))
SIGIL prior BE (SUNDER ("α🪶🪶β🪶") AT ("🪶"))
SIGIL next BE (AUGMENT (prior) WITH ((ENSHRINE ("新") WITH (TRUE))))
SAY: INSCRIBE prior AS JSON
SAY: INSCRIBE next AS JSON
`), "18\n3/1\n1/100\n0/1\n[\"α\",\"\",\"β\",\"\"]\n[\"α\",\"\",\"β\",\"\",{\"新\":true}]\n")
	for _, word := range []string{"field", "FIELD", "Field", "append", "APPEND", "Append", "split", "SPLIT", "Split", "decimal", "DECIMAL", "Decimal"} {
		for _, gap := range []string{"\n", "\n\n"} {
			source := fmt.Sprintf("SIGIL %s BE 2\nSAY: %s%s%s BECOMES 3\nSAY: %s", word, word, gap, word, word)
			canonicalExecuteFixture(t, canonicalFixture(source), "2\n3\n")
		}
	}
	for _, x := range []string{`FIELD("x")`, `FIELD("x",1,2)`, `DECIMAL("1","2")`, `SPLIT("a",)`, `APPEND(,1)`, `(SUNDER (1) AT (";"))`, `(MANIFEST (1) AS DECIMAL TO YIELD FRACTION)`, `(ENSHRINE (0) WITH (TRUE))`, `(ENSHRINE ("x") WITH ((MANIFEST ("1") AS DECIMAL TO YIELD FRACTION)))`, `(AUGMENT ("list") WITH (1))`, `(AUGMENT ((SUNDER ("a") AT ("|"))) WITH ((MANIFEST ("1") AS DECIMAL TO YIELD FRACTION)))`} {
		if _, err := canonical.Check(canonicalFixture("SIGIL result BE "+x), "invalid.sic"); err == nil {
			t.Fatal("admitted", x)
		}
	}
	t.Log("APP5_CONTEXTUAL 24 historical name/mutation cases, 11 malformed/domain refusals")
}
func TestAPP5DecimalAndBounds(t *testing.T) {
	for _, s := range []string{"", "+", "-", ".1", "1.", "1..2", "1e2", "1,2", "１２.３", " 1", "1 ", "1/2", "--1", "+ -1", "∞"} {
		_, err := parseNativeDecimal(s, func() {})
		if !errors.Is(err, errFractionInvalid) {
			t.Fatal("unexpected acceptance", s, err)
		}
	}
	if _, err := parseNativeDecimal(strings.Repeat("9", nativeDecimalMaxBytes), func() {}); err != nil {
		t.Fatal(err)
	}
	if _, err := parseNativeDecimal(strings.Repeat("9", nativeDecimalMaxBytes+1), func() {}); !errors.Is(err, errFractionLimit) {
		t.Fatal(err)
	}
	eval := func(op string, a, b sicValue) (sicValue, error) { return evaluateNativeData(op, a, b, func() {}) }
	for _, n := range []int{structuredMaxNodes - 2, structuredMaxNodes - 1} {
		l, err := eval("SPLIT", valueFromText(strings.Repeat("|", n)), valueFromText("|"))
		if n == structuredMaxNodes-2 {
			if err != nil || l.structured.nodes != structuredMaxNodes {
				t.Fatal("exact nodes", err)
			}
			if _, err := eval("APPEND", l, valueFromVoid()); !errors.Is(err, errStructuredLimit) {
				t.Fatal("excess append", err)
			}
		} else if !errors.Is(err, errStructuredLimit) {
			t.Fatal("excess split", err)
		}
	}
	for _, n := range []int{structuredMaxBytes, structuredMaxBytes + 1} {
		v, err := eval("FIELD", valueFromText(strings.Repeat("a", n)), valueFromText(""))
		if n == structuredMaxBytes {
			if err != nil || v.structured.bytes != n {
				t.Fatal(err)
			}
		} else if !errors.Is(err, errStructuredLimit) {
			t.Fatal(err)
		}
	}
	deep := q36JSON(t, strings.Repeat("[", structuredMaxDepth-1)+"0"+strings.Repeat("]", structuredMaxDepth-1))
	if _, err := eval("APPEND", q36JSON(t, "[]"), deep); !errors.Is(err, errStructuredLimit) {
		t.Fatal("depth", err)
	}
	for _, sep := range []string{"", "ab", "é", "\xff"} {
		if _, err := eval("SPLIT", valueFromText("a"), valueFromText(sep)); !errors.Is(err, errStructuredDomain) {
			t.Fatal("sep", sep, err)
		}
	}
	if _, err := eval("SPLIT", valueFromText("\xff"), valueFromText("|")); !errors.Is(err, errStructuredDomain) {
		t.Fatal(err)
	}
	old := q36JSON(t, "[1,true,null]")
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			v, err := eval("APPEND", old, valueFromInt64(int64(n)))
			if err != nil || len(v.structured.items) != 4 || len(old.structured.items) != 3 {
				t.Error("ownership", err)
			}
		}(i)
	}
	wg.Wait()
	t.Log("APP5_BOUNDARIES 15 malformed decimals, exact/excess lexical/node/byte/depth, Unicode, 32 concurrent immutable appends")
}
func TestAPP5ProtectionProvenanceAndPolls(t *testing.T) {
	now := time.Now()
	old := newObservationMetadata("SIMULATED", now.Add(-time.Minute), time.Second, true)
	for _, tc := range []struct {
		op      string
		a, b    sicValue
		charges int
	}{
		{"FIELD", valueFromText("x"), valueFromInt64(1), 3},
		{"APPEND", q36JSON(t, "[1,2]"), valueFromInt64(3), 3},
		{"SPLIT", valueFromText("a|b|c"), valueFromText("|"), 3},
		{"DECIMAL", sicValue{}, valueFromText("12.30"), 2},
	} {
		x := &canonical.Expression{Kind: canonical.NativeDataExpression, Operator: tc.op, Right: q36Ref("b")}
		if tc.charges == 3 {
			x.Left = q36Ref("a")
		}
		frame := func() *canonicalFrame {
			f := newCanonicalFrame(nil)
			if tc.charges == 3 {
				storeSigilBinding(f.sigils, "a", canonicalEntry(tc.a), false)
			}
			storeSigilBinding(f.sigils, "b", canonicalEntry(tc.b), false)
			return f
		}
		for _, side := range []string{"a", "b"} {
			if side == "a" && tc.charges == 2 {
				continue
			}
			f := frame()
			v := tc.b
			if side == "a" {
				v = tc.a
			}
			storeSigilBinding(f.sigils, side, canonicalEntry(v), true)
			e := &canonicalExecutor{}
			r, err := q36Run(e, x, f)
			if err == nil || err.Code != "C1-R021" || e.steps != 0 || r.value.kind != valueInvalid {
				t.Fatal("protected dependency", tc.op, side, e.steps, err)
			}
		}
		f := frame()
		b := tc.b
		b.observation = old
		storeSigilBinding(f.sigils, "b", canonicalEntry(b), false)
		e := &canonicalExecutor{}
		r, err := q36Run(e, x, f)
		if err != nil || !q36Same(r.value.observation, old) || !q36Same(e.reachabilityObservation, old) || !errors.Is(e.valueObservationPublicationError(valueFromText("independent"), now), errObservationStale) {
			t.Fatal("provenance", tc.op, err)
		}
		for cap := 0; cap < tc.charges; cap++ {
			e := &canonicalExecutor{boundedSteps: true, stepAllowance: cap}
			r, err := q36Run(e, x, frame())
			if err == nil || err.Code != "C1-R001" || e.steps != cap || r.value.kind != valueInvalid {
				t.Fatal("budget", tc.op, cap, err)
			}
		}
		ctx, cancel := context.WithCancel(context.Background())
		poll := &app3PollingContext{Context: ctx, cancel: cancel}
		e = &canonicalExecutor{lifetime: newExecutionLifetime(poll), boundedSteps: true, stepAllowance: tc.charges}
		r, err = q36Run(e, x, frame())
		cancel()
		if err != nil || e.steps != tc.charges || r.value.kind == valueInvalid {
			t.Fatal("charges", tc.op, err)
		}
		for at := 1; at <= poll.calls; at++ {
			ctx, cancel := context.WithCancel(context.Background())
			p := &app3PollingContext{Context: ctx, cancel: cancel, at: at}
			e := &canonicalExecutor{lifetime: newExecutionLifetime(p), boundedSteps: true, stepAllowance: tc.charges}
			r, err := q36Run(e, x, frame())
			cancel()
			if err == nil || err.Code != "C1-R018" || r.value.kind != valueInvalid {
				t.Fatal("cancel", tc.op, at, err)
			}
		}
		t.Logf("APP5_PREFIX %s charges=%d polls=%d", tc.op, tc.charges, poll.calls)
	}
	// Checked tree: pre-evaluation route rules also refuse protected malformed data.
	for _, raw := range []string{"1.00", "bad"} {
		src := canonicalFixture(fmt.Sprintf("INVISIBLE SIGIL secret BE %q\nSAY: TEXT((MANIFEST (secret) AS DECIMAL TO YIELD FRACTION))", raw))
		var out bytes.Buffer
		err := ExecuteCanonical(src, "protected.sic", &out)
		var fail *CanonicalRuntimeError
		if !errors.As(err, &fail) || fail.Code != "C1-R021" || out.Len() != 0 {
			t.Fatal(err, &out)
		}
	}
	for _, value := range []string{"", "hidden", "x|y"} {
		for _, expr := range []string{`(ENSHRINE (secret) WITH (1 / 0))`, `(ENSHRINE ("k") WITH (secret))`, `(AUGMENT (MANIFEST "[]" AS JSON TO YIELD LITANY) WITH (secret))`, `(SUNDER (secret) AT ("|"))`, `(SUNDER ("a") AT (secret))`} {
			src := canonicalFixture(fmt.Sprintf("INVISIBLE SIGIL secret BE %q\nSIGIL result BE %s\nSAY: \"never\"", value, expr))
			var out bytes.Buffer
			err := ExecuteCanonical(src, "secret.sic", &out)
			var fail *CanonicalRuntimeError
			if !errors.As(err, &fail) || fail.Code != "C1-R021" || out.Len() != 0 {
				t.Fatal(expr, err, &out)
			}
		}
	}
	t.Log("APP5_PROVENANCE protected and stale operand refusal, exact budget and lifetime prefixes, 15 checked-tree protected gates")
}
func TestAPP5InvoiceStream(t *testing.T) {
	source, err := os.ReadFile("../examples/invoice_data_preview.sic")
	if err != nil {
		t.Fatal(err)
	}
	input := "{\"invoice\":\"α|12.30| Freight \"}\n{\"invoice\":\"β|-1.25| RETAIL\"}\n"
	var out bytes.Buffer
	stats, err := ExecuteCanonicalDataJSONL(nil, string(source), "invoice.sic", strings.NewReader(input), &out)
	if err != nil || stats.Records != 2 || out.String() != "{\"count\":2,\"refunds\":1,\"tags\":[\"freight\",\"retail\"],\"total_cents\":1105}\n" {
		t.Fatal(stats, err, &out)
	}
	out.Reset()
	pre := false
	if _, err := ExecuteCanonicalJSONL(nil, string(source), "old.sic", streamReaderFunc(func([]byte) (int, error) { pre = true; return 0, errors.New("read") }), &out); err == nil || pre || out.Len() != 0 {
		t.Fatal("old profile", err)
	}
	for _, bad := range []string{"{\"invoice\":\"x|.1|a\"}\n", "{\"invoice\":\"x|1.001|a\"}\n", "{\"invoice\":\"α|1|a\"}\n", "{\"invoice\":1.0}\n", "{\"invoice\":\"x|3|a\",\"extra\":1}\n", "{\"invoice\":\"x|3|\"}\n"} {
		out.Reset()
		_, err := ExecuteCanonicalDataJSONL(nil, string(source), "bad.sic", strings.NewReader(input+bad), &out)
		if err == nil || out.Len() != 0 {
			t.Fatal("partial output", bad, err, &out)
		}
	}
	out.Reset()
	for cap := 0; cap <= stats.WorkSteps; cap++ {
		s, err := executeCanonicalJSONLProfile(nil, string(source), "cut.sic", strings.NewReader(input), &out, streamLimits{2, len(input), StreamMaxWorkSteps, cap}, true)
		if s.WorkSteps != cap || (cap < stats.WorkSteps) != (err != nil) || (cap < stats.WorkSteps && out.Len() != 0) {
			t.Fatal("stream cut", cap, s, err, &out)
		}
		out.Reset()
	}
	// Existing admitted program agrees in both stream profiles.
	oldinput := "{\"n\":3}\n{\"n\":-1}\n"
	var a, b bytes.Buffer
	sa, ea := ExecuteCanonicalJSONL(nil, streamFixture, "same.sic", strings.NewReader(oldinput), &a)
	sb, eb := ExecuteCanonicalDataJSONL(nil, streamFixture, "same.sic", strings.NewReader(oldinput), &b)
	if ea != nil || eb != nil || sa != sb || a.String() != b.String() {
		t.Fatal(sa, sb, ea, eb)
	}
	t.Logf("APP5_STREAM exact %d budget cutoffs; old route refusal pre-input and 6 no-partial-output malformed rows", stats.WorkSteps+1)
}
