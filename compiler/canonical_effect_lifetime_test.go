package compiler

import (
	"bytes"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestCanonicalEffectLifetimeRestoration(t *testing.T) {
	for _, flag := range []bool{false, true} {
		for _, priorProtected := range []bool{false, true} {
			outer := newCanonicalFrame(nil)
			frame := newCanonicalFrame(outer)
			frame.beginLifetime()
			storeSigilBinding(outer.sigils, "flag", canonicalEntry(valueFromBoolean(flag)), true)
			storeSigilBinding(outer.sigils, "capacity", canonicalEntry(valueFromInt64(120)), priorProtected)
			storeSigilBinding(outer.sigils, "survivor", canonicalEntry(valueFromInt64(0)), false)
			original := captureSigilBinding(outer.sigils, "capacity")
			e := &canonicalExecutor{}
			e.instruction(canonical.Instruction{
				Kind: canonical.Establishment, Ephemeral: true, Name: "capacity",
				Expression: protectedProofAtom(canonical.IntegerExpression, "5"),
			}, frame)
			temporary := captureSigilBinding(outer.sigils, "capacity")
			instruction := protectedProofConditional(
				protectedProofReference("flag"),
				[]canonical.Instruction{protectedProofMutation("capacity", canonical.IntegerExpression, "30")},
				[]canonical.Instruction{protectedProofMutation("capacity", canonical.IntegerExpression, "40")},
			)
			plan, ok := canonicalPlanProtectedConditional(instruction, frame)
			if !ok || plan.destinationCount() != 1 || plan.cost != 3 {
				t.Fatal("temporary effect plan rejected")
			}
			if captureSigilBinding(outer.sigils, "capacity") != temporary ||
				frame.temporary[outer.sigils]["capacity"] != original {
				t.Fatal("admission changed payload or predecessor")
			}
			e.instruction(instruction, frame)
			want := int64(40)
			if flag {
				want = 30
			}
			protectedProofCheck(t, outer, "capacity", valueFromInt64(want))
			e.instruction(canonical.Instruction{
				Kind: canonical.Mutation, Name: "survivor",
				Expression: protectedProofReference("capacity"),
			}, frame)
			frame.restoreLifetime()
			if captureSigilBinding(outer.sigils, "capacity") != original {
				t.Fatal("exact predecessor was not restored")
			}
			protectedProofCheck(t, outer, "survivor", valueFromInt64(want))
			if e.steps != 8 {
				t.Fatalf("lifetime effect accounting: %d", e.steps)
			}
			var output bytes.Buffer
			e.output = &output
			for _, name := range []string{"capacity", "survivor"} {
				e.instruction(canonical.Instruction{Kind: canonical.Communication, Expression: protectedProofReference(name)}, outer)
			}
			expected := "120\n" + sicRedacted + "\n"
			if priorProtected {
				expected = sicRedacted + "\n" + sicRedacted + "\n"
			}
			if output.String() != expected {
				t.Fatal("restoration or surviving public trace changed")
			}
		}
	}
}

func TestCanonicalEffectLifetimeNested(t *testing.T) {
	for _, flag := range []bool{false, true} {
		outer := newCanonicalFrame(nil)
		first := newCanonicalFrame(outer)
		second := newCanonicalFrame(first)
		first.beginLifetime()
		second.beginLifetime()
		storeSigilBinding(outer.sigils, "flag", canonicalEntry(valueFromBoolean(flag)), true)
		storeSigilBinding(outer.sigils, "n", canonicalEntry(valueFromInt64(120)), false)
		original := captureSigilBinding(outer.sigils, "n")
		e := &canonicalExecutor{}
		temporary := func(frame *canonicalFrame, value string) {
			e.instruction(canonical.Instruction{
				Kind: canonical.Establishment, Name: "n", Ephemeral: true,
				Expression: protectedProofAtom(canonical.IntegerExpression, value),
			}, frame)
		}
		temporary(first, "5")
		firstValue := captureSigilBinding(outer.sigils, "n")
		temporary(second, "6")
		e.instruction(protectedProofConditional(
			protectedProofReference("flag"),
			[]canonical.Instruction{protectedProofMutation("n", canonical.IntegerExpression, "30")},
			[]canonical.Instruction{protectedProofMutation("n", canonical.IntegerExpression, "40")},
		), second)
		want := int64(40)
		if flag {
			want = 30
		}
		protectedProofCheck(t, outer, "n", valueFromInt64(want))
		second.restoreLifetime()
		if captureSigilBinding(outer.sigils, "n") != firstValue {
			t.Fatal("inner lifetime predecessor changed")
		}
		first.restoreLifetime()
		if captureSigilBinding(outer.sigils, "n") != original {
			t.Fatal("outer lifetime predecessor changed")
		}
	}
}

func TestCanonicalEffectLifetimeManuscript(t *testing.T) {
	for _, flag := range []string{"TRUE", "FALSE"} {
		for _, raise := range []string{"", "RAISE OMEN \"failure\""} {
			source := canonicalFixture(`
INVISIBLE SIGIL flag BE ` + flag + `
SIGIL capacity BE 120
SIGIL survivor BE 0
OMEN "failure":
    EPHEMERAL SIGIL capacity BE 5
    DISCERN flag:
        capacity BECOMES 30
    OTHERWISE:
        capacity BECOMES 40
    CEASE DISCERN
    survivor BECOMES capacity
    SAY: capacity
    ` + raise + `
FALLS TO RUIN:
    SAY: "recovered"
CEASE OMEN
SAY: capacity
SAY: survivor
`)
			expected := sicRedacted + "\n120\n" + sicRedacted + "\n"
			if raise != "" {
				expected = sicRedacted + "\nrecovered\n120\n" + sicRedacted + "\n"
			}
			canonicalExecuteFixture(t, source, expected)
		}
	}
}
