package canonical

import "testing"

func TestCanonicalDrawingUponStructure(t *testing.T) {
	source := parserHeader + `
WORK Assess
    WITH SIGIL demand AS INTEGER
    DRAWING UPON SIGIL capacity AS INTEGER,
                 SIGIL threshold AS INTEGER
    MUST YIELD BOOLEAN:
    BESTOW capacity - demand IS AT LEAST threshold
CEASE WORK.

WORK MAIN:
    SIGIL demand BE 85
    SIGIL capacity BE 120
    SIGIL threshold BE 10
    SUMMON WORK Assess
        WITH SIGIL demand
        DRAWING UPON SIGIL capacity,
                     SIGIL threshold
        TO YIELD SIGIL sufficient
CEASE WORK.
`
	m := mustParse(t, source)
	work := m.Works[0]
	if len(work.Parameters) != 1 || len(work.Context) != 2 ||
		work.Context[0].Name != "capacity" ||
		work.Context[1].Name != "threshold" ||
		work.Context[0].Type != "INTEGER" ||
		work.Context[1].Type != "INTEGER" ||
		work.ReturnType != "BOOLEAN" {
		t.Fatal("contextual declaration lost structural identity")
	}
	call := m.Works[1].Body[3]
	if len(call.Arguments) != 1 || len(call.Context) != 2 ||
		call.Context[0].Name != "capacity" ||
		call.Context[1].Name != "threshold" ||
		call.Capture != "sufficient" {
		t.Fatal("contextual invocation lost structural identity")
	}
	if checked, err := Check(source, "context.sic"); err != nil || checked == nil {
		t.Fatalf("valid contextual manuscript rejected: %v", err)
	}
}

func TestCanonicalDrawingUponContextualVocabulary(t *testing.T) {
	if IsKeyword("DRAWING") || IsKeyword("UPON") {
		t.Fatal("contextual phrase globally reserved an identifier")
	}
	source := manuscriptWith("SIGIL DRAWING BE 42\nSIGIL UPON BE DRAWING\nSAY: UPON")
	if _, err := Check(source, "identifiers.sic"); err != nil {
		t.Fatal(err)
	}

	m := mustParse(t, manuscriptWith("SUMMON WORK Assess drawing upon SIGIL capacity"))
	if got := m.Works[0].Body[0].Context; len(got) != 1 || got[0].Name != "capacity" {
		t.Fatal("case-insensitive contextual phrase was not recognized")
	}
}

func TestCanonicalDrawingUponStructuralRejections(t *testing.T) {
	for _, body := range []string{
		"SUMMON WORK Assess DRAWING",
		"SUMMON WORK Assess DRAWING SIGIL capacity",
		"SUMMON WORK Assess DRAWING UPON",
		"SUMMON WORK Assess DRAWING UPON capacity",
		"SUMMON WORK Assess DRAWING UPON SIGIL capacity,",
		"SUMMON WORK Assess DRAWING UPON SIGIL capacity DRAWING UPON SIGIL threshold",
		"SUMMON WORK Assess DRAWING UPON VISIBLE",
		"SUMMON WORK Assess DRAWING UPON VISIBLE SIGILS, SIGIL capacity",
		"SUMMON WORK Assess DRAWING UPON SIGIL capacity AS INTEGER",
	} {
		t.Run(body, func(t *testing.T) {
			if m, err := Parse(manuscriptWith(body), "invalid.sic"); err == nil || m != nil {
				t.Fatal("invalid context clause was accepted")
			}
		})
	}
}

func TestCanonicalDrawingUponInvocationAdmission(t *testing.T) {
	source := parserHeader + `
WORK Assess:
    SAY: 42
CEASE WORK.
WORK MAIN:
    SIGIL capacity BE 120
    SUMMON WORK Assess DRAWING UPON SIGIL capacity
CEASE WORK.
`
	if m, err := Check(source, "context-call.sic"); err == nil || m != nil {
		t.Fatal("undeclared contextual invocation was admitted")
	}
}
