package compiler

import (
	"bytes"
	"context"
	"errors"
	"math"
	"testing"
	"time"
)

func TestTemporalDurationAdmission(t *testing.T) {
	for unit, expected := range map[string]time.Duration{
		"NANOSECOND":  time.Nanosecond,
		"MICROSECOND": time.Microsecond,
		"MILLISECOND": time.Millisecond,
		"SECOND":      time.Second,
		"MINUTE":      time.Minute,
		"HOUR":        time.Hour,
	} {
		got, err := exactTemporalDuration(integerFromInt64(1), unit)
		if err != nil || got != expected {
			t.Fatalf("%s: %v %v", unit, got, err)
		}
	}
	for _, value := range []exprValue{makeFloat(math.NaN()), makeFloat(math.Inf(1)), makeFloat(-1), makeInt(math.MaxInt64)} {
		if _, err := historicalTemporalDuration(value); err == nil {
			t.Fatal("invalid duration admitted")
		}
	}
	got, err := historicalTemporalDuration(makeFloat(0.5))
	if err != nil || got != 500*time.Millisecond {
		t.Fatal("historical fractional duration lost", got, err)
	}
}

func TestCanonicalAwait(t *testing.T) {
	canonicalExecuteFixture(t, canonicalFixture(`
SIGIL interval BE 1
AWAIT interval NANOSECOND
AWAIT 0 MICROSECONDS
AWAIT 0 MILLISECONDS
AWAIT 0 SECONDS
AWAIT 0 MINUTES
AWAIT 0 HOURS
SAY: "complete"
`), "complete\n")
	for _, body := range []string{
		"AWAIT -1 SECONDS",
		"AWAIT 9223372036854775807 HOURS",
		"INVISIBLE SIGIL secret BE 0\nAWAIT secret SECONDS",
	} {
		var output bytes.Buffer
		if err := ExecuteCanonical(canonicalFixture(body), "await.sic", &output); err == nil || output.Len() != 0 {
			t.Fatal("invalid suspension admitted", body, err)
		}
	}
}

func TestCanonicalAwaitDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	var output bytes.Buffer
	err := ExecuteCanonicalContext(ctx, canonicalFixture("AWAIT 60 SECONDS\nSAY: \"unexpected\""), "await.sic", &output)
	if !errors.Is(err, context.DeadlineExceeded) || output.Len() != 0 {
		t.Fatal("suspension did not preserve deadline", err)
	}
}
