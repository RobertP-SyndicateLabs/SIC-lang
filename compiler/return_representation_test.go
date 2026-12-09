package compiler

import (
	"strings"
	"testing"
)

func returnRepresentationTokens(name string) []Token {
	return []Token{
		{Type: TOK_SEND, Lexeme: "SEND"},
		{Type: TOK_IDENT, Lexeme: "BACK"},
		{Type: TOK_SIGIL, Lexeme: "SIGIL"},
		{Type: TOK_IDENT, Lexeme: name},
		{Type: TOK_DOT, Lexeme: "."},
	}
}

func TestReturnRepresentationCanonical(t *testing.T) {
	for _, raw := range []string{
		"0",
		"-42",
		"9007199254740993",
		"9223372036854775808",
		strings.Repeat("9", 2048),
	} {
		env := fixtureNewSigilTable()
		setSigilInt(env, "X", representationInteger(t, raw))
		original := fixtureBacking(env)["X"]
		tokens := returnRepresentationTokens("X")

		out, next, err := execSendBackOutcome(
			&Program{}, tokens, 0, env,
		)
		if err != nil || next != len(tokens) {
			t.Fatalf("return failed: %v", err)
		}
		if !out.returned || out.canonical == nil {
			t.Fatal("canonical return not retained")
		}
		if out.canonical != original.canonical {
			t.Fatal("canonical identity was replaced")
		}
		if out.value != "" || out.text() != raw {
			t.Fatal("return realization mismatch")
		}
		if fixtureBacking(env)["X"] != original {
			t.Fatal("return mutated source binding")
		}
	}
}

func TestReturnRepresentationProtected(t *testing.T) {
	env := fixtureNewSigilTable()
	setSigilInt(env, "X", representationInteger(
		t, strings.Repeat("9", 2048),
	))
	markInvisibleSigil(env, "X")
	original := fixtureBacking(env)["X"]

	out, _, err := execSendBackOutcome(
		&Program{}, returnRepresentationTokens("X"), 0, env,
	)
	if err != nil || !out.returned {
		t.Fatalf("protected return failed: %v", err)
	}
	if out.canonical != nil || out.value != sicRedacted {
		t.Fatal("protected representation escaped")
	}
	if fixtureBacking(env)["X"] != original || !isInvisibleSigil(env, "X") {
		t.Fatal("protected source binding changed")
	}
}

func TestReturnRepresentationRaw(t *testing.T) {
	for _, raw := range []string{
		"", "00042", "+00042", "  text  ",
	} {
		env := fixtureNewSigilTable()
		fixtureWriteSigilEntry(env, "X", raw)

		out, _, err := execSendBackOutcome(
			&Program{}, returnRepresentationTokens("X"), 0, env,
		)
		if err != nil || !out.returned {
			t.Fatalf("raw return failed: %v", err)
		}
		if out.canonical != nil || out.text() != raw {
			t.Fatal("raw return spelling changed")
		}
	}
}

func TestReturnRepresentationWorkBoundary(t *testing.T) {
	env := fixtureNewSigilTable()
	raw := strings.Repeat("9", 2048)
	setSigilInt(env, "X", representationInteger(t, raw))

	w := &WorkDecl{
		Name: "RETURN_TEST",
		Body: returnRepresentationTokens("X"),
	}

	out, err := execOwnedWork(&Program{}, w, env)
	if err != nil || !out.returned {
		t.Fatalf("WORK return failed: %v", err)
	}
	if out.canonical != fixtureBacking(env)["X"].canonical {
		t.Fatal("WORK boundary lost canonical identity")
	}

	text, err := execWork(&Program{}, w, env, true)
	if err != nil || text != raw {
		t.Fatal("textual WORK adapter changed result")
	}
}

func TestReturnRepresentationLifetime(t *testing.T) {
	env := fixtureNewSigilTable()
	setSigilInt(env, "X", integerFromInt64(7))
	original := fixtureBacking(env)["X"]

	scope := make(ephemeralScope)
	scope.capture(env, "X")

	raw := strings.Repeat("9", 256)
	setSigilInt(env, "X", representationInteger(t, raw))
	temporary := fixtureBacking(env)["X"].canonical

	out, _, err := execSendBackOutcome(
		&Program{}, returnRepresentationTokens("X"), 0, env,
	)
	if err != nil {
		t.Fatal(err)
	}

	scope.restore(env)

	if fixtureBacking(env)["X"] != original {
		t.Fatal("predecessor restoration failed")
	}
	if out.canonical != temporary || out.text() != raw {
		t.Fatal("eligible returned identity lost during restoration")
	}
}

func TestReturnRepresentationCompletion(t *testing.T) {
	env := fixtureNewSigilTable()
	out, err := execOwnedWork(
		&Program{}, &WorkDecl{Name: "EMPTY"}, env,
	)
	if err != nil || out.returned || out.canonical != nil {
		t.Fatal("normal completion changed")
	}

	fixtureWriteSigilEntry(env, "X", "")
	out, _, err = execSendBackOutcome(
		&Program{}, returnRepresentationTokens("X"), 0, env,
	)
	if err != nil || !out.returned || out.text() != "" {
		t.Fatal("explicit empty return lost identity")
	}
}

func TestReturnRepresentationMissing(t *testing.T) {
	env := fixtureNewSigilTable()
	out, _, err := execSendBackOutcome(
		&Program{}, returnRepresentationTokens("MISSING"), 0, env,
	)
	if err == nil || out.returned || out.canonical != nil {
		t.Fatal("missing binding produced a successful return")
	}
}

func TestReturnRepresentationProtectedWorkBoundary(t *testing.T) {
	env := fixtureNewSigilTable()
	setSigilInt(env, "X", representationInteger(
		t, "9223372036854775808",
	))
	markInvisibleSigil(env, "X")

	w := &WorkDecl{
		Name: "PROTECTED_RETURN",
		Body: returnRepresentationTokens("X"),
	}

	out, err := execOwnedWork(&Program{}, w, env)
	if err != nil || !out.returned {
		t.Fatalf("protected WORK return failed: %v", err)
	}
	if out.canonical != nil || out.text() != sicRedacted {
		t.Fatal("protected identity escaped WORK")
	}

	text, err := execWork(&Program{}, w, env, true)
	if err != nil || text != sicRedacted {
		t.Fatal("textual adapter violated confidentiality")
	}
}
