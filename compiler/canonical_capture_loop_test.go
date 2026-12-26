package compiler

import (
	"bytes"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestCanonicalCompactCaptureLoopEligibility(t *testing.T) {
	invocation := canonical.Instruction{Kind: canonical.Invocation, Capture: "result"}
	mutation := canonical.Instruction{Kind: canonical.Mutation}
	if !canonicalCompactCaptureLoop([]canonical.Instruction{invocation, mutation, mutation}) {
		t.Fatal("one initial result capture followed only by mutations must qualify")
	}
	for _, body := range [][]canonical.Instruction{
		{}, {invocation}, {mutation, invocation}, {{Kind: canonical.Invocation}, mutation},
		{invocation, invocation}, {invocation, {Kind: canonical.Conditional}},
		{invocation, {Kind: canonical.Establishment, Ephemeral: true}}, {invocation, {Kind: canonical.Return}},
	} {
		if canonicalCompactCaptureLoop(body) {
			t.Fatalf("unexpected eligibility for %+v", body)
		}
	}
}

func TestCanonicalCompactCaptureLoopStorageMatchesMap(t *testing.T) {
	parent := newCanonicalFrame(nil)
	writeSigilInteger(parent.sigils, "shadow", integerFromInt64(7))
	compact := canonicalIterationStorage(parent, true, true)
	ordinary := canonicalIterationStorage(parent, true, false)
	if compact == ordinary || compact.parent != parent || compact.sigils.compact == nil || ordinary.sigils.compact != nil {
		t.Fatal("each iteration must have its own child and backing")
	}
	for _, frame := range []*canonicalFrame{ordinary, compact} {
		publishCanonicalBinding(frame, "result", expressionOutcome{value: valueFromInt64(17)}, false)
		publishCanonicalBinding(frame, "result", expressionOutcome{value: valueFromInt64(19), tainted: true}, false)
		got := captureSigilBinding(frame.sigils, "result")
		if !got.existed || !got.hadInvisible || got.entry.canonical.i.small != 19 {
			t.Fatal("mutation changed protection or type")
		}
		owner, _, exists := frame.resolve("shadow")
		if !exists || owner != parent {
			t.Fatal("existing parent binding resolved to a different owner")
		}
	}
	next := canonicalIterationStorage(parent, true, true)
	if _, _, exists := next.resolve("result"); exists || next.sigils == compact.sigils {
		t.Fatal("captured result escaped its iteration")
	}
}

func TestCanonicalCompactCaptureLoopManuscript(t *testing.T) {
	source := `LANGUAGE "SIC 1.0".
GRAMMAR CANONICAL.
SCROLL CaptureLoop.
MODE CHANT.
PROFILE CIVIL.
WORK Step WITH SIGIL v AS INTEGER MUST YIELD INTEGER:
    BESTOW v + 1
CEASE WORK.
WORK MAIN:
    SIGIL n BE 0
    REPEAT WHILE n < 17:
        SUMMON WORK Step WITH SIGIL n TO YIELD SIGIL result
        n BECOMES result
    CEASE REPEAT
    SAY: n
CEASE WORK.
`
	var out bytes.Buffer
	if err := ExecuteCanonical(source, "capture-loop.sic", &out); err != nil || out.String() != "17\n" {
		t.Fatalf("capture loop = %q, %v", out.String(), err)
	}
}
