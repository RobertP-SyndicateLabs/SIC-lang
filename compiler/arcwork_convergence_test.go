package compiler

import (
	"context"
	"errors"
	"testing"
)

func TestArcworkCanonicalMigration(t *testing.T) {
	env := fixtureSigilTableFromEntries(map[string]string{"value": "9223372036854775807"})
	arcRepresentationStep(t, env, "RAISE", "3")
	arcRepresentationStep(t, env, "LOWER", "1")
	arcRepresentationRequire(t, env, "9223372036854775809")

	canonicalExecuteFixture(t, canonicalFixture(`
SIGIL value BE 9223372036854775807
value BECOMES value + 3
value BECOMES value - 1
SAY: value
`), "9223372036854775809\n")
}

func TestArcworkCanceledMutation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	lifetime := newExecutionLifetime(ctx)
	env := fixtureSigilTableFromEntries(map[string]string{"value": "10"})
	previous := captureSigilBinding(env, "value")
	_, err := execArcRaise(&Program{lifetime: lifetime}, arcworkNumericalTokens("RAISE", "1"), 0, env)
	if !errors.Is(err, context.Canceled) {
		t.Fatal("canceled raise", err)
	}
	_, err = execArcLowerWithLifetime(lifetime, arcworkNumericalTokens("LOWER", "1"), 0, env)
	if !errors.Is(err, context.Canceled) {
		t.Fatal("canceled lower", err)
	}
	if captureSigilBinding(env, "value") != previous {
		t.Fatal("canceled mutation modified destination")
	}
}
