package canonical

import (
	"errors"
	"testing"
)

func TestCanonicalObservationAcceptance(t *testing.T) {
	source := altarTestSource(
		`SIGIL total AS INTEGER BE OBSERVE "memory.total"
SIGIL available BE observe "memory.available"
SIGIL occupied BE total - available
SIGIL provider AS TEXT BE Observe "source"
SAY: occupied
SAY: provider`,
		"",
	)

	manuscript, err := Check(source, "observation.sic")

	if err != nil {
		t.Fatal(err)
	}

	expression := manuscript.Works[0].Body[0].Expression

	if expression == nil ||
		expression.Kind != ObservationExpression ||
		expression.Value != "memory.total" {
		t.Fatal("incorrect observation representation")
	}
}

func TestCanonicalObservationIdentifierCompatibility(t *testing.T) {
	if IsKeyword("OBSERVE") || IsKeyword("Observe") {
		t.Fatal("existing identifier reserved")
	}

	source := altarTestSource(
		`SIGIL Observe BE 42
SAY: Observe
SUMMON WORK Observe TO YIELD SIGIL result
SAY: result
ALTAR AT "127.0.0.1:0":
    ROUTE GET "/" TO WORK Observe
CEASE ALTAR`,
		altarTestWorker,
	)

	if _, err := Check(source, "compatibility.sic"); err != nil {
		t.Fatal(err)
	}
}

func TestCanonicalObservationRejections(t *testing.T) {
	cases := []struct {
		body string
		code DiagnosticCode
	}{
		{
			`SIGIL value BE OBSERVE "unknown"`,
			InvalidObservation,
		},
		{
			`SIGIL value BE OBSERVE "/proc/meminfo"`,
			InvalidObservation,
		},
		{
			`SIGIL value BE OBSERVE "MEMORY.TOTAL"`,
			InvalidObservation,
		},
		{
			`SIGIL value AS TEXT BE OBSERVE "memory.total"`,
			TypeMismatch,
		},
		{
			`SIGIL value AS INTEGER BE OBSERVE "source"`,
			TypeMismatch,
		},
		{
			`SIGIL value BE OBSERVE`,
			UnboundSigil,
		},
	}

	for _, tc := range cases {
		t.Run(tc.body, func(t *testing.T) {
			manuscript, err := Check(
				altarTestSource(tc.body, ""),
				"invalid_observation.sic",
			)

			var diagnostic *Diagnostic

			if manuscript != nil ||
				!errors.As(err, &diagnostic) ||
				diagnostic.Code != tc.code {
				t.Fatalf("unexpected diagnostic: %v", err)
			}
		})
	}
}

func TestCanonicalObservationGrammarRejections(t *testing.T) {
	cases := []string{
		`SIGIL value BE OBSERVE 42`,
		`SIGIL value BE OBSERVE metric`,
		`SIGIL value BE OBSERVE "source" "extra"`,
	}

	for _, body := range cases {
		t.Run(body, func(t *testing.T) {
			manuscript, err := Parse(
				altarTestSource(body, ""),
				"invalid_grammar.sic",
			)

			if err == nil || manuscript != nil {
				t.Fatal("invalid observation grammar accepted")
			}
		})
	}
}
