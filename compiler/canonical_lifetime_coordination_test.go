package compiler

import (
	"context"
	"errors"
	"io"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestCanonicalLifetimeCollectivePublication(t *testing.T) {
	// Reuse the existing canonical CHOIR fixture
	// definitions and frame qualification boundary.
	works := choirRecoveryDefinitions(t, `
CHOIR:
    SUMMON WORK Number TO YIELD SIGIL first
    SUMMON WORK Number TO YIELD SIGIL second
CEASE CHOIR
`)

	// Establish the uncancelled control.
	normal := &canonicalExecutor{
		name:   "lifetime_collective.sic",
		output: io.Discard,
		works:  works,
	}

	normalFrame := newCanonicalFrame(nil)

	if failure := choirRecoveryExecuteFrame(
		normal, works["MAIN"].Body, normalFrame,
	); failure != nil {
		t.Fatal(failure)
	}

	for _, name := range []string{"first", "second"} {
		if _, _, ok := normalFrame.resolve(name); !ok {
			t.Fatalf("control capture absent: %s", name)
		}
	}

	// Exercise cancellation at progressively later
	// checkpoints, including within worker execution.
	//
	// No timing assumptions are made concerning
	// which worker reaches the cancellation boundary.
	cancelled := 0
	completed := 0

	for limit := int64(1); limit <= 64; limit++ {
		ctx, cancel := context.WithCancel(
			context.Background(),
		)

		checkpoints := &lifetimeCheckpointContext{
			Context: ctx,
			limit:   limit,
			cancel:  cancel,
		}

		executor := &canonicalExecutor{
			lifetime: newExecutionLifetime(checkpoints),
			name:     "lifetime_collective.sic",
			output:   io.Discard,
			works:    works,
		}

		frame := newCanonicalFrame(nil)

		failure := choirRecoveryExecuteFrame(
			executor, works["MAIN"].Body, frame,
		)

		cancel()

		_, _, first := frame.resolve("first")
		_, _, second := frame.resolve("second")

		if first != second {
			t.Fatalf(
				"partial publication at checkpoint %d",
				limit,
			)
		}

		if failure != nil {
			if !errors.Is(failure, context.Canceled) {
				t.Fatalf(
					"unexpected failure at %d: %v",
					limit, failure,
				)
			}

			if failure.Code != "C1-R018" {
				t.Fatal("cancellation classification changed")
			}

			if first || second {
				t.Fatal("cancelled group published captures")
			}

			cancelled++
		} else {
			if !first || !second {
				t.Fatal("successful group missing captures")
			}

			completed++
		}

		if executor.steps > canonicalMaxSteps {
			t.Fatal("aggregate resource accounting exceeded")
		}
	}

	if cancelled == 0 || completed == 0 {
		t.Fatal("both publication outcomes must be exercised")
	}

	t.Logf(
		"Collective publication: cancelled=%d completed=%d partial=0",
		cancelled, completed,
	)
}

func TestCanonicalLifetimeEmptyIteration(t *testing.T) {
	ctx, cancel := context.WithCancel(
		context.Background(),
	)
	defer cancel()

	checkpoints := &lifetimeCheckpointContext{
		Context: ctx,
		limit:   64,
		cancel:  cancel,
	}

	executor := &canonicalExecutor{
		lifetime: newExecutionLifetime(checkpoints),
		name:     "lifetime_iteration.sic",
		output:   io.Discard,
	}

	body := []canonical.Instruction{
		{
			Kind: canonical.Iteration,
			Expression: &canonical.Expression{
				Kind:  canonical.BooleanExpression,
				Value: "TRUE",
			},
		},
	}

	failure := choirRecoveryExecuteFrame(
		executor, body, newCanonicalFrame(nil),
	)

	if failure == nil ||
		failure.Code != "C1-R018" ||
		!errors.Is(failure, context.Canceled) {
		t.Fatalf("iteration consequence: %v", failure)
	}

	if executor.steps >= canonicalMaxSteps {
		t.Fatal("iteration reached resource limit")
	}
}
