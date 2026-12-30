package canonical

import (
	"strings"
	"testing"
)

func TestCollectionContextualDelimiterReferences(t *testing.T) {
	for _, name := range []string{"count", "COUNT", "Count", "keys", "KEYS", "Keys", "merge", "MERGE", "Merge"} {
		for _, tc := range []struct {
			source  string
			operand func(*Expression) *Expression
		}{
			{"FRACTION " + name + " OVER 2", func(x *Expression) *Expression { return x.Left }},
			{"FRACTION -" + name + " OVER 2", func(x *Expression) *Expression { return x.Left.Right }},
			{"FRACTION " + name + " OVER over", func(x *Expression) *Expression { return x.Left }},
			{"EXTRACT " + name + " FROM record TO YIELD INTEGER", func(x *Expression) *Expression { return x.Left }},
			{"EXTRACT " + name + " FROM from TO YIELD INTEGER", func(x *Expression) *Expression { return x.Left }},
		} {
			x := tc.operand(expressionOf(t, tc.source))
			if x == nil || x.Kind != ReferenceExpression || !strings.EqualFold(x.Value, name) {
				t.Fatalf("%s: wrong reference: %+v", tc.source, x)
			}
		}
		for _, unit := range []string{"NANOSECONDS", "microsecond", "MILLISECONDS", "SECONDS", "MINUTES", "HOURS"} {
			m := mustParse(t, manuscriptWith("AWAIT "+name+" "+unit))
			x := m.Works[0].Body[0].Expression
			if x.Kind != ReferenceExpression || !strings.EqualFold(x.Value, name) {
				t.Fatalf("%s %s: %+v", name, unit, x)
			}
		}
	}
}

func TestCollectionContextualDelimiterOperators(t *testing.T) {
	for _, tc := range []struct {
		source string
		kind   ExpressionKind
	}{
		{"FRACTION COUNT over OVER 2", CollectionCountExpression},
		{"FRACTION COUNT over OVER -1", CollectionCountExpression},
		{"EXTRACT COUNT from FROM record TO YIELD INTEGER", CollectionCountExpression},
		{"EXTRACT KEYS from FROM record TO YIELD INTEGER", CollectionKeysExpression},
		{"EXTRACT MERGE from WITH other FROM record TO YIELD INTEGER", CollectionMergeExpression},
		{"FRACTION COUNT (MERGE over WITH other) OVER 2", CollectionCountExpression},
		{"FRACTION COUNT over OVER over", CollectionCountExpression},
	} {
		x := expressionOf(t, tc.source).Left
		if x.Kind != tc.kind {
			t.Fatalf("%s: %+v", tc.source, x)
		}
	}
	for _, expr := range []string{"COUNT seconds SECONDS", "COUNT seconds + 0 SECONDS", "COUNT seconds MILLISECONDS"} {
		m := mustParse(t, manuscriptWith("AWAIT "+expr))
		x := m.Works[0].Body[0].Expression
		if x.Kind == BinaryExpression {
			x = x.Left
		}
		if x.Kind != CollectionCountExpression {
			t.Fatalf("%s: %+v", expr, x)
		}
	}
}

func TestCollectionContextualMalformedAndPriority(t *testing.T) {
	for _, body := range []string{
		"SIGIL count BE 7\nSAY: FRACTION count OVER",
		"SIGIL keys BE \"k\"\nSAY: EXTRACT keys FROM",
		"SIGIL merge BE 0\nAWAIT merge",
		"SAY: FRACTION COUNT over OVER",
		"SAY: EXTRACT COUNT from FROM row TO YIELD",
	} {
		if _, err := Check(manuscriptWith(body), "malformed.sic"); err == nil {
			t.Fatalf("unexpected admission: %s", body)
		}
	}
	// VII's interpretation in ambiguous grammar must not silently change.
	x := expressionOf(t, "FRACTION count OVER over - FRACTION 1 OVER 1")
	if x.Kind != FractionExpression || x.Left.Kind != CollectionCountExpression {
		t.Fatalf("VII priority changed: %+v", x)
	}
	y := expressionOf(t, "FRACTION (count) OVER over - FRACTION 1 OVER 1")
	if y.Kind != BinaryExpression || y.Left.Kind != FractionExpression || y.Left.Left.Kind != ReferenceExpression {
		t.Fatalf("grouped old interpretation lost: %+v", y)
	}
}
