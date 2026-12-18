package compiler

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

const canonicalAuthorityWorks = `
WORK Calibrate
    WITH SIGIL capacity AS INTEGER
    SEALED BY "test_authority"
    MUST YIELD INTEGER:

    SAY: "authorized"
    BESTOW capacity * 2

CEASE WORK.
`

func TestCanonicalAuthorityValidSeal(t *testing.T) {
	source := canonicalTestHeader +
		canonicalAuthorityWorks + `
WORK MAIN:
    SIGIL capacity BE 120

    SUMMON WORK Calibrate
        WITH SIGIL capacity
        WITH SEAL "test_authority"
        TO YIELD SIGIL result

    SAY: result
CEASE WORK.
`

	canonicalExecuteFixture(
		t, source,
		"authorized\n240\n",
	)
}

func TestCanonicalAuthorityProtectedCredential(t *testing.T) {
	source := canonicalTestHeader +
		canonicalAuthorityWorks + `
WORK MAIN:
    INVISIBLE SIGIL credential BE "test_authority"

    SUMMON WORK Calibrate
        WITH 120
        WITH SEAL SIGIL credential
        TO YIELD SIGIL result

    SAY: result
    SAY: credential
CEASE WORK.
`

	canonicalExecuteFixture(
		t, source,
		"authorized\n240\n[REDACTED]\n",
	)
}

func TestCanonicalAuthorityDenial(t *testing.T) {
	cases := []struct {
		name   string
		clause string
	}{
		{"missing", ""},
		{"incorrect", ` WITH SEAL "wrong_credential"`},
		{"empty", ` WITH SEAL ""`},
		{"case mismatch", ` WITH SEAL "TEST_AUTHORITY"`},
		{"whitespace", ` WITH SEAL " test_authority"`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := canonicalTestHeader +
				canonicalAuthorityWorks +
				"WORK MAIN:\n" +
				"SAY: \"before\"\n" +
				"SUMMON WORK Calibrate WITH 120" +
				tc.clause +
				" TO YIELD SIGIL result\n" +
				"SAY: result\nCEASE WORK.\n"

			var output bytes.Buffer

			err := ExecuteCanonical(
				source, "authority.sic", &output,
			)

			var omen *CanonicalOmen
			var failure *CanonicalRuntimeError

			if !errors.As(err, &omen) ||
				!errors.As(err, &failure) ||
				omen.Name != "sealed_work" ||
				failure.Code != "C1-R013" ||
				output.String() != "before\n" {

				t.Fatalf(
					"authority boundary failure: %v %q",
					err, output.String(),
				)
			}

			if strings.Contains(err.Error(), "wrong_credential") ||
				strings.Contains(err.Error(), "test_authority") {
				t.Fatal("credential disclosed by diagnostic")
			}
		})
	}
}

func TestCanonicalAuthorityNoInheritance(t *testing.T) {
	source := canonicalTestHeader + `
WORK Inner SEALED BY "test_authority":
    SAY: "unexpected"
CEASE WORK.

WORK Outer SEALED BY "test_authority":
    SAY: "outer authorized"
    SUMMON WORK Inner
CEASE WORK.

WORK MAIN:
    SUMMON WORK Outer WITH SEAL "test_authority"
CEASE WORK.
`

	var output bytes.Buffer

	err := ExecuteCanonical(
		source, "nested-authority.sic", &output,
	)

	var omen *CanonicalOmen

	if !errors.As(err, &omen) ||
		omen.Name != "sealed_work" ||
		output.String() != "outer authorized\n" {
		t.Fatalf(
			"authority inherited unexpectedly: %v %q",
			err, output.String(),
		)
	}
}

func TestCanonicalAuthorityExplicitNestedSeal(t *testing.T) {
	source := canonicalTestHeader + `
WORK Inner SEALED BY "test_authority":
    SAY: "inner authorized"
CEASE WORK.

WORK Outer SEALED BY "test_authority":
    SUMMON WORK Inner WITH SEAL "test_authority"
CEASE WORK.

WORK MAIN:
    SUMMON WORK Outer WITH SEAL "test_authority"
CEASE WORK.
`

	canonicalExecuteFixture(
		t, source, "inner authorized\n",
	)
}

