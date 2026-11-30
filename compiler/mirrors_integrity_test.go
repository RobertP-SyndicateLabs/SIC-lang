package compiler

import (
	"strings"
	"testing"
)

func TestMirrorsIntegrityBindInvisible(t *testing.T) {
	out, err := captureRunFileOutput(t, writeTempScroll(t, `
  INVISIBLE SIGIL RAW BE "{\"secret\":\"mirror_private\"}".
  BIND JSON FROM RAW AS SIGIL cfg.
  SAY: cfg.`))

	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "mirror_private") {
		t.Fatal("BIND JSON leaked invisible data")
	}
	if !strings.Contains(out, "[SIC SAY] [REDACTED]") {
		t.Fatalf("expected redaction; got:\n%s", out)
	}
}

func TestMirrorsIntegrityWriteInvisible(t *testing.T) {
	out, err := captureRunFileOutput(t, writeTempScroll(t, `
  INVISIBLE SIGIL RAW BE "{\"secret\":\"mirror_private\"}".
  WRITE JSON RAW AS TEXT INTO SIGIL result.
  SAY: result.`))

	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "mirror_private") {
		t.Fatal("WRITE JSON leaked invisible data")
	}
	if !strings.Contains(out, "[SIC SAY] [REDACTED]") {
		t.Fatalf("expected redaction; got:\n%s", out)
	}
}

func TestMirrorsIntegrityExistingInvisible(t *testing.T) {
	out, err := captureRunFileOutput(t, writeTempScroll(t, `
  INVISIBLE SIGIL cfg BE "{}".
  BIND JSON FROM "{\"value\":1}" AS SIGIL cfg.
  SAY: cfg.
  WRITE JSON "{\"value\":2}" AS TEXT INTO SIGIL cfg.
  SAY: cfg.`))

	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(out, "[SIC SAY] [REDACTED]") != 2 {
		t.Fatalf("destination lost invisibility:\n%s", out)
	}
}

func TestMirrorsIntegrityPublicJSON(t *testing.T) {
	out, err := captureRunFileOutput(t, writeTempScroll(t, `
  BIND JSON FROM "{\"value\":1}" AS SIGIL cfg.
  WRITE JSON cfg AS TEXT INTO SIGIL result.
  SAY: cfg.
  SAY: result.`))

	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(out, `[SIC SAY] {"value":1}`) != 2 {
		t.Fatalf("public JSON changed:\n%s", out)
	}
}
