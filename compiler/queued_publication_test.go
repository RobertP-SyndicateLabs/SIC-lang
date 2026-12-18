package compiler

import (
	"bytes"
	"context"
	"runtime"
	"testing"
	"time"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestH7QueuedPublication(t *testing.T) {
	for _, kind := range []canonical.InstructionKind{canonical.Communication, canonical.DiagnosticObservation} {
		name := "SAY"
		if kind == canonical.DiagnosticObservation {
			name = "SCRIBE"
		}
		for _, mode := range []string{"cancel", "expire", "fresh"} {
			t.Run(name+"/"+mode, func(t *testing.T) {
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				var out bytes.Buffer
				out.WriteString("prior\n")
				w := &canonicalSynchronizedWriter{target: &out}
				e := &canonicalExecutor{lifetime: newExecutionLifetime(ctx), output: w}
				if mode == "expire" {
					e.reachabilityObservation = newObservationMetadata("MEASURED", time.Now(), time.Second, true)
				}
				inst := canonical.Instruction{Kind: kind, Expression: &canonical.Expression{Kind: canonical.TextExpression, Value: "queued"}}
				done := make(chan *CanonicalRuntimeError, 1)
				// Hold the actual CHOIR lock as a preceding writer would. Confirm
				// contention before changing authority, without a scheduling sleep.
				w.mu.Lock()
				go func() {
					done <- h6CostCapture(func() { e.instruction(inst, newCanonicalFrame(nil)) })
				}()
				deadline := time.Now().Add(5 * time.Second)
				stack := make([]byte, 1<<20)
				for {
					trace := stack[:runtime.Stack(stack, true)]
					blocked := false
					for _, g := range bytes.Split(trace, []byte("\n\n")) {
						if bytes.Contains(g, []byte("TestH7QueuedPublication.func")) && bytes.Contains(g, []byte("sync.(*Mutex).Lock")) {
							blocked = true
							break
						}
					}
					if blocked {
						break
					}
					if time.Now().After(deadline) {
						w.mu.Unlock()
						t.Fatal("could not establish queued writer")
					}
					runtime.Gosched()
				}
				want, code := "prior\n", ""
				switch mode {
				case "cancel":
					cancel()
					code = "C1-R018"
				case "expire":
					time.Sleep(time.Until(e.reachabilityObservation.expires) + time.Millisecond)
					code = "C1-R020"
				case "fresh":
					if kind == canonical.DiagnosticObservation {
						want += "[SIC SCRIBE] "
					}
					want += "queued\n"
				}
				w.mu.Unlock()
				select {
				case err := <-done:
					if out.String() != want {
						t.Fatalf("QUEUED_OUTPUT_MISMATCH got=%q want=%q", out.String(), want)
					}
					if (code == "" && err != nil) || (code != "" && (err == nil || err.Code != code)) {
						t.Fatalf("got %v want %q", err, code)
					}
					if !w.mu.TryLock() {
						t.Fatal("publication left the writer locked")
					}
					w.mu.Unlock()
				case <-time.After(5 * time.Second):
					t.Fatal("queued writer stalled")
				}
			})
		}
	}
}
