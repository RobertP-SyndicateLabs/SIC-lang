package compiler

import (
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestCanonicalContextRealizationIdentity(t *testing.T) {
	for _, protect := range []bool{false, true} {
		caller := newCanonicalFrame(nil)
		child := newCanonicalFrame(nil)
		typed := valueFromInteger(summonOutcomeInteger(t, "18446744073709551616"))
		storeSigilBinding(caller.sigils, "capacity", sigilEntry{
			canonical:        &typed,
			responseEligible: true,
		}, protect)
		storeSigilBinding(caller.sigils, "unrelated", sigilEntry{raw: "private"}, true)
		before := captureSigilBinding(caller.sigils, "capacity")
		work := &canonical.Undertaking{
			Context: []canonical.Parameter{{Name: "capacity", Type: "INTEGER"}},
		}
		executor := &canonicalExecutor{}
		executor.realizeInvocationContext(child, newCanonicalFrame(caller), work,
			[]canonical.ContextReference{{Name: "capacity"}}, canonical.Span{})

		got := captureSigilBinding(child.sigils, "capacity")
		if !got.existed || got.entry.canonical != &typed ||
			got.hadInvisible != protect || got.entry.responseEligible ||
			!child.context["capacity"] {
			t.Fatal("context representation or classification changed")
		}
		if _, exists := captureSigilEntry(child.sigils, "unrelated"); exists {
			t.Fatal("undeclared context escaped")
		}
		if child.parent != nil || child.coreFrame() != nil || child.temporary != nil {
			t.Fatal("caller execution state was inherited")
		}
		if captureSigilBinding(caller.sigils, "capacity") != before {
			t.Fatal("caller binding changed")
		}

		snapshot := canonicalContextSnapshot(newCanonicalFrame(child))
		if !snapshot["capacity"] {
			t.Fatal("detached snapshot lost contextual classification")
		}
		delete(snapshot, "capacity")
		if !child.context["capacity"] {
			t.Fatal("snapshot aliases original classification")
		}
	}
}

func TestCanonicalContextRealizationRejectsInvalidSelection(t *testing.T) {
	cases := []struct {
		name       string
		context    []canonical.Parameter
		selections []canonical.ContextReference
		raw        bool
		code       string
	}{
		{"Missing", []canonical.Parameter{{Name: "capacity", Type: "INTEGER"}}, nil, false, "C1-R005"},
		{"WrongName", []canonical.Parameter{{Name: "capacity", Type: "INTEGER"}}, []canonical.ContextReference{{Name: "other"}}, false, "C1-R005"},
		{"WrongDomain", []canonical.Parameter{{Name: "capacity", Type: "TEXT"}}, []canonical.ContextReference{{Name: "capacity"}}, false, "C1-R003"},
		{"Raw", []canonical.Parameter{{Name: "capacity", Type: "INTEGER"}}, []canonical.ContextReference{{Name: "capacity"}}, true, "C1-R004"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			caller := newCanonicalFrame(nil)
			if tc.raw {
				writeSigilEntry(caller.sigils, "capacity", "42")
			} else {
				writeSigilInteger(caller.sigils, "capacity", integerFromInt64(42))
			}
			executor := &canonicalExecutor{}
			defer func() {
				failure, ok := recover().(canonicalAbort)
				if !ok || failure.err.Code != tc.code {
					t.Fatalf("expected contextual failure %s, got %#v", tc.code, failure)
				}
			}()
			executor.realizeInvocationContext(newCanonicalFrame(nil), caller,
				&canonical.Undertaking{Context: tc.context}, tc.selections, canonical.Span{})
		})
	}
}
