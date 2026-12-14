package compiler

import "testing"

func TestFractionRetainedValueIdentity(t *testing.T) {
	a, err := valueFromFraction(fractionFixture(t, 2, 6))
	if err != nil {
		t.Fatal(err)
	}
	b, err := valueFromFraction(fractionFixture(t, 1, 3))
	if err != nil {
		t.Fatal(err)
	}
	if !a.identical(b) || a.identical(valueFromText("1/3")) {
		t.Fatal("fraction identity mismatch")
	}
	if text, err := a.render(); err != nil || text != "1/3" {
		t.Fatal("fraction rendering", text, err)
	}
	if _, ok := a.asInteger(); ok {
		t.Fatal("implicit integer conversion")
	}
	if _, ok := a.asFloat(); ok {
		t.Fatal("implicit float conversion")
	}
	f, ok := a.asFraction()
	if !ok {
		t.Fatal("fraction identity lost")
	}
	requireFraction(t, f, "1/3")
	whole, err := valueFromFraction(fractionFixture(t, 4, 2))
	if err != nil {
		t.Fatal(err)
	}
	if whole.identical(valueFromInt64(2)) {
		t.Fatal("whole fraction collapsed into INTEGER")
	}
	if _, err := valueFromFraction(sicFraction{}); err == nil {
		t.Fatal("invalid fraction retained")
	}
	if _, ok := (sicValue{kind: valueFraction}).asFraction(); ok {
		t.Fatal("missing payload accepted")
	}
}
