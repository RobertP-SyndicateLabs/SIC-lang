package compiler

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func parseOwnershipContextFixture(
	t *testing.T,
	body string,
	works string,
) *Program {
	t.Helper()

	source := `LANGUAGE "SIC 1.0".
SCROLL ownership_context_test
MODE CHANT.

WORK MAIN WITH SIGIL UNUSED AS TEXT:
` + body + `
ENDWORK.
` + works

	parser := NewParser(
		NewLexer(source, "ownership_context.sic"),
	)

	prog := parser.ParseProgram()

	if errs := parser.Errors(); len(errs) != 0 {
		t.Fatalf("parse errors: %v", errs)
	}

	if findWork(prog, "MAIN") == nil {
		t.Fatal("missing MAIN")
	}

	return prog
}

func TestOwnershipContextViews(t *testing.T) {
	parsed := &Program{
		Language: "SIC 1.0",
		Works: []*WorkDecl{
			{Name: "MAIN"},
		},
	}

	first := freshOwnershipProgram(parsed)
	second := freshOwnershipProgram(parsed)

	if parsed.ownership != nil {
		t.Fatal("parsed manuscript acquired mutable state")
	}

	if first.Works[0] != parsed.Works[0] {
		t.Fatal("manuscript definitions not shared")
	}

	if !claimCoreOwnership(first.ownership, "core") ||
		!claimCoreOwnership(second.ownership, "core") {
		t.Fatal("independent acquisition failed")
	}

	if !releaseCoreOwnership(first.ownership, "core") {
		t.Fatal("release failed")
	}

	if !second.ownership["core"] {
		t.Fatal("ownership crossed execution boundary")
	}

	if ensureOwnershipProgram(first) != first {
		t.Fatal("active context was replaced")
	}
}

func TestOwnershipContextConcurrentExecution(t *testing.T) {
	prog := parseOwnershipContextFixture(t, `
ENTANGLE CORE shared_core.

CHAMBER OUTER_SCOPE:
    ENTANGLE CORE shared_core.

    CHAMBER INNER_SCOPE:
        ENTANGLE CORE shared_core.
        RELEASE shared_core.
    ENDCHAMBER.

    RELEASE shared_core.
ENDCHAMBER.

RELEASE shared_core.
SEND BACK "stable".
`, "")

	main := findWork(prog, "MAIN")

	const workers = 16
	const repetitions = 64

	var wg sync.WaitGroup
	failures := make(chan error, workers)
	start := make(chan struct{})

	for worker := 0; worker < workers; worker++ {
		wg.Add(1)

		go func() {
			defer wg.Done()
			<-start

			for trial := 0; trial < repetitions; trial++ {
				answer, err := execWork(
					prog,
					main,
					newSigilTable(),
					true,
				)

				if err != nil || answer != "stable" {
					failures <- fmt.Errorf(
						"trial %d: %q %v",
						trial, answer, err,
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

	if prog.ownership != nil {
		t.Fatal("shared manuscript mutated")
	}

	if !t.Failed() {
		t.Logf(
			"Independent legacy executions: %d",
			workers*repetitions,
		)
	}
}

func TestOwnershipContextInvocation(t *testing.T) {
	prog := parseOwnershipContextFixture(t, `
CHAMBER SCOPE:
    ENTANGLE CORE shared_core.
    SUMMON WORK CHILD WITH SIGIL "value".
    SEND BACK "stable".
ENDCHAMBER.
`, `
WORK CHILD WITH SIGIL ARG AS TEXT:
    RELEASE shared_core.
ENDWORK.
`)

	answer, err := execWork(
		prog, findWork(prog, "MAIN"),
		newSigilTable(), true,
	)

	if err != nil || answer != "stable" {
		t.Fatalf(
			"invocation ownership lost: %q %v",
			answer, err,
		)
	}
}

func TestOwnershipContextFailureIsolation(t *testing.T) {
	prog := parseOwnershipContextFixture(t, `
CHAMBER SCOPE:
    ENTANGLE CORE shared_core.
    SEND BACK "invalid".
ENDCHAMBER.
`, "")

	frame := map[string]bool{"outer": true}

	view := ownershipProgramView(prog, frame)

	for trial := 0; trial < 32; trial++ {
		result, err := execOwnedWork(
			view, findWork(view, "MAIN"),
			newSigilTable(),
		)

		if err == nil ||
			!strings.Contains(
				err.Error(), "entangle leak in CHAMBER",
			) ||
			result.returned {
			t.Fatalf("invalid result delivered: %v", err)
		}

		if len(frame) != 1 || !frame["outer"] {
			t.Fatalf("outer frame corrupted: %v", frame)
		}
	}
}

func TestOwnershipContextChoir(t *testing.T) {
	prog := parseOwnershipContextFixture(t, `
ENTANGLE CORE shared_core.

CHOIR:
    SUMMON WORK CHILD WITH SIGIL "a".
    SUMMON WORK CHILD WITH SIGIL "b".
    SUMMON WORK CHILD WITH SIGIL "c".
    SUMMON WORK CHILD WITH SIGIL "d".
ENDCHOIR.

RELEASE shared_core.
SEND BACK "stable".
`, `
WORK CHILD WITH SIGIL ARG AS TEXT:
    ENTANGLE CORE shared_core.
    RELEASE shared_core.
ENDWORK.
`)

	for trial := 0; trial < 64; trial++ {
		answer, err := execWork(
			prog, findWork(prog, "MAIN"),
			newSigilTable(), true,
		)

		if err != nil || answer != "stable" {
			t.Fatalf(
				"CHOIR ownership interference: %q %v",
				answer, err,
			)
		}
	}
}

func TestOwnershipContextAltarRequests(t *testing.T) {
	frame := map[string]bool{"shared_core": true}

	mux := registerReturnAltar(
		t,
		`ROUTE GET "/probe" TO WORK ALTAR_RETURN_PROBE.`,
		`
WORK ALTAR_RETURN_PROBE WITH SIGIL UNUSED AS TEXT:
    ENTANGLE CORE shared_core.
    RELEASE shared_core.
    SEND BACK "stable".
ENDWORK.
`,
		newSigilTable(),
		frame,
	)

	const workers = 16
	const repetitions = 16

	var wg sync.WaitGroup
	failures := make(chan error, workers)
	start := make(chan struct{})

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
						http.MethodGet,
						"/probe",
						nil,
					),
				)

				if rec.Code != 200 ||
					rec.Body.String() != "stable\n" {
					failures <- fmt.Errorf(
						"request: %d %q",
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

	if len(frame) != 1 || !frame["shared_core"] {
		t.Fatal("request modified registration context")
	}

	if !t.Failed() {
		t.Logf(
			"Independent HTTP requests: %d",
			workers*repetitions,
		)
	}
}
