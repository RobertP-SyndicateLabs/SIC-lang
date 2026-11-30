package compiler

import (
	"strings"
	"testing"
)

func TestEphemeralBlockSimple(t *testing.T) {
	out, err := captureRunFileOutput(t, writeTempScroll(t, `
  EPHEMERAL:
      SAY: "SIMPLE_BLOCK".
  END EPHEMERAL.
  SAY: "CONTINUED".`))

	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(out, "[SIC SAY] SIMPLE_BLOCK") ||
		!strings.Contains(out, "[SIC SAY] CONTINUED") {
		t.Fatalf("simple block failed:\n%s", out)
	}
}

func TestEphemeralBlockDirectDeclaration(t *testing.T) {
	out, err := captureRunFileOutput(t, writeTempScroll(t, `
  EPHEMERAL:
      EPHEMERAL SIGIL TEMP BE "DIRECT_VALUE".
      SAY: TEMP.
  END EPHEMERAL.
  SAY: "CONTINUED".`))

	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(out, "[SIC SAY] DIRECT_VALUE") ||
		!strings.Contains(out, "[SIC SAY] CONTINUED") {
		t.Fatalf("declaration block failed:\n%s", out)
	}
}

func TestEphemeralBlockLetDeclaration(t *testing.T) {
	out, err := captureRunFileOutput(t, writeTempScroll(t, `
  EPHEMERAL:
      LET EPHEMERAL SIGIL TEMP BE "LET_VALUE".
      SAY: TEMP.
  END EPHEMERAL.
  SAY: "CONTINUED".`))

	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(out, "[SIC SAY] LET_VALUE") ||
		!strings.Contains(out, "[SIC SAY] CONTINUED") {
		t.Fatalf("LET declaration block failed:\n%s", out)
	}
}

func TestEphemeralBlockNested(t *testing.T) {
	out, err := captureRunFileOutput(t, writeTempScroll(t, `
  EPHEMERAL:
      SAY: "OUTER_BEFORE".
      EPHEMERAL:
          SAY: "INNER_BLOCK".
      END EPHEMERAL.
      SAY: "OUTER_AFTER".
  END EPHEMERAL.
  SAY: "CONTINUED".`))

	if err != nil {
		t.Fatal(err)
	}

	expected := []string{
		"[SIC SAY] OUTER_BEFORE",
		"[SIC SAY] INNER_BLOCK",
		"[SIC SAY] OUTER_AFTER",
		"[SIC SAY] CONTINUED",
	}

	remaining := out

	for _, marker := range expected {
		pos := strings.Index(remaining, marker)
		if pos < 0 {
			t.Fatalf("missing or unordered %q:\n%s", marker, out)
		}
		remaining = remaining[pos+len(marker):]
	}
}

func TestEphemeralBlockUnmatched(t *testing.T) {
	_, err := captureRunFileOutput(t, writeTempScroll(t, `
  EPHEMERAL:
      SAY: "UNCLOSED_BLOCK".`))

	if err == nil {
		t.Fatal("unmatched EPHEMERAL block was accepted")
	}

	if !strings.Contains(err.Error(), "unmatched END EPHEMERAL") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestEphemeralBlockColonless(t *testing.T) {
	out, err := captureRunFileOutput(t, writeTempScroll(t, `
  EPHEMERAL
      EPHEMERAL
          SAY: "COLONLESS_INNER".
      END EPHEMERAL.
  END EPHEMERAL.
  SAY: "CONTINUED".`))

	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(out, "[SIC SAY] COLONLESS_INNER") ||
		!strings.Contains(out, "[SIC SAY] CONTINUED") {
		t.Fatalf("colonless block failed:\n%s", out)
	}
}

func TestEphemeralBlockCombinedModifiers(t *testing.T) {
	out, err := captureRunFileOutput(t, writeTempScroll(t, `
  EPHEMERAL:
      LET INVISIBLE EPHEMERAL SIGIL TEMP BE "private_marker".
      SAY: TEMP.
  END EPHEMERAL.
  SAY: "CONTINUED".`))

	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(out, "private_marker") {
		t.Fatal("combined modifiers leaked invisible data")
	}

	if !strings.Contains(out, "[SIC SAY] [REDACTED]") ||
		!strings.Contains(out, "[SIC SAY] CONTINUED") {
		t.Fatalf("combined modifiers failed:\n%s", out)
	}
}

func TestEphemeralBlockImplicitSigil(t *testing.T) {
	out, err := captureRunFileOutput(t, writeTempScroll(t, `
  EPHEMERAL:
      LET EPHEMERAL TEMP BE "IMPLICIT_VALUE".
      SAY: TEMP.
  END EPHEMERAL.
  SAY: "CONTINUED".`))

	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(out, "[SIC SAY] IMPLICIT_VALUE") ||
		!strings.Contains(out, "[SIC SAY] CONTINUED") {
		t.Fatalf("implicit SIGIL failed:\n%s", out)
	}
}
