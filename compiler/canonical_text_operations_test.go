package compiler

import "testing"

func TestCanonicalTextOperationConvergence(t *testing.T) {
	canonicalExecuteFixture(t, canonicalFixture(`
SIGIL message BE "  Hello  "
SIGIL normalized BE UPPER(TRIM(message))
SAY: normalized
SAY: LOWER(normalized)
SAY: LENGTH("é🙂")
INVISIBLE SIGIL secret BE "private"
SAY: UPPER(secret)
SAY: LENGTH(secret)
`), "HELLO\nhello\n2\n[REDACTED]\n[REDACTED]\n")
}

func TestSharedTextOperationConvergence(t *testing.T) {
	for _, name := range []string{"UPPER", "LOWER", "TRIM", "LENGTH"} {
		for _, input := range []string{"", "  AbC  ", "é🙂", "e\u0301"} {
			value, ok := applyTextOperation(name, input)
			if !ok {
				t.Fatal("missing common operation")
			}
			want, err := value.render()
			if err != nil {
				t.Fatal(err)
			}
			for _, protected := range []bool{false, true} {
				legacy, err := evalHandsFunction(name, []exprValue{withTaint(makeText(input), protected)})
				if err != nil || legacy.String() != want || legacy.tainted != protected {
					t.Fatalf("historical operation diverged: %s %v", name, err)
				}
			}
		}
	}
}
