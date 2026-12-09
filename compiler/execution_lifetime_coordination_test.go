package compiler

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"
)

// Cancel after a deterministic number of execution
// checkpoints, avoiding dependence on timer scheduling.
type lifetimeCheckpointContext struct {
	context.Context
	checks atomic.Int64
	limit  int64
	cancel context.CancelFunc
}

func (c *lifetimeCheckpointContext) Err() error {
	if c.checks.Add(1) >= c.limit {
		c.cancel()
	}
	return c.Context.Err()
}

func TestExecutionLifetimeEmptyWhile(t *testing.T) {
	source := `LANGUAGE "SIC 1.0".
SCROLL empty_while_lifetime
MODE CHANT.

WORK MAIN WITH SIGIL UNUSED AS TEXT:
    LET SIGIL flag BE "go".
    WHILE SIGIL flag EQUALS "go":
    ENDWHILE.
    SEND BACK "UNEXPECTED".
ENDWORK.
`

	parser := NewParser(
		NewLexer(source, "empty_while_lifetime.sic"),
	)

	parsed := parser.ParseProgram()

	if len(parser.Errors()) != 0 {
		t.Fatal(parser.Errors())
	}

	ctx, cancel := context.WithCancel(
		context.Background(),
	)
	defer cancel()

	checkpoints := &lifetimeCheckpointContext{
		Context: ctx,
		limit:   64,
		cancel:  cancel,
	}

	program := executionLifetimeProgram(
		parsed, newExecutionLifetime(checkpoints),
	)

	outcome, err := execOwnedWork(
		program,
		findWork(parsed, "MAIN"),
		newSigilTable(),
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("empty WHILE cancellation: %v", err)
	}

	if outcome.returned {
		t.Fatal("cancelled WHILE returned success")
	}

	if checkpoints.checks.Load() < 64 {
		t.Fatal("checkpoint cancellation not exercised")
	}
}

func TestExecutionLifetimeLegacyCoordination(t *testing.T) {
	for _, mode := range []string{"WEAVE", "CHOIR"} {
		t.Run(mode, func(t *testing.T) {
			body := fmt.Sprintf(`
    %s:
        SUMMON WORK WAITING WITH SIGIL UNUSED.
        SUMMON WORK WAITING WITH SIGIL UNUSED.
`, mode)

			if mode == "CHOIR" {
				body += `
    BIND_CHANT:
        LET SIGIL published BE "UNEXPECTED".
`
			}

			body += "END" + mode + ".\n"

			source := `LANGUAGE "SIC 1.0".
SCROLL coordinated_lifetime
MODE CHANT.

WORK WAITING WITH SIGIL UNUSED AS TEXT:
    SLEEP FOR 60 SECONDS.
    SEND BACK "UNEXPECTED".
ENDWORK.

WORK MAIN WITH SIGIL UNUSED AS TEXT:
    LET SIGIL entered BE "YES".
` + body + `
    LET SIGIL completed BE "UNEXPECTED".
    SEND BACK "UNEXPECTED".
ENDWORK.
`

			parser := NewParser(
				NewLexer(source, "coordinated_lifetime.sic"),
			)

			parsed := parser.ParseProgram()

			if len(parser.Errors()) != 0 {
				t.Fatal(parser.Errors())
			}

			ctx, cancel := context.WithTimeout(
				context.Background(),
				25*time.Millisecond,
			)
			defer cancel()

			program := executionLifetimeProgram(
				parsed, newExecutionLifetime(ctx),
			)

			environment := newSigilTable()

			type result struct {
				outcome executionOutcome
				err     error
			}

			done := make(chan result, 1)

			go func() {
				outcome, err := execOwnedWork(
					program,
					findWork(parsed, "MAIN"),
					environment,
				)
				done <- result{outcome, err}
			}()

			select {
			case got := <-done:
				if !errors.Is(
					got.err, context.DeadlineExceeded,
				) {
					t.Fatalf("%s consequence: %v",
						mode, got.err)
				}

				if got.outcome.returned {
					t.Fatal("cancelled coordination succeeded")
				}

			case <-time.After(3 * time.Second):
				t.Fatal("coordination did not terminate")
			}

			if value, _ := lookupSigilEntry(
				environment, "entered",
			); value != "YES" {
				t.Fatal("manuscript did not enter")
			}

			for _, name := range []string{
				"published", "completed",
			} {
				if _, exists := lookupSigilEntry(
					environment, name,
				); exists {
					t.Fatalf("unexpected binding: %s", name)
				}
			}
		})
	}
}
