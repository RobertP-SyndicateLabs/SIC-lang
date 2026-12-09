package compiler

import (
	"strings"
	"testing"
)

func arcRepresentationStep(
	t *testing.T,
	env sigilTable,
	verb, operand string,
) {
	t.Helper()
	tokens := arcworkNumericalTokens(verb, operand)
	var next int
	var err error

	if verb == "RAISE" {
		next, err = execArcRaise(&Program{}, tokens, 0, env)
	} else {
		next, err = execArcLower(tokens, 0, env)
	}

	if err != nil {
		t.Fatal(err)
	}
	if next != len(tokens) {
		t.Fatal("incomplete statement consumption")
	}
}

func arcRepresentationRequire(
	t *testing.T,
	env sigilTable,
	want string,
) {
	t.Helper()

	// Inspect actual backing state independently.
	entry, exists := fixtureBacking(env)["value"]
	if !exists || entry.canonical == nil {
		t.Fatal("canonical destination not retained")
	}
	if entry.raw != "" {
		t.Fatal("unexpected eager textual realization")
	}

	n, ok := entry.canonical.asInteger()
	if !ok || n.String() != want {
		t.Fatal("incorrect retained INTEGER")
	}

	got, exists := getSigil(env, "value")
	if !exists || got != want {
		t.Fatal("incorrect textual observation")
	}
}

func TestArcworkRepresentationAlternating(t *testing.T) {
	env := fixtureSigilTableFromEntries(
		map[string]string{"value": "9223372036854775807"},
	)

	arcRepresentationStep(t, env, "RAISE", "1")
	arcRepresentationRequire(t, env, "9223372036854775808")

	predecessor := fixtureBacking(env)["value"].canonical

	arcRepresentationStep(t, env, "LOWER", "2")
	arcRepresentationRequire(t, env, "9223372036854775806")

	arcRepresentationStep(t, env, "RAISE", "3")
	arcRepresentationRequire(t, env, "9223372036854775809")

	old, ok := predecessor.asInteger()
	if !ok || old.String() != "9223372036854775808" {
		t.Fatal("immutable predecessor changed")
	}
}

func TestArcworkRepresentationExpandedChain(t *testing.T) {
	env := fixtureSigilTableFromEntries(
		map[string]string{"value": strings.Repeat("9", 2048)},
	)

	for i := 0; i < 16; i++ {
		arcRepresentationStep(t, env, "RAISE", "1")
	}

	arcRepresentationRequire(
		t, env, "1"+strings.Repeat("0", 2046)+"15",
	)

	for i := 0; i < 16; i++ {
		arcRepresentationStep(t, env, "LOWER", "1")
	}

	arcRepresentationRequire(
		t, env, strings.Repeat("9", 2048),
	)
}

func TestArcworkRepresentationMixedCompatibility(t *testing.T) {
	env := fixtureSigilTableFromEntries(
		map[string]string{"value": "10"},
	)

	arcRepresentationStep(t, env, "RAISE", "1")
	arcRepresentationRequire(t, env, "11")

	arcRepresentationStep(t, env, "RAISE", "0.5")

	entry := fixtureBacking(env)["value"]
	if entry.canonical != nil || entry.raw != "11.5" {
		t.Fatal("mixed arithmetic compatibility changed")
	}
}

func TestArcworkRepresentationRawReplacement(t *testing.T) {
	env := newSigilTable()

	arcRepresentationStep(t, env, "RAISE", "7")
	arcRepresentationRequire(t, env, "7")

	setSigil(env, "value", "  00042  ")

	entry := fixtureBacking(env)["value"]
	if entry.canonical != nil || entry.raw != "  00042  " {
		t.Fatal("raw replacement did not invalidate identity")
	}

	arcRepresentationStep(t, env, "RAISE", "1")
	arcRepresentationRequire(t, env, "43")
}

func TestArcworkRepresentationRejectedMutation(t *testing.T) {
	env := newSigilTable()

	arcRepresentationStep(t, env, "RAISE", "9007199254740993")
	markInvisibleSigil(env, "value")

	previous := fixtureBacking(env)["value"]
	marker := fixtureBacking(env)[sicInvisibleMetaPrefix+"value"]

	tokens := arcworkNumericalTokens("RAISE", "0.5")
	_, err := execArcRaise(&Program{}, tokens, 0, env)

	if err == nil {
		t.Fatal("inexact conversion was accepted")
	}
	if fixtureBacking(env)["value"] != previous {
		t.Fatal("rejected computation replaced representation")
	}
	if fixtureBacking(env)[sicInvisibleMetaPrefix+"value"] != marker {
		t.Fatal("rejected computation changed metadata")
	}
	if strings.Contains(err.Error(), "9007199254740993") {
		t.Fatal("protected numerical payload disclosed")
	}
}

func TestArcworkRepresentationProtectedOperand(t *testing.T) {
	env := newSigilTable()
	secret, err := parseInteger("18446744073709551617")
	if err != nil {
		t.Fatal(err)
	}

	writeSigilInteger(env, "secret", secret)
	markInvisibleSigil(env, "secret")

	tokens := arcworkNumericalTokens("RAISE", "0")
	tokens[4] = Token{Type: TOK_IDENT, Lexeme: "secret"}

	_, err = execArcRaise(&Program{}, tokens, 0, env)
	if err != nil {
		t.Fatal(err)
	}

	arcRepresentationRequire(t, env, "18446744073709551617")

	if !isInvisibleSigil(env, "value") {
		t.Fatal("protected operand classification lost")
	}

	arcRepresentationStep(t, env, "LOWER", "1")
	arcRepresentationRequire(t, env, "18446744073709551616")

	if !isInvisibleSigil(env, "value") {
		t.Fatal("protected destination classification lost")
	}
}

func TestArcworkRepresentationResourceRejection(t *testing.T) {
	env := newSigilTable()

	arcRepresentationStep(t, env, "RAISE", "17")
	previous := fixtureBacking(env)["value"]

	tokens := arcworkNumericalTokens(
		"RAISE", strings.Repeat("9", 20000),
	)

	_, err := execArcRaise(&Program{}, tokens, 0, env)

	if err == nil {
		t.Fatal("resource ceiling violation accepted")
	}
	if fixtureBacking(env)["value"] != previous {
		t.Fatal("resource rejection replaced retained value")
	}
}
