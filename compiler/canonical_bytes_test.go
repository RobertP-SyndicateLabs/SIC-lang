package compiler

import (
	"bytes"
	"context"
	"errors"
	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
	"strings"
	"testing"
	"time"
)

func TestSYS1BinaryRecord(t *testing.T) {
	source := canonicalTestHeader + `
WORK ParseTemp WITH SIGIL record AS BYTES MUST YIELD INTEGER:
  BESTOW (MANIFEST ((DRAW FROM ((SHED FROM (record) FIRST (4) OCTETS)) FIRST (4) OCTETS)) AS SIGNED 32 BIT LITTLE ENDIAN TO YIELD INTEGER)
CEASE WORK.
WORK Identity WITH SIGIL payload AS BYTES MUST YIELD BYTES:
  BESTOW payload
CEASE WORK.
WORK MAIN:
 SIGIL record AS BYTES BE (MANIFEST ("4d31002afeffffff0000000000000064") AS HEX TO YIELD BYTES)
 SIGIL retained BE record
 SIGIL header BE (DRAW FROM (record) FIRST (2) OCTETS)
 SUMMON WORK ParseTemp WITH SIGIL record TO YIELD SIGIL temp
 SUMMON WORK Identity WITH SIGIL record TO YIELD SIGIL payload
 record BECOMES (CONJOIN (header) WITH ((MANIFEST ("00") AS HEX TO YIELD BYTES)))
 SAY: (INSCRIBE (header) AS HEX)
 SAY: (MANIFEST ((DRAW FROM ((SHED FROM (retained) FIRST (2) OCTETS)) FIRST (2) OCTETS)) AS UNSIGNED 16 BIT BIG ENDIAN TO YIELD INTEGER)
 SAY: temp
 SAY: (MANIFEST ((SHED FROM (retained) FIRST (8) OCTETS)) AS UNSIGNED 64 BIT BIG ENDIAN TO YIELD INTEGER)
 SAY: (INSCRIBE (payload) AS HEX)
 SAY: (INSCRIBE (record) AS HEX)
 SAY: (COUNT OCTETS IN (payload))
 SAY: (MATCH OCTETS (retained) WITH (payload))
 SAY: (MATCH OCTETS (record) WITH (payload))
CEASE WORK.
`
	canonicalExecuteFixture(t, source, "4d31\n42\n-2\n100\n4d31002afeffffff0000000000000064\n4d3100\n16\ntrue\nfalse\n")
	t.Log("SYS1_BINARY_RECORD_PASS source-level typed WORK parameter/return/capture and independent retained aliases")
}

