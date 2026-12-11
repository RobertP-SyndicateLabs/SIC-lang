package compiler

import "testing"

func TestCommonWorkRetainedOutcome(t *testing.T) {
	value := valueFromInteger(summonOutcomeInteger(t, "18446744073709551616"))
	cases := []struct {
		name    string
		binding bindingSnapshot
		want    executionOutcome
	}{
		{"absent", bindingSnapshot{}, executionOutcome{}},
		{"empty", bindingSnapshot{existed: true}, executionOutcome{returned: true}},
		{"raw", bindingSnapshot{existed: true, entry: sigilEntry{raw: "  exact  "}}, executionOutcome{returned: true, value: "  exact  "}},
		{"retained", bindingSnapshot{existed: true, entry: sigilEntry{canonical: &value}}, executionOutcome{returned: true, canonical: &value}},
		{"protected raw", bindingSnapshot{existed: true, hadInvisible: true, entry: sigilEntry{raw: "secret"}}, executionOutcome{returned: true, value: sicRedacted}},
		{"protected retained", bindingSnapshot{existed: true, hadInvisible: true, entry: sigilEntry{canonical: &value}}, executionOutcome{returned: true, value: sicRedacted}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := retainedExecutionReturn(tc.binding)
			if got.returned != tc.want.returned || got.value != tc.want.value ||
				got.canonical != tc.want.canonical || got.inline.kind != valueInvalid {
				t.Fatal("outcome representation or protection changed")
			}
		})
	}
}

func TestCommonWorkRetainedObservation(t *testing.T) {
	env := newSigilTable()
	value := valueFromInteger(summonOutcomeInteger(t, "18446744073709551616"))
	storeSigilBinding(env, "capacity", sigilEntry{canonical: &value}, true)
	protected := captureSigilBinding(env, "capacity")
	deleteSigilEntry(env, sicInvisibleMetaPrefix+"capacity")
	writeSigilEntry(env, "capacity", "public")
	visible := captureSigilBinding(env, "capacity")

	first := retainedExecutionReturn(protected)
	second := retainedExecutionReturn(visible)
	if first.text() != sicRedacted || first.canonical != nil ||
		second.text() != "public" || !second.returned {
		t.Fatal("outcome did not retain its observed protection boundary")
	}
}
