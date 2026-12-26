package compiler

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestCanonicalPlanOwnershipRejectsStaleFacts(t *testing.T) {
	const profileName = "plan-ownership.sic"
	source := "LANGUAGE \"SIC 1.0\".\nGRAMMAR CANONICAL.\nSCROLL OwnedPlan.\nMODE CHANT.\nPROFILE CIVIL.\nWORK MAIN:\nSIGIL a BE 2\nSIGIL b BE 4 + a\nSAY: b\nCEASE WORK.\n"
	m, err := canonical.Check(source, profileName)
	if err != nil {
		t.Fatal(err)
	}
	x := m.Works[0].Body[1].Expression
	// Only confirm the candidate annotated a syntax fact. The public tree
	// is then changed. No trusted executor is given the changed tree.
	if x.ConsequenceRoute()&canonical.RouteDivisor != 0 {
		t.Fatal("expected checked addition plan")
	}
	x.Operator = canonical.OpDivide
	f := newCanonicalFrame(nil)
	storeSigilBinding(f.sigils, "a", canonicalEntry(valueFromInt64(2)), true)
	e := &canonicalExecutor{name: profileName, lifetime: newExecutionLifetime(context.Background())}
	if e.ownedConsequenceRoute(x)&canonical.RouteDivisor == 0 {
		t.Fatal("unowned tree trusted stale metadata")
	}
	defer func() {
		q := recover()
		a, ok := q.(canonicalAbort)
		if !ok || !strings.Contains(fmt.Sprint(a.err), "protected divisor") {
			t.Fatal(q)
		}
	}()
	e.admitCanonicalConsequences(x, f)
}

func TestCanonicalPrivateIterationDoesNotReclassifySharedStorage(t *testing.T) {
	parent := newCanonicalFrame(nil)
	if got := privateIterationStorage(parent, false, false, true); got != parent || parent.sigils.privateIteration {
		t.Fatal("reused parent became private")
	}
	compact := privateIterationStorage(parent, true, true, true)
	if compact == parent || compact.sigils.privateIteration {
		t.Fatal("capture frame became private")
	}
	first := privateIterationStorage(parent, true, false, true)
	second := privateIterationStorage(parent, true, false, true)
	if first == second || first.sigils == second.sigils || !first.sigils.privateIteration || !second.sigils.privateIteration {
		t.Fatal("eligible iterations must own separate storage")
	}
	storeSigilBinding(first.sigils, "name", canonicalEntry(valueFromInt64(4)), true)
	if _, ok, protected := readSigilBinding(first.sigils, "name"); !ok || !protected || first.sigils.markerFree {
		t.Fatal("a marker must restore the ordinary read path")
	}
	if _, ok, _ := readSigilBinding(second.sigils, "name"); ok {
		t.Fatal("iteration storage leaked into a sibling")
	}
}
