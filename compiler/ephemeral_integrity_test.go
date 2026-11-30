package compiler

import (
	"strings"
	"testing"
)

func TestEphemeralIntegrityDirectTaint(t *testing.T) {
	out, err := captureRunFileOutput(t, writeTempScroll(t, `
  INVISIBLE SIGIL SECRET BE "ephemeral_private".
  EPHEMERAL SIGIL TEMP BE SECRET.
  SAY: TEMP.`))

	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(out, "ephemeral_private") {
		t.Fatal("EPHEMERAL SIGIL leaked invisible data")
	}

	if !strings.Contains(out, "[SIC SAY] [REDACTED]") {
		t.Fatalf("expected redaction; got:\n%s", out)
	}
}

func TestEphemeralIntegrityLetTaint(t *testing.T) {
	out, err := captureRunFileOutput(t, writeTempScroll(t, `
  INVISIBLE SIGIL SECRET BE "ephemeral_private".
  LET EPHEMERAL SIGIL TEMP BE SECRET.
  SAY: TEMP.`))

	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(out, "ephemeral_private") {
		t.Fatal("LET EPHEMERAL leaked invisible data")
	}

	if !strings.Contains(out, "[SIC SAY] [REDACTED]") {
		t.Fatalf("expected redaction; got:\n%s", out)
	}
}

func TestEphemeralIntegrityOrdinaryLetTaint(t *testing.T) {
	out, err := captureRunFileOutput(t, writeTempScroll(t, `
  INVISIBLE SIGIL SECRET BE "ephemeral_private".
  LET SIGIL COPY BE SECRET.
  SAY: COPY.`))

	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(out, "ephemeral_private") {
		t.Fatal("LET SIGIL leaked invisible data")
	}

	if !strings.Contains(out, "[SIC SAY] [REDACTED]") {
		t.Fatalf("expected redaction; got:\n%s", out)
	}
}

func TestEphemeralIntegrityPublicValues(t *testing.T) {
	out, err := captureRunFileOutput(t, writeTempScroll(t, `
  EPHEMERAL SIGIL FIRST BE "public_value".
  LET EPHEMERAL SIGIL SECOND BE FIRST.
  SAY: FIRST.
  SAY: SECOND.`))

	if err != nil {
		t.Fatal(err)
	}

	if strings.Count(out, "[SIC SAY] public_value") != 2 {
		t.Fatalf("public values changed:\n%s", out)
	}
}

func TestEphemeralIntegrityExistingInvisible(t *testing.T) {
	out, err := captureRunFileOutput(t, writeTempScroll(t, `
  INVISIBLE SIGIL TEMP BE "original".
  EPHEMERAL SIGIL TEMP BE "replacement_one".
  SAY: TEMP.
  LET EPHEMERAL SIGIL TEMP BE "replacement_two".
  SAY: TEMP.`))

	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(out, "replacement_one") ||
		strings.Contains(out, "replacement_two") {
		t.Fatal("assignment removed existing invisibility")
	}

	if strings.Count(out, "[SIC SAY] [REDACTED]") != 2 {
		t.Fatalf("destination lost invisibility:\n%s", out)
	}
}

func TestEphemeralIntegrityExplicitInvisible(t *testing.T) {
	out, err := captureRunFileOutput(t, writeTempScroll(t, `
  LET EPHEMERAL INVISIBLE SIGIL TEMP BE "explicit_private".
  SAY: TEMP.`))

	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(out, "explicit_private") {
		t.Fatal("explicit invisible EPHEMERAL leaked data")
	}

	if !strings.Contains(out, "[SIC SAY] [REDACTED]") {
		t.Fatalf("expected redaction; got:\n%s", out)
	}
}
