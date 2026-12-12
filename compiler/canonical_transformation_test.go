package compiler

import (
	"os"
	"testing"
)

func TestCanonicalTransformationConformance(t *testing.T) {
	source, err := os.ReadFile(
		"../conformance/canonical/valid/Transformation.sic",
	)

	if err != nil {
		t.Fatal(err)
	}

	canonicalExecuteFixture(t, string(source), "35\n")
}
