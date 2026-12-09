package compiler

import (
	"strings"
	"testing"
)

func expressionRepresentationForms(name string) [][]Token {
	return [][]Token{
		{
			{Type: TOK_SIGIL, Lexeme: "SIGIL"},
			{Type: TOK_IDENT, Lexeme: name},
		},
		{
			{Type: TOK_DOLLAR, Lexeme: "$"},
			{Type: TOK_IDENT, Lexeme: name},
		},
		{
			{Type: TOK_IDENT, Lexeme: name},
		},
	}
}

func TestExpressionRepresentationExactIdentity(t *testing.T) {
	env := newSigilTable()

	n, err := parseInteger(strings.Repeat("9", 2048))
	if err != nil {
		t.Fatal(err)
	}

	writeSigilInteger(env, "value", n)
	original := fixtureBacking(env)["value"]

	for _, tokens := range expressionRepresentationForms("value") {
		i := 0

		got, err := parsePrimary(
			&Program{}, tokens, &i,
			env, exprPolicyExactInteger,
		)

		if err != nil {
			t.Fatal(err)
		}
		if i != len(tokens) {
			t.Fatal("incomplete reference consumption")
		}
		if got.kind != exprInt || got.i.cmp(n) != 0 {
			t.Fatal("exact numerical identity lost")
		}
		if got.i.large != n.large {
			t.Fatal("expanded INTEGER was unnecessarily reconstructed")
		}
		if got.tainted {
			t.Fatal("public value unexpectedly classified")
		}
		if fixtureBacking(env)["value"] != original {
			t.Fatal("expression access changed stored representation")
		}
	}
}

func TestExpressionRepresentationProtectedIdentity(t *testing.T) {
	env := newSigilTable()

	n, err := parseInteger("18446744073709551617")
	if err != nil {
		t.Fatal(err)
	}

	writeSigilInteger(env, "secret", n)
	markInvisibleSigil(env, "secret")

	original := fixtureBacking(env)["secret"]
	marker := fixtureBacking(env)[sicInvisibleMetaPrefix+"secret"]

	for _, tokens := range expressionRepresentationForms("secret") {
		i := 0

		got, err := parsePrimary(
			&Program{}, tokens, &i,
			env, exprPolicyExactInteger,
		)

		if err != nil {
			t.Fatal(err)
		}
		if got.kind != exprInt || got.i.large != n.large {
			t.Fatal("protected numerical identity lost")
		}
		if !got.tainted {
			t.Fatal("protected classification lost")
		}
		if fixtureBacking(env)["secret"] != original ||
			fixtureBacking(env)[sicInvisibleMetaPrefix+"secret"] != marker {
			t.Fatal("protected binding changed during access")
		}
	}
}

func TestExpressionRepresentationLegacyCompatibility(t *testing.T) {
	retained := newSigilTable()
	raw := newSigilTable()

	n, err := parseInteger("9007199254740993")
	if err != nil {
		t.Fatal(err)
	}

	writeSigilInteger(retained, "value", n)
	writeSigilEntry(raw, "value", "9007199254740993")

	for _, tokens := range expressionRepresentationForms("value") {
		i, j := 0, 0

		a, errA := parsePrimary(
			&Program{}, tokens, &i,
			retained, exprPolicyLegacy,
		)

		b, errB := parsePrimary(
			&Program{}, tokens, &j,
			raw, exprPolicyLegacy,
		)

		if errA != nil || errB != nil {
			t.Fatal("legacy access failed")
		}
		if a.kind != b.kind ||
			a.String() != b.String() ||
			a.tainted != b.tainted ||
			i != j {
			t.Fatal("legacy expression semantics changed")
		}
	}
}

func TestExpressionRepresentationRawContinuity(t *testing.T) {
	env := newSigilTable()
	writeSigilEntry(env, "value", "  00042  ")

	original := fixtureBacking(env)["value"]

	for _, tokens := range expressionRepresentationForms("value") {
		i := 0

		got, err := parsePrimary(
			&Program{}, tokens, &i,
			env, exprPolicyExactInteger,
		)

		if err != nil {
			t.Fatal(err)
		}
		if got.kind != exprInt || got.i.String() != "42" {
			t.Fatal("raw numerical coercion changed")
		}
		if fixtureBacking(env)["value"] != original {
			t.Fatal("raw expression access mutated storage")
		}
	}
}

func TestExpressionRepresentationMissingAndEmpty(t *testing.T) {
	env := newSigilTable()

	for _, tokens := range expressionRepresentationForms("value") {
		i := 0

		_, err := parsePrimary(
			&Program{}, tokens, &i,
			env, exprPolicyExactInteger,
		)

		if err == nil {
			t.Fatal("missing reference accepted")
		}
	}

	writeSigilEntry(env, "value", "")

	for _, tokens := range expressionRepresentationForms("value") {
		i := 0

		got, err := parsePrimary(
			&Program{}, tokens, &i,
			env, exprPolicyExactInteger,
		)

		if err != nil || got.kind != exprText || got.String() != "" {
			t.Fatal("empty reference semantics changed")
		}
	}
}

func TestExpressionRepresentationArcworkIntegration(t *testing.T) {
	env := newSigilTable()

	n, err := parseInteger("18446744073709551617")
	if err != nil {
		t.Fatal(err)
	}

	writeSigilInteger(env, "operand", n)
	markInvisibleSigil(env, "operand")

	original := fixtureBacking(env)["operand"]

	for _, form := range expressionRepresentationForms("operand") {
		writeSigilEntry(env, "value", "1")

		tokens := []Token{
			{Type: TOK_RAISE, Lexeme: "RAISE"},
			{Type: TOK_SIGIL, Lexeme: "SIGIL"},
			{Type: TOK_IDENT, Lexeme: "value"},
			{Type: TOK_IDENT, Lexeme: "BY"},
		}

		tokens = append(tokens, form...)
		tokens = append(tokens, Token{Type: TOK_DOT, Lexeme: "."})

		next, err := execArcRaise(
			&Program{}, tokens, 0, env,
		)

		if err != nil {
			t.Fatal(err)
		}
		if next != len(tokens) {
			t.Fatal("incomplete ARCWORK consumption")
		}

		arcRepresentationRequire(
			t, env, "18446744073709551618",
		)

		if !isInvisibleSigil(env, "value") {
			t.Fatal("expression confidentiality lost")
		}
		if fixtureBacking(env)["operand"] != original {
			t.Fatal("operand representation mutated")
		}
	}
}