func TestCanonicalAuthorityDoesNotRemoveVisibility(t *testing.T) {
	source := canonicalTestHeader + `
WORK Protected
    WITH SIGIL data AS INTEGER
    SEALED BY "test_authority"
    MUST YIELD INTEGER:

    SAY: data
    BESTOW data

CEASE WORK.

WORK MAIN:
    INVISIBLE SIGIL secret BE 42

    SUMMON WORK Protected
        WITH SIGIL secret
        WITH SEAL "test_authority"
        TO YIELD SIGIL result

    SAY: result
CEASE WORK.
`

	var output bytes.Buffer

	err := ExecuteCanonical(
		source, "visibility-authority.sic", &output,
	)

	var failure *CanonicalRuntimeError

	if !errors.As(err, &failure) ||
		failure.Code != "C1-R012" ||
		output.String() != "[REDACTED]\n" {
		t.Fatalf(
			"authority changed confidentiality: %v %q",
			err, output.String(),
		)
	}
}

func TestCanonicalAuthorityRejections(t *testing.T) {
	cases := []string{
		`WORK MAIN SEALED BY "key":
CEASE WORK.`,

		`WORK Guard SEALED BY "":
CEASE WORK.
WORK MAIN:
CEASE WORK.`,

		`WORK Guard SEALED BY " key":
CEASE WORK.
WORK MAIN:
CEASE WORK.`,

		`WORK Guard:
CEASE WORK.
WORK MAIN:
SAY: 1
SUMMON WORK Guard WITH SEAL "key"
CEASE WORK.`,

		`WORK Guard SEALED BY "key":
CEASE WORK.
WORK MAIN:
SAY: 1
SIGIL credential BE 123
SUMMON WORK Guard WITH SEAL SIGIL credential
CEASE WORK.`,

		`WORK Guard SEALED BY "key":
CEASE WORK.
WORK MAIN:
SUMMON WORK Guard WITH SEAL "key" WITH SEAL "key"
CEASE WORK.`,
	}

	for _, source := range cases {
		var output bytes.Buffer

		err := ExecuteCanonical(
			canonicalTestHeader+source,
			"invalid-authority.sic",
			&output,
		)

		var diagnostic *canonical.Diagnostic

		if !errors.As(err, &diagnostic) ||
			output.Len() != 0 {
			t.Fatalf(
				"expected static rejection: %v %q",
				err, output.String(),
			)
		}
	}
}

func TestCanonicalChamberContainment(t *testing.T) {
	cases := []struct {
		name     string
		body     string
		expected string
	}{
		{
			"ordinary mutation isolation",
			`SIGIL power BE 100
CHAMBER Calibration:
    power BECOMES 250
    SAY: power
CEASE CHAMBER
SAY: power`,
			"250\n100\n",
		},
		{
			"nested containment",
			`SIGIL power BE 100
CHAMBER Outer:
    power BECOMES 200
    CHAMBER Inner:
        power BECOMES 300
        SAY: power
    CEASE CHAMBER
    SAY: power
CEASE CHAMBER
SAY: power`,
			"300\n200\n100\n",
		},
		{
			"protected inheritance",
			`INVISIBLE SIGIL secret BE 9007199254740993
CHAMBER Calibration:
    SIGIL reserve BE secret - 9007199254740983
    SAY: reserve
CEASE CHAMBER
SAY: secret`,
			"[REDACTED]\n[REDACTED]\n",
		},
		{
			"marker isolation",
			`SIGIL power BE 100
CHAMBER Calibration:
    INVISIBLE SIGIL secret BE 250
    power BECOMES secret
    SAY: power
CEASE CHAMBER
SAY: power`,
			"[REDACTED]\n100\n",
		},
		{
			"temporary replacement",
			`SIGIL power BE 100
CHAMBER Calibration:
    EPHEMERAL SIGIL power BE 250
    SAY: power
CEASE CHAMBER
SAY: power`,
			"250\n100\n",
		},
		{
			"expanded identity",
			`SIGIL power BE 9223372036854775808
CHAMBER Calibration:
    power BECOMES power + 1
    SAY: power
CEASE CHAMBER
SAY: power`,
			"9223372036854775809\n9223372036854775808\n",
		},
		{
			"nested lexical snapshot",
			`SIGIL outer BE 100
DISCERN TRUE:
    SIGIL local BE 200
    CHAMBER Calibration:
        SAY: outer
        SAY: local
        local BECOMES 300
        outer BECOMES 400
    CEASE CHAMBER
    SAY: local
CEASE DISCERN
SAY: outer`,
			"100\n200\n200\n100\n",
		},
		{
			"local binding removal",
			`CHAMBER Calibration:
    SIGIL reserve BE 35
    SAY: reserve
CEASE CHAMBER
SIGIL reserve BE 50
SAY: reserve`,
			"35\n50\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			canonicalExecuteFixture(
				t,
				canonicalFixture(tc.body),
				tc.expected,
			)
		})
	}
}

