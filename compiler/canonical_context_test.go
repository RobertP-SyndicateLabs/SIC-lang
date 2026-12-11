package compiler

import (
	"bytes"
	"errors"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestCanonicalContextRealizationIdentity(t *testing.T) {
	for _, protect := range []bool{false, true} {
		caller := newCanonicalFrame(nil)
		child := newCanonicalFrame(nil)
		typed := valueFromInteger(summonOutcomeInteger(t, "18446744073709551616"))
		storeSigilBinding(caller.sigils, "capacity", sigilEntry{
			canonical:        &typed,
			responseEligible: true,
		}, protect)
		storeSigilBinding(caller.sigils, "unrelated", sigilEntry{raw: "private"}, true)
		before := captureSigilBinding(caller.sigils, "capacity")
		work := &canonical.Undertaking{
			Context: []canonical.Parameter{{Name: "capacity", Type: "INTEGER"}},
		}
		executor := &canonicalExecutor{}
		executor.realizeInvocationContext(child, newCanonicalFrame(caller), work,
			[]canonical.ContextReference{{Name: "capacity"}}, canonical.Span{})

		got := captureSigilBinding(child.sigils, "capacity")
		if !got.existed || got.entry.canonical != &typed ||
			got.hadInvisible != protect || got.entry.responseEligible ||
			!child.context["capacity"] {
			t.Fatal("context representation or classification changed")
		}
		if _, exists := captureSigilEntry(child.sigils, "unrelated"); exists {
			t.Fatal("undeclared context escaped")
		}
		if child.parent != nil || child.coreFrame() != nil || child.temporary != nil {
			t.Fatal("caller execution state was inherited")
		}
		if captureSigilBinding(caller.sigils, "capacity") != before {
			t.Fatal("caller binding changed")
		}

		snapshot := canonicalContextSnapshot(newCanonicalFrame(child))
		if !snapshot["capacity"] {
			t.Fatal("detached snapshot lost contextual classification")
		}
		delete(snapshot, "capacity")
		if !child.context["capacity"] {
			t.Fatal("snapshot aliases original classification")
		}
	}
}

func TestCanonicalContextRealizationRejectsInvalidSelection(t *testing.T) {
	cases := []struct {
		name       string
		context    []canonical.Parameter
		selections []canonical.ContextReference
		raw        bool
		code       string
	}{
		{"Missing", []canonical.Parameter{{Name: "capacity", Type: "INTEGER"}}, nil, false, "C1-R005"},
		{"WrongName", []canonical.Parameter{{Name: "capacity", Type: "INTEGER"}}, []canonical.ContextReference{{Name: "other"}}, false, "C1-R005"},
		{"WrongDomain", []canonical.Parameter{{Name: "capacity", Type: "TEXT"}}, []canonical.ContextReference{{Name: "capacity"}}, false, "C1-R003"},
		{"Raw", []canonical.Parameter{{Name: "capacity", Type: "INTEGER"}}, []canonical.ContextReference{{Name: "capacity"}}, true, "C1-R004"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			caller := newCanonicalFrame(nil)
			if tc.raw {
				writeSigilEntry(caller.sigils, "capacity", "42")
			} else {
				writeSigilInteger(caller.sigils, "capacity", integerFromInt64(42))
			}
			executor := &canonicalExecutor{}
			defer func() {
				failure, ok := recover().(canonicalAbort)
				if !ok || failure.err.Code != tc.code {
					t.Fatalf("expected contextual failure %s, got %#v", tc.code, failure)
				}
			}()
			executor.realizeInvocationContext(newCanonicalFrame(nil), caller,
				&canonical.Undertaking{Context: tc.context}, tc.selections, canonical.Span{})
		})
	}
}

