package compiler

import (
	"bytes"
	"errors"
	"testing"
)

func TestCanonicalOmenPresenceScope(t *testing.T) {
	canonicalExecuteFixture(t, canonicalFixture(`
SAY: OMEN "outer" IS PRESENT
OMEN "outer":
    SAY: OMEN "outer" IS PRESENT
    RAISE OMEN "outer"
FALLS TO RUIN:
    DISCERN OMEN "outer" IS PRESENT:
        SAY: "recovering"
    OTHERWISE:
        SAY: "unexpected"
    CEASE DISCERN
    OMEN "inner":
        RAISE OMEN "inner"
    FALLS TO RUIN:
        SAY: OMEN "outer" IS PRESENT
        SAY: OMEN "inner" IS PRESENT
        SAY: OMEN "INNER" IS PRESENT
    CEASE OMEN
    SAY: OMEN "inner" IS PRESENT
CEASE OMEN
SAY: OMEN "outer" IS PRESENT
`), "false\nfalse\nrecovering\ntrue\ntrue\nfalse\nfalse\nfalse\n")
}

func TestCanonicalOmenPresenceWorkIsolation(t *testing.T) {
	source := canonicalTestHeader + `
WORK Probe MUST YIELD TRUTH:
    BESTOW OMEN "failure" IS PRESENT
CEASE WORK.
WORK MAIN:
    OMEN "failure":
        RAISE OMEN "failure"
    FALLS TO RUIN:
        SUMMON WORK Probe TO YIELD SIGIL state
        SAY: state
        SAY: OMEN "failure" IS PRESENT
    CEASE OMEN
CEASE WORK.
`
	canonicalExecuteFixture(t, source, "false\ntrue\n")
}

func TestCanonicalOmenPresenceUnmatched(t *testing.T) {
	var output bytes.Buffer
	err := ExecuteCanonical(canonicalFixture(`
OMEN "other":
    RAISE OMEN "failure"
FALLS TO RUIN:
    SAY: OMEN "failure" IS PRESENT
CEASE OMEN
`), "omen.sic", &output)
	var consequence *CanonicalOmen
	if !errors.As(err, &consequence) || consequence.Name != "failure" || output.Len() != 0 {
		t.Fatal("unmatched consequence altered", err)
	}
}
