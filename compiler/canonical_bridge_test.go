package compiler

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math/big"
	"os"
	"strings"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

const canonicalTestHeader = `LANGUAGE "SIC 1.0".
GRAMMAR CANONICAL.
SCROLL Qualification.
MODE CHANT.
PROFILE CIVIL.
`

func canonicalFixture(body string) string {
	return canonicalTestHeader +
		"WORK MAIN:\n" +
		body +
		"\nCEASE WORK.\n"
}

func canonicalExecuteFixture(
	t *testing.T,
	source, expected string,
) {
	t.Helper()

	var output bytes.Buffer

	err := ExecuteCanonical(
		source,
		"fixture.sic",
		&output,
	)

	if err != nil {
		t.Fatal(err)
	}

	if output.String() != expected {
		t.Fatalf(
			"output %q; expected %q",
			output.String(),
			expected,
		)
	}
}

func TestCanonicalFirstLightExecution(t *testing.T) {
	source, err := os.ReadFile(
		"../conformance/canonical/valid/FirstLight.sic",
	)

	if err != nil {
		t.Fatal(err)
	}

	var output bytes.Buffer

	err = ExecuteCanonical(
		string(source),
		"FirstLight.sic",
		&output,
	)

	if err != nil {
		t.Fatal(err)
	}

	expected := "The core is stable.\n35\n"

	if output.String() != expected {
		t.Fatalf("unexpected FirstLight output: %q", output.String())
	}

	t.Log("FIRSTLIGHT ACTUAL OUTPUT:")
	t.Logf("\n%s", output.String())
	t.Log("SIC_FIRSTLIGHT_EXECUTION_PASS")
}

func TestCanonicalFirstLightBoundaries(t *testing.T) {
	data, err := os.ReadFile(
		"../conformance/canonical/valid/FirstLight.sic",
	)

	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		capacity string
		demand   string
		expected string
		omen     bool
	}{
		{"120", "85", "35", false},
		{"100", "90", "10", false},
		{"100", "91", "9", true},
		{"100", "100", "0", true},
		{"85", "120", "-35", true},
		{"9007199254740993", "9007199254740983", "10", false},
	}

	for _, tc := range cases {
		name := tc.capacity + "_minus_" + tc.demand

		t.Run(name, func(t *testing.T) {
			source := strings.Replace(
				string(data),
				"SIGIL capacity BE 120",
				"SIGIL capacity BE "+tc.capacity,
				1,
			)

			source = strings.Replace(
				source,
				"SIGIL demand BE 85",
				"SIGIL demand BE "+tc.demand,
				1,
			)

			var output bytes.Buffer

			err := ExecuteCanonical(
				source,
				"FirstLight.sic",
				&output,
			)

			if tc.omen {
				var omen *CanonicalOmen

				if !errors.As(err, &omen) ||
					omen.Name != "insufficient_capacity" ||
					output.Len() != 0 {
					t.Fatalf(
						"expected OMEN, got %v, output %q",
						err,
						output.String(),
					)
				}

				return
			}

			expected := "The core is stable.\n" +
				tc.expected + "\n"

			if err != nil || output.String() != expected {
				t.Fatalf(
					"error %v; output %q; expected %q",
					err,
					output.String(),
					expected,
				)
			}
		})
	}
}

func TestCanonicalComputationalArithmetic(t *testing.T) {
	cases := []struct {
		expression string
		expected   string
	}{
		{"2 + 3 * 4", "14"},
		{"(2 + 3) * 4", "20"},
		{"10 - 3 - 2", "5"},
		{"-7 / 3", "-2"},
		{"7 / -3", "-2"},
		{"-7 / -3", "2"},
		{"7 / 3", "2"},
		{"-7 % 3", "-1"},
		{"7 % -3", "1"},
		{"-7 % -3", "-1"},
		{"7 % 3", "1"},
		{"9223372036854775807 + 1", "9223372036854775808"},
		{"-9223372036854775808 - 1", "-9223372036854775809"},
		{"-9223372036854775808 / -1", "9223372036854775808"},
		{"9007199254740993 - 9007199254740983", "10"},
		{"(9223372036854775807 + 1) * 2", "18446744073709551616"},
		{"18446744073709551616 / 2", "9223372036854775808"},
		{"18446744073709551616 % 3", "1"},
		{"-(9223372036854775807 + 1)", "-9223372036854775808"},
	}

	for _, tc := range cases {
		t.Run(tc.expression, func(t *testing.T) {
			canonicalExecuteFixture(
				t,
				canonicalFixture("SAY: "+tc.expression),
				tc.expected+"\n",
			)
		})
	}
}

