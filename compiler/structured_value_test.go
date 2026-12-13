package compiler

import (
	"errors"
	"strings"
	"testing"
)

func TestStructuredValueIdentityAndOwnership(t *testing.T) {
	items := []sicValue{valueFromInt64(7), valueFromVoid()}
	litany, err := valueFromLitany(items)
	if err != nil {
		t.Fatal(err)
	}
	items[0] = valueFromInt64(9)
	fields := []structuredField{{"z", litany}, {"a", valueFromBoolean(true)}}
	codex, err := valueFromCodex(fields)
	if err != nil {
		t.Fatal(err)
	}
	fields[0].value = valueFromVoid()
	reordered, err := valueFromCodex([]structuredField{{"a", valueFromBoolean(true)}, {"z", litany}})
	if err != nil || !codex.identical(reordered) {
		t.Fatal("CODEX identity depends on input order", err)
	}
	nested, ok := codex.codexField("z")
	if !ok {
		t.Fatal("CODEX lost field")
	}
	first, ok := nested.litanyItem(0)
	if !ok || !first.identical(valueFromInt64(7)) {
		t.Fatal("LITANY lost immutable ownership")
	}
	absent, ok := nested.litanyItem(1)
	if !ok || !absent.identical(valueFromVoid()) {
		t.Fatal("explicit VOID was lost")
	}
	if _, ok := codex.codexField("missing"); ok {
		t.Fatal("missing field confused with explicit VOID")
	}
	if _, ok := nested.litanyItem(-1); ok {
		t.Fatal("negative index admitted")
	}
	reversed, err := valueFromLitany([]sicValue{valueFromVoid(), valueFromInt64(7)})
	if err != nil || reversed.identical(litany) {
		t.Fatal("LITANY order lost", err)
	}
	if _, err := codex.render(); err == nil {
		t.Fatal("implicit serialization admitted")
	}
	if valueFromVoid().identical(sicValue{}) {
		t.Fatal("VOID confused with INVALID")
	}
	emptyCodex, err := valueFromCodex(nil)
	if err != nil {
		t.Fatal(err)
	}
	emptyLitany, err := valueFromLitany(nil)
	if err != nil || emptyCodex.identical(emptyLitany) || emptyCodex.identical(valueFromVoid()) {
		t.Fatal("empty domains confused", err)
	}
}

func TestStructuredValueAdmissionBounds(t *testing.T) {
	if _, err := valueFromCodex([]structuredField{{"a", valueFromVoid()}, {"a", valueFromVoid()}}); !errors.Is(err, errStructuredDomain) {
		t.Fatal("duplicate key admitted", err)
	}
	for _, invalid := range []sicValue{{}, valueFromFloat(1.5), valueFromText(string([]byte{255}))} {
		if _, err := valueFromLitany([]sicValue{invalid}); !errors.Is(err, errStructuredDomain) {
			t.Fatal("unsupported value admitted", err)
		}
	}
	if _, err := valueFromLitany(make([]sicValue, structuredMaxNodes)); !errors.Is(err, errStructuredLimit) {
		t.Fatal("node ceiling not enforced", err)
	}
	if _, err := valueFromLitany([]sicValue{valueFromText(strings.Repeat("x", structuredMaxBytes+1))}); !errors.Is(err, errStructuredLimit) {
		t.Fatal("byte ceiling not enforced", err)
	}
	v := valueFromVoid()
	for i := 1; i < structuredMaxDepth; i++ {
		next, err := valueFromLitany([]sicValue{v})
		if err != nil {
			t.Fatal("within-bound depth rejected", err)
		}
		v = next
	}
	if _, err := valueFromLitany([]sicValue{v}); !errors.Is(err, errStructuredLimit) {
		t.Fatal("depth ceiling not enforced", err)
	}
}