func TestSYS1WidthAndBoundary(t *testing.T) {
	for _, tc := range []struct{ body, want string }{
		{"SAY: (INSCRIBE ((INSCRIBE (18446744073709551615) AS UNSIGNED 64 BIT BIG ENDIAN)) AS HEX)", "ffffffffffffffff"},
		{"SAY: (MANIFEST ((MANIFEST (\"ffffffffffffffff\") AS HEX TO YIELD BYTES)) AS UNSIGNED 64 BIT LITTLE ENDIAN TO YIELD INTEGER)", "18446744073709551615"},
		{"SAY: (INSCRIBE ((INSCRIBE (-9223372036854775808) AS SIGNED 64 BIT LITTLE ENDIAN)) AS HEX)", "0000000000000080"},
		{"SAY: (MANIFEST ((MANIFEST (\"8000000000000000\") AS HEX TO YIELD BYTES)) AS SIGNED 64 BIT BIG ENDIAN TO YIELD INTEGER)", "-9223372036854775808"},
		{"SAY: (INSCRIBE ((INSCRIBE (-1) AS SIGNED 16 BIT BIG ENDIAN)) AS HEX)", "ffff"},
		{"SAY: (MANIFEST ((MANIFEST (\"ff\") AS HEX TO YIELD BYTES)) AS SIGNED 8 BIT TO YIELD INTEGER)", "-1"},
		{"SAY: (INSCRIBE ((INSCRIBE (258) AS UNSIGNED 16 BIT LITTLE ENDIAN)) AS HEX)", "0201"},
		{"SAY: (COUNT OCTETS IN ((MANIFEST (\"\") AS HEX TO YIELD BYTES)))", "0"},
		{"SAY: (INSCRIBE ((DRAW FROM ((MANIFEST (\"00\") AS HEX TO YIELD BYTES)) FIRST (0) OCTETS)) AS HEX)", ""},
		{"SAY: (INSCRIBE ((SHED FROM ((MANIFEST (\"00\") AS HEX TO YIELD BYTES)) FIRST (1) OCTETS)) AS HEX)", ""},
		{"SAY: (INSCRIBE ((MANIFEST (\"aB00FF\") AS HEX TO YIELD BYTES)) AS HEX)", "ab00ff"},
	} {
		canonicalExecuteFixture(t, canonicalFixture(tc.body), tc.want+"\n")
	}
	for _, body := range []string{
		"SAY: (INSCRIBE ((INSCRIBE (128) AS SIGNED 8 BIT)) AS HEX)", "SAY: (INSCRIBE ((INSCRIBE (-129) AS SIGNED 8 BIT)) AS HEX)", "SAY: (INSCRIBE ((INSCRIBE (-1) AS UNSIGNED 8 BIT)) AS HEX)", "SAY: (INSCRIBE ((INSCRIBE (256) AS UNSIGNED 8 BIT)) AS HEX)", "SAY: (INSCRIBE ((INSCRIBE (9223372036854775808) AS SIGNED 64 BIT LITTLE ENDIAN)) AS HEX)", "SAY: (INSCRIBE ((INSCRIBE (18446744073709551616) AS UNSIGNED 64 BIT BIG ENDIAN)) AS HEX)",
		"SAY: (MANIFEST ((MANIFEST (\"0102\") AS HEX TO YIELD BYTES)) AS UNSIGNED 32 BIT BIG ENDIAN TO YIELD INTEGER)", "SAY: (COUNT OCTETS IN ((MANIFEST (\"0\") AS HEX TO YIELD BYTES)))", "SAY: (COUNT OCTETS IN ((MANIFEST (\"0g\") AS HEX TO YIELD BYTES)))", "SAY: (COUNT OCTETS IN ((MANIFEST (\" 0\") AS HEX TO YIELD BYTES)))", "SAY: (COUNT OCTETS IN ((MANIFEST (\"é\") AS HEX TO YIELD BYTES)))",
		"SAY: (COUNT OCTETS IN ((DRAW FROM ((MANIFEST (\"00\") AS HEX TO YIELD BYTES)) FIRST (-1) OCTETS)))", "SAY: (COUNT OCTETS IN ((SHED FROM ((MANIFEST (\"00\") AS HEX TO YIELD BYTES)) FIRST (2) OCTETS)))", "SAY: (COUNT OCTETS IN ((DRAW FROM ((MANIFEST (\"00\") AS HEX TO YIELD BYTES)) FIRST (18446744073709551616) OCTETS)))",
	} {
		var out bytes.Buffer
		err := ExecuteCanonical(canonicalFixture(body), "sys1.sic", &out)
		var runtime *CanonicalRuntimeError
		if !errors.As(err, &runtime) || runtime.Code != "C1-R003" || out.Len() != 0 {
			t.Fatalf("%s: %v %q", body, err, out.String())
		}
	}
	t.Log("SYS1_WIDTH_BOUNDARY_PASS 11 positive 14 runtime-invalid")
}

