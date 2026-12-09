package compiler

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestExecutionLifetimeEphemeralRestoration(t *testing.T) {
	source := `LANGUAGE "SIC 1.0".
SCROLL lifetime_restoration
MODE CHANT.

WORK MAIN WITH SIGIL UNUSED AS TEXT:
    EPHEMERAL SIGIL temporary BE "ACTIVE".
    SLEEP FOR 60 SECONDS.
    SEND BACK "UNEXPECTED".
ENDWORK.
`

	parser := NewParser(
		NewLexer(source, "lifetime_restoration.sic"),
	)

	parsed := parser.ParseProgram()

	if len(parser.Errors()) != 0 {
		t.Fatal(parser.Errors())
	}

	work := findWork(parsed, "MAIN")

	if work == nil {
		t.Fatal("MAIN missing")
	}

	for _, protected := range []bool{false, true} {
		environment := newSigilTable()

		storeSigilBinding(
			environment,
			"temporary",
			sigilEntry{raw: "  ORIGINAL  "},
			protected,
		)

		before := captureSigilBinding(
			environment, "temporary",
		)

		ctx, cancel := context.WithCancel(
			context.Background(),
		)

		program := executionLifetimeProgram(
			parsed, newExecutionLifetime(ctx),
		)

		done := make(chan error, 1)

		go func() {
			_, err := execOwnedWork(
				program, work, environment,
			)
			done <- err
		}()

		limit := time.Now().Add(3 * time.Second)

		for {
			value, _ := lookupSigilEntry(
				environment, "temporary",
			)

			if value == "ACTIVE" {
				break
			}

			select {
			case err := <-done:
				cancel()
				t.Fatalf(
					"premature execution termination: %v",
					err,
				)
			default:
			}

			if time.Now().After(limit) {
				cancel()
				t.Fatal("temporary binding not established")
			}

			time.Sleep(time.Millisecond)
		}

		cancel()

		select {
		case err := <-done:
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("unexpected consequence: %v", err)
			}

		case <-time.After(3 * time.Second):
			t.Fatal("cancelled execution did not terminate")
		}

		after := captureSigilBinding(
			environment, "temporary",
		)

		if !reflect.DeepEqual(before, after) {
			t.Fatal("exact predecessor not restored")
		}
	}
}
