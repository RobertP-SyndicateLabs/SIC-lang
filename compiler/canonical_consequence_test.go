package compiler

import (
	"bytes"
	"errors"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestCanonicalConsequenceRecovery(t *testing.T) {
	cases := []struct {
		name     string
		body     string
		expected string
	}{
		{
			"normal completion",
			`OMEN "failure":
    SAY: "normal"
FALLS TO RUIN:
    SAY: "unexpected"
CEASE OMEN
SAY: "continued"`,
			"normal\ncontinued\n",
		},
		{
			"matching recovery",
			`OMEN "failure":
    SAY: "before"
    RAISE OMEN "failure"
    SAY: "unreachable"
FALLS TO RUIN:
    SAY: "recovered"
CEASE OMEN
SAY: "continued"`,
			"before\nrecovered\ncontinued\n",
		},
		{
			"ordinary mutation persists",
			`SIGIL capacity BE 120
OMEN "failure":
    capacity BECOMES 35
    RAISE OMEN "failure"
FALLS TO RUIN:
    SAY: capacity
CEASE OMEN
SAY: capacity`,
			"35\n35\n",
		},
		{
			"temporary restoration before recovery",
			`SIGIL capacity BE 120
OMEN "failure":
    EPHEMERAL SIGIL capacity BE 5
    SAY: capacity
    RAISE OMEN "failure"
FALLS TO RUIN:
    SAY: capacity
CEASE OMEN
SAY: capacity`,
			"5\n120\n120\n",
		},
		{
			"visibility metadata restoration",
			`SIGIL capacity BE 120
OMEN "failure":
    INVISIBLE EPHEMERAL SIGIL capacity BE 5
    SAY: capacity
    RAISE OMEN "failure"
FALLS TO RUIN:
    SAY: capacity
CEASE OMEN`,
			"[REDACTED]\n120\n",
		},
		{
			"protected predecessor",
			`INVISIBLE SIGIL capacity BE 120
OMEN "failure":
    EPHEMERAL SIGIL capacity BE 5
    RAISE OMEN "failure"
FALLS TO RUIN:
    SAY: capacity
CEASE OMEN`,
			"[REDACTED]\n",
		},
		{
			"expanded integer restoration",
			`SIGIL capacity BE 9223372036854775808
OMEN "failure":
    EPHEMERAL SIGIL capacity BE capacity + 1
    SAY: capacity
    RAISE OMEN "failure"
FALLS TO RUIN:
    SAY: capacity
CEASE OMEN`,
			"9223372036854775809\n9223372036854775808\n",
		},
		{
			"normal lifetime restoration",
			`SIGIL capacity BE 120
OMEN "failure":
    EPHEMERAL SIGIL capacity BE 5
    SAY: capacity
FALLS TO RUIN:
    SAY: "unexpected"
CEASE OMEN
SAY: capacity`,
			"5\n120\n",
		},
		{
			"nearest matching handler",
			`OMEN "failure":
    OMEN "failure":
        RAISE OMEN "failure"
    FALLS TO RUIN:
        SAY: "inner"
    CEASE OMEN
    SAY: "outer continued"
FALLS TO RUIN:
    SAY: "unexpected"
CEASE OMEN`,
			"inner\nouter continued\n",
		},
		{
			"unmatched inner handler",
			`OMEN "outer":
    OMEN "inner":
        RAISE OMEN "outer"
    FALLS TO RUIN:
        SAY: "unexpected"
    CEASE OMEN
FALLS TO RUIN:
    SAY: "outer recovered"
CEASE OMEN`,
			"outer recovered\n",
		},
		{
			"recovery failure propagation",
			`OMEN "outer":
    OMEN "inner":
        RAISE OMEN "inner"
    FALLS TO RUIN:
        RAISE OMEN "outer"
    CEASE OMEN
FALLS TO RUIN:
    SAY: "outer recovered"
CEASE OMEN`,
			"outer recovered\n",
		},
		{
			"chamber failure isolation",
			`SIGIL capacity BE 120
OMEN "failure":
    CHAMBER Calibration:
        CLAIM CORE calibration
        capacity BECOMES 5
        SAY: capacity
        RAISE OMEN "failure"
    CEASE CHAMBER
FALLS TO RUIN:
    SAY: capacity
CEASE OMEN
CHAMBER Calibration:
    CLAIM CORE calibration
    RELEASE CORE calibration
    SAY: "ownership available"
CEASE CHAMBER`,
			"5\n120\nownership available\n",
		},
		{
			"enclosing ownership preserved",
			`CHAMBER Calibration:
    CLAIM CORE calibration
    OMEN "failure":
        RAISE OMEN "failure"
    FALLS TO RUIN:
        RELEASE CORE calibration
        SAY: "released"
    CEASE OMEN
CEASE CHAMBER`,
			"released\n",
		},
		{
			"branch local declarations",
			`OMEN "failure":
    SIGIL local BE 5
    RAISE OMEN "failure"
FALLS TO RUIN:
    SIGIL local BE 35
    SAY: local
CEASE OMEN
SIGIL local BE 120
SAY: local`,
			"35\n120\n",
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

func TestCanonicalConsequenceInvocation(t *testing.T) {
	source := canonicalTestHeader + `
WORK Calibrate MUST YIELD INTEGER:
    RAISE OMEN "failure"
CEASE WORK.

WORK MAIN:
    OMEN "failure":
        SUMMON WORK Calibrate TO YIELD SIGIL result
        SAY: result
    FALLS TO RUIN:
        SIGIL result BE 35
        SAY: result
    CEASE OMEN
CEASE WORK.
`

	canonicalExecuteFixture(t, source, "35\n")
}

func TestCanonicalConsequenceAuthority(t *testing.T) {
	source := canonicalTestHeader + `
WORK Guard SEALED BY "credential":
    SAY: "unexpected"
CEASE WORK.

WORK MAIN:
    OMEN "sealed_work":
        SUMMON WORK Guard
    FALLS TO RUIN:
        SAY: "denied"
    CEASE OMEN
CEASE WORK.
`

	canonicalExecuteFixture(t, source, "denied\n")
}

func TestCanonicalConsequenceReturn(t *testing.T) {
	cases := []struct {
		name     string
		body     string
		expected string
	}{
		{
			"protected return",
			"BESTOW 35",
			"35\n",
		},
		{
			"recovery return",
			`RAISE OMEN "failure"`,
			"120\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := canonicalTestHeader + `
WORK Compute MUST YIELD INTEGER:
    OMEN "failure":
        ` + tc.body + `
    FALLS TO RUIN:
        BESTOW 120
    CEASE OMEN
CEASE WORK.

WORK MAIN:
    SUMMON WORK Compute TO YIELD SIGIL result
    SAY: result
CEASE WORK.
`

			canonicalExecuteFixture(
				t, source, tc.expected,
			)
		})
	}
}

func TestCanonicalConsequencePropagation(t *testing.T) {
	cases := []struct {
		name string
		body string
		code string
		omen string
	}{
		{
			"unmatched",
			`OMEN "expected":
    RAISE OMEN "actual"
FALLS TO RUIN:
    SAY: "unexpected"
CEASE OMEN`,
			"C1-R008", "actual",
		},
		{
			"case sensitive",
			`OMEN "Failure":
    RAISE OMEN "failure"
FALLS TO RUIN:
    SAY: "unexpected"
CEASE OMEN`,
			"C1-R008", "failure",
		},
		{
			"handler does not catch itself",
			`OMEN "failure":
    RAISE OMEN "failure"
FALLS TO RUIN:
    RAISE OMEN "failure"
CEASE OMEN`,
			"C1-R008", "failure",
		},
		{
			"arithmetic failure",
			`OMEN "failure":
    SAY: 1 / 0
FALLS TO RUIN:
    SAY: "unexpected"
CEASE OMEN`,
			"C1-R010", "",
		},
		{
			"ownership failure",
			`OMEN "failure":
    CHAMBER Calibration:
        CLAIM CORE calibration
    CEASE CHAMBER
FALLS TO RUIN:
    SAY: "unexpected"
CEASE OMEN`,
			"C1-R017", "",
		},
		{
			"resource exhaustion",
			`OMEN "failure":
    REPEAT WHILE TRUE:
    CEASE REPEAT
FALLS TO RUIN:
    SAY: "unexpected"
CEASE OMEN`,
			"C1-R001", "",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var output bytes.Buffer

			err := ExecuteCanonical(
				canonicalFixture(tc.body),
				"propagation.sic",
				&output,
			)

			var failure *CanonicalRuntimeError

			if !errors.As(err, &failure) ||
				failure.Code != tc.code ||
				output.Len() != 0 {
				t.Fatalf(
					"incorrect propagation: %v %q",
					err, output.String(),
				)
			}

			var omen *CanonicalOmen

			if tc.omen != "" {
				if !errors.As(err, &omen) ||
					omen.Name != tc.omen {
					t.Fatalf(
						"lost consequence identity: %v",
						err,
					)
				}
			} else if errors.As(err, &omen) {
				t.Fatal("ordinary failure became OMEN")
			}
		})
	}
}

func TestCanonicalConsequenceStaticRejections(t *testing.T) {
	cases := []string{
		`OMEN "failure":
CEASE OMEN`,

		`OMEN "failure":
FALLS TO RUIN:
CEASE WORK`,

		`OMEN failure:
FALLS TO RUIN:
CEASE OMEN`,

		`OMEN "failure":
FALLS_TO_RUIN:
CEASE OMEN`,

		`FALLS TO RUIN:
SAY: 35`,

		`OMEN "failure":
    SIGIL local BE 35
FALLS TO RUIN:
    SAY: local
CEASE OMEN`,

		`OMEN "failure":
FALLS TO RUIN:
    SIGIL local BE 35
CEASE OMEN
SAY: local`,

		`OMEN "failure":
FALLS TO RUIN:
    EPHEMERAL SIGIL local BE 35
CEASE OMEN`,
	}

	for _, body := range cases {
		var output bytes.Buffer

		err := ExecuteCanonical(
			canonicalFixture("SAY: 1\n"+body),
			"invalid-consequence.sic",
			&output,
		)

		var diagnostic *canonical.Diagnostic

		if !errors.As(err, &diagnostic) ||
			output.Len() != 0 {
			t.Fatalf(
				"invalid manuscript executed: %v %q",
				err, output.String(),
			)
		}
	}
}

type consequencePanicWriter struct{}

func (consequencePanicWriter) Write(
	data []byte,
) (int, error) {
	panic("unexpected implementation panic")
}

func TestCanonicalConsequenceDoesNotSwallowPanic(t *testing.T) {
	defer func() {
		if recovered := recover(); recovered != "unexpected implementation panic" {
			t.Fatalf(
				"unexpected panic outcome: %v",
				recovered,
			)
		}
	}()

	_ = ExecuteCanonical(
		canonicalFixture(`
OMEN "failure":
    SAY: 35
FALLS TO RUIN:
    SAY: "unexpected"
CEASE OMEN`),
		"panic.sic",
		consequencePanicWriter{},
	)
}

func TestCanonicalConsequenceSharedIdentity(t *testing.T) {
	if !omenIdentityMatches("failure", "failure") {
		t.Fatal("matching identity rejected")
	}

	if omenIdentityMatches("failure", "Failure") {
		t.Fatal("case distinction lost")
	}

	if omenIdentityMatches("failure", "other") {
		t.Fatal("unmatched identity accepted")
	}
}
