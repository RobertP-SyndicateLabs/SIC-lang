package compiler

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestOwnershipContextExpressionInvocation(t *testing.T) {
	prog := parseOwnershipContextFixture(t, `
CHAMBER SCOPE:
    ENTANGLE CORE shared_core.

    LET SIGIL RESULT BE SUMMON WORK CHILD WITH SIGIL "value".

    SEND BACK RESULT.
ENDCHAMBER.
`, `
WORK CHILD WITH SIGIL ARG AS TEXT:
    RELEASE shared_core.
    SEND BACK "stable".
ENDWORK.
`)

	answer, err := execWork(
		prog, findWork(prog, "MAIN"),
		newSigilTable(), true,
	)

	if err != nil || answer != "stable" {
		t.Fatalf(
			"expression ownership propagation: %q %v",
			answer, err,
		)
	}
}

func TestOwnershipContextWeave(t *testing.T) {
	prog := parseOwnershipContextFixture(t, `
CHAMBER SCOPE:
    ENTANGLE CORE parent_core.

    WEAVE:
        SUMMON WORK ACQUIRE WITH SIGIL "value".
        SUMMON WORK DISCHARGE WITH SIGIL "value".
    ENDWEAVE.

    RELEASE parent_core.
    SEND BACK "stable".
ENDCHAMBER.
`, `
WORK ACQUIRE WITH SIGIL ARG AS TEXT:
    ENTANGLE CORE sequential_core.
ENDWORK.

WORK DISCHARGE WITH SIGIL ARG AS TEXT:
    RELEASE sequential_core.
ENDWORK.
`)

	for trial := 0; trial < 64; trial++ {
		answer, err := execWork(
			prog, findWork(prog, "MAIN"),
			newSigilTable(), true,
		)

		if err != nil || answer != "stable" {
			t.Fatalf(
				"WEAVE ownership propagation: %q %v",
				answer, err,
			)
		}
	}
}

func TestOwnershipContextInlineRequests(t *testing.T) {
	parent := map[string]bool{"shared_core": true}

	mux := registerReturnAltar(
		t,
		`ROUTE GET "/probe" TO SEND BACK SUMMON WORK INLINE_PROBE WITH SIGIL "value".`,
		`
WORK INLINE_PROBE WITH SIGIL ARG AS TEXT:
    ENTANGLE CORE shared_core.
    RELEASE shared_core.
    SEND BACK "stable".
ENDWORK.
`,
		newSigilTable(),
		parent,
	)

	const workers = 16
	const repetitions = 16

	var wg sync.WaitGroup
	start := make(chan struct{})
	failures := make(chan error, workers)

	for worker := 0; worker < workers; worker++ {
		wg.Add(1)

		go func() {
			defer wg.Done()
			<-start

			for trial := 0; trial < repetitions; trial++ {
				rec := httptest.NewRecorder()

				mux.ServeHTTP(
					rec,
					httptest.NewRequest(
						http.MethodGet, "/probe", nil,
					),
				)

				if rec.Code != 200 ||
					rec.Body.String() != "stable\n" {
					failures <- fmt.Errorf(
						"inline request: %d %q",
						rec.Code, rec.Body.String(),
					)
					return
				}
			}
		}()
	}

	close(start)
	wg.Wait()
	close(failures)

	for err := range failures {
		t.Error(err)
	}

	if len(parent) != 1 || !parent["shared_core"] {
		t.Fatal("inline request modified parent ownership")
	}

	if !t.Failed() {
		t.Logf(
			"Independent inline HTTP requests: %d",
			workers*repetitions,
		)
	}
}

func TestOwnershipContextMixedConcurrent(t *testing.T) {
	successful := parseOwnershipContextFixture(t, `
CHAMBER SCOPE:
    ENTANGLE CORE shared_core.
    RELEASE shared_core.
    SEND BACK "stable".
ENDCHAMBER.
`, "")

	failing := parseOwnershipContextFixture(t, `
CHAMBER SCOPE:
    ENTANGLE CORE shared_core.
    SEND BACK "invalid".
ENDCHAMBER.
`, "")

	const workers = 16
	const repetitions = 64

	var wg sync.WaitGroup
	start := make(chan struct{})
	failures := make(chan error, workers)

	for worker := 0; worker < workers; worker++ {
		wg.Add(1)

		go func(id int) {
			defer wg.Done()
			<-start

			for trial := 0; trial < repetitions; trial++ {
				prog := successful
				shouldFail := (id+trial)%2 == 0

				if shouldFail {
					prog = failing
				}

				frame := map[string]bool{
					"shared_core": true,
				}

				view := ownershipProgramView(prog, frame)

				result, err := execOwnedWork(
					view,
					findWork(view, "MAIN"),
					newSigilTable(),
				)

				if shouldFail {
					if err == nil ||
						!strings.Contains(
							err.Error(),
							"entangle leak in CHAMBER",
						) ||
						result.returned {
						failures <- fmt.Errorf(
							"invalid failure outcome: %v",
							err,
						)
						return
					}
				} else if err != nil ||
					!result.returned ||
					result.text() != "stable" {
					failures <- fmt.Errorf(
						"successful execution corrupted: %v",
						err,
					)
					return
				}

				if len(frame) != 1 ||
					!frame["shared_core"] {
					failures <- fmt.Errorf(
						"parent ownership corrupted: %v",
						frame,
					)
					return
				}
			}
		}(worker)
	}

	close(start)
	wg.Wait()
	close(failures)

	for err := range failures {
		t.Error(err)
	}

	if successful.ownership != nil ||
		failing.ownership != nil {
		t.Fatal("parsed manuscript mutated")
	}

	if !t.Failed() {
		t.Logf(
			"Mixed concurrent executions: %d",
			workers*repetitions,
		)
	}
}

func BenchmarkOwnershipContextView(b *testing.B) {
	parsed := &Program{
		Language: "SIC 1.0",
		Works:    []*WorkDecl{{Name: "MAIN"}},
	}

	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		view := freshOwnershipProgram(parsed)

		if !claimCoreOwnership(view.ownership, "core") ||
			!releaseCoreOwnership(view.ownership, "core") ||
			!coreOwnershipComplete(view.ownership) {
			b.Fatal("ownership operation failed")
		}
	}
}
