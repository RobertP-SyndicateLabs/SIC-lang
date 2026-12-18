package compiler

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestCanonicalBecomesExecution(t *testing.T) {
	canonicalExecuteFixture(
		t,
		canonicalFixture(`
SIGIL capacity BE 120
SIGIL demand BE 85
capacity BECOMES capacity - demand
SAY: capacity`),
		"35\n",
	)
}

func TestCanonicalBecomesContextualIdentifier(t *testing.T) {
	canonicalExecuteFixture(
		t,
		canonicalFixture(`
SIGIL becomes BE 10
becomes BECOMES becomes + 1
becomes becomes becomes + 1
SAY: becomes`),
		"12\n",
	)
}

func TestCanonicalBecomesRetiredSpelling(t *testing.T) {
	for _, spelling := range []string{
		"SET value TO value + 1",
		"set value to value + 1",
	} {
		t.Run(spelling, func(t *testing.T) {
			var output bytes.Buffer
			err := ExecuteCanonical(
				canonicalFixture("SIGIL value BE 41\nSAY: value\n"+spelling),
				"retired-mutation.sic",
				&output,
			)
			var d *canonical.Diagnostic
			if !errors.As(err, &d) ||
				d.Code != canonical.UnexpectedToken ||
				d.Span.Start.Line != 9 ||
				d.Span.Start.Column != 1 ||
				!strings.Contains(d.Message, "BECOMES") ||
				output.Len() != 0 {
				t.Fatalf("expected migration diagnostic before effects: %v, %q", err, output.String())
			}
		})
	}
}

func TestCanonicalBecomesDomains(t *testing.T) {
	canonicalExecuteFixture(
		t,
		canonicalFixture(`
SIGIL number BE 18446744073709551617
SIGIL message BE "a"
SIGIL state BE TRUE

number BECOMES number + 1
message BECOMES message + "b"
state BECOMES NOT state

SAY: number
SAY: message
SAY: state`),
		"18446744073709551618\nab\nfalse\n",
	)
}

func TestCanonicalBecomesProtection(t *testing.T) {
	canonicalExecuteFixture(
		t,
		canonicalFixture(`
INVISIBLE SIGIL reserve BE 120
reserve BECOMES reserve - 20

SIGIL derived BE 0
derived BECOMES reserve

SAY: reserve
SAY: derived`),
		sicRedacted+"\n"+sicRedacted+"\n",
	)
}

func TestCanonicalBecomesContextualAlteration(t *testing.T) {
	source := canonicalTestHeader + `
WORK AssessReserve
    DRAWING UPON VISIBLE SIGILS
    MUST KNOW SIGIL capacity AS INTEGER TO ALTER,
              SIGIL demand AS INTEGER
    MUST YIELD INTEGER:

    capacity BECOMES capacity - demand
    BESTOW capacity

CEASE WORK.

WORK MAIN:
    SIGIL capacity BE 120
    SIGIL demand BE 85

    SUMMON WORK AssessReserve
        DRAWING UPON VISIBLE SIGILS
        TO YIELD SIGIL result

    SAY: result
    SAY: capacity
CEASE WORK.
`

	canonicalExecuteFixture(t, source, "35\n120\n")
}

func TestCanonicalBecomesRejection(t *testing.T) {
	for _, body := range []string{
		"missing BECOMES 10",
		"SIGIL n BE 10\nn BECOMES \"text\"",
		"SIGIL n BE 10\nn BECOMES",
		"SIGIL n BE 10\nn BECOME 20",
		"SIGIL n BE 10\nn BECOMES 20 BECOMES 30",
	} {
		t.Run(body, func(t *testing.T) {
			var output bytes.Buffer

			err := ExecuteCanonical(
				canonicalFixture("SAY: 1\n"+body),
				"becomes-invalid.sic",
				&output,
			)

			if err == nil || output.Len() != 0 {
				t.Fatalf(
					"expected preexecution rejection: %v, %q",
					err,
					output.String(),
				)
			}
		})
	}
}

func TestCanonicalBecomesReadOnlyRejection(t *testing.T) {
	source := canonicalTestHeader + `
WORK AssessReserve
    DRAWING UPON VISIBLE SIGILS
    MUST KNOW SIGIL capacity AS INTEGER:

    SAY: "unexpected effect"
    capacity BECOMES 0

CEASE WORK.

WORK MAIN:
    SIGIL capacity BE 120
    SUMMON WORK AssessReserve
        DRAWING UPON VISIBLE SIGILS
CEASE WORK.
`

	var output bytes.Buffer

	err := ExecuteCanonical(
		source,
		"becomes-readonly.sic",
		&output,
	)

	if err == nil || output.Len() != 0 {
		t.Fatalf(
			"expected preexecution rejection: %v, %q",
			err,
			output.String(),
		)
	}
}
