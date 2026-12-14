package compiler

import (
	"bytes"
	"context"
	"errors"
	"testing"
)

func TestJSONGovernanceRefinementLifetime(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if result, err := refineJSONWithLifetime(newExecutionLifetime(ctx), "[]"); result != "" || !errors.Is(err, context.Canceled) {
		t.Fatal("canceled refinement", result, err)
	}
}

func TestJSONGovernanceFractionExclusion(t *testing.T) {
	value, err := valueFromFraction(fractionFixture(t, 1, 3))
	if err != nil {
		t.Fatal(err)
	}
	if text, err := inscribeStructuredJSON(value, nil); text != "" || !errors.Is(err, errStructuredDomain) {
		t.Fatal("fraction silently serialized", text, err)
	}
	var output bytes.Buffer
	err = ExecuteCanonical(canonicalFixture("SIGIL f BE FRACTION 1 OVER 3\nSAY: INSCRIBE f AS JSON"), "fraction-json.sic", &output)
	if err == nil || output.Len() != 0 {
		t.Fatal("fraction manuscript inscription admitted", err)
	}
}
