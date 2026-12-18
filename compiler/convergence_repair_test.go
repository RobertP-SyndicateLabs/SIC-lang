package compiler

import (
	"errors"
	"io"
	"math"
	"math/big"
	"strings"
	"testing"
)

func TestConvergenceDurationDiagnostics(t *testing.T) {
	for _, v := range []exprValue{makeInt(-1), makeFloat(-0.5)} {
		if _, err := historicalTemporalDuration(v); !errors.Is(err, errNegativeDuration) {
			t.Fatal("negative duration classification", err)
		}
	}
	if _, err := exactTemporalDuration(integerFromInt64(math.MaxInt64), "HOUR"); err == nil || errors.Is(err, errNegativeDuration) {
		t.Fatal("overflow classification", err)
	}
	path := writeTempScroll(t, "  SLEEP FOR -1 SECONDS.")
	err := RunFile(path)
	if !errors.Is(err, errNegativeDuration) || !strings.Contains(err.Error(), "SLEEP: duration must be >= 0 at "+path+":6:3") {
		t.Fatal("historical diagnostic", err)
	}
	err = ExecuteCanonical(canonicalFixture("AWAIT -1 SECONDS"), "await.sic", io.Discard)
	if !errors.Is(err, errNegativeDuration) {
		t.Fatal("canonical negative duration", err)
	}
}

func TestConvergenceIntegerResourceDiagnostic(t *testing.T) {
	maximum := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), sicIntegerMaxBits), big.NewInt(1))
	err := ExecuteCanonical(canonicalFixture("SAY: "+maximum.String()+" + 1"), "limit.sic", io.Discard)
	var failure *CanonicalRuntimeError
	if !errors.Is(err, errIntegerLimit) || !errors.As(err, &failure) || failure.Code != "C1-R001" {
		t.Fatal("INTEGER resource diagnostic", err)
	}
	err = ExecuteCanonical(canonicalFixture("SAY: 1 / 0"), "division.sic", io.Discard)
	if !errors.As(err, &failure) || failure.Code != "C1-R010" {
		t.Fatal("arithmetic diagnostic", err)
	}
}