func TestSYS1StaticAndCompatibility(t *testing.T) {
	for _, body := range []string{
		"SAY: (MANIFEST (\"00\") AS HEX TO YIELD BYTES)", "SAY: (INSCRIBE (\"00\") AS HEX)", "SIGIL x AS TEXT BE (MANIFEST (\"00\") AS HEX TO YIELD BYTES)", "SAY: INTEGER((MANIFEST (\"00\") AS HEX TO YIELD BYTES))",
		"SAY: (COUNT OCTETS IN (1))", "SAY: (MATCH OCTETS ((MANIFEST (\"00\") AS HEX TO YIELD BYTES)) WITH (\"00\"))", "SAY: (MANIFEST (\"00\") AS HEX TO YIELD BYTES) == (MANIFEST (\"00\") AS HEX TO YIELD BYTES)",
		"SAY: (INSCRIBE (TAKEBYTES((MANIFEST (\"00\") AS HEX TO YIELD BYTES))) AS HEX)", "SAY: (INSCRIBE (PACKU16BE(1,2)) AS HEX)",
		"SAY: INSCRIBE (MANIFEST (\"00\") AS HEX TO YIELD BYTES) AS JSON",
	} {
		var out bytes.Buffer
		if err := ExecuteCanonical(canonicalFixture(body), "sys1.sic", &out); err == nil || out.Len() != 0 {
			t.Fatalf("accepted %s: %v", body, err)
		}
	}
	names := []string{"bytes", "octets", "hextext", "bytecount", "takebytes", "dropbytes", "joinbytes", "byteequal", "packu8", "unpacki8", "packi64be", "unpacku32le"}
	for _, name := range names {
		for _, n := range []string{name, strings.ToUpper(name)} {
			source := canonicalTestHeader + "WORK Noop:\nCEASE WORK.\nWORK MAIN:\nSIGIL " + n + " BE 3\nSUMMON WORK Noop\n" + n + " BECOMES 7\nSAY: " + n + "\nCEASE WORK.\n"
			canonicalExecuteFixture(t, source, "7\n")
		}
	}
	t.Log("SYS1_STATIC_COMPAT_PASS 10 static negatives and 24 contextual identifier mutations after SUMMON")
}

