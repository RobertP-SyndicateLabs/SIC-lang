package compiler

import (
	"strings"
	"testing"
)

func assignmentRepresentationTokens(
	prefix []Token, expression []Token,
) []Token {
	tokens := append([]Token{}, prefix...)
	tokens = append(tokens,
		Token{Type: TOK_SIGIL, Lexeme: "SIGIL"},
		Token{Type: TOK_IDENT, Lexeme: "RESULT"},
		Token{Type: TOK_BE, Lexeme: "BE"},
	)
	tokens = append(tokens, expression...)
	tokens = append(tokens,
		Token{Type: TOK_DOT, Lexeme: "."},
	)
	return tokens
}

func assignmentRepresentationLet(
	expression []Token,
) []Token {
	return assignmentRepresentationTokens(
		[]Token{{Type: TOK_LET, Lexeme: "LET"}},
		expression,
	)
}

func TestAssignmentRepresentationCanonicalIdentity(t *testing.T) {
	for _, raw := range []string{
		"0", "-42", "9007199254740993",
		"9223372036854775808",
		strings.Repeat("9", 2048),
	} {
		env := newSigilTable()
		writeSigilInteger(
			env, "VALUE", summonOutcomeInteger(t, raw),
		)
		original, _ := captureSigilEntry(env, "VALUE")

		prog := summonOutcomeProgram(
			summonOutcomeReturnBody("ARG"),
		)

		tokens := assignmentRepresentationLet(
			summonOutcomeTokens(),
		)

		next, err := execLet(
			prog, tokens, 0, env, make(ephemeralScope),
		)

		if err != nil || next != len(tokens) {
			t.Fatalf("canonical assignment failed: %v", err)
		}

		result, exists := captureSigilEntry(env, "RESULT")

		if !exists || result.canonical == nil ||
			result.canonical != original.canonical ||
			result.raw != "" {
			t.Fatal("canonical assignment identity lost")
		}

		if result.text() != raw {
			t.Fatal("canonical assignment realization changed")
		}
	}
}

func TestAssignmentRepresentationRawIdentity(t *testing.T) {
	for _, raw := range []string{
		"", "00042", "+00042", "  text  ",
	} {
		env := newSigilTable()
		writeSigilEntry(env, "VALUE", raw)

		prog := summonOutcomeProgram(
			summonOutcomeReturnBody("ARG"),
		)

		_, err := execLet(
			prog,
			assignmentRepresentationLet(summonOutcomeTokens()),
			0, env, make(ephemeralScope),
		)

		result, exists := captureSigilEntry(env, "RESULT")

		if err != nil || !exists ||
			result.canonical != nil || result.raw != raw {
			t.Fatalf("raw assignment changed: %v", err)
		}
	}
}

func TestAssignmentRepresentationProtectedOutcome(t *testing.T) {
	env := newSigilTable()
	writeSigilInteger(
		env, "VALUE", summonOutcomeInteger(t, "9007199254740993"),
	)
	markInvisibleSigil(env, "VALUE")

	prog := summonOutcomeProgram(
		summonOutcomeReturnBody("ARG"),
	)

	_, err := execLet(
		prog,
		assignmentRepresentationLet(summonOutcomeTokens()),
		0, env, make(ephemeralScope),
	)

	result, exists := captureSigilEntry(env, "RESULT")

	if err != nil || !exists ||
		result.canonical != nil || result.raw != sicRedacted {
		t.Fatal("protected canonical outcome escaped")
	}

	if isInvisibleSigil(env, "RESULT") {
		t.Fatal("established SUMMON taint semantics changed")
	}
}

func TestAssignmentRepresentationDestinationVisibility(t *testing.T) {
	for _, explicit := range []bool{false, true} {
		env := newSigilTable()
		writeSigilInteger(
			env, "VALUE", summonOutcomeInteger(t, "42"),
		)
		original, _ := captureSigilEntry(env, "VALUE")

		prefix := []Token{{Type: TOK_LET, Lexeme: "LET"}}

		if explicit {
			prefix = append(prefix,
				Token{Type: TOK_INVISIBLE, Lexeme: "INVISIBLE"},
			)
		} else {
			writeSigilEntry(env, "RESULT", "predecessor")
			markInvisibleSigil(env, "RESULT")
		}

		prog := summonOutcomeProgram(
			summonOutcomeReturnBody("ARG"),
		)

		_, err := execLet(
			prog,
			assignmentRepresentationTokens(
				prefix, summonOutcomeTokens(),
			),
			0, env, make(ephemeralScope),
		)

		result, _ := captureSigilEntry(env, "RESULT")

		if err != nil ||
			result.canonical != original.canonical ||
			!isInvisibleSigil(env, "RESULT") {
			t.Fatal("destination confidentiality changed")
		}
	}
}

