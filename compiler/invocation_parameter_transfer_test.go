package compiler

import "testing"

func TestInvocationParameterTransfer(t *testing.T) {
	typed := valueFromInt64(42)
	large := valueFromInteger(summonOutcomeInteger(t, "18446744073709551616"))
	cases := []struct {
		name  string
		entry sigilEntry
	}{
		{"RawEmpty", sigilEntry{raw: ""}},
		{"RawExact", sigilEntry{raw: " +00042 "}},
		{"TypedInteger", sigilEntry{canonical: &typed}},
		{"ExpandedInteger", sigilEntry{canonical: &large}},
	}

	for _, tc := range cases {
		for _, protect := range []bool{false, true} {
			t.Run(tc.name+map[bool]string{false: "/Visible", true: "/Protected"}[protect], func(t *testing.T) {
				parent := newSigilTable()
				child := newSigilTable()
				entry := tc.entry
				entry.responseEligible = true
				storeSigilBinding(parent, "SOURCE", entry, protect)
				before := captureSigilBinding(parent, "SOURCE")

				bindInvocationParameter(child, "ARG", before.entry, before.hadInvisible)

				got := captureSigilBinding(child, "ARG")
				expected := entry
				expected.responseEligible = false
				if !got.existed || got.entry != expected {
					t.Fatal("parameter representation or eligibility changed incorrectly")
				}
				if got.hadInvisible != protect {
					t.Fatal("parameter protection changed")
				}
				if captureSigilBinding(parent, "SOURCE") != before {
					t.Fatal("caller binding changed")
				}
				writeSigilEntry(child, "ARG", "replacement")
				if captureSigilBinding(parent, "SOURCE") != before {
					t.Fatal("child mutation escaped into caller")
				}
			})
		}
	}
}

func TestInvocationParameterTransferPreservesDestinationProtection(t *testing.T) {
	dst := newSigilTable()
	storeSigilBinding(dst, "ARG", sigilEntry{raw: "old"}, true)
	bindInvocationParameter(dst, "ARG", sigilEntry{raw: "new", responseEligible: true}, false)
	got := captureSigilBinding(dst, "ARG")
	if !got.existed || !got.hadInvisible || got.entry.raw != "new" || got.entry.responseEligible {
		t.Fatal("replacement weakened destination protection or transferred response eligibility")
	}
}

func TestInvocationParameterTransferHistoricalBoundary(t *testing.T) {
	for _, protect := range []bool{false, true} {
		env := newSigilTable()
		value := valueFromInt64(42)
		storeSigilBinding(env, "VALUE", sigilEntry{
			canonical:        &value,
			responseEligible: true,
		}, protect)
		before := captureSigilBinding(env, "VALUE")
		prog := summonOutcomeProgram(summonOutcomeReturnBody("ARG"))
		tokens := summonOutcomeTokens()
		out, consumed, err := evalSummonOutcome(prog, tokens, 0, env)
		if err != nil || consumed != len(tokens) || !out.returned {
			t.Fatalf("historical invocation failed: %v", err)
		}
		if protect {
			if out.canonical != nil || out.text() != sicRedacted {
				t.Fatal("protected parameter escaped")
			}
		} else if out.canonical != &value {
			t.Fatal("retained identity changed")
		}
		if captureSigilBinding(env, "VALUE") != before {
			t.Fatal("caller metadata changed")
		}
	}
}