func TestCanonicalDrawingUponExecution(t *testing.T) {
	cases := []struct {
		name     string
		works    string
		body     string
		expected string
	}{
		{
			"Selective",
			`WORK Assess WITH SIGIL demand AS INTEGER
    DRAWING UPON SIGIL capacity AS INTEGER
    MUST YIELD INTEGER:
    BESTOW capacity - demand
CEASE WORK.
`,
			`SIGIL capacity BE 120
SIGIL demand BE 85
SUMMON WORK Assess WITH SIGIL demand
    DRAWING UPON SIGIL capacity TO YIELD SIGIL reserve
SAY: reserve
SAY: capacity`,
			"35\n120\n",
		},
		{
			"MultipleExact",
			`WORK Assess DRAWING UPON SIGIL capacity AS INTEGER, SIGIL demand AS INTEGER
    MUST YIELD INTEGER:
    BESTOW capacity - demand
CEASE WORK.
`,
			`SIGIL capacity BE 18446744073709551616
SIGIL demand BE 1
SUMMON WORK Assess DRAWING UPON SIGIL demand, SIGIL capacity TO YIELD SIGIL reserve
SAY: reserve`,
			"18446744073709551615\n",
		},
		{
			"Protected",
			`WORK Assess DRAWING UPON SIGIL capacity AS INTEGER:
    SAY: capacity
    SAY: capacity + 1
CEASE WORK.
`,
			`INVISIBLE SIGIL capacity BE 120
SUMMON WORK Assess DRAWING UPON SIGIL capacity`,
			"[REDACTED]\n[REDACTED]\n",
		},
		{
			"Nested",
			`WORK Inner DRAWING UPON SIGIL capacity AS INTEGER MUST YIELD INTEGER:
    BESTOW capacity + 1
CEASE WORK.
WORK Outer DRAWING UPON SIGIL capacity AS INTEGER MUST YIELD INTEGER:
    SUMMON WORK Inner DRAWING UPON SIGIL capacity TO YIELD SIGIL result
    BESTOW result
CEASE WORK.
`,
			`SIGIL capacity BE 120
SUMMON WORK Outer DRAWING UPON SIGIL capacity TO YIELD SIGIL result
SAY: result`,
			"121\n",
		},
		{
			"Chamber",
			`WORK Assess DRAWING UPON SIGIL capacity AS INTEGER:
    CHAMBER ContextRoom:
        SAY: capacity
    CEASE CHAMBER
CEASE WORK.
`,
			`SIGIL capacity BE 120
SUMMON WORK Assess DRAWING UPON SIGIL capacity
SAY: capacity`,
			"120\n120\n",
		},
		{
			"Weave",
			`WORK Assess DRAWING UPON SIGIL capacity AS INTEGER MUST YIELD INTEGER:
    BESTOW capacity + 1
CEASE WORK.
`,
			`SIGIL capacity BE 120
WEAVE:
    SUMMON WORK Assess DRAWING UPON SIGIL capacity TO YIELD SIGIL result
CEASE WEAVE
SAY: result`,
			"121\n",
		},
		{
			"Choir",
			`WORK Assess DRAWING UPON SIGIL capacity AS INTEGER MUST YIELD INTEGER:
    BESTOW capacity + 1
CEASE WORK.
`,
			`SIGIL capacity BE 120
CHOIR:
    SUMMON WORK Assess DRAWING UPON SIGIL capacity TO YIELD SIGIL result
    SUMMON WORK Assess DRAWING UPON SIGIL capacity TO YIELD SIGIL other
CEASE CHOIR
SAY: result
SAY: other`,
			"121\n121\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := canonicalTestHeader + tc.works + "WORK MAIN:\n" + tc.body + "\nCEASE WORK.\n"
			canonicalExecuteFixture(t, source, tc.expected)
		})
	}
}

func TestCanonicalDrawingUponProtectedReturn(t *testing.T) {
	source := canonicalTestHeader + `
WORK Assess DRAWING UPON SIGIL capacity AS INTEGER MUST YIELD INTEGER:
    BESTOW capacity
CEASE WORK.
WORK MAIN:
    INVISIBLE SIGIL capacity BE 120
    SUMMON WORK Assess DRAWING UPON SIGIL capacity TO YIELD SIGIL result
    SAY: result
CEASE WORK.
`
	var output bytes.Buffer
	err := ExecuteCanonical(source, "context-protected.sic", &output)
	var failure *CanonicalRuntimeError
	if !errors.As(err, &failure) || failure.Code != "C1-R012" || output.Len() != 0 {
		t.Fatalf("protected context escaped: %v %q", err, output.String())
	}
}