func TestCanonicalTypedStorageExecution(t *testing.T) {
	canonicalExecuteFixture(
		t,
		canonicalFixture(`
SIGIL digits AS TEXT BE "00123"
SIGIL number AS INTEGER BE 00123
SIGIL state AS BOOLEAN BE TRUE
digits BECOMES digits + "4"
number BECOMES number + 1
state BECOMES NOT state
SAY: digits
SAY: number
SAY: state`),
		"001234\n124\nfalse\n",
	)
}

func TestCanonicalComparisonExecution(t *testing.T) {
	cases := []string{
		"10 EQUALS 10",
		"10 == 10",
		"10 DOES NOT EQUAL 9",
		"10 != 9",
		"10 IS GREATER THAN 9",
		"10 > 9",
		"9 IS LESS THAN 10",
		"9 < 10",
		"10 IS AT LEAST 10",
		"10 >= 10",
		"10 IS AT MOST 10",
		"10 <= 10",
		`"001" DOES NOT EQUAL "1"`,
		"TRUE EQUALS TRUE",
		"9007199254740993 > 9007199254740992",
	}

	for _, expression := range cases {
		t.Run(expression, func(t *testing.T) {
			canonicalExecuteFixture(
				t,
				canonicalFixture("SAY: "+expression),
				"true\n",
			)
		})
	}
}

func TestCanonicalShortCircuitExecution(t *testing.T) {
	canonicalExecuteFixture(
		t,
		canonicalFixture(`
SAY: FALSE AND (1 / 0 EQUALS 0)
SAY: TRUE OR (1 / 0 EQUALS 0)
SAY: NOT 2 < 3 AND TRUE OR FALSE`),
		"false\ntrue\nfalse\n",
	)

	for _, expression := range []string{
		"TRUE AND (1 / 0 EQUALS 0)",
		"FALSE OR (1 / 0 EQUALS 0)",
	} {
		var output bytes.Buffer

		err := ExecuteCanonical(
			canonicalFixture("SAY: "+expression),
			"short-circuit.sic",
			&output,
		)

		if !errors.Is(err, errIntegerZeroDivisor) ||
			output.Len() != 0 {
			t.Fatalf("expected required operand failure: %v", err)
		}
	}
}

func TestCanonicalScopeExecution(t *testing.T) {
	canonicalExecuteFixture(
		t,
		canonicalFixture(`
SIGIL outer BE 3
REPEAT WHILE outer > 0:
    SIGIL local BE outer * 2
    SAY: local
    outer BECOMES outer - 1
CEASE REPEAT
DISCERN outer EQUALS 0:
    outer BECOMES 10
OTHERWISE:
    outer BECOMES 20
CEASE DISCERN
SIGIL local BE 99
SAY: outer
SAY: local`),
		"6\n4\n2\n10\n99\n",
	)
}

func TestCanonicalAlternativeExecution(t *testing.T) {
	canonicalExecuteFixture(
		t,
		canonicalFixture(`
DISCERN FALSE:
    SAY: "wrong"
OTHERWISE DISCERN TRUE:
    SAY: "correct"
OTHERWISE:
    SAY: "wrong"
CEASE DISCERN`),
		"correct\n",
	)
}

func TestCanonicalInvocationExecution(t *testing.T) {
	source := canonicalTestHeader + `
WORK Twice
    WITH SIGIL x AS INTEGER
    MUST YIELD INTEGER:

    BESTOW x * 2
CEASE WORK.

WORK Empty MUST YIELD TEXT:
    BESTOW ""
CEASE WORK.

WORK MAIN:
    SIGIL input BE 21
    SUMMON WORK Twice
        WITH SIGIL input
        TO YIELD SIGIL result
    SUMMON WORK Empty TO YIELD SIGIL empty
    SAY: result
    SAY: input
    SAY: empty + "complete"
CEASE WORK.
`

	canonicalExecuteFixture(
		t,
		source,
		"42\n21\ncomplete\n",
	)
}

func TestCanonicalNestedReturnExecution(t *testing.T) {
	source := canonicalTestHeader + `
WORK Find MUST YIELD INTEGER:
    REPEAT WHILE TRUE:
        DISCERN TRUE:
            BESTOW 42
        CEASE DISCERN
    CEASE REPEAT
    BESTOW 0
CEASE WORK.

WORK MAIN:
    SUMMON WORK Find TO YIELD SIGIL result
    SAY: result
CEASE WORK.
`

	canonicalExecuteFixture(t, source, "42\n")
}

func TestCanonicalFailurePublicationBoundary(t *testing.T) {
	source := canonicalTestHeader + `
WORK Fail MUST YIELD INTEGER:
    SAY: "child effect"
    RAISE OMEN "child_failure"
CEASE WORK.

WORK MAIN:
    SAY: "caller effect"
    SUMMON WORK Fail TO YIELD SIGIL result
    SAY: result
CEASE WORK.
`

	var output bytes.Buffer

	err := ExecuteCanonical(
		source,
		"failure.sic",
		&output,
	)

	var omen *CanonicalOmen

	if !errors.As(err, &omen) ||
		omen.Name != "child_failure" {
		t.Fatalf("unexpected failure: %v", err)
	}

	if output.String() != "caller effect\nchild effect\n" {
		t.Fatalf("unexpected observable effects: %q", output.String())
	}
}

