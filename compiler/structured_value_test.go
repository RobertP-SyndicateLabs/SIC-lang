package compiler

import (
	"errors"
	"math"
	"math/big"
	"math/rand"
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

func TestStructuredIntegerByteMeasurement(t *testing.T) {
	values := []int64{
		math.MinInt64, math.MinInt64 + 1, -100, -99, -10, -9, -1,
		0, 1, 9, 10, 99, 100, math.MaxInt64 - 1, math.MaxInt64,
	}
	r := rand.New(rand.NewSource(90921))
	for i := 0; i < 1000; i++ {
		values = append(values, int64(r.Uint64()))
	}
	for _, n := range values {
		v := integerFromInt64(n)
		depth, nodes, bytes, err := structuredMeasure(valueFromInteger(v))
		if err != nil || depth != 1 || nodes != 1 || bytes != len(v.String()) {
			t.Fatalf("measure %d = %d, %d, %d, %v", n, depth, nodes, bytes, err)
		}
	}
	expanded, err := integerFromBig(new(big.Int).Lsh(big.NewInt(-1), 128))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, bytes, err := structuredMeasure(valueFromInteger(expanded)); err != nil || bytes != len(expanded.String()) {
		t.Fatalf("expanded measure = %d, %v", bytes, err)
	}
}

func TestStructuredDecodedOwnershipRetainsExactBounds(t *testing.T) {
	var checks int
	value, err := interpretStructuredJSON(`{"z":[-9223372036854775808,0,null],"a":{"":9223372036854775808}}`, func() { checks++ })
	if err != nil {
		t.Fatal(err)
	}
	meta := value.structured
	if checks == 0 || meta == nil || meta.depth != 3 || meta.nodes != 7 || meta.bytes != 42 {
		t.Fatalf("unexpected decoded metadata: %+v, %d checks", meta, checks)
	}
	if meta.fields[0].name != "a" || meta.fields[1].name != "z" {
		t.Fatalf("keys lost canonical order: %+v", meta.fields)
	}
	if _, err := interpretStructuredJSON(`{"same":0,"s\u0061me":1}`, nil); !errors.Is(err, errStructuredDomain) {
		t.Fatalf("duplicate decoded key lost its domain failure: %v", err)
	}
	if _, err := interpretStructuredJSON("[0,"+strings.Repeat("0,", structuredMaxNodes-2)+"0]", nil); !errors.Is(err, errStructuredLimit) {
		t.Fatalf("node ceiling lost its resource failure: %v", err)
	}
}
