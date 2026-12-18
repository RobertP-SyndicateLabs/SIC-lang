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
	observe ...bool,
) (err error) {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)

	defer stop()

	if len(observe) == 1 && observe[0] {
		ctx = withObservationScope(
			ctx,
			&observationAuthorization{
				provider: observationProvider{
					filesystem: os.DirFS("/"),
				},
				provenance: "MEASURED",
				maximumAge: observationMaximumAge,
			},
		)
	}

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

	return canonicalCLICompletion(ctx.Err(), service, err)
}

// Only interruption observed inside SUSTAIN is orderly service shutdown.
// The caller must already have completed service cleanup successfully.
func canonicalCLICompletion(hostErr error, service *CanonicalAltarService, err error) error {
	if errors.Is(hostErr, context.Canceled) &&
		errors.Is(err, context.Canceled) &&
		service != nil && service.sustainInterrupted {
		return nil
	}
	return err
}
