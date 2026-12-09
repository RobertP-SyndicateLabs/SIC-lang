package compiler

import (
	"context"
	"time"
)

// executionLifetime carries host-owned cancellation
// independently of SIGIL storage and invocation authority.
//
// A zero lifetime preserves ordinary historical execution.
type executionLifetime struct {
	ctx context.Context
}

func newExecutionLifetime(
	ctx context.Context,
) executionLifetime {
	return executionLifetime{ctx: ctx}
}

func (l executionLifetime) err() error {
	if l.ctx == nil {
		return nil
	}

	return l.ctx.Err()
}

// wait preserves ordinary waiting when cancellation is
// unavailable, and otherwise observes host cancellation.
//
// No detached computational goroutine is introduced.
func (l executionLifetime) wait(
	duration time.Duration,
) error {
	if err := l.err(); err != nil {
		return err
	}

	if l.ctx == nil || l.ctx.Done() == nil {
		time.Sleep(duration)
		return nil
	}

	if duration <= 0 {
		return l.err()
	}

	timer := time.NewTimer(duration)
	defer timer.Stop()

	select {
	case <-l.ctx.Done():
		return l.ctx.Err()

	case <-timer.C:
		return l.err()
	}
}

// executionLifetimeProgram creates a new execution view.
// Parsed manuscript definitions remain shared, while
// ownership and execution lifetime are explicitly supplied.
func executionLifetimeProgram(
	prog *Program,
	lifetime executionLifetime,
) *Program {
	view := freshOwnershipProgram(prog)
	view.lifetime = lifetime
	return view
}
