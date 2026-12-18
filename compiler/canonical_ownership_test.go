package compiler

import (
	"bytes"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestCanonicalOwnershipSharedRules(t *testing.T) {
	first := make(map[string]bool)
	second := make(map[string]bool)

	if !claimCoreOwnership(first, "core") {
		t.Fatal("initial claim failed")
	}

	if claimCoreOwnership(first, "core") {
		t.Fatal("duplicate claim accepted")
	}

	if !claimCoreOwnership(second, "core") {
		t.Fatal("independent frame rejected")
	}

	if releaseCoreOwnership(first, "unknown") {
		t.Fatal("unauthorized release accepted")
	}

	if coreOwnershipComplete(first) {
		t.Fatal("outstanding ownership accepted")
	}

	if !releaseCoreOwnership(first, "core") ||
		!coreOwnershipComplete(first) {
		t.Fatal("valid release failed")
	}

	if coreOwnershipComplete(second) {
		t.Fatal("independent frame changed")
	}
}

func TestCanonicalOwnershipSuccess(t *testing.T) {
	cases := []struct {
		name     string
		body     string
		expected string
	}{
		{
			"claim and release",
			`CHAMBER Calibration:
    CLAIM CORE calibration
    SAY: 120 - 85
    RELEASE CORE calibration
CEASE CHAMBER`,
			"35\n",
		},
		{
			"multiple cores",
			`CHAMBER Calibration:
    CLAIM CORE first
    CLAIM CORE second
    RELEASE CORE second
    RELEASE CORE first
    SAY: 35
CEASE CHAMBER`,
			"35\n",
		},
		{
			"reacquisition",
			`CHAMBER Calibration:
    CLAIM CORE calibration
    RELEASE CORE calibration
    CLAIM CORE calibration
    RELEASE CORE calibration
    SAY: 35
CEASE CHAMBER`,
			"35\n",
		},
		{
			"case identity",
			`CHAMBER Calibration:
    CLAIM CORE power
    CLAIM CORE Power
    RELEASE CORE power
    RELEASE CORE Power
    SAY: 35
CEASE CHAMBER`,
			"35\n",
		},
		{
			"nested ownership",
			`CHAMBER Outer:
    CLAIM CORE calibration
    CHAMBER Inner:
        CLAIM CORE calibration
        RELEASE CORE calibration
        SAY: 1
    CEASE CHAMBER
    RELEASE CORE calibration
    SAY: 2
CEASE CHAMBER`,
			"1\n2\n",
		},
		{
			"conditional ownership",
			`CHAMBER Calibration:
    CLAIM CORE calibration
    DISCERN TRUE:
        RELEASE CORE calibration
    CEASE DISCERN
    SAY: 35
CEASE CHAMBER`,
			"35\n",
		},
		{
			"iterative ownership",
			`CHAMBER Calibration:
    SIGIL count BE 3
    REPEAT WHILE count > 0:
        CLAIM CORE calibration
        RELEASE CORE calibration
        count BECOMES count - 1
    CEASE REPEAT
    SAY: count
CEASE CHAMBER`,
			"0\n",
		},
		{
			"independent namespaces",
			`CHAMBER Calibration:
    SIGIL calibration BE 35
    CLAIM CORE calibration
    SAY: calibration
    RELEASE CORE calibration
CEASE CHAMBER`,
			"35\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			canonicalExecuteFixture(
				t,
				canonicalFixture(tc.body),
				tc.expected,
			)
		})
	}
}

func TestCanonicalOwnershipFailures(t *testing.T) {
	cases := []struct {
		name string
		body string
		code string
	}{
		{
			"duplicate",
			`CLAIM CORE calibration
CLAIM CORE calibration`,
			"C1-R015",
		},
		{
			"release without ownership",
			`RELEASE CORE calibration`,
			"C1-R016",
		},
		{
			"double release",
			`CLAIM CORE calibration
RELEASE CORE calibration
RELEASE CORE calibration`,
			"C1-R016",
		},
		{
			"outstanding claim",
			`CLAIM CORE calibration`,
			"C1-R017",
		},
		{
			"nested unauthorized release",
			`CLAIM CORE calibration
CHAMBER Inner:
    RELEASE CORE calibration
CEASE CHAMBER`,
			"C1-R016",
		},
		{
			"conditional outstanding claim",
			`DISCERN TRUE:
    CLAIM CORE calibration
CEASE DISCERN`,
			"C1-R017",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := canonicalFixture(
				"SAY: \"before\"\n" +
					"CHAMBER Calibration:\n" +
					tc.body +
					"\nCEASE CHAMBER\n" +
					"SAY: \"after\"",
			)

			var output bytes.Buffer

			err := ExecuteCanonical(
				source, "ownership.sic", &output,
			)

			var failure *CanonicalRuntimeError

			if !errors.As(err, &failure) ||
				failure.Code != tc.code ||
				output.String() != "before\n" {
				t.Fatalf(
					"unexpected result: %v %q",
					err, output.String(),
				)
			}
		})
	}
}

func TestCanonicalOwnershipReturnBoundary(t *testing.T) {
	for _, release := range []bool{true, false} {
		body := ""

		if release {
			body = "RELEASE CORE calibration\n"
		}

		source := canonicalTestHeader + `
WORK Compute MUST YIELD INTEGER:
    CHAMBER Calibration:
        CLAIM CORE calibration
        SAY: "computed"
        ` + body + `
        BESTOW 35
    CEASE CHAMBER
CEASE WORK.

WORK MAIN:
    SUMMON WORK Compute TO YIELD SIGIL result
    SAY: result
CEASE WORK.
`

		var output bytes.Buffer

		err := ExecuteCanonical(
			source, "ownership-return.sic", &output,
		)

		if release {
			if err != nil ||
				output.String() != "computed\n35\n" {
				t.Fatalf(
					"valid return failed: %v %q",
					err, output.String(),
				)
			}
		} else {
			var failure *CanonicalRuntimeError

			if !errors.As(err, &failure) ||
				failure.Code != "C1-R017" ||
				output.String() != "computed\n" {
				t.Fatalf(
					"invalid return escaped: %v %q",
					err, output.String(),
				)
			}
		}
	}
}

