package compiler

import (
	"bytes"
	"errors"
	"io"
	"os"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

const weaveWorks = `
WORK Number MUST YIELD INTEGER:
    BESTOW 35
CEASE WORK.

WORK Twice WITH SIGIL value AS INTEGER MUST YIELD INTEGER:
    BESTOW value * 2
CEASE WORK.

WORK TextValue MUST YIELD TEXT:
    BESTOW ""
CEASE WORK.

WORK Expanded MUST YIELD INTEGER:
    BESTOW 9223372036854775808
CEASE WORK.

WORK Flag MUST YIELD BOOLEAN:
    BESTOW TRUE
CEASE WORK.

WORK Observe WITH SIGIL value AS INTEGER:
    SAY: value
CEASE WORK.

WORK Notice:
    SAY: "notice"
CEASE WORK.

WORK Guard SEALED BY "credential" MUST YIELD INTEGER:
    BESTOW 120
CEASE WORK.

WORK Fail MUST YIELD INTEGER:
    SAY: "failure reached"
    RAISE OMEN "calibration_failed"
CEASE WORK.

WORK Protected MUST YIELD INTEGER:
    INVISIBLE SIGIL secret BE 120
    BESTOW secret
CEASE WORK.

WORK InvalidOwnership MUST YIELD INTEGER:
    CHAMBER Scope:
        CLAIM CORE local
        BESTOW 35
    CEASE CHAMBER
CEASE WORK.

WORK Temporary MUST YIELD INTEGER:
    SIGIL value BE 120
    EPHEMERAL:
        EPHEMERAL SIGIL value BE 5
    CEASE EPHEMERAL
    BESTOW value
CEASE WORK.
`

func weaveFixture(body string) string {
	return canonicalTestHeader +
		weaveWorks +
		"\nWORK MAIN:\n" +
		body +
		"\nCEASE WORK.\n"
}

func TestCanonicalWeaveConvergence(t *testing.T) {
	source, err := os.ReadFile(
		"../conformance/canonical/valid/Convergence.sic",
	)

	if err != nil {
		t.Fatal(err)
	}

	var output bytes.Buffer

	err = ExecuteCanonical(
		string(source),
		"Convergence.sic",
		&output,
	)

	if err != nil {
		t.Fatal(err)
	}

	if output.String() != "35\nSTABLE\n" {
		t.Fatalf(
			"Convergence output: %q",
			output.String(),
		)
	}

	t.Log("CONVERGENCE ACTUAL OUTPUT:")
	t.Log("\n" + output.String())
	t.Log("SIC_CONVERGENCE_EXECUTION_PASS")
}

func TestCanonicalWeaveSuccess(t *testing.T) {
	cases := []struct {
		name     string
		body     string
		expected string
	}{
		{
			"sequential typed dependency",
			`WEAVE:
    SUMMON WORK Number TO YIELD SIGIL first
    SUMMON WORK Twice WITH SIGIL first TO YIELD SIGIL second
CEASE WEAVE
SAY: first
SAY: second`,
			"35\n70\n",
		},
		{
			"source ordered effects",
			`WEAVE:
    SUMMON WORK Observe WITH 1
    SUMMON WORK Observe WITH 2
    SUMMON WORK Observe WITH 3
CEASE WEAVE`,
			"1\n2\n3\n",
		},
		{
			"ordinary continuation",
			`WEAVE:
    SUMMON WORK Number TO YIELD SIGIL reserve
CEASE WEAVE
reserve BECOMES reserve + 5
SAY: reserve`,
			"40\n",
		},
		{
			"discard result",
			`WEAVE:
    SUMMON WORK Number
    SUMMON WORK Notice
CEASE WEAVE`,
			"notice\n",
		},
		{
			"empty text result",
			`WEAVE:
    SUMMON WORK TextValue TO YIELD SIGIL empty
CEASE WEAVE
SAY: empty`,
			"\n",
		},
		{
			"expanded integer transfer",
			`WEAVE:
    SUMMON WORK Expanded TO YIELD SIGIL large
    SUMMON WORK Twice WITH SIGIL large TO YIELD SIGIL result
CEASE WEAVE
SAY: result`,
			"18446744073709551616\n",
		},
		{
			"boolean transfer",
			`WEAVE:
    SUMMON WORK Flag TO YIELD SIGIL ready
CEASE WEAVE
DISCERN ready:
    SAY: "ready"
CEASE DISCERN`,
			"ready\n",
		},
		{
			"successive coordination",
			`WEAVE:
    SUMMON WORK Number TO YIELD SIGIL first
CEASE WEAVE
WEAVE:
    SUMMON WORK Twice WITH SIGIL first TO YIELD SIGIL second
CEASE WEAVE
SAY: second`,
			"70\n",
		},
		{
			"case insensitive vocabulary",
			`weave:
    summon work Number to yield sigil result
cease weave
SAY: result`,
			"35\n",
		},
		{
			"explicit seal",
			`WEAVE:
    SUMMON WORK Guard
        WITH SEAL "credential"
        TO YIELD SIGIL result
CEASE WEAVE
SAY: result`,
			"120\n",
		},
		{
			"protected seal",
			`INVISIBLE SIGIL credential BE "credential"
WEAVE:
    SUMMON WORK Guard
        WITH SEAL SIGIL credential
        TO YIELD SIGIL result
CEASE WEAVE
SAY: result
SAY: credential`,
			"120\n[REDACTED]\n",
		},
		{
			"lifetime restoration",
			`WEAVE:
    SUMMON WORK Temporary TO YIELD SIGIL result
CEASE WEAVE
SAY: result`,
			"120\n",
		},
		{
			"chamber ownership preserved",
			`CHAMBER Scope:
    CLAIM CORE local
    WEAVE:
        SUMMON WORK Number TO YIELD SIGIL result
    CEASE WEAVE
    RELEASE CORE local
    SAY: result
CEASE CHAMBER`,
			"35\n",
		},
		{
			"enclosing temporary value",
			`SIGIL value BE 120
EPHEMERAL:
    EPHEMERAL SIGIL value BE 5
    WEAVE:
        SUMMON WORK Twice
            WITH SIGIL value
            TO YIELD SIGIL result
    CEASE WEAVE
    SAY: result
CEASE EPHEMERAL
SAY: value`,
			"10\n120\n",
		},
		{
			"conditional coordination",
			`DISCERN TRUE:
    WEAVE:
        SUMMON WORK Number TO YIELD SIGIL result
    CEASE WEAVE
    SAY: result
CEASE DISCERN`,
			"35\n",
		},
		{
			"iterative coordination",
			`SIGIL counter BE 0
REPEAT WHILE counter IS LESS THAN 3:
    WEAVE:
        SUMMON WORK Twice
            WITH SIGIL counter
            TO YIELD SIGIL result
    CEASE WEAVE
    SAY: result
    counter BECOMES counter + 1
CEASE REPEAT`,
			"0\n2\n4\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			canonicalExecuteFixture(
				t,
				weaveFixture(tc.body),
				tc.expected,
			)
		})
	}
}

