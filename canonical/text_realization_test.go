package canonical

import (
	"errors"
	"testing"
)

func TestTextRealizationAcceptance(t *testing.T) {
	expressions := []string{
		`TEXT(0)`,
		`TEXT(-1)`,
		`TEXT(18446744073709551617)`,
		`TEXT(2 + 3 * 4)`,
		`TEXT((2 + 3) * 4)`,
		`"value=" + TEXT(42)`,
		`TEXT(OBSERVE "memory.total")`,
	}

	for _, expression := range expressions {
		t.Run(expression, func(t *testing.T) {
			source := altarTestSource(
				"SIGIL result AS TEXT BE "+
					expression+"\nSAY: result",
				"",
			)

			if _, err := Check(
				source, "text.sic",
			); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestTextRealizationTypeRejection(t *testing.T) {
	expressions := []string{
		`TEXT("42")`,
		`TEXT(TRUE)`,
		`TEXT(TEXT(42))`,
		`"value=" + 42`,
	}

	for _, expression := range expressions {
		t.Run(expression, func(t *testing.T) {
			source := altarTestSource(
				"SIGIL result BE "+expression,
				"",
			)

			_, err := Check(
				source, "invalid_text.sic",
			)

			var diagnostic *Diagnostic

			if !errors.As(err, &diagnostic) ||
				diagnostic.Code != TypeMismatch {
				t.Fatalf(
					"unexpected diagnostic: %v",
					err,
				)
			}
		})
	}
}

func TestTextRealizationGrammarRejection(t *testing.T) {
	expressions := []string{
		`TEXT()`,
		`TEXT(42`,
		`TEXT(42, 43)`,
		`TEXT 42`,
	}

	for _, expression := range expressions {
		t.Run(expression, func(t *testing.T) {
			source := altarTestSource(
				"SIGIL result BE "+expression,
				"",
			)

			if _, err := Check(
				source, "invalid_text.sic",
			); err == nil {
				t.Fatal("invalid realization accepted")
			}
		})
	}
}
