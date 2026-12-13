package compiler

import "testing"

func TestCanonicalLiteraryTextPredicates(t *testing.T) {
	canonicalExecuteFixture(t, canonicalFixture(`
SIGIL message BE "NOTICE: approved"
SAY: message CONTAINS "approved"
SAY: message STARTS WITH "NOTICE"
SAY: message ENDS WITH "approved"
SAY: NOT message CONTAINS "denied"
SAY: message STARTS WITH "NOTICE" AND message ENDS WITH "approved"
SAY: message CONTAINS "APPROVED"
SAY: message CONTAINS ""
SIGIL contains BE "identifier"
SAY: contains
INVISIBLE SIGIL secret BE "private"
SAY: secret CONTAINS "private"
SAY: message ENDS WITH secret
`), "TRUE\nTRUE\nTRUE\nTRUE\nTRUE\nFALSE\nTRUE\nidentifier\n[REDACTED]\n[REDACTED]\n")
}

func TestSharedTextPredicateConvergence(t *testing.T) {
	for _, name := range []string{"CONTAINS", "STARTS_WITH", "ENDS_WITH"} {
		for _, pair := range [][2]string{{"éclair", "é"}, {"", ""}, {"abc", "B"}, {"abc", "c"}} {
			want, ok := applyTextPredicate(name, pair[0], pair[1])
			if !ok {
				t.Fatal("missing common predicate")
			}
			for _, protected := range []bool{false, true} {
				legacy, err := evalHandsFunction(name, []exprValue{makeText(pair[0]), withTaint(makeText(pair[1]), protected)})
				if err != nil || legacy.asBool() != want || legacy.tainted != protected {
					t.Fatalf("historical predicate diverged: %s %v", name, err)
				}
			}
		}
	}
}
