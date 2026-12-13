package compiler

import (
	"bytes"
	"testing"
)

func TestCanonicalLiteraryVocabulary(t *testing.T) {
	for _, vocabulary := range []struct {
		kind, upper, lower, begins string
	}{
		{"TRUTH", "EXALT", "HUMBLE", "BEGINS"},
		{"BOOLEAN", "UPPER", "LOWER", "STARTS"},
		{"truth", "exalt", "humble", "begins"},
	} {
		source := canonicalTestHeader +
			"WORK Recognize WITH SIGIL message AS TEXT MUST YIELD " + vocabulary.kind + ":\n" +
			"    BESTOW " + vocabulary.lower + "(TRIM(message)) " + vocabulary.begins + " WITH \"approved\"\n" +
			"CEASE WORK.\n" +
			"WORK MAIN:\n" +
			"    SIGIL message BE \"  Approved Covenant  \"\n" +
			"    SIGIL permitted AS " + vocabulary.kind + " BE FALSE\n" +
			"    SUMMON WORK Recognize WITH SIGIL message TO YIELD SIGIL accepted\n" +
			"    permitted BECOMES accepted\n" +
			"    SAY: permitted\n" +
			"    SAY: " + vocabulary.upper + "(TRIM(message))\n" +
			"    INVISIBLE SIGIL secret BE \"hidden\"\n" +
			"    SAY: " + vocabulary.lower + "(secret)\n" +
			"CEASE WORK.\n"
		canonicalExecuteFixture(t, source, "true\nAPPROVED COVENANT\n[REDACTED]\n")
	}
}

func TestCanonicalTruthDomainStrictness(t *testing.T) {
	for _, expression := range []string{"1", "\"true\""} {
		var output bytes.Buffer
		err := ExecuteCanonical(canonicalFixture("SIGIL state AS TRUTH BE "+expression+"\nSAY: state"), "truth.sic", &output)
		if err == nil || output.Len() != 0 {
			t.Fatalf("nonlogical value admitted: %v", err)
		}
	}
	canonicalExecuteFixture(t, canonicalFixture("SIGIL truth BE TRUE\nSAY: truth"), "true\n")
}
