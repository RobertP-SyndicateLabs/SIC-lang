package compiler

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestExecutionLifetimeActiveSleep(t *testing.T) {
	source := `LANGUAGE "SIC 1.0".
SCROLL active_lifetime_probe
MODE CHANT.

WORK MAIN WITH SIGIL UNUSED AS TEXT:
    LET SIGIL observation BE "ENTERED".
    SLEEP FOR 60 SECONDS.
    LET SIGIL observation BE "AFTER_SLEEP".
    SEND BACK "COMPLETE".
ENDWORK.
`

	parser := NewParser(
		NewLexer(source, "active_lifetime_probe.sic"),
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
	defer cancel()

	program := executionLifetimeProgram(
		parsed,
		newExecutionLifetime(ctx),
	)

	environment := newSigilTable()

	type result struct {
		outcome executionOutcome
		err     error
	}

	done := make(chan result, 1)

	go func() {
		outcome, err := execOwnedWork(
			program, work, environment,
		)

		done <- result{outcome, err}
	}()

	deadline := time.Now().Add(3 * time.Second)

	for {
		value, _ := lookupSigilEntry(
			environment, "observation",
		)

		if value == "ENTERED" {
			break
		}

		select {
		case got := <-done:
			t.Fatalf(
				"execution terminated prematurely: %+v",
				got,
			)
		default:
		}

		if time.Now().After(deadline) {
			t.Fatal("execution did not enter manuscript")
		}

		time.Sleep(time.Millisecond)
	}

	cancel()

	select {
	case got := <-done:
		if !errors.Is(got.err, context.Canceled) {
			t.Fatalf(
				"unexpected cancellation result: %v",
				got.err,
			)
		}

		if got.outcome.returned {
			t.Fatal("cancelled computation returned success")
		}

	case <-time.After(3 * time.Second):
		t.Fatal("active manuscript failed to terminate")
	}

	value, _ := lookupSigilEntry(
		environment, "observation",
	)

	if value != "ENTERED" {
		t.Fatalf(
			"post-cancellation statement executed: %q",
			value,
		)
	}
}

func TestExecutionLifetimeSleepDeadline(t *testing.T) {
	source := `LANGUAGE "SIC 1.0".
SCROLL sleep_deadline_probe
MODE CHANT.

WORK MAIN WITH SIGIL UNUSED AS TEXT:
    SLEEP FOR 60 SECONDS.
    SEND BACK "COMPLETE".
ENDWORK.
`

	parser := NewParser(
		NewLexer(source, "sleep_deadline_probe.sic"),
	)

	parsed := parser.ParseProgram()

	if len(parser.Errors()) != 0 {
		t.Fatal(parser.Errors())
	}

	work := findWork(parsed, "MAIN")

	if work == nil {
		t.Fatal("MAIN missing")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Millisecond,
	)
	defer cancel()

	program := executionLifetimeProgram(
		parsed,
		newExecutionLifetime(ctx),
	)

	outcome, err := execOwnedWork(
		program, work, newSigilTable(),
	)

	if !errors.Is(
		err, context.DeadlineExceeded,
	) {
		t.Fatalf("deadline result: %v", err)
	}

	if outcome.returned {
		t.Fatal("expired computation returned success")
	}
}
