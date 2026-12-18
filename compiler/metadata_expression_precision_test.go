package compiler

import (
	"testing"
	"time"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestMetadataExpressionLocalPrecision(t *testing.T) {
	frame := newCanonicalFrame(nil)
	value := valueFromInt64(42)
	value.observation = newObservationMetadata("SIMULATED", time.Unix(1000, 0), time.Second, true)
	storeSigilBinding(frame.sigils, "measurement", canonicalEntry(value), false)
	e := &canonicalExecutor{}
	ref := &canonical.Expression{Kind: canonical.ReferenceExpression, Value: "measurement"}
	literal := &canonical.Expression{Kind: canonical.IntegerExpression, Value: "100"}
	derived := &canonical.Expression{Kind: canonical.BinaryExpression, Operator: canonical.OpAdd, Left: ref, Right: literal}
	outcome := e.evaluateOutcome(derived, frame)
	if outcome.value.observation != value.observation {
		t.Fatal("derived dependency lost")
	}
	if !outcome.value.identical(valueFromInt64(142)) {
		t.Fatal("computed value changed")
	}
	independent := e.evaluateOutcome(literal, frame)
	if independent.value.observation != nil {
		t.Fatal("independent literal inherited earlier observation")
	}
	if e.observation != value.observation {
		t.Fatal("publication safeguard lost earlier observation")
	}
}