func TestCanonicalStaticRejectionBeforeEffects(t *testing.T) {
	cases := []string{
		"SAY: 1\nSAY: missing",
		"SAY: 1\nLET SIGIL x BE 2",
		"SAY: 1\nDISCERN FALSE:\nSAY: missing\nCEASE DISCERN",
	}

	for _, body := range cases {
		var output bytes.Buffer

		err := ExecuteCanonical(
			canonicalFixture(body),
			"invalid.sic",
			&output,
		)

		var diagnostic *canonical.Diagnostic

		if !errors.As(err, &diagnostic) ||
			output.Len() != 0 {
			t.Fatalf(
				"expected preexecution rejection: %v, %q",
				err,
				output.String(),
			)
		}
	}
}

func TestCanonicalArithmeticFailure(t *testing.T) {
	for _, expression := range []string{
		"1 / 0",
		"1 % 0",
	} {
		var output bytes.Buffer

		err := ExecuteCanonical(
			canonicalFixture(
				"SAY: \"before\"\nSAY: "+expression+
					"\nSAY: \"after\"",
			),
			"arithmetic.sic",
			&output,
		)

		var failure *CanonicalRuntimeError

		if !errors.Is(err, errIntegerZeroDivisor) ||
			!errors.As(err, &failure) ||
			failure.Span.Start.Line != 8 ||
			output.String() != "before\n" {
			t.Fatalf(
				"unexpected failure or effects: %v, %q",
				err,
				output.String(),
			)
		}
	}
}

func TestCanonicalExpandedIntegerBoundaryExecution(
	t *testing.T,
) {
	boundary := new(big.Int).Lsh(
		big.NewInt(1),
		65536,
	)

	maximum := new(big.Int).Sub(
		boundary,
		big.NewInt(1),
	)

	canonicalExecuteFixture(
		t,
		canonicalFixture(
			"SIGIL x BE "+maximum.String()+
				"\nSAY: x - x",
		),
		"0\n",
	)

	var output bytes.Buffer

	err := ExecuteCanonical(
		canonicalFixture(
			"SIGIL x BE "+maximum.String()+
				"\nSAY: x + 1",
		),
		"magnitude.sic",
		&output,
	)

	if !errors.Is(err, errIntegerLimit) ||
		output.Len() != 0 {
		t.Fatalf("expected magnitude failure: %v", err)
	}
}

func TestCanonicalRecursiveInvocationGuard(t *testing.T) {
	source := canonicalTestHeader + `
WORK Recurse:
    SUMMON WORK Recurse
CEASE WORK.

WORK MAIN:
    SUMMON WORK Recurse
CEASE WORK.
`

	err := ExecuteCanonical(
		source,
		"recursion.sic",
		io.Discard,
	)

	var failure *CanonicalRuntimeError

	if !errors.As(err, &failure) ||
		failure.Code != "C1-R001" {
		t.Fatalf("expected recursion guard: %v", err)
	}
}

func TestCanonicalIterationResourceGuard(t *testing.T) {
	err := ExecuteCanonical(
		canonicalFixture(
			"REPEAT WHILE TRUE:\nCEASE REPEAT",
		),
		"loop.sic",
		io.Discard,
	)

	var failure *CanonicalRuntimeError

	if !errors.As(err, &failure) ||
		failure.Code != "C1-R001" {
		t.Fatalf("expected iteration guard: %v", err)
	}
}

type canonicalFailingWriter struct{}

func (canonicalFailingWriter) Write(
	p []byte,
) (int, error) {
	return 0, fmt.Errorf("deliberate output failure")
}

func TestCanonicalOutputFailure(t *testing.T) {
	err := ExecuteCanonical(
		canonicalFixture("SAY: 1"),
		"output.sic",
		canonicalFailingWriter{},
	)

	var failure *CanonicalRuntimeError

	if !errors.As(err, &failure) ||
		failure.Code != "C1-R007" {
		t.Fatalf("expected output failure: %v", err)
	}
}

func BenchmarkCanonicalFirstLightExecution(b *testing.B) {
	data, err := os.ReadFile(
		"../conformance/canonical/valid/FirstLight.sic",
	)

	if err != nil {
		b.Fatal(err)
	}

	source := string(data)

	b.ReportAllocs()
	b.SetBytes(int64(len(source)))
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		if err := ExecuteCanonical(
			source,
			"FirstLight.sic",
			io.Discard,
		); err != nil {
			b.Fatal(err)
		}
	}
}