func TestAssignmentRepresentationEphemeralRestore(t *testing.T) {
	for _, direct := range []bool{false, true} {
		env := newSigilTable()
		writeSigilInteger(
			env, "VALUE", summonOutcomeInteger(t, "42"),
		)
		writeSigilInteger(
			env, "RESULT",
			summonOutcomeInteger(t, "9223372036854775808"),
		)
		markInvisibleSigil(env, "RESULT")

		original, _ := captureSigilEntry(env, "VALUE")
		predecessor, _ := captureSigilEntry(env, "RESULT")

		scope := make(ephemeralScope)

		prog := summonOutcomeProgram(
			summonOutcomeReturnBody("ARG"),
		)

		if direct {
			tokens := assignmentRepresentationTokens(
				[]Token{
					{Type: TOK_EPHEMERAL, Lexeme: "EPHEMERAL"},
				},
				summonOutcomeTokens(),
			)

			next, name, err := execEphemeralSigil(
				prog, tokens, 0, env, scope,
			)

			if err != nil || name != "RESULT" ||
				next != len(tokens) {
				t.Fatalf("direct ephemeral assignment failed: %v", err)
			}
		} else {
			tokens := assignmentRepresentationTokens(
				[]Token{
					{Type: TOK_LET, Lexeme: "LET"},
					{Type: TOK_EPHEMERAL, Lexeme: "EPHEMERAL"},
				},
				summonOutcomeTokens(),
			)

			next, err := execLet(
				prog, tokens, 0, env, scope,
			)

			if err != nil || next != len(tokens) {
				t.Fatalf("LET ephemeral assignment failed: %v", err)
			}
		}

		current, _ := captureSigilEntry(env, "RESULT")

		if current.canonical != original.canonical ||
			!isInvisibleSigil(env, "RESULT") {
			t.Fatal("ephemeral canonical identity lost")
		}

		scope.restore(env)

		restored, exists := captureSigilEntry(env, "RESULT")

		if !exists || restored != predecessor ||
			!isInvisibleSigil(env, "RESULT") {
			t.Fatal("canonical predecessor restoration failed")
		}
	}
}

func TestAssignmentRepresentationEphemeralNewBinding(t *testing.T) {
	env := newSigilTable()
	writeSigilInteger(
		env, "VALUE", summonOutcomeInteger(t, "42"),
	)

	prog := summonOutcomeProgram(
		summonOutcomeReturnBody("ARG"),
	)

	scope := make(ephemeralScope)

	tokens := assignmentRepresentationTokens(
		[]Token{
			{Type: TOK_LET, Lexeme: "LET"},
			{Type: TOK_EPHEMERAL, Lexeme: "EPHEMERAL"},
			{Type: TOK_INVISIBLE, Lexeme: "INVISIBLE"},
		},
		summonOutcomeTokens(),
	)

	_, err := execLet(prog, tokens, 0, env, scope)

	result, exists := captureSigilEntry(env, "RESULT")

	if err != nil || !exists || result.canonical == nil ||
		!isInvisibleSigil(env, "RESULT") {
		t.Fatal("new ephemeral canonical binding failed")
	}

	scope.restore(env)

	_, exists = captureSigilEntry(env, "RESULT")

	if exists || isInvisibleSigil(env, "RESULT") {
		t.Fatal("ephemeral canonical binding survived cleanup")
	}
}

func TestAssignmentRepresentationFailedInitializer(t *testing.T) {
	for _, direct := range []bool{false, true} {
		env := newSigilTable()
		writeSigilInteger(
			env, "RESULT", summonOutcomeInteger(t, "42"),
		)
		markInvisibleSigil(env, "RESULT")

		predecessor, _ := captureSigilEntry(env, "RESULT")
		scope := make(ephemeralScope)

		prog := summonOutcomeProgram(
			summonOutcomeReturnBody("MISSING"),
		)

		if direct {
			_, _, err := execEphemeralSigil(
				prog,
				assignmentRepresentationTokens(
					[]Token{
						{Type: TOK_EPHEMERAL, Lexeme: "EPHEMERAL"},
					},
					summonOutcomeTokens(),
				),
				0, env, scope,
			)

			if err == nil {
				t.Fatal("failed direct initializer succeeded")
			}
		} else {
			_, err := execLet(
				prog,
				assignmentRepresentationTokens(
					[]Token{
						{Type: TOK_LET, Lexeme: "LET"},
						{Type: TOK_EPHEMERAL, Lexeme: "EPHEMERAL"},
					},
					summonOutcomeTokens(),
				),
				0, env, scope,
			)

			if err == nil {
				t.Fatal("failed LET initializer succeeded")
			}
		}

		current, _ := captureSigilEntry(env, "RESULT")

		if current != predecessor ||
			!isInvisibleSigil(env, "RESULT") ||
			len(scope) != 0 {
			t.Fatal("failed initializer changed destination ownership")
		}
	}
}

func TestAssignmentRepresentationCompletion(t *testing.T) {
	env := newSigilTable()

	prog := summonOutcomeProgram(nil)

	_, err := execLet(
		prog,
		assignmentRepresentationLet(summonOutcomeTokens()),
		0, env, make(ephemeralScope),
	)

	result, exists := captureSigilEntry(env, "RESULT")

	if err != nil || !exists ||
		result.canonical != nil || result.raw != "" {
		t.Fatal("normal completion assignment changed")
	}
}