func TestCanonicalWeaveFailure(t *testing.T) {
	cases := []struct {
		name     string
		body     string
		expected string
		code     string
	}{
		{
			"named failure stops later undertaking",
			`WEAVE:
    SUMMON WORK Observe WITH 1
    SUMMON WORK Fail TO YIELD SIGIL result
    SUMMON WORK Notice
CEASE WEAVE
SAY: "unreachable"`,
			"1\nfailure reached\n",
			"C1-R008",
		},
		{
			"authority denial",
			`WEAVE:
    SUMMON WORK Observe WITH 1
    SUMMON WORK Guard TO YIELD SIGIL result
    SUMMON WORK Notice
CEASE WEAVE`,
			"1\n",
			"C1-R013",
		},
		{
			"protected return denial",
			`WEAVE:
    SUMMON WORK Protected TO YIELD SIGIL result
    SUMMON WORK Notice
CEASE WEAVE`,
			"",
			"C1-R012",
		},
		{
			"ownership failure prevents capture",
			`WEAVE:
    SUMMON WORK InvalidOwnership TO YIELD SIGIL result
    SUMMON WORK Notice
CEASE WEAVE`,
			"",
			"C1-R017",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var output bytes.Buffer

			err := ExecuteCanonical(
				weaveFixture(tc.body),
				"weave_failure.sic",
				&output,
			)

			var failure *CanonicalRuntimeError

			if !errors.As(err, &failure) ||
				failure.Code != tc.code {
				t.Fatalf("incorrect failure: %v", err)
			}

			if output.String() != tc.expected {
				t.Fatalf(
					"incorrect effects: %q",
					output.String(),
				)
			}
		})
	}
}

func TestCanonicalWeaveRecovery(t *testing.T) {
	canonicalExecuteFixture(
		t,
		weaveFixture(`
SIGIL recoveryCount BE 0

OMEN "calibration_failed":
    WEAVE:
        SUMMON WORK Observe WITH 35
        SUMMON WORK Fail TO YIELD SIGIL result
        SUMMON WORK Notice
    CEASE WEAVE
FALLS TO RUIN:
    recoveryCount BECOMES recoveryCount + 1
    SIGIL result BE 120
    SAY: result
CEASE OMEN

SAY: recoveryCount
`),
		"35\nfailure reached\n120\n1\n",
	)
}

func TestCanonicalWeaveReturnBoundary(t *testing.T) {
	source := canonicalTestHeader + weaveWorks + `
WORK Compute MUST YIELD INTEGER:
    WEAVE:
        SUMMON WORK Number TO YIELD SIGIL reserve
        SUMMON WORK Twice
            WITH SIGIL reserve
            TO YIELD SIGIL result
    CEASE WEAVE

    BESTOW result
CEASE WORK.

WORK MAIN:
    SUMMON WORK Compute TO YIELD SIGIL result
    SAY: result
CEASE WORK.
`

	canonicalExecuteFixture(t, source, "70\n")
}

