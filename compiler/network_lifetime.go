package compiler

import (
	"context"
	"errors"
	"net/http"
	"time"
)

// Provisional host policy, not SIC language semantics.
const altarDefaultExecutionTimeout = 10 * time.Second

// newAltarExecutionProgram establishes a fresh request
// lifetime. It must not inherit the transient lifetime
// of the computation that registered the route.
func newAltarExecutionProgram(
	prog *Program,
	request *http.Request,
) (*Program, context.CancelFunc) {
	ctx, cancel := context.WithTimeout(
		request.Context(),
		altarDefaultExecutionTimeout,
	)

	return executionLifetimeProgram(
		prog,
		newExecutionLifetime(ctx),
	), cancel
}

// altarLifetimeTerminated handles an observed host
// cancellation before successful response publication.
//
// Ordinary computational failures retain their existing
// generic failure boundary.
func altarLifetimeTerminated(
	w http.ResponseWriter,
	request *http.Request,
	lifetime executionLifetime,
	executionErr error,
) bool {
	if request.Context().Err() != nil {
		return true
	}

	err := lifetime.err()

	if err == nil {
		err = executionErr
	}

	if errors.Is(err, context.Canceled) {
		return true
	}

	if errors.Is(err, context.DeadlineExceeded) {
		http.Error(
			w,
			"request deadline exceeded",
			http.StatusGatewayTimeout,
		)
		return true
	}

	return false
}