func TestCanonicalOwnershipExceptionalExit(t *testing.T) {
	failing := canonicalFixture(`
CHAMBER Calibration:
    CLAIM CORE calibration
    SAY: "before failure"
    RAISE OMEN "calibration_failed"
CEASE CHAMBER`)

	var output bytes.Buffer

	err := ExecuteCanonical(
		failing, "ownership-failure.sic", &output,
	)

	var omen *CanonicalOmen

	if !errors.As(err, &omen) ||
		omen.Name != "calibration_failed" ||
		output.String() != "before failure\n" {
		t.Fatalf(
			"primary failure not preserved: %v %q",
			err, output.String(),
		)
	}

	canonicalExecuteFixture(
		t,
		canonicalFixture(`
CHAMBER Calibration:
    CLAIM CORE calibration
    RELEASE CORE calibration
    SAY: 35
CEASE CHAMBER`),
		"35\n",
	)
}

func TestCanonicalOwnershipCombinedGovernance(t *testing.T) {
	source := canonicalTestHeader + `
WORK Calibrate
    SEALED BY "test_authority"
    MUST YIELD INTEGER:

    SIGIL capacity BE 120

    CHAMBER Calibration:

        CLAIM CORE calibration

        EPHEMERAL INVISIBLE SIGIL capacity BE 250
        SAY: capacity

        RELEASE CORE calibration

        BESTOW 35

    CEASE CHAMBER

CEASE WORK.

WORK MAIN:
    INVISIBLE SIGIL credential BE "test_authority"

    SUMMON WORK Calibrate
        WITH SEAL SIGIL credential
        TO YIELD SIGIL result

    SAY: result
    SAY: credential
CEASE WORK.
`

	canonicalExecuteFixture(
		t, source,
		"[REDACTED]\n35\n[REDACTED]\n",
	)
}

func TestCanonicalOwnershipStaticRejections(t *testing.T) {
	cases := []string{
		`CLAIM CORE calibration`,
		`RELEASE CORE calibration`,
		`CHAMBER Calibration:
CLAIM calibration
CEASE CHAMBER`,
		`CHAMBER Calibration:
CLAIM CORE
CEASE CHAMBER`,
		`CHAMBER Calibration:
CLAIM CORE "calibration"
CEASE CHAMBER`,
		`CHAMBER Calibration:
ENTANGLE CORE calibration
CEASE CHAMBER`,
		`CHAMBER Calibration:
CLAIM CORE __SIC_reserved
CEASE CHAMBER`,
		`CHAMBER Calibration:
CLAIM CORE calibration WITH "STACK"
CEASE CHAMBER`,
	}

	for _, body := range cases {
		var output bytes.Buffer

		err := ExecuteCanonical(
			canonicalFixture("SAY: 1\n"+body),
			"invalid-ownership.sic",
			&output,
		)

		var diagnostic *canonical.Diagnostic

		if !errors.As(err, &diagnostic) ||
			output.Len() != 0 {
			t.Fatalf(
				"invalid manuscript executed: %v %q",
				err, output.String(),
			)
		}
	}
}

func TestCanonicalOwnershipNoInvocationInheritance(
	t *testing.T,
) {
	source := canonicalTestHeader + `
WORK ReleaseOuter:
    RELEASE CORE calibration
CEASE WORK.

WORK MAIN:
    CHAMBER Calibration:
        CLAIM CORE calibration
        SUMMON WORK ReleaseOuter
        RELEASE CORE calibration
    CEASE CHAMBER
CEASE WORK.
`

	var output bytes.Buffer

	err := ExecuteCanonical(
		source, "ownership-inheritance.sic", &output,
	)

	var diagnostic *canonical.Diagnostic

	if !errors.As(err, &diagnostic) ||
		diagnostic.Code != canonical.InvalidOwnership ||
		output.Len() != 0 {
		t.Fatalf(
			"ownership inherited unexpectedly: %v",
			err,
		)
	}
}

func TestCanonicalOwnershipConcurrentIsolation(t *testing.T) {
	const workers = 16
	const repetitions = 64

	source := canonicalFixture(`
CHAMBER Outer:
    CLAIM CORE calibration

    CHAMBER Inner:
        CLAIM CORE calibration
        RELEASE CORE calibration
    CEASE CHAMBER

    RELEASE CORE calibration
    SAY: 35

CEASE CHAMBER`)

	var wg sync.WaitGroup
	failures := make(chan error, workers)
	start := make(chan struct{})

	for worker := 0; worker < workers; worker++ {
		wg.Add(1)

		go func(id int) {
			defer wg.Done()

			<-start

			for trial := 0; trial < repetitions; trial++ {
				var output bytes.Buffer

				err := ExecuteCanonical(
					source,
					"concurrent-ownership.sic",
					&output,
				)

				if err != nil ||
					output.String() != "35\n" {
					failures <- fmt.Errorf(
						"worker %d trial %d: %v %q",
						id, trial, err, output.String(),
					)
					return
				}
			}
		}(worker)
	}

	close(start)

	wg.Wait()
	close(failures)

	for failure := range failures {
		t.Error(failure)
	}

	if !t.Failed() {
		t.Logf(
			"Independent canonical executions passed: %d",
			workers*repetitions,
		)
	}
}
