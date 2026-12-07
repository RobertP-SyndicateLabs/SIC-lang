package compiler

import (
	"strings"
	"testing"
)

func summonOutcomeTokens() []Token {
	return []Token{
		{Type: TOK_SUMMON, Lexeme: "SUMMON"},
		{Type: TOK_WORK, Lexeme: "WORK"},
		{Type: TOK_IDENT, Lexeme: "CHILD"},
		{Type: TOK_WITH, Lexeme: "WITH"},
		{Type: TOK_SIGIL, Lexeme: "SIGIL"},
		{Type: TOK_IDENT, Lexeme: "VALUE"},
	}
}

func summonOutcomeReturnBody(name string) []Token {
	return []Token{
		{Type: TOK_SEND, Lexeme: "SEND"},
		{Type: TOK_IDENT, Lexeme: "BACK"},
		{Type: TOK_SIGIL, Lexeme: "SIGIL"},
		{Type: TOK_IDENT, Lexeme: name},
		{Type: TOK_DOT, Lexeme: "."},
	}
}

func summonOutcomeProgram(body []Token) *Program {
	return &Program{
		Works: []*WorkDecl{
			{
				Name:        "CHILD",
				SigilParams: []string{"ARG"},
				Body:        body,
			},
		},
	}
}

func summonOutcomeInteger(t *testing.T, raw string) sicInteger {
	t.Helper()
	value, err := parseInteger(raw)
	if err != nil {
		t.Fatalf("invalid INTEGER fixture: %v", err)
	}
	return value
}

func TestSummonOutcomeCanonicalIdentity(t *testing.T) {
	cases := []string{
		"0",
		"-42",
		"9007199254740993",
		"9223372036854775808",
		strings.Repeat("9", 2048),
	}

	for _, raw := range cases {
		env := newSigilTable()
		writeSigilInteger(
			env, "VALUE", summonOutcomeInteger(t, raw),
		)
		original, _ := captureSigilEntry(env, "VALUE")

		prog := summonOutcomeProgram(
			summonOutcomeReturnBody("ARG"),
		)
		tokens := summonOutcomeTokens()

		out, consumed, err := evalSummonOutcome(
			prog, tokens, 0, env,
		)

		if err != nil || consumed != len(tokens) {
			t.Fatalf("invocation failed: %v", err)
		}

		if !out.returned || out.canonical == nil {
			t.Fatal("canonical invocation outcome lost")
		}

		if out.canonical != original.canonical {
			t.Fatal("canonical identity was reconstructed")
		}

		if out.value != "" {
			t.Fatal("canonical outcome contains eager text")
		}

		if out.text() != raw {
			t.Fatal("canonical realization mismatch")
		}

		text, consumed, err := evalSummonExpr(
			prog, tokens, 0, env,
		)

		if err != nil || consumed != len(tokens) || text != raw {
			t.Fatal("textual compatibility failed")
		}

		current, _ := captureSigilEntry(env, "VALUE")
		if current != original {
			t.Fatal("parent identity changed")
		}
	}
}

func TestSummonOutcomeProtectedIdentity(t *testing.T) {
	env := newSigilTable()
	writeSigilInteger(
		env, "VALUE",
		summonOutcomeInteger(t, strings.Repeat("9", 256)),
	)
	markInvisibleSigil(env, "VALUE")
	original, _ := captureSigilEntry(env, "VALUE")

	prog := summonOutcomeProgram(
		summonOutcomeReturnBody("ARG"),
	)

	out, _, err := evalSummonOutcome(
		prog, summonOutcomeTokens(), 0, env,
	)

	if err != nil || !out.returned {
		t.Fatalf("protected invocation failed: %v", err)
	}

	if out.canonical != nil || out.text() != sicRedacted {
		t.Fatal("protected canonical representation escaped")
	}

	current, _ := captureSigilEntry(env, "VALUE")

	if current != original ||
		!isInvisibleSigil(env, "VALUE") {
		t.Fatal("protected parent state changed")
	}
}

func TestSummonOutcomeRawIdentity(t *testing.T) {
	for _, raw := range []string{
		"", "00042", "+00042", "  text  ",
	} {
		env := newSigilTable()
		writeSigilEntry(env, "VALUE", raw)

		prog := summonOutcomeProgram(
			summonOutcomeReturnBody("ARG"),
		)

		out, _, err := evalSummonOutcome(
			prog, summonOutcomeTokens(), 0, env,
		)

		if err != nil || !out.returned ||
			out.canonical != nil || out.text() != raw {
			t.Fatal("raw invocation representation changed")
		}
	}
}

func TestSummonOutcomeCompletionDistinction(t *testing.T) {
	env := newSigilTable()
	writeSigilEntry(env, "VALUE", "")

	explicit := summonOutcomeProgram(
		summonOutcomeReturnBody("ARG"),
	)
	normal := summonOutcomeProgram(nil)

	out, _, err := evalSummonOutcome(
		explicit, summonOutcomeTokens(), 0, env,
	)

	if err != nil || !out.returned || out.text() != "" {
		t.Fatal("explicit empty return lost")
	}

	out, _, err = evalSummonOutcome(
		normal, summonOutcomeTokens(), 0, env,
	)

	if err != nil || out.returned ||
		out.canonical != nil || out.value != "" {
		t.Fatal("normal completion became explicit return")
	}

	text, _, err := evalSummonExpr(
		normal, summonOutcomeTokens(), 0, env,
	)

	if err != nil || text != "" {
		t.Fatal("normal completion compatibility failed")
	}
}