func TestSYS1ResourcesAndCancellation(t *testing.T) {
	var calls int
	poll := func() { calls++ }
	input := strings.Repeat("00", canonicalMaxBytes)
	a, err := executeByteOperation("OCTETS", valueFromText(input), sicValue{}, poll)
	if err != nil || len(a.s) != canonicalMaxBytes || calls < canonicalMaxBytes*2/bytePollStride {
		t.Fatal("maximum decode", err, calls)
	}
	_, err = executeByteOperation("OCTETS", valueFromText(input+"00"), sicValue{}, poll)
	if !errors.Is(err, errBytesLimit) {
		t.Fatal("decode overflow", err)
	}
	_, err = executeByteOperation("JOINBYTES", a, valueFromBytes("x"), poll)
	if !errors.Is(err, errBytesLimit) {
		t.Fatal("join overflow", err)
	}
	b, err := executeByteOperation("DROPBYTES", a, valueFromInt64(canonicalMaxBytes-1), poll)
	if err != nil || b.s != "\x00" || len(a.s) != canonicalMaxBytes {
		t.Fatal("slice ownership", err)
	}
	sentinel := errors.New("poll canceled")
	for _, n := range []string{"OCTETS", "HEXTEXT", "TAKEBYTES", "DROPBYTES", "JOINBYTES", "BYTEEQUAL"} {
		func() {
			defer func() {
				if p := recover(); p != sentinel {
					t.Fatalf("%s missing poll: %v", n, p)
				}
			}()
			calls = 0
			x := a
			y := a
			if n == "OCTETS" {
				x = valueFromText(input)
			}
			if n == "JOINBYTES" {
				x = valueFromBytes(a.s[:canonicalMaxBytes/2])
				y = x
			}
			if n == "TAKEBYTES" {
				y = valueFromInt64(canonicalMaxBytes)
			}
			if n == "DROPBYTES" {
				y = valueFromInt64(0)
			}
			_, _ = executeByteOperation(n, x, y, func() {
				calls++
				if calls == 3 {
					panic(sentinel)
				}
			})
		}()
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := ExecuteCanonicalContext(ctx, canonicalFixture("SAY: (COUNT OCTETS IN ((MANIFEST (\"00\") AS HEX TO YIELD BYTES)))"), "sys1.sic", &bytes.Buffer{}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	t.Log("SYS1_RESOURCE_CANCELLATION_PASS exact ceiling, overflow, cancellation probes in six bulk operations")
}

func TestSYS1ProtectionAndObservation(t *testing.T) {
	for _, s := range []string{"00", "zz"} {
		source := canonicalFixture("INVISIBLE SIGIL secret BE \"" + s + "\"\nSAY: (COUNT OCTETS IN ((MANIFEST (secret) AS HEX TO YIELD BYTES)))")
		var out bytes.Buffer
		err := ExecuteCanonical(source, "sys1.sic", &out)
		var runtime *CanonicalRuntimeError
		if !errors.As(err, &runtime) || runtime.Code != "C1-R021" || out.Len() != 0 {
			t.Fatalf("protected %v", err)
		}
	}
	// Potential protected operand must win before a malformed left operand.
	for _, s := range []string{"00", "ff"} {
		source := canonicalFixture("INVISIBLE SIGIL secret BE (MANIFEST (\"" + s + "\") AS HEX TO YIELD BYTES)\nSAY: (INSCRIBE ((CONJOIN ((MANIFEST (\"z\") AS HEX TO YIELD BYTES)) WITH (secret))) AS HEX)")
		var out bytes.Buffer
		err := ExecuteCanonical(source, "sys1.sic", &out)
		var runtime *CanonicalRuntimeError
		if !errors.As(err, &runtime) || runtime.Code != "C1-R021" || out.Len() != 0 {
			t.Fatalf("protected left precedence %v", err)
		}
	}
	fs := &observationCountingFS{FS: observationFixture()}
	auth := testObservationAuthorization(fs)
	auth.maximumAge = 100 * time.Millisecond
	ctx := withObservationScope(context.Background(), auth)
	source := canonicalFixture("SIGIL reading BE OBSERVE \"memory.available\"\nSIGIL wire BE (INSCRIBE (reading) AS UNSIGNED 64 BIT BIG ENDIAN)\nAWAIT 200 MILLISECONDS\nSAY: (MANIFEST (wire) AS UNSIGNED 64 BIT BIG ENDIAN TO YIELD INTEGER)")
	var out bytes.Buffer
	err := ExecuteCanonicalContext(ctx, source, "sys1.sic", &out)
	var runtime *CanonicalRuntimeError
	if !errors.As(err, &runtime) || runtime.Code != "C1-R020" || out.Len() != 0 {
		t.Fatalf("expired observation published %v %q", err, out.String())
	}
	// Explicit operations do not create hidden observations or authorization.
	if _, err := canonical.Check(canonicalFixture("SAY: (COUNT OCTETS IN ((MANIFEST (\"00\") AS HEX TO YIELD BYTES)))"), "sys1.sic"); err != nil {
		t.Fatal(err)
	}
	t.Log("SYS1_PROTECTION_OBSERVATION_PASS no payload-dependent validation, stale publication refused")
}

func TestSYS1Accounting(t *testing.T) {
	m, err := canonical.Check(canonicalFixture("SAY: (INSCRIBE ((CONJOIN ((INSCRIBE (258) AS UNSIGNED 16 BIT LITTLE ENDIAN)) WITH ((DRAW FROM ((MANIFEST (\"ff\") AS HEX TO YIELD BYTES)) FIRST (1) OCTETS)))) AS HEX)"), "sys1-budget.sic")
	if err != nil {
		t.Fatal(err)
	}
	x := m.Works[0].Body[0].Expression
	for limit := 0; limit <= 9; limit++ {
		func() {
			e := &canonicalExecutor{ownsCheckedTree: true, boundedSteps: true, stepAllowance: limit}
			defer func() {
				p := recover()
				if limit < 8 {
					abort, ok := p.(canonicalAbort)
					if !ok || abort.err.Code != "C1-R001" || e.steps != limit {
						t.Fatalf("limit=%d: %v steps=%d", limit, p, e.steps)
					}
				} else if p != nil {
					t.Fatalf("limit=%d refused %v", limit, p)
				}
			}()
			r := e.evaluateOutcome(x, newCanonicalFrame(nil))
			if r.value.s != "0201ff" || r.tainted || e.steps != 8 {
				t.Fatalf("success %v steps %d", r, e.steps)
			}
		}()
	}
	t.Log("SYS1_BUDGET_PASS 10 exact structural logical cutoffs")
}