func TestAssignmentRepresentationEligibility(t *testing.T) {
	tokens := summonOutcomeTokens()

	if !isDirectSummonInitializer(
		prepareExpressionTokens(tokens),
	) {
		t.Fatal("normalized direct invocation rejected")
	}

	if !isDirectSummonInitializer(tokens[:3]) {
		t.Fatal("argument-free invocation rejected")
	}

	sealed := append(
		summonOutcomeTokens(),
		Token{Type: TOK_SEAL, Lexeme: "SEAL"},
		Token{Type: TOK_STRING, Lexeme: "required"},
	)

	if isDirectSummonInitializer(
		prepareExpressionTokens(sealed),
	) {
		t.Fatal("sealed invocation incorrectly specialized")
	}

	compound := append(
		summonOutcomeTokens(),
		Token{Type: TOK_LPAREN, Lexeme: "("},
		Token{Type: TOK_STRING, Lexeme: "suffix"},
		Token{Type: TOK_RPAREN, Lexeme: ")"},
	)

	if isDirectSummonInitializer(
		prepareExpressionTokens(compound),
	) {
		t.Fatal("non-direct expression incorrectly specialized")
	}

	if isDirectSummonInitializer(tokens[:4]) {
		t.Fatal("incomplete argument incorrectly specialized")
	}
}

func TestAssignmentRepresentationSealedFallback(t *testing.T) {
	env := newSigilTable()
	writeSigilInteger(
		env, "VALUE", summonOutcomeInteger(t, "42"),
	)

	prog := summonOutcomeProgram(
		summonOutcomeReturnBody("ARG"),
	)
	prog.Works[0].Sealed = true
	prog.Works[0].SealToken = "required"

	expression := append(
		summonOutcomeTokens(),
		Token{Type: TOK_SEAL, Lexeme: "SEAL"},
		Token{Type: TOK_STRING, Lexeme: "required"},
	)

	_, err := execLet(
		prog,
		assignmentRepresentationLet(expression),
		0, env, make(ephemeralScope),
	)

	result, exists := captureSigilEntry(env, "RESULT")

	if err != nil || !exists ||
		result.canonical != nil || result.raw != "42" {
		t.Fatalf("sealed fallback changed: %v", err)
	}
}

func TestAssignmentRepresentationCompoundCompatibility(t *testing.T) {
	env := newSigilTable()
	writeSigilInteger(
		env, "VALUE", summonOutcomeInteger(t, "42"),
	)

	child := `WORK CHILD WITH SIGIL ARG AS TEXT:
        SEND BACK SIGIL ARG.
    ENDWORK.`

	result, err := runReturnInvocationSource(
		t,
		`LET SIGIL RESULT BE SUMMON WORK CHILD WITH SIGIL VALUE + " suffix".
         SEND BACK SIGIL RESULT.`,
		child, env,
	)

	if err != nil || result != "42 suffix" {
		t.Fatalf("compound SUMMON semantics changed: %v", err)
	}

	entry, exists := captureSigilEntry(env, "RESULT")

	if !exists || entry.canonical != nil ||
		entry.raw != "42 suffix" {
		t.Fatal("compound expression retained incorrect identity")
	}
}

func TestAssignmentRepresentationLanguageContinuity(t *testing.T) {
	env := newSigilTable()
	raw := strings.Repeat("9", 2048)
	writeSigilInteger(
		env, "VALUE", summonOutcomeInteger(t, raw),
	)
	original, _ := captureSigilEntry(env, "VALUE")

	result, err := runReturnInvocationSource(
		t,
		`LET SIGIL RESULT BE SUMMON WORK CHILD WITH SIGIL VALUE.
         ARCWORK:
             RAISE SIGIL RESULT BY 1.
         ENDARCWORK.
         SEND BACK SIGIL RESULT.`,
		summonOutcomeArithmeticChild,
		env,
	)

	expected := "1" + strings.Repeat("0", 2047) + "1"

	if err != nil || result != expected {
		t.Fatalf("integrated exact computation failed: %v", err)
	}

	entry, exists := captureSigilEntry(env, "RESULT")

	if !exists || entry.canonical == nil ||
		entry.raw != "" || entry.text() != expected {
		t.Fatal("integrated canonical destination lost")
	}

	current, _ := captureSigilEntry(env, "VALUE")

	if current != original {
		t.Fatal("integrated invocation modified parent identity")
	}
}

func TestAssignmentRepresentationLegacyTaint(t *testing.T) {
	env := newSigilTable()
	writeSigilEntry(env, "VALUE", "secret")
	markInvisibleSigil(env, "VALUE")

	expression := []Token{
		{Type: TOK_SIGIL, Lexeme: "SIGIL"},
		{Type: TOK_IDENT, Lexeme: "VALUE"},
	}

	_, err := execLet(
		&Program{},
		assignmentRepresentationLet(expression),
		0, env, make(ephemeralScope),
	)

	result, exists := captureSigilEntry(env, "RESULT")

	if err != nil || !exists ||
		result.raw != "secret" || result.canonical != nil ||
		!isInvisibleSigil(env, "RESULT") {
		t.Fatal("legacy expression confidentiality changed")
	}
}
