package compiler

import (
	"strings"
	"testing"
)

func TestMirrorsOmenBindMissing(t *testing.T) {
	out, err := captureRunFileOutput(t, writeTempScroll(t, `
  OMEN "missing":
      BIND JSON FROM UNDEFINED_JSON AS SIGIL cfg.
      SAY: "UNEXPECTED_SUCCESS".
  FALLS_TO_RUIN:
      SAY: "BIND_RECOVERED".
  ENDOMEN.
  SAY: "CONTINUED".`))

	if err != nil {
		t.Fatalf("OMEN recovery failed: %v", err)
	}
	if !strings.Contains(out, "[SIC SAY] BIND_RECOVERED") {
		t.Fatalf("missing recovery output:\n%s", out)
	}
	if !strings.Contains(out, "[SIC SAY] CONTINUED") {
		t.Fatalf("execution did not continue:\n%s", out)
	}
	if strings.Contains(out, "UNEXPECTED_SUCCESS") {
		t.Fatal("execution continued inside failed OMEN block")
	}
}

func TestMirrorsOmenWriteMissing(t *testing.T) {
	out, err := captureRunFileOutput(t, writeTempScroll(t, `
  OMEN "missing":
      WRITE JSON UNDEFINED_JSON AS TEXT INTO SIGIL result.
      SAY: "UNEXPECTED_SUCCESS".
  FALLS_TO_RUIN:
      SAY: "WRITE_RECOVERED".
  ENDOMEN.
  SAY: "CONTINUED".`))

	if err != nil {
		t.Fatalf("OMEN recovery failed: %v", err)
	}
	if !strings.Contains(out, "[SIC SAY] WRITE_RECOVERED") {
		t.Fatalf("missing recovery output:\n%s", out)
	}
	if !strings.Contains(out, "[SIC SAY] CONTINUED") {
		t.Fatalf("execution did not continue:\n%s", out)
	}
	if strings.Contains(out, "UNEXPECTED_SUCCESS") {
		t.Fatal("execution continued inside failed OMEN block")
	}
}

func TestMirrorsOmenOutsideTry(t *testing.T) {
	err := RunFile(writeTempScroll(t, `
  BIND JSON FROM UNDEFINED_JSON AS SIGIL cfg.`))

	if err == nil {
		t.Fatal("expected unknown SIGIL error")
	}
	if _, ok := err.(*omenError); ok {
		t.Fatal("unexpected typed OMEN outside recovery block")
	}
	if !strings.Contains(err.Error(), "unknown SIGIL") {
		t.Fatalf("unexpected error: %v", err)
	}
}
