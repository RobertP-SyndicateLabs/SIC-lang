package canonical

import (
	"errors"
	"testing"
)

func TestCanonicalBecomesDiagnosticPreservation(t *testing.T) {
	for _, body := range []string{
		"LET SIGIL x BE 10",
		"UNKNOWN",
		"capacity BECOME 20",
		"capacity",
		"capacity\nBECOMES 20",
	} {
		t.Run(body, func(t *testing.T) {
			_, err := Parse(
				manuscriptWith(body),
				"becomes-diagnostic.sic",
			)

			var d *Diagnostic

			if !errors.As(err, &d) ||
				d.Code != UnexpectedToken ||
				d.Span.Start.Line != 7 ||
				d.Span.Start.Column != 1 {
				t.Fatalf("unexpected diagnostic: %v", err)
			}
		})
	}
}

func TestCanonicalBecomesStructuralRecognition(t *testing.T) {
	for _, body := range []string{
		"capacity BECOMES 20",
		"capacity becomes 20",
		"becomes BECOMES 20",
		"capacity BECOMES\n20",
	} {
		t.Run(body, func(t *testing.T) {
			result, err := Parse(
				manuscriptWith(body),
				"becomes-structure.sic",
			)

			if err != nil || result == nil {
				t.Fatalf("mutation not recognized: %v", err)
			}

			if len(result.Works) != 1 ||
				len(result.Works[0].Body) != 1 ||
				result.Works[0].Body[0].Kind != Mutation {
				t.Fatal("existing Mutation AST not preserved")
			}
		})
	}
}
