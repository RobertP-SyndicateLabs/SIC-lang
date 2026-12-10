package compiler

import (
	"context"
	"errors"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// runCanonicalCLI owns any service established by
// the manuscript and releases it before returning.
//
// The historical RunFile execution path remains
// unchanged.
func runCanonicalCLI(
	source, name string,
	output io.Writer,
) (err error) {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)

	defer stop()

	service, err := ExecuteCanonicalWithAltar(
		ctx, source, name, output,
	)

	if service != nil {
		// The shutdown deadline is independent of
		// the already cancelled execution lifetime.
		shutdownCtx, cancel :=
			context.WithTimeout(
				context.Background(),
				15*time.Second,
			)

		shutdownErr := service.Shutdown(
			shutdownCtx,
		)

		cancel()

		if shutdownErr != nil {
			return errors.Join(err, shutdownErr)
		}
	}

	// An explicit host interruption is an orderly
	// CLI termination when service cleanup succeeds.
	if ctx.Err() != nil &&
		errors.Is(err, context.Canceled) {
		return nil
	}

	return err
}
