package compiler

import (
	"bytes"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestCanonicalEffectSetPromotion(t *testing.T) {
	for _, flag := range []bool{false, true} {
		outer := newCanonicalFrame(nil)
		frame := newCanonicalFrame(outer)
		storeSigilBinding(frame.sigils, "flag", canonicalEntry(valueFromBoolean(flag)), true)
		storeSigilBinding(outer.sigils, "a", canonicalEntry(valueFromInt64(90)), false)
		storeSigilBinding(frame.sigils, "a", canonicalEntry(valueFromInt64(10)), false)
		storeSigilBinding(outer.sigils, "b", canonicalEntry(valueFromInt64(20)), false)
		shadowed := captureSigilBinding(outer.sigils, "a")
		a := captureSigilBinding(frame.sigils, "a")
		b := captureSigilBinding(outer.sigils, "b")
		instruction := protectedProofConditional(
			protectedProofReference("flag"),
			[]canonical.Instruction{protectedProofMutation("a", canonical.IntegerExpression, "30")},
			[]canonical.Instruction{protectedProofMutation("b", canonical.IntegerExpression, "40")},
		)
		plan, ok := canonicalPlanProtectedConditional(instruction, frame)
		if !ok || plan.cost != 3 || plan.destinationCount() != 2 {
			t.Fatal("effect union or cost incorrect")
		}
		if captureSigilBinding(frame.sigils, "a") != a || captureSigilBinding(outer.sigils, "b") != b {
			t.Fatal("planning published an effect")
		}
		var output bytes.Buffer
		e := &canonicalExecutor{output: &output, boundedSteps: true, stepAllowance: 8}
		e.instruction(instruction, frame)
		wantA, wantB := int64(10), int64(40)
		if flag {
			wantA, wantB = 30, 20
			if captureSigilBinding(outer.sigils, "b").entry != b.entry {
				t.Fatal("untaken payload identity changed")
			}
		} else if captureSigilBinding(frame.sigils, "a").entry != a.entry {
			t.Fatal("untaken payload identity changed")
		}
		protectedProofCheck(t, frame, "a", valueFromInt64(wantA))
		protectedProofCheck(t, outer, "b", valueFromInt64(wantB))
		if captureSigilBinding(outer.sigils, "a") != shadowed || e.steps != 4 {
			t.Fatal("lexical identity or accounting changed")
		}
		for _, name := range []string{"a", "b"} {
			e.instruction(canonical.Instruction{Kind: canonical.Communication, Expression: protectedProofReference(name)}, frame)
		}
		if output.String() != sicRedacted+"\n"+sicRedacted+"\n" || e.steps != 8 {
			t.Fatal("public trace differs")
		}
	}
}

func TestCanonicalEffectSetRejectedWithoutPromotion(t *testing.T) {
	for _, scenario := range []string{"budget", "invalid alternative", "temporary creation", "stale plan"} {
		for _, flag := range []bool{false, true} {
			t.Run(scenario, func(t *testing.T) {
				outer := newCanonicalFrame(nil)
				frame := newCanonicalFrame(outer)
				storeSigilBinding(frame.sigils, "flag", canonicalEntry(valueFromBoolean(flag)), true)
				storeSigilBinding(outer.sigils, "a", canonicalEntry(valueFromInt64(10)), false)
				storeSigilBinding(outer.sigils, "b", canonicalEntry(valueFromInt64(20)), false)
				instruction := protectedProofConditional(
					protectedProofReference("flag"),
					[]canonical.Instruction{protectedProofMutation("a", canonical.IntegerExpression, "30")},
					[]canonical.Instruction{protectedProofMutation("b", canonical.IntegerExpression, "40")},
				)
				e := &canonicalExecutor{}
				code := "C1-R021"
				switch scenario {
				case "budget":
					e.boundedSteps, e.stepAllowance = true, 3
					code = "C1-R001"
				case "invalid alternative":
					instruction.Branches[1].Body[0].Name = "missing"
				case "temporary creation":
					instruction.Branches[1].Body[0] = canonical.Instruction{
						Kind: canonical.Establishment, Name: "b", Ephemeral: true,
						Expression: protectedProofAtom(canonical.IntegerExpression, "40"),
					}
				case "stale plan":
					plan, ok := canonicalPlanProtectedConditional(instruction, frame)
					if !ok {
						t.Fatal("initial plan rejected")
					}
					storeSigilBinding(outer.sigils, "b", canonicalEntry(valueFromInt64(21)), false)
					if plan.promote() || captureSigilBinding(outer.sigils, "a").hadInvisible || captureSigilBinding(outer.sigils, "b").hadInvisible {
						t.Fatal("stale plan promoted a destination")
					}
					return
				}
				a := captureSigilBinding(outer.sigils, "a")
				b := captureSigilBinding(outer.sigils, "b")
				defer func() {
					abort, ok := recover().(canonicalAbort)
					if !ok || abort.err == nil || abort.err.Code != code || e.steps != 1 ||
						captureSigilBinding(outer.sigils, "a") != a || captureSigilBinding(outer.sigils, "b") != b {
						t.Fatalf("nonuniform or effectful rejection: %#v", abort)
					}
				}()
				e.instruction(instruction, frame)
			})
		}
	}
}

func TestCanonicalEffectSetDeduplicated(t *testing.T) {
	frame, instruction := protectedEffectFixture(120)
	storeSigilBinding(frame.sigils, "assessment", canonicalEntry(valueFromInt64(0)), false)
	plan, ok := canonicalPlanProtectedConditional(instruction, frame)
	if !ok || plan.destinationCount() != 1 || plan.cost != 5 {
		t.Fatal("duplicate destination not consolidated")
	}
}

func TestCanonicalEffectSetManuscript(t *testing.T) {
	canonicalExecuteFixture(t, canonicalFixture(`
INVISIBLE SIGIL reserve BE 120
SIGIL assessment BE 0
SIGIL contingency BE 0
DISCERN reserve > 100:
    assessment BECOMES 1
OTHERWISE:
    contingency BECOMES 1
CEASE DISCERN
SAY: assessment
SAY: contingency
`), sicRedacted+"\n"+sicRedacted+"\n")
}

func TestCanonicalEffectSetInlineAndOrderedSpill(t *testing.T) {
	tab := newSigilTable()
	var plan canonicalProtectedEffectPlan
	if plan.destinationCount() != 0 || !plan.promote() {
		t.Fatal("empty plan behavior changed")
	}

	add := func(name string, value int64) canonicalEffectDestination {
		storeSigilBinding(tab, name, canonicalEntry(valueFromInt64(value)), false)
		d := canonicalEffectDestination{tab, name}
		if !plan.remember(d, captureSigilBinding(tab, name)) {
			t.Fatal("fresh destination rejected")
		}
		return d
	}

	a := add("a", 1)
	if plan.destinationCount() != 1 || plan.indices != nil || len(plan.rest) != 0 ||
		!plan.remember(a, captureSigilBinding(tab, "a")) {
		t.Fatal("duplicate sole destination must stay inline")
	}
	b, c := add("b", 2), add("c", 3)
	if plan.destinationCount() != 3 || plan.first.destination != a ||
		plan.rest[0].destination != b || plan.rest[1].destination != c ||
		!plan.remember(b, captureSigilBinding(tab, "b")) {
		t.Fatal("spilled plans must retain first-seen order and deduplicate")
	}

	storeSigilBinding(tab, "c", canonicalEntry(valueFromInt64(4)), false)
	if plan.remember(c, captureSigilBinding(tab, "c")) || plan.promote() {
		t.Fatal("stale spilled predecessor was accepted")
	}
	for _, name := range []string{"a", "b", "c"} {
		if captureSigilBinding(tab, name).hadInvisible {
			t.Fatal("publication occurred before every predecessor was checked")
		}
	}
}
