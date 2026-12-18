package compiler

import "testing"

func TestInvocationOutcomeConvergence(t *testing.T) {
	cases := []struct {
		name  string
		value sicValue
	}{
		{"EmptyText", valueFromText("")},
		{"NumericText", valueFromText("42")},
		{"ZeroInteger", valueFromInt64(0)},
		{"Integer", valueFromInt64(42)},
		{"ExpandedInteger", valueFromInteger(summonOutcomeInteger(t, "18446744073709551616"))},
		{"FalseBoolean", valueFromBoolean(false)},
		{"TrueBoolean", valueFromBoolean(true)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var result canonicalResult = typedExecutionReturn(tc.value)
			var historical executionOutcome = result

			if !historical.returned || historical.canonical != nil ||
				historical.inline.kind == valueInvalid {
				t.Fatal("explicit typed return was lost")
			}
			if !historical.typedValue().identical(tc.value) {
				t.Fatal("retained value identity changed")
			}
			expected, err := tc.value.render()
			if err != nil {
				t.Fatal(err)
			}
			entry := historical.retainedEntry()
			if entry.canonical == nil || !entry.canonical.identical(tc.value) {
				t.Fatal("storage realization changed typed identity")
			}
			if historical.text() != expected {
				t.Fatal("textual delivery changed")
			}
		})
	}
}

func TestInvocationOutcomeConvergenceNoImplicitCoercion(t *testing.T) {
	value := valueFromInt64(42)
	cases := []struct {
		name    string
		outcome executionOutcome
	}{
		{"Completion", executionOutcome{}},
		{"RawEmptyReturn", executionOutcome{returned: true}},
		{"RawNumericReturn", executionOutcome{returned: true, value: "42"}},
		{"RawBooleanReturn", executionOutcome{returned: true, value: "false"}},
		{"NonReturnPayload", executionOutcome{canonical: &value}},
		{"NonReturnInlinePayload", executionOutcome{inline: value}},
		{"InvalidTypedReturn", typedExecutionReturn(sicValue{})},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.outcome.typedValue()
			if got.kind != valueInvalid {
				t.Fatal("non-typed outcome acquired a canonical value")
			}
			for _, domain := range []string{"INTEGER", "TEXT", "BOOLEAN"} {
				if canonicalValueMatches(got, domain) {
					t.Fatalf("invalid outcome satisfies %s", domain)
				}
			}
		})
	}
}

func BenchmarkInvocationOutcomeConvergence(b *testing.B) {
	value := valueFromInt64(42)
	b.Run("TypedConstructionAndConsumption", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			result := typedExecutionReturn(value)
			if !result.returned || !result.typedValue().identical(value) {
				b.Fatal("incorrect result")
			}
		}
	})
}

func TestInvocationOutcomeConvergenceRetainedReference(t *testing.T) {
	value := valueFromInt64(42)
	outcome := executionOutcome{returned: true, canonical: &value}
	if outcome.retainedEntry().canonical != &value {
		t.Fatal("retained identity was reconstructed")
	}
	if !outcome.typedValue().identical(value) {
		t.Fatal("retained typed identity changed")
	}
}
