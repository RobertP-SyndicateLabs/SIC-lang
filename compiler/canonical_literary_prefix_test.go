package compiler

import (
	"bytes"
	"testing"
)

func TestCanonicalLiteraryTextPrefix(t *testing.T) {
	canonicalExecuteFixture(t, canonicalFixture(`
SIGIL message BE "  Abc  "
SIGIL suffix BE "def"
SAY: EXALT TRIM message
SAY: HUMBLE EXALT TRIM message
SAY: EXALT TRIM message + suffix
SAY: EXALT (TRIM message + suffix)
SAY: LENGTH TRIM message + 1
SAY: LENGTH (TRIM message + suffix)
SAY: EXALT TRIM message BEGINS WITH "AB"
SAY: NOT HUMBLE TRIM message CONTAINS "z"
SAY: EXALT TEXT(42)
SIGIL exalt BE "name"
SIGIL length BE 7
SAY: exalt
SAY: exalt CONTAINS "am"
SAY: length + 1
INVISIBLE SIGIL secret BE "private"
SAY: EXALT TRIM secret
SAY: LENGTH secret
`), "ABC\nabc\nABCdef\nABCDEF\n4\n6\ntrue\ntrue\n42\nname\ntrue\n8\n[REDACTED]\n[REDACTED]\n")
}

func TestCanonicalLiteraryTextPrefixStrictness(t *testing.T) {
	for _, expression := range []string{
		"EXALT 7",
		"HUMBLE TRUE",
		"LENGTH FALSE",
		"TRIM 3",
		"EXALT \"a\" \"b\"",
	} {
		var output bytes.Buffer
		err := ExecuteCanonical(canonicalFixture("SAY: "+expression), "prefix.sic", &output)
		if err == nil || output.Len() != 0 {
			t.Fatalf("invalid literary prefix admitted: %s: %v", expression, err)
		}
	}
}
