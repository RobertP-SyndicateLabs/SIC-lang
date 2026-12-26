package compiler

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestCanonicalPrivateIterationRejectsEscapeAndScheduling(t *testing.T) {
	literal := &canonical.Expression{Kind: canonical.IntegerExpression, Value: "1"}
	ordinary := canonical.Instruction{Kind: canonical.Establishment, Expression: literal}
	nested := func(x canonical.Instruction) canonical.Instruction {
		return canonical.Instruction{Kind: canonical.Conditional, Branches: []canonical.Branch{{Body: []canonical.Instruction{x}}}}
	}
	if !privateIterationBody([]canonical.Instruction{ordinary, nested(ordinary)}) {
		t.Fatal("isolated synchronous local body should qualify")
	}
	for _, k := range []canonical.InstructionKind{
		canonical.Invocation, canonical.Suspension, canonical.Communication,
		canonical.DiagnosticObservation, canonical.LifetimeBlock, canonical.ChamberBlock,
		canonical.AltarBlock, canonical.OmenBlock, canonical.WeaveBlock, canonical.ChoirBlock, canonical.Iteration,
	} {
		t.Run(string(k), func(t *testing.T) {
			x := canonical.Instruction{Kind: k}
			if privateIterationBody([]canonical.Instruction{ordinary, x}) ||
				privateIterationBody([]canonical.Instruction{nested(nested(x))}) {
				t.Fatal("nonlocal or scheduling operation was admitted")
			}
		})
	}
	variants := map[string]func(*canonical.Instruction){
		"broad context":     func(x *canonical.Instruction) { x.BroadContext = true },
		"capture":           func(x *canonical.Instruction) { x.Capture = "value" },
		"lifetime":          func(x *canonical.Instruction) { x.Ephemeral = true },
		"protected storage": func(x *canonical.Instruction) { x.Invisible = true },
		"observation expression": func(x *canonical.Instruction) {
			x.Expression = &canonical.Expression{Kind: canonical.ObservationExpression}
		},
	}
	for name, mutate := range variants {
		t.Run(name, func(t *testing.T) {
			x := ordinary
			mutate(&x)
			if privateIterationBody([]canonical.Instruction{nested(x)}) {
				t.Fatal("nested operation was admitted")
			}
		})
	}
}

func canonicalReviewedGuard(t *testing.T) *canonical.Expression {
	t.Helper()
	const source = `LANGUAGE "SIC 1.0".
GRAMMAR CANONICAL.
SCROLL Guard.
MODE CHANT.
PROFILE CIVIL.
WORK MAIN:
SIGIL a BE 3
SIGIL b BE 7
SIGIL decision BE (a < 4) AND (a < 5) AND (a < 6) AND (a < 7)
CEASE WORK.
`
	m, err := canonical.Check(source, "review-guard.sic")
	if err != nil {
		t.Fatal(err)
	}
	x := m.Works[0].Body[2].Expression
	if n, ok := x.GuardNames(); !ok || n.Len() != 1 || n.At(0) != "a" {
		t.Fatal("fixture did not produce a deduplicated guard plan for a")
	}
	return x
}

func TestCanonicalPreparedGuardChecksLiveNearestBinding(t *testing.T) {
	x := canonicalReviewedGuard(t)
	names, _ := x.GuardNames()
	for _, c := range []struct {
		name          string
		outer, inner  bool
		local         bool
		before, after bool
	}{
		{"ordinary becomes protected", false, false, false, true, false},
		{"protected outer shadowed by ordinary local", true, false, true, true, true},
		{"ordinary outer shadowed by protected local", false, true, true, false, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := newCanonicalFrame(nil)
			local := newCanonicalFrame(root)
			entry := canonicalEntry(valueFromInt64(3))
			storeSigilBinding(root.sigils, "a", entry, c.outer)
			if c.local {
				storeSigilBinding(local.sigils, "a", entry, c.inner)
			}
			if got := preparedGuardBindingsOrdinary(names, local); got != c.before {
				t.Fatalf("initial ordinary admission = %v, want %v", got, c.before)
			}
			storeSigilBinding(root.sigils, "a", entry, true)
			if got := preparedGuardBindingsOrdinary(names, local); got != c.after {
				t.Fatalf("updated ordinary admission = %v, want %v", got, c.after)
			}
		})
	}
}

func TestCanonicalPreparedGuardDoesNotTrustCallerMetadata(t *testing.T) {
	x := canonicalReviewedGuard(t)
	x.Left.Left.Left.Left.Value = "b"
	f := newCanonicalFrame(nil)
	storeSigilBinding(f.sigils, "a", canonicalEntry(valueFromInt64(3)), false)
	storeSigilBinding(f.sigils, "b", canonicalEntry(valueFromInt64(7)), true)
	names, _ := x.GuardNames()
	if !preparedGuardBindingsOrdinary(names, f) || !canonicalUnsupportedProtectedLogical(x, f) {
		t.Fatal("fixture must distinguish the stale plan from the live conservative scan")
	}
	e := &canonicalExecutor{name: "review-guard.sic", lifetime: newExecutionLifetime(context.Background())}
	defer func() {
		a, ok := recover().(canonicalAbort)
		if !ok || !strings.Contains(fmt.Sprint(a.err), "protected short circuit") {
			t.Fatalf("conservative admission did not return the expected refusal: %v", a.err)
		}
	}()
	e.admitCanonicalConsequences(x, f)
}
