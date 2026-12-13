package compiler

import "testing"

func TestHistoricalReturnDisposition(t *testing.T) {
	public := historicalTextReturn(sicRedacted, false)
	protected := historicalTextReturn("fixture value", true)
	if public.redacted || !protected.redacted {
		t.Fatal("publication provenance lost")
	}
	if public.text() != protected.text() || protected.value != sicRedacted ||
		protected.canonical != nil || protected.inline.kind != valueInvalid {
		t.Fatal("publication contract or payload exclusion changed")
	}
	if protected.retainedEntry().raw != sicRedacted || protected.typedValue().kind != valueInvalid {
		t.Fatal("redacted publication acquired computational identity")
	}
}

func TestHistoricalReturnDispositionForms(t *testing.T) {
	for _, form := range []string{"SEND BACK SIGIL VALUE.", "SEND BACK UPPER(VALUE).", "THUS WE ANSWER WITH VALUE."} {
		for _, protect := range []bool{false, true} {
			env := newSigilTable()
			storeSigilBinding(env, "VALUE", sigilEntry{raw: "fixture"}, protect)
			original := captureSigilBinding(env, "VALUE")
			lexer := NewLexer(form, "return.sic")
			var tokens []Token
			for token := lexer.NextToken(); token.Type != TOK_EOF; token = lexer.NextToken() {
				tokens = append(tokens, token)
			}
			outcome, err := execOwnedWork(&Program{}, &WorkDecl{Name: "TEST", Body: tokens}, env)
			if err != nil || !outcome.returned || outcome.redacted != protect {
				t.Fatalf("return disposition changed: %v", err)
			}
			if protect && (outcome.text() != sicRedacted || outcome.value != sicRedacted || outcome.canonical != nil) {
				t.Fatal("protected payload crossed return")
			}
			if captureSigilBinding(env, "VALUE") != original {
				t.Fatal("return modified source binding")
			}
		}
	}
}

func TestHistoricalReturnDispositionInvocation(t *testing.T) {
	for _, protect := range []bool{false, true} {
		env := newSigilTable()
		storeSigilBinding(env, "VALUE", sigilEntry{raw: sicRedacted}, protect)
		prog := summonOutcomeProgram(summonOutcomeReturnBody("ARG"))
		outcome, consumed, err := evalSummonOutcome(prog, summonOutcomeTokens(), 0, env)
		if err != nil || consumed != len(summonOutcomeTokens()) || !outcome.returned ||
			outcome.redacted != protect || outcome.text() != sicRedacted {
			t.Fatalf("invocation disposition changed: %v", err)
		}
		entry, tainted, err := evalAssignmentInitializer(prog, summonOutcomeTokens(), env)
		if err != nil || tainted || entry.raw != sicRedacted {
			t.Fatal("historical publication compatibility changed")
		}
	}
}