func TestCanonicalWeaveStaticRejections(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{
			"empty coordination",
			`WEAVE:
CEASE WEAVE`,
		},
		{
			"incorrect closure",
			`WEAVE:
    SUMMON WORK Notice
CEASE CHOIR`,
		},
		{
			"legacy closure",
			`WEAVE:
    SUMMON WORK Notice
ENDWEAVE`,
		},
		{
			"ordinary declaration",
			`WEAVE:
    SIGIL value BE 35
CEASE WEAVE`,
		},
		{
			"direct communication",
			`WEAVE:
    SAY: 35
CEASE WEAVE`,
		},
		{
			"direct return",
			`WEAVE:
    BESTOW 35
CEASE WEAVE`,
		},
		{
			"nested coordination",
			`WEAVE:
    SUMMON WORK Notice
    WEAVE:
        SUMMON WORK Notice
    CEASE WEAVE
CEASE WEAVE`,
		},
		{
			"duplicate captures",
			`WEAVE:
    SUMMON WORK Number TO YIELD SIGIL result
    SUMMON WORK Number TO YIELD SIGIL result
CEASE WEAVE`,
		},
		{
			"existing destination",
			`SIGIL result BE 120
WEAVE:
    SUMMON WORK Number TO YIELD SIGIL result
CEASE WEAVE`,
		},
		{
			"forward result dependency",
			`WEAVE:
    SUMMON WORK Twice
        WITH SIGIL later
        TO YIELD SIGIL result
    SUMMON WORK Number TO YIELD SIGIL later
CEASE WEAVE`,
		},
		{
			"incorrect dependency type",
			`WEAVE:
    SUMMON WORK TextValue TO YIELD SIGIL value
    SUMMON WORK Twice WITH SIGIL value
CEASE WEAVE`,
		},
		{
			"capture without return contract",
			`WEAVE:
    SUMMON WORK Notice TO YIELD SIGIL result
CEASE WEAVE`,
		},
		{
			"unknown undertaking",
			`WEAVE:
    SUMMON WORK Unknown
CEASE WEAVE`,
		},
		{
			"chamber capture escape",
			`CHAMBER Scope:
    WEAVE:
        SUMMON WORK Number TO YIELD SIGIL result
    CEASE WEAVE
CEASE CHAMBER
SAY: result`,
		},
		{
			"conditional capture escape",
			`DISCERN TRUE:
    WEAVE:
        SUMMON WORK Number TO YIELD SIGIL result
    CEASE WEAVE
CEASE DISCERN
SAY: result`,
		},
		{
			"temporary scope capture escape",
			`EPHEMERAL:
    WEAVE:
        SUMMON WORK Number TO YIELD SIGIL result
    CEASE WEAVE
CEASE EPHEMERAL
SAY: result`,
		},
		{
			"protected passage capture escape",
			`OMEN "failure":
    WEAVE:
        SUMMON WORK Number TO YIELD SIGIL result
    CEASE WEAVE
FALLS TO RUIN:
    SAY: result
CEASE OMEN`,
		},
		{
			"seal supplied to unsealed undertaking",
			`WEAVE:
    SUMMON WORK Number WITH SEAL "credential"
CEASE WEAVE`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var output bytes.Buffer

			err := ExecuteCanonical(
				weaveFixture(
					"SAY: 999\n"+tc.body,
				),
				"invalid_weave.sic",
				&output,
			)

			var diagnostic *canonical.Diagnostic

			if !errors.As(err, &diagnostic) ||
				output.Len() != 0 {
				t.Fatalf(
					"invalid coordination executed: %v %q",
					err,
					output.String(),
				)
			}
		})
	}
}

func TestCanonicalWeaveMissingReturn(t *testing.T) {
	source := canonicalTestHeader + weaveWorks + `
WORK Missing MUST YIELD INTEGER:
    WEAVE:
        SUMMON WORK Number TO YIELD SIGIL result
    CEASE WEAVE
CEASE WORK.

WORK MAIN:
    SAY: 999
    SUMMON WORK Missing
CEASE WORK.
`

	var output bytes.Buffer

	err := ExecuteCanonical(
		source,
		"missing_return.sic",
		&output,
	)

	var diagnostic *canonical.Diagnostic

	if !errors.As(err, &diagnostic) ||
		diagnostic.Code != canonical.MissingReturn ||
		output.Len() != 0 {
		t.Fatalf(
			"return obligation bypassed: %v %q",
			err,
			output.String(),
		)
	}
}

func BenchmarkCanonicalConvergenceExecution(b *testing.B) {
	data, err := os.ReadFile(
		"../conformance/canonical/valid/Convergence.sic",
	)

	if err != nil {
		b.Fatal(err)
	}

	source := string(data)

	b.SetBytes(int64(len(source)))
	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		if err := ExecuteCanonical(
			source,
			"Convergence.sic",
			io.Discard,
		); err != nil {
			b.Fatal(err)
		}
	}
}
