package compiler

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestCanonicalGovernanceVisibility(t *testing.T) {
	cases := []struct {
		name     string
		body     string
		expected string
	}{
		{
			"direct text",
			`INVISIBLE SIGIL secret BE "example"
SAY: secret`,
			"[REDACTED]\n",
		},
		{
			"derived text",
			`INVISIBLE SIGIL secret BE "example"
SIGIL derived BE secret + "_suffix"
SAY: derived`,
			"[REDACTED]\n",
		},
		{
			"exact integer",
			`INVISIBLE SIGIL power BE 9007199254740993
SIGIL result BE power - 9007199254740983
SAY: result`,
			"[REDACTED]\n",
		},
		{
			"sticky visibility",
			`INVISIBLE SIGIL secret BE 100
secret BECOMES 200
SAY: secret`,
			"[REDACTED]\n",
		},
		{
			"mutation propagation",
			`INVISIBLE SIGIL secret BE 100
SIGIL public BE 0
public BECOMES secret + 1
SAY: public`,
			"[REDACTED]\n",
		},
		{
			"unary propagation",
			`INVISIBLE SIGIL secret BE TRUE
SAY: NOT secret`,
			"[REDACTED]\n",
		},
		{
			"comparison propagation",
			`INVISIBLE SIGIL secret BE 100
SAY: secret EQUALS 100`,
			"[REDACTED]\n",
		},
		{
			"short circuit",
			`INVISIBLE SIGIL secret BE TRUE
SAY: FALSE AND secret
SAY: TRUE OR secret
SAY: TRUE AND secret`,
			"false\ntrue\n[REDACTED]\n",
		},
		{
			"independent public expression",
			`INVISIBLE SIGIL secret BE 100
SAY: secret
SAY: 35`,
			"[REDACTED]\n35\n",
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

func TestCanonicalGovernanceInvocation(t *testing.T) {
	source := canonicalTestHeader + `
WORK Observe WITH SIGIL input AS INTEGER:
    SAY: input
    SAY: input + 1
CEASE WORK.

WORK MAIN:
    INVISIBLE SIGIL secret BE 35
    SUMMON WORK Observe WITH SIGIL secret
    SAY: 10
CEASE WORK.
`

	canonicalExecuteFixture(
		t, source,
		"[REDACTED]\n[REDACTED]\n10\n",
	)
}

func TestCanonicalGovernanceProtectedReturn(t *testing.T) {
	source := canonicalTestHeader + `
WORK Assess MUST YIELD INTEGER:
    INVISIBLE SIGIL secret BE 35
    BESTOW secret
CEASE WORK.

WORK MAIN:
    SAY: "before"
    SUMMON WORK Assess TO YIELD SIGIL result
    SAY: result
CEASE WORK.
`

	var output bytes.Buffer

	err := ExecuteCanonical(
		source, "protected.sic", &output,
	)

	var failure *CanonicalRuntimeError

	if !errors.As(err, &failure) ||
		failure.Code != "C1-R012" ||
		output.String() != "before\n" {
		t.Fatalf(
			"protected result boundary failed: %v %q",
			err, output.String(),
		)
	}
}

func TestCanonicalGovernanceLifetime(t *testing.T) {
	cases := []struct {
		name     string
		body     string
		expected string
	}{
		{
			"replacement",
			`SIGIL power BE 100
EPHEMERAL:
    EPHEMERAL SIGIL power BE 250
    SAY: power
CEASE EPHEMERAL
SAY: power`,
			"250\n100\n",
		},
		{
			"first predecessor",
			`SIGIL power BE 100
EPHEMERAL:
    EPHEMERAL SIGIL power BE 250
    EPHEMERAL SIGIL power BE 300
    SAY: power
CEASE EPHEMERAL
SAY: power`,
			"300\n100\n",
		},
		{
			"nested restoration",
			`SIGIL power BE 100
EPHEMERAL:
    EPHEMERAL SIGIL power BE 250
    EPHEMERAL:
        EPHEMERAL SIGIL power BE 300
        SAY: power
    CEASE EPHEMERAL
    SAY: power
CEASE EPHEMERAL
SAY: power`,
			"300\n250\n100\n",
		},
		{
			"new binding removal",
			`EPHEMERAL:
    EPHEMERAL SIGIL power BE 250
    SAY: power
CEASE EPHEMERAL
SIGIL power BE 100
SAY: power`,
			"250\n100\n",
		},
		{
			"ordinary mutation persists",
			`SIGIL power BE 100
SIGIL ordinary BE 10
EPHEMERAL:
    EPHEMERAL SIGIL power BE 250
    ordinary BECOMES 20
CEASE EPHEMERAL
SAY: power
SAY: ordinary`,
			"100\n20\n",
		},
		{
			"expanded integer restoration",
			`SIGIL power BE 9223372036854775808
EPHEMERAL:
    EPHEMERAL SIGIL power BE 1
CEASE EPHEMERAL
SAY: power`,
			"9223372036854775808\n",
		},
		{
			"direct work lifetime",
			`EPHEMERAL SIGIL power BE 100
SAY: power`,
			"100\n",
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

func TestCanonicalGovernanceCombined(t *testing.T) {
	canonicalExecuteFixture(
		t,
		canonicalFixture(`
SIGIL power BE 100

EPHEMERAL:
    EPHEMERAL INVISIBLE SIGIL power BE 250
    SAY: power

    EPHEMERAL:
        INVISIBLE EPHEMERAL SIGIL power BE 300
        SAY: power
    CEASE EPHEMERAL

    SAY: power
CEASE EPHEMERAL

SAY: power`),
		"[REDACTED]\n[REDACTED]\n[REDACTED]\n100\n",
	)
}

func TestCanonicalGovernanceProtectedPredecessor(
	t *testing.T,
) {
	canonicalExecuteFixture(
		t,
		canonicalFixture(`
INVISIBLE SIGIL power BE 100

EPHEMERAL:
    EPHEMERAL SIGIL power BE 250
    SAY: power
CEASE EPHEMERAL

SAY: power`),
		"[REDACTED]\n[REDACTED]\n",
	)
}

func TestCanonicalGovernanceCleanup(t *testing.T) {
	cases := []struct {
		name  string
		body  string
		fails bool
	}{
		{
			"normal completion",
			"",
			false,
		},
		{
			"explicit return",
			"BESTOW power",
			false,
		},
		{
			"omen",
			`RAISE OMEN "stop"`,
			true,
		},
		{
			"arithmetic failure",
			"SAY: 1 / 0",
			true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := canonicalTestHeader +
				"WORK MAIN:\n" +
				"EPHEMERAL:\n" +
				"EPHEMERAL SIGIL power BE 250\n" +
				"EPHEMERAL INVISIBLE SIGIL local BE 20\n" +
				"ordinary BECOMES 99\n" +
				tc.body +
				"\nCEASE EPHEMERAL\nCEASE WORK.\n"

			// Parse deliberately: this internal fixture
			// exercises cleanup independently of Check's
			// entry-point return restrictions.
			manuscript, err := canonical.Parse(
				source, "cleanup.sic",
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

			transferSigilEntry(
				frame.sigils,
				"ordinary",
				canonicalEntry(valueFromInt64(10)),
			)

			executor := &canonicalExecutor{
				name:   "cleanup.sic",
				output: io.Discard,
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

			if failed != tc.fails {
				t.Fatal("unexpected execution disposition")
			}

			restored, exists := captureSigilEntry(
				frame.sigils, "power",
			)

			if !exists ||
				restored != original ||
				isInvisibleSigil(frame.sigils, "power") {
				t.Fatal("predecessor identity not restored")
			}

			if _, _, exists := frame.resolve("local"); exists {
				t.Fatal("temporary local binding escaped")
			}

			ordinary, _ := captureSigilEntry(
				frame.sigils, "ordinary",
			)

			if ordinary.text() != "99" {
				t.Fatal("ordinary effect incorrectly rolled back")
			}
		})
	}
}

func TestCanonicalGovernanceRejections(t *testing.T) {
	cases := []string{
		`INVISIBLE INVISIBLE SIGIL x BE 1`,
		`EPHEMERAL EPHEMERAL SIGIL x BE 1`,
		`INVISIBLE EPHEMERAL:
CEASE EPHEMERAL`,
		`SIGIL __SIC_META_INVISIBLE__secret BE 1`,
		`SIGIL __sic_reserved BE 1`,
		`SIGIL x BE 1
EPHEMERAL SIGIL x BE "wrong"`,
		`DISCERN TRUE:
    EPHEMERAL SIGIL x BE 1
CEASE DISCERN`,
		`EPHEMERAL:
    EPHEMERAL SIGIL x BE 1
CEASE EPHEMERAL
SAY: x`,
		`SIGIL x BE 1
INVISIBLE SIGIL x BE 2`,
		`EPHEMERAL:
    SAY: 1
CEASE DISCERN`,
	}

	for _, body := range cases {
		var output bytes.Buffer

		err := ExecuteCanonical(
			canonicalFixture("SAY: 1\n"+body),
			"invalid-governance.sic",
			&output,
		)

		var diagnostic *canonical.Diagnostic

		if !errors.As(err, &diagnostic) ||
			output.Len() != 0 {
			t.Fatalf(
				"expected rejection before effects: %v %q",
				err, output.String(),
			)
		}
	}
}
