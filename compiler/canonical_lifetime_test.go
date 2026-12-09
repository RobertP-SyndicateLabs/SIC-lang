package compiler

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCanonicalLifetimePreCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(
		context.Background(),
	)
	cancel()

	var output bytes.Buffer

	err := ExecuteCanonicalContext(
		ctx, "", "cancelled.sic", &output,
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("unexpected consequence: %v", err)
	}

	if output.Len() != 0 {
		t.Fatal("cancelled execution produced output")
	}
}

// The first successful writer call establishes an actual
// execution boundary before cancellation is introduced.
type lifetimeCancellingWriter struct {
	output bytes.Buffer
	cancel context.CancelFunc
	calls  int
}

func (w *lifetimeCancellingWriter) Write(
	data []byte,
) (int, error) {
	w.calls++

	n, err := w.output.Write(data)

	w.cancel()

	return n, err
}

func TestCanonicalLifetimeExistingManuscripts(t *testing.T) {
	fixtures, err := filepath.Glob(
		"../conformance/canonical/valid/*.sic",
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(fixtures) == 0 {
		t.Fatal("canonical specimens missing")
	}

	qualified := 0

	for _, fixture := range fixtures {
		source, err := os.ReadFile(fixture)

		if err != nil {
			t.Fatal(err)
		}

		var reference bytes.Buffer

		if err := ExecuteCanonical(
			string(source),
			fixture,
			&reference,
		); err != nil {
			t.Fatal(err)
		}

		// Only specimens containing an observable
		// output can exercise writer-triggered cancellation.
		if reference.Len() == 0 {
			continue
		}

		t.Run(filepath.Base(fixture), func(t *testing.T) {
			ctx, cancel := context.WithCancel(
				context.Background(),
			)
			defer cancel()

			writer := &lifetimeCancellingWriter{
				cancel: cancel,
			}

			err := ExecuteCanonicalContext(
				ctx,
				string(source),
				fixture,
				writer,
			)

			if !errors.Is(err, context.Canceled) {
				t.Fatalf(
					"unexpected cancellation: %v", err,
				)
			}

			if writer.calls != 1 {
				t.Fatalf(
					"writer invoked %d times after cancellation",
					writer.calls,
				)
			}

			if !strings.HasPrefix(
				reference.String(),
				writer.output.String(),
			) {
				t.Fatal("completed output changed")
			}

			// An independent execution must remain usable.
			if err := ExecuteCanonicalContext(
				context.Background(),
				string(source),
				fixture,
				io.Discard,
			); err != nil {
				t.Fatal(err)
			}
		})

		qualified++
	}

	if qualified == 0 {
		t.Fatal("no observable canonical specimens")
	}

	t.Logf(
		"Canonical cancellation specimens: %d",
		qualified,
	)
}
