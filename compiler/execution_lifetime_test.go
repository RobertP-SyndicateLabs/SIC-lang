package compiler

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestExecutionLifetimeZero(t *testing.T) {
	var lifetime executionLifetime

	if lifetime.err() != nil {
		t.Fatal("ordinary execution unexpectedly cancelled")
	}

	if err := lifetime.wait(0); err != nil {
		t.Fatal(err)
	}
}

func TestExecutionLifetimeCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(
		context.Background(),
	)
	cancel()

	lifetime := newExecutionLifetime(ctx)

	if !errors.Is(
		lifetime.err(), context.Canceled,
	) {
		t.Fatal("cancellation identity changed")
	}

	if err := lifetime.wait(time.Hour); !errors.Is(
		err, context.Canceled,
	) {
		t.Fatalf("pre-cancelled wait: %v", err)
	}
}

func TestExecutionLifetimeInterruptibleWait(t *testing.T) {
	ctx, cancel := context.WithCancel(
		context.Background(),
	)
	defer cancel()

	lifetime := newExecutionLifetime(ctx)

	done := make(chan error, 1)
	started := make(chan struct{})

	go func() {
		close(started)
		done <- lifetime.wait(time.Hour)
	}()

	<-started
	cancel()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("wait consequence: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("cancelled wait did not terminate")
	}
}

func TestExecutionLifetimeDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Millisecond,
	)
	defer cancel()

	lifetime := newExecutionLifetime(ctx)

	done := make(chan error, 1)

	go func() {
		done <- lifetime.wait(time.Hour)
	}()

	select {
	case err := <-done:
		if !errors.Is(
			err, context.DeadlineExceeded,
		) {
			t.Fatalf("deadline consequence: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("deadline failed to terminate wait")
	}
}

func TestExecutionLifetimeInheritance(t *testing.T) {
	parsed := &Program{}

	ctx, cancel := context.WithCancel(
		context.Background(),
	)
	defer cancel()

	first := executionLifetimeProgram(
		parsed,
		newExecutionLifetime(ctx),
	)

	second := freshOwnershipProgram(first)

	third := ownershipProgramView(
		second,
		make(map[string]bool),
	)

	independent := freshOwnershipProgram(parsed)

	first.ownership["local"] = true

	if second.ownership["local"] ||
		third.ownership["local"] {
		t.Fatal("ownership state became shared")
	}

	cancel()

	for _, view := range []*Program{
		first, second, third,
	} {
		if !errors.Is(
			view.lifetime.err(),
			context.Canceled,
		) {
			t.Fatal("execution view lost lifetime")
		}
	}

	if parsed.lifetime.err() != nil ||
		independent.lifetime.err() != nil {
		t.Fatal("independent lifetime contaminated")
	}
}

func TestExecutionLifetimeWorkBoundary(t *testing.T) {
	source := `LANGUAGE "SIC 1.0".
SCROLL lifetime_probe
MODE CHANT.

WORK MAIN WITH SIGIL UNUSED AS TEXT:
    LET SIGIL observation BE "CHANGED".
    SEND BACK "COMPLETE".
ENDWORK.
`

	parser := NewParser(
		NewLexer(source, "lifetime_probe.sic"),
	)

	parsed := parser.ParseProgram()

	if len(parser.Errors()) != 0 {
		t.Fatal(parser.Errors())
	}

	work := findWork(parsed, "MAIN")

	if work == nil {
		t.Fatal("MAIN missing")
	}

	ctx, cancel := context.WithCancel(
		context.Background(),
	)
	cancel()

	cancelled := executionLifetimeProgram(
		parsed,
		newExecutionLifetime(ctx),
	)

	environment := newSigilTable()

	writeSigilEntry(
		environment, "observation", "INITIAL",
	)

	outcome, err := execOwnedWork(
		cancelled, work, environment,
	)

	if !errors.Is(err, context.Canceled) ||
		outcome.returned {
		t.Fatalf(
			"cancelled WORK: %+v %v", outcome, err,
		)
	}

	if got, _ := lookupSigilEntry(
		environment, "observation",
	); got != "INITIAL" {
		t.Fatal("cancelled WORK entered computation")
	}

	// The parsed definitions remain available
	// to an independent ordinary execution.
	normal := freshOwnershipProgram(parsed)

	outcome, err = execOwnedWork(
		normal, work, environment,
	)

	if err != nil ||
		!outcome.returned ||
		outcome.text() != "COMPLETE" {
		t.Fatalf(
			"ordinary WORK: %+v %v", outcome, err,
		)
	}

	if got, _ := lookupSigilEntry(
		environment, "observation",
	); got != "CHANGED" {
		t.Fatal("ordinary WORK behavior changed")
	}
}
