package compiler

import (
	"context"
	"errors"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestCanonicalLifetimeTypedConsequence(t *testing.T) {
	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	executor := &canonicalExecutor{
		name:     "lifetime_identity.sic",
		lifetime: newExecutionLifetime(ctx),
	}

	defer func() {
		recovered := recover()

		aborted, ok := recovered.(canonicalAbort)

		if !ok {
			t.Fatalf(
				"unexpected termination: %#v",
				recovered,
			)
		}

		if aborted.err == nil {
			t.Fatal("missing canonical consequence")
		}

		if aborted.err.Code != "C1-R018" {
			t.Fatalf(
				"incorrect consequence code: %s",
				aborted.err.Code,
			)
		}

		if !errors.Is(
			aborted.err,
			context.Canceled,
		) {
			t.Fatal("original cancellation cause lost")
		}

		if aborted.err.Source != "lifetime_identity.sic" {
			t.Fatal("source identity lost")
		}

		if executor.steps != 0 {
			t.Fatal("cancelled execution consumed a step")
		}
	}()

	executor.tick(canonical.Span{})

	t.Fatal("cancelled execution continued")
}