func TestSummonOutcomeMissingBinding(t *testing.T) {
	env := newSigilTable()
	writeSigilInteger(
		env, "VALUE", summonOutcomeInteger(t, "42"),
	)
	original, _ := captureSigilEntry(env, "VALUE")

	prog := summonOutcomeProgram(
		summonOutcomeReturnBody("MISSING"),
	)

	out, consumed, err := evalSummonOutcome(
		prog, summonOutcomeTokens(), 0, env,
	)

	if err == nil || consumed != 0 ||
		out.returned || out.canonical != nil ||
		out.value != "" {
		t.Fatal("failed invocation produced a return")
	}

	current, _ := captureSigilEntry(env, "VALUE")
	if current != original {
		t.Fatal("failed invocation modified parent")
	}
}

func TestSummonOutcomeSealEnforcement(t *testing.T) {
	env := newSigilTable()
	writeSigilInteger(
		env, "VALUE", summonOutcomeInteger(t, "42"),
	)
	original, _ := captureSigilEntry(env, "VALUE")

	prog := summonOutcomeProgram(
		summonOutcomeReturnBody("ARG"),
	)

	prog.Works[0].Sealed = true
	prog.Works[0].SealToken = "required"

	tokens := summonOutcomeTokens()

	out, consumed, err := evalSummonOutcome(
		prog, tokens, 0, env,
	)

	oe, ok := err.(*omenError)

	if !ok || oe.name != "sealed_work" ||
		consumed != len(tokens) ||
		out.returned || out.canonical != nil {
		t.Fatal("seal rejection semantics changed")
	}

	authorized := append(
		summonOutcomeTokens(),
		Token{Type: TOK_SEAL, Lexeme: "SEAL"},
		Token{Type: TOK_STRING, Lexeme: "required"},
	)

	out, consumed, err = evalSummonOutcome(
		prog, authorized, 0, env,
	)

	if err != nil || consumed != len(authorized) ||
		!out.returned ||
		out.canonical != original.canonical {
		t.Fatalf("authorized canonical return failed: %v", err)
	}

	current, _ := captureSigilEntry(env, "VALUE")
	if current != original {
		t.Fatal("seal processing modified parent")
	}
}

func TestSummonOutcomeStandaloneDiscard(t *testing.T) {
	env := newSigilTable()
	writeSigilInteger(
		env, "VALUE",
		summonOutcomeInteger(t, strings.Repeat("9", 2048)),
	)
	original, _ := captureSigilEntry(env, "VALUE")

	prog := summonOutcomeProgram(
		summonOutcomeReturnBody("ARG"),
	)

	tokens := append(
		summonOutcomeTokens(),
		Token{Type: TOK_DOT, Lexeme: "."},
	)

	next, err := execSummonStmt(prog, tokens, 0, env)

	if err != nil || next != len(tokens) {
		t.Fatalf("standalone invocation failed: %v", err)
	}

	current, _ := captureSigilEntry(env, "VALUE")
	if current != original {
		t.Fatal("standalone invocation modified parent")
	}
}

const summonOutcomeArithmeticChild = `WORK CHILD WITH SIGIL ARG AS TEXT:
    ARCWORK:
        RAISE SIGIL ARG BY 1.
    ENDARCWORK.
    SEND BACK SIGIL ARG.
ENDWORK.`

const summonOutcomeFailureChild = `WORK CHILD WITH SIGIL ARG AS TEXT:
    RAISE OMEN "candidate_failure".
ENDWORK.`

func TestSummonOutcomeLanguageArithmetic(t *testing.T) {
	env := newSigilTable()
	raw := strings.Repeat("9", 2048)
	writeSigilInteger(
		env, "VALUE", summonOutcomeInteger(t, raw),
	)
	original, _ := captureSigilEntry(env, "VALUE")

	result, err := runReturnInvocationSource(
		t,
		"SEND BACK SUMMON WORK CHILD WITH SIGIL VALUE.",
		summonOutcomeArithmeticChild,
		env,
	)

	expected := "1" + strings.Repeat("0", 2048)

	if err != nil || result != expected {
		t.Fatalf("exact invocation arithmetic failed: %v", err)
	}

	current, _ := captureSigilEntry(env, "VALUE")
	if current != original {
		t.Fatal("child arithmetic modified parent")
	}
}

func TestSummonOutcomeLanguageContinuation(t *testing.T) {
	env := newSigilTable()
	writeSigilInteger(
		env, "VALUE", summonOutcomeInteger(t, "42"),
	)

	result, err := runReturnInvocationSource(
		t,
		`SUMMON WORK CHILD WITH SIGIL VALUE.
         SEND BACK "continued".`,
		summonOutcomeArithmeticChild,
		env,
	)

	if err != nil || result != "continued" {
		t.Fatalf("standalone invocation interrupted caller: %v", err)
	}
}

func TestSummonOutcomeLanguageFailure(t *testing.T) {
	env := newSigilTable()
	writeSigilInteger(
		env, "VALUE", summonOutcomeInteger(t, "42"),
	)
	writeSigilEntry(env, "RESULT", "predecessor")
	original, _ := captureSigilEntry(env, "RESULT")

	_, err := runReturnInvocationSource(
		t,
		`LET SIGIL RESULT BE SUMMON WORK CHILD WITH SIGIL VALUE.
         SEND BACK SIGIL RESULT.`,
		summonOutcomeFailureChild,
		env,
	)

	if err == nil {
		t.Fatal("failed initializer reported success")
	}

	current, _ := captureSigilEntry(env, "RESULT")
	if current != original {
		t.Fatal("failed initializer replaced predecessor")
	}

	_, err = runReturnInvocationSource(
		t,
		`SUMMON WORK CHILD WITH SIGIL VALUE.
         SEND BACK "unexpected".`,
		summonOutcomeFailureChild,
		env,
	)

	if err == nil {
		t.Fatal("standalone invocation suppressed failure")
	}
}