func TestCanonicalChamberReturn(t *testing.T) {
	source := canonicalTestHeader + `
WORK Compute MUST YIELD INTEGER:
    SIGIL reserve BE 35

    CHAMBER Calibration:
        reserve BECOMES reserve * 2
        BESTOW reserve
    CEASE CHAMBER

    SAY: "unreachable"
CEASE WORK.

WORK MAIN:
    SUMMON WORK Compute TO YIELD SIGIL result
    SAY: result
CEASE WORK.
`

	canonicalExecuteFixture(t, source, "70\n")
}

func TestCanonicalChamberProtectedReturn(t *testing.T) {
	source := canonicalTestHeader + `
WORK Compute MUST YIELD INTEGER:
    INVISIBLE SIGIL reserve BE 35

    CHAMBER Calibration:
        BESTOW reserve
    CEASE CHAMBER
CEASE WORK.

WORK MAIN:
    SUMMON WORK Compute TO YIELD SIGIL result
    SAY: result
CEASE WORK.
`

	var output bytes.Buffer

	err := ExecuteCanonical(
		source, "chamber-return.sic", &output,
	)

	var failure *CanonicalRuntimeError

	if !errors.As(err, &failure) ||
		failure.Code != "C1-R012" ||
		output.Len() != 0 {
		t.Fatalf(
			"protected chamber return escaped: %v %q",
			err, output.String(),
		)
	}
}

func TestCanonicalChamberFailureIsolation(t *testing.T) {
	cases := []string{
		`RAISE OMEN "contained_failure"`,
		`SAY: 1 / 0`,
	}

	for _, body := range cases {
		source := canonicalFixture(`
CHAMBER Calibration:
    power BECOMES 250
    INVISIBLE SIGIL local BE 35
    SAY: "contained effect"
    ` + body + `
CEASE CHAMBER`)

		// Internal test exposes the parent environment
		// to verify state after exceptional exit.
		manuscript, err := canonical.Parse(
			source, "failure-isolation.sic",
		)

		if err != nil {
			t.Fatal(err)
		}

		frame := newCanonicalFrame(nil)

		original := canonicalEntry(
			valueFromInt64(100),
		)

		transferSigilEntry(
			frame.sigils, "power", original,
		)

		var output bytes.Buffer

		executor := &canonicalExecutor{
			name:   "failure-isolation.sic",
			output: &output,
		}

		failed := false

		func() {
			defer func() {
				if recovered := recover(); recovered != nil {
					if _, ok := recovered.(canonicalAbort); !ok {
						panic(recovered)
					}
					failed = true
				}
			}()

			executor.instruction(
				manuscript.Works[0].Body[0],
				frame,
			)
		}()

		restored, exists := captureSigilEntry(
			frame.sigils, "power",
		)

		if !failed || !exists ||
			restored != original ||
			output.String() != "contained effect\n" {

			t.Fatal("contained failure corrupted parent state")
		}

		if _, _, exists := frame.resolve("local"); exists {
			t.Fatal("contained local binding escaped")
		}
	}
}

func TestCanonicalChamberRejections(t *testing.T) {
	cases := []string{
		`CHAMBER:
CEASE CHAMBER`,

		`CHAMBER Calibration:
CEASE DISCERN`,

		`CHAMBER Calibration:
SIGIL local BE 1
CEASE CHAMBER
SAY: local`,

		`SIGIL power BE 100
CHAMBER Calibration:
power BECOMES "wrong"
CEASE CHAMBER`,

		`SIGIL power BE 100
CHAMBER Calibration:
SIGIL power BE 200
CEASE CHAMBER`,
	}

	for _, body := range cases {
		var output bytes.Buffer

		err := ExecuteCanonical(
			canonicalFixture("SAY: 1\n"+body),
			"invalid-chamber.sic",
			&output,
		)

		var diagnostic *canonical.Diagnostic

		if !errors.As(err, &diagnostic) ||
			output.Len() != 0 {
			t.Fatalf(
				"expected static rejection: %v %q",
				err, output.String(),
			)
		}
	}
}
