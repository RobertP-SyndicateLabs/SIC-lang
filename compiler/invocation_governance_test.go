package compiler

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestInvocationGovernanceHistoricalBorrowing(t *testing.T) {
	prog := parseOwnershipContextFixture(t, `
CHAMBER SCOPE:
    ENTANGLE CORE shared_core.
    SUMMON WORK CHILD WITH SIGIL "value".
    SEND BACK "stable".
ENDCHAMBER.
`, `
WORK CHILD WITH SIGIL ARG AS TEXT:
    RELEASE shared_core.
ENDWORK.
`)
	answer, err := execWork(prog, findWork(prog, "MAIN"), newSigilTable(), true)
	if err != nil || answer != "stable" || prog.ownership != nil {
		t.Fatalf("historical ownership contract changed: %q %v", answer, err)
	}
}

func TestInvocationGovernanceContextNotOwnership(t *testing.T) {
	source := canonicalTestHeader + `
WORK Child DRAWING UPON SIGIL capacity AS INTEGER:
    RELEASE CORE calibration
CEASE WORK.
WORK MAIN:
    CHAMBER Calibration:
        CLAIM CORE calibration
        SIGIL capacity BE 120
        SUMMON WORK Child DRAWING UPON SIGIL capacity
        RELEASE CORE calibration
    CEASE CHAMBER
CEASE WORK.
`
	var output bytes.Buffer
	err := ExecuteCanonical(source, "context-ownership.sic", &output)
	var diagnostic *canonical.Diagnostic
	if !errors.As(err, &diagnostic) || diagnostic.Code != canonical.InvalidOwnership || output.Len() != 0 {
		t.Fatalf("context conferred ownership or wrong diagnostic: %v %q", err, output.String())
	}
}

func TestInvocationGovernanceFreshOwnershipRetainsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	parsed := &Program{}
	root := executionLifetimeProgram(parsed, newExecutionLifetime(ctx))
	if !claimCoreOwnership(root.ownership, "core") {
		t.Fatal("root claim failed")
	}
	child := freshOwnershipProgram(root)
	if !claimCoreOwnership(child.ownership, "core") {
		t.Fatal("fresh ownership was not independent")
	}
	cancel()
	for _, view := range []*Program{root, child, ensureOwnershipProgram(child)} {
		if !errors.Is(view.lifetime.err(), context.Canceled) {
			t.Fatal("ownership boundary lost host cancellation")
		}
		if !view.ownership["core"] {
			t.Fatal("cancellation silently released ownership")
		}
	}
	if !releaseCoreOwnership(child.ownership, "core") || !root.ownership["core"] || parsed.ownership != nil {
		t.Fatal("ownership crossed independent boundary")
	}
}

func TestInvocationGovernanceContextCancellation(t *testing.T) {
	source := canonicalTestHeader + `
WORK Child DRAWING UPON SIGIL capacity AS INTEGER:
    SAY: capacity
    SAY: capacity + 1
CEASE WORK.
WORK MAIN:
    SIGIL capacity BE 120
    SUMMON WORK Child DRAWING UPON SIGIL capacity
    SAY: "unexpected"
CEASE WORK.
`
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	writer := &lifetimeCancellingWriter{cancel: cancel}
	err := ExecuteCanonicalContext(ctx, source, "context-cancel.sic", writer)
	if !errors.Is(err, context.Canceled) || writer.calls != 1 || writer.output.String() != "120\n" {
		t.Fatalf("context cancellation changed: %v %q", err, writer.output.String())
	}
}
