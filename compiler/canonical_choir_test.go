package compiler

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

// Self-contained fixture authority. These tests do not
// depend on the names of existing WEAVE undertakings.
const choirRecoveryHeader = `LANGUAGE "SIC 1.0".
GRAMMAR CANONICAL.
SCROLL ChoirQualification.
MODE CHANT.
PROFILE CIVIL.

`

const choirRecoveryWorks = `
WORK Number MUST YIELD INTEGER:
    BESTOW 35
CEASE WORK.

WORK Flag MUST YIELD BOOLEAN:
    BESTOW TRUE
CEASE WORK.

WORK Empty MUST YIELD TEXT:
    BESTOW ""
CEASE WORK.

WORK Twice WITH SIGIL input AS INTEGER MUST YIELD INTEGER:
    BESTOW input * 2
CEASE WORK.

WORK Expanded MUST YIELD INTEGER:
    BESTOW 9223372036854775808
CEASE WORK.

WORK Observe WITH SIGIL input AS INTEGER:
    SAY: input
CEASE WORK.

WORK Notice:
    SAY: "notice"
CEASE WORK.

WORK Fail MUST YIELD INTEGER:
    SAY: "failure reached"
    RAISE OMEN "first_failure"
CEASE WORK.

WORK SecondFailure MUST YIELD INTEGER:
    RAISE OMEN "second_failure"
CEASE WORK.

WORK Guard SEALED BY "credential" MUST YIELD INTEGER:
    BESTOW 120
CEASE WORK.

WORK Protected MUST YIELD INTEGER:
    INVISIBLE SIGIL secret BE 120
    BESTOW secret
CEASE WORK.

WORK Owned MUST YIELD INTEGER:
    CHAMBER Scope:
        CLAIM CORE same_core
        RELEASE CORE same_core
        BESTOW 35
    CEASE CHAMBER
CEASE WORK.

WORK InvalidOwnership MUST YIELD INTEGER:
    CHAMBER Scope:
        CLAIM CORE same_core
        BESTOW 35
    CEASE CHAMBER
CEASE WORK.

WORK Temporary MUST YIELD INTEGER:
    SIGIL value BE 120
    EPHEMERAL:
        EPHEMERAL SIGIL value BE 5
    CEASE EPHEMERAL
    BESTOW value
CEASE WORK.

WORK Nested MUST YIELD INTEGER:
    CHOIR:
        SUMMON WORK Number TO YIELD SIGIL first
        SUMMON WORK Number TO YIELD SIGIL second
    CEASE CHOIR
    BESTOW first + second
CEASE WORK.

WORK Exhaust:
    REPEAT WHILE TRUE:
        SIGIL local BE 1
    CEASE REPEAT
CEASE WORK.

WORK Recurse:
    CHOIR:
        SUMMON WORK Recurse
    CEASE CHOIR
CEASE WORK.
`

func choirRecoveryFixture(body string) string {
	return choirRecoveryHeader +
		choirRecoveryWorks +
		"\nWORK MAIN:\n" +
		body +
		"\nCEASE WORK.\n"
}

func assertChoirRecoveryOutput(
	t *testing.T,
	body, expected string,
) {
	t.Helper()

	var output bytes.Buffer

	err := ExecuteCanonical(
		choirRecoveryFixture(body),
		"choir_qualification.sic",
		&output,
	)

	if err != nil {
		t.Fatal(err)
	}

	if output.String() != expected {
		t.Fatalf(
			"output: got %q, want %q",
			output.String(), expected,
		)
	}
}

func choirRecoveryDefinitions(
	t *testing.T,
	body string,
) map[string]*canonical.Undertaking {
	t.Helper()

	manuscript, err := canonical.Check(
		choirRecoveryFixture(body),
		"choir_internal.sic",
	)

	if err != nil {
		t.Fatal(err)
	}

	works := make(map[string]*canonical.Undertaking)

	for index := range manuscript.Works {
		work := &manuscript.Works[index]
		works[work.Name] = work
	}

	return works
}

func choirRecoveryExecuteFrame(
	executor *canonicalExecutor,
	body []canonical.Instruction,
	frame *canonicalFrame,
) (failure *CanonicalRuntimeError) {
	defer func() {
		if recovered := recover(); recovered != nil {
			aborted, ok := recovered.(canonicalAbort)

			if !ok {
				panic(recovered)
			}

			failure = aborted.err
		}
	}()

	executor.passage(body, frame)
	return nil
}

func TestCanonicalChoirHarmony(t *testing.T) {
	source, err := os.ReadFile(
		"../conformance/canonical/valid/Harmony.sic",
	)

	if err != nil {
		t.Fatal(err)
	}

	var output bytes.Buffer

	err = ExecuteCanonical(
		string(source),
		"Harmony.sic",
		&output,
	)

	if err != nil {
		t.Fatal(err)
	}

	expected := "120\n85\n42\n35\nSTABLE\n"

	if output.String() != expected {
		t.Fatalf(
			"Harmony output: %q",
			output.String(),
		)
	}

	t.Log("HARMONY ACTUAL OUTPUT:")
	t.Log("\n" + output.String())
	t.Log("SIC_HARMONY_EXECUTION_PASS")
}

func TestCanonicalChoirSuccess(t *testing.T) {
	cases := []struct {
		name     string
		body     string
		expected string
	}{
		{
			"typed collective captures",
			`CHOIR:
    SUMMON WORK Number TO YIELD SIGIL first
    SUMMON WORK Flag TO YIELD SIGIL ready
    SUMMON WORK Empty TO YIELD SIGIL empty
CEASE CHOIR
SAY: first
DISCERN ready:
    SAY: "ready"
CEASE DISCERN
SAY: empty`,
			"35\nready\n\n",
		},
		{
			"initial environment",
			`SIGIL value BE 17
CHOIR:
    SUMMON WORK Twice WITH SIGIL value TO YIELD SIGIL first
    SUMMON WORK Twice WITH SIGIL value TO YIELD SIGIL second
CEASE CHOIR
SAY: first + second
SAY: value`,
			"68\n17\n",
		},
		{
			"expanded integer transfer",
			`CHOIR:
    SUMMON WORK Expanded TO YIELD SIGIL large
    SUMMON WORK Number TO YIELD SIGIL small
CEASE CHOIR
WEAVE:
    SUMMON WORK Twice WITH SIGIL large TO YIELD SIGIL result
CEASE WEAVE
SAY: result`,
			"18446744073709551616\n",
		},
		{
			"independent ownership",
			`CHAMBER Scope:
    CLAIM CORE same_core
    CHOIR:
        SUMMON WORK Owned TO YIELD SIGIL first
        SUMMON WORK Owned TO YIELD SIGIL second
    CEASE CHOIR
    RELEASE CORE same_core
    SAY: first + second
CEASE CHAMBER`,
			"70\n",
		},
		{
			"protected explicit seal",
			`INVISIBLE SIGIL credential BE "credential"
CHOIR:
    SUMMON WORK Guard
        WITH SEAL SIGIL credential
        TO YIELD SIGIL first
    SUMMON WORK Guard
        WITH SEAL "credential"
        TO YIELD SIGIL second
CEASE CHOIR
SAY: first + second
SAY: credential`,
			"240\n[REDACTED]\n",
		},
		{
			"lifetime restoration",
			`CHOIR:
    SUMMON WORK Temporary TO YIELD SIGIL first
    SUMMON WORK Temporary TO YIELD SIGIL second
CEASE CHOIR
SAY: first + second`,
			"240\n",
		},
		{
			"nested coordination",
			`CHOIR:
    SUMMON WORK Nested TO YIELD SIGIL first
    SUMMON WORK Nested TO YIELD SIGIL second
CEASE CHOIR
SAY: first + second`,
			"140\n",
		},
		{
			"enclosing lifetime",
			`SIGIL value BE 120
EPHEMERAL:
    EPHEMERAL SIGIL value BE 5
    CHOIR:
        SUMMON WORK Twice WITH SIGIL value TO YIELD SIGIL first
        SUMMON WORK Twice WITH SIGIL value TO YIELD SIGIL second
    CEASE CHOIR
    SAY: first + second
CEASE EPHEMERAL
SAY: value`,
			"20\n120\n",
		},
		{
			"ordinary continuation",
			`CHOIR:
    SUMMON WORK Number TO YIELD SIGIL result
    SUMMON WORK Number
CEASE CHOIR
result BECOMES result + 5
SAY: result`,
			"40\n",
		},
		{
			"case insensitive vocabulary",
			`choir:
    summon work Number to yield sigil result
cease choir
SAY: result`,
			"35\n",
		},
		{
			"maximum undertaking count",
			"CHOIR:\n" +
				strings.Repeat(
					"SUMMON WORK Number\n",
					canonical.MaxChoirUndertakings,
				) +
				"CEASE CHOIR\nSAY: \"complete\"",
			"complete\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertChoirRecoveryOutput(
				t, tc.body, tc.expected,
			)
		})
	}
}

func TestCanonicalChoirStaticRejections(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{
			"empty group",
			`CHOIR:
CEASE CHOIR`,
		},
		{
			"incorrect closure",
			`CHOIR:
    SUMMON WORK Number
CEASE WEAVE`,
		},
		{
			"legacy closure",
			`CHOIR:
    SUMMON WORK Number
ENDCHOIR`,
		},
		{
			"direct declaration",
			`CHOIR:
    SIGIL value BE 35
CEASE CHOIR`,
		},
		{
			"direct communication",
			`CHOIR:
    SAY: 35
CEASE CHOIR`,
		},
		{
			"direct return",
			`CHOIR:
    BESTOW 35
CEASE CHOIR`,
		},
		{
			"direct nested group",
			`CHOIR:
    CHOIR:
        SUMMON WORK Number
    CEASE CHOIR
CEASE CHOIR`,
		},
		{
			"backward sibling dependency",
			`CHOIR:
    SUMMON WORK Number TO YIELD SIGIL first
    SUMMON WORK Twice WITH SIGIL first TO YIELD SIGIL second
CEASE CHOIR`,
		},
		{
			"forward sibling dependency",
			`CHOIR:
    SUMMON WORK Twice WITH SIGIL later TO YIELD SIGIL first
    SUMMON WORK Number TO YIELD SIGIL later
CEASE CHOIR`,
		},
		{
			"duplicate destinations",
			`CHOIR:
    SUMMON WORK Number TO YIELD SIGIL result
    SUMMON WORK Number TO YIELD SIGIL result
CEASE CHOIR`,
		},
		{
			"existing destination",
			`SIGIL result BE 1
CHOIR:
    SUMMON WORK Number TO YIELD SIGIL result
CEASE CHOIR`,
		},
		{
			"wrong argument type",
			`CHOIR:
    SUMMON WORK Twice WITH "not integer"
CEASE CHOIR`,
		},
		{
			"missing return contract",
			`CHOIR:
    SUMMON WORK Notice TO YIELD SIGIL result
CEASE CHOIR`,
		},
		{
			"unknown undertaking",
			`CHOIR:
    SUMMON WORK Undefined
CEASE CHOIR`,
		},
		{
			"chamber escape",
			`CHAMBER Scope:
    CHOIR:
        SUMMON WORK Number TO YIELD SIGIL result
    CEASE CHOIR
CEASE CHAMBER
SAY: result`,
		},
		{
			"seal on unsealed target",
			`CHOIR:
    SUMMON WORK Number WITH SEAL "credential"
CEASE CHOIR`,
		},
		{
			"undertaking limit",
			"CHOIR:\n" +
				strings.Repeat(
					"SUMMON WORK Number\n",
					canonical.MaxChoirUndertakings+1,
				) +
				"CEASE CHOIR",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var output bytes.Buffer

			err := ExecuteCanonical(
				choirRecoveryFixture(
					"SAY: 999\n"+tc.body,
				),
				"invalid_choir.sic",
				&output,
			)

			var diagnostic *canonical.Diagnostic

			if !errors.As(err, &diagnostic) ||
				output.Len() != 0 {
				t.Fatalf(
					"invalid CHOIR executed: %v %q",
					err, output.String(),
				)
			}
		})
	}
}

func TestCanonicalChoirPublicationBoundary(t *testing.T) {
	cases := []struct {
		name       string
		invocation string
		code       string
	}{
		{
			"named consequence",
			"SUMMON WORK Fail TO YIELD SIGIL failed",
			"C1-R008",
		},
		{
			"authority denial",
			"SUMMON WORK Guard TO YIELD SIGIL failed",
			"C1-R013",
		},
		{
			"protected result",
			"SUMMON WORK Protected TO YIELD SIGIL failed",
			"C1-R012",
		},
		{
			"ownership failure",
			"SUMMON WORK InvalidOwnership TO YIELD SIGIL failed",
			"C1-R017",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			works := choirRecoveryDefinitions(t, `
SIGIL predecessor BE 120
CHOIR:
    SUMMON WORK Number TO YIELD SIGIL first
    `+tc.invocation+`
    SUMMON WORK Owned TO YIELD SIGIL last
    SUMMON WORK Notice
CEASE CHOIR
SAY: "unreachable"
`)

			var output bytes.Buffer

			executor := &canonicalExecutor{
				name:   "choir_publication.sic",
				works:  works,
				output: &output,
			}

			frame := newCanonicalFrame(nil)
			frame.beginLifetime()
			defer frame.restoreLifetime()

			failure := choirRecoveryExecuteFrame(
				executor,
				works["MAIN"].Body,
				frame,
			)

			if failure == nil ||
				failure.Code != tc.code {
				t.Fatalf(
					"incorrect failure: %v", failure,
				)
			}

			for _, name := range []string{
				"first", "failed", "last",
			} {
				if _, _, ok := frame.resolve(name); ok {
					t.Errorf(
						"partial capture published: %s",
						name,
					)
				}
			}

			_, original, ok := frame.resolve(
				"predecessor",
			)

			if !ok || original.canonical == nil {
				t.Fatal("predecessor lost")
			}

			rendered, err := original.canonical.render()

			if err != nil || rendered != "120" {
				t.Fatalf(
					"predecessor corrupted: %q %v",
					rendered, err,
				)
			}

			if !strings.Contains(
				output.String(), "notice\n",
			) || strings.Contains(
				output.String(), "unreachable",
			) {
				t.Fatalf(
					"incorrect collective effects: %q",
					output.String(),
				)
			}
		})
	}
}

func TestCanonicalChoirSourceOrderedFailure(t *testing.T) {
	source := choirRecoveryFixture(`
CHOIR:
    SUMMON WORK Fail
    SUMMON WORK SecondFailure
    SUMMON WORK Notice
CEASE CHOIR
`)

	for trial := 0; trial < 64; trial++ {
		var output bytes.Buffer

		err := ExecuteCanonical(
			source, "choir_order.sic", &output,
		)

		var omen *CanonicalOmen

		if !errors.As(err, &omen) ||
			omen.Name != "first_failure" {
			t.Fatalf(
				"incorrect selected consequence: %v",
				err,
			)
		}

		lines := strings.Split(
			strings.TrimSpace(output.String()),
			"\n",
		)

		sort.Strings(lines)

		if strings.Join(lines, "\n") !=
			"failure reached\nnotice" {
			t.Fatalf(
				"incomplete ordinary effects: %q",
				output.String(),
			)
		}
	}
}

func TestCanonicalChoirRecovery(t *testing.T) {
	assertChoirRecoveryOutput(t, `
OMEN "first_failure":
    CHOIR:
        SUMMON WORK Number TO YIELD SIGIL result
        SUMMON WORK Fail
    CEASE CHOIR
FALLS TO RUIN:
    SIGIL result BE 120
    SAY: result
CEASE OMEN
SAY: "recovered"
`, "failure reached\n120\nrecovered\n")
}

func TestCanonicalChoirResourceBoundaries(t *testing.T) {
	for _, work := range []string{
		"Exhaust", "Recurse",
	} {
		t.Run(work, func(t *testing.T) {
			var output bytes.Buffer

			source := choirRecoveryFixture(`
CHOIR:
    SUMMON WORK Number TO YIELD SIGIL result
    SUMMON WORK ` + work + `
CEASE CHOIR
SAY: "unreachable"
`)

			err := ExecuteCanonical(
				source,
				"choir_resource.sic",
				&output,
			)

			var failure *CanonicalRuntimeError

			if !errors.As(err, &failure) ||
				failure.Code != "C1-R001" ||
				output.Len() != 0 {
				t.Fatalf(
					"resource boundary bypassed: %v %q",
					err, output.String(),
				)
			}
		})
	}
}

func TestCanonicalChoirAggregateAccounting(t *testing.T) {
	works := choirRecoveryDefinitions(t, `
CHOIR:
    SUMMON WORK Exhaust
    SUMMON WORK Exhaust
    SUMMON WORK Exhaust
CEASE CHOIR
`)

	for trial := 0; trial < 16; trial++ {
		executor := &canonicalExecutor{
			name:          "choir_budget.sic",
			output:        io.Discard,
			works:         works,
			boundedSteps:  true,
			stepAllowance: 1000,
		}

		failure := choirRecoveryExecuteFrame(
			executor,
			works["MAIN"].Body,
			newCanonicalFrame(nil),
		)

		if failure == nil ||
			failure.Code != "C1-R001" {
			t.Fatalf(
				"expected resource failure: %v",
				failure,
			)
		}

		if executor.steps != 1000 {
			t.Fatalf(
				"incorrect aggregate accounting: %d",
				executor.steps,
			)
		}
	}
}

func TestCanonicalChoirResourcePrecedence(t *testing.T) {
	works := choirRecoveryDefinitions(t, `
OMEN "first_failure":
    CHOIR:
        SUMMON WORK Fail
        SUMMON WORK Exhaust
    CEASE CHOIR
FALLS TO RUIN:
    SAY: "incorrect recovery"
CEASE OMEN
SAY: "unreachable"
`)

	for trial := 0; trial < 16; trial++ {
		var output bytes.Buffer

		executor := &canonicalExecutor{
			name:          "choir_precedence.sic",
			works:         works,
			output:        &output,
			boundedSteps:  true,
			stepAllowance: 1000,
		}

		failure := choirRecoveryExecuteFrame(
			executor,
			works["MAIN"].Body,
			newCanonicalFrame(nil),
		)

		if failure == nil ||
			failure.Code != "C1-R001" {
			t.Fatalf(
				"resource exhaustion concealed: %v",
				failure,
			)
		}

		if output.String() != "failure reached\n" {
			t.Fatalf(
				"invalid consequence recovery: %q",
				output.String(),
			)
		}

		if executor.steps > 1000 {
			t.Fatal("aggregate allowance exceeded")
		}
	}
}

func TestCanonicalChoirZeroBudget(t *testing.T) {
	works := choirRecoveryDefinitions(t, `
CHOIR:
    SUMMON WORK Number TO YIELD SIGIL first
    SUMMON WORK Number TO YIELD SIGIL second
CEASE CHOIR
`)

	for allowance := 0; allowance < 6; allowance++ {
		executor := &canonicalExecutor{
			name:          "choir_zero_budget.sic",
			output:        io.Discard,
			works:         works,
			boundedSteps:  true,
			stepAllowance: allowance,
		}

		frame := newCanonicalFrame(nil)

		failure := choirRecoveryExecuteFrame(
			executor,
			works["MAIN"].Body,
			frame,
		)

		if failure == nil ||
			failure.Code != "C1-R001" {
			t.Fatalf(
				"budget %d not enforced: %v",
				allowance, failure,
			)
		}

		if executor.steps > allowance {
			t.Fatalf(
				"budget %d exceeded: %d",
				allowance, executor.steps,
			)
		}

		for _, name := range []string{
			"first", "second",
		} {
			if _, _, ok := frame.resolve(name); ok {
				t.Fatal("capture survived exhaustion")
			}
		}
	}
}

func TestCanonicalChoirUnusedAllowance(t *testing.T) {
	works := choirRecoveryDefinitions(t, `
CHOIR:
    SUMMON WORK Number TO YIELD SIGIL first
    SUMMON WORK Number TO YIELD SIGIL second
CEASE CHOIR
WEAVE:
    SUMMON WORK Twice WITH SIGIL first TO YIELD SIGIL third
CEASE WEAVE
SAY: third
`)

	var output bytes.Buffer

	executor := &canonicalExecutor{
		name:          "choir_unused_budget.sic",
		output:        &output,
		works:         works,
		boundedSteps:  true,
		stepAllowance: 1000,
	}

	failure := choirRecoveryExecuteFrame(
		executor,
		works["MAIN"].Body,
		newCanonicalFrame(nil),
	)

	if failure != nil {
		t.Fatal(failure)
	}

	if output.String() != "70\n" {
		t.Fatalf("continuation failed: %q",
			output.String())
	}

	if executor.steps <= 0 ||
		executor.steps >= 1000 {
		t.Fatalf(
			"incorrect consumed allowance: %d",
			executor.steps,
		)
	}
}

func TestCanonicalChoirConcurrentWrites(t *testing.T) {
	var body strings.Builder

	body.WriteString("CHOIR:\n")

	const count = 64

	for index := 0; index < count; index++ {
		fmt.Fprintf(
			&body,
			"SUMMON WORK Observe WITH %d\n",
			index,
		)
	}

	body.WriteString("CEASE CHOIR\n")

	source := choirRecoveryFixture(body.String())

	for trial := 0; trial < 16; trial++ {
		var output bytes.Buffer

		err := ExecuteCanonical(
			source, "choir_output.sic", &output,
		)

		if err != nil {
			t.Fatal(err)
		}

		lines := strings.Fields(output.String())

		if len(lines) != count {
			t.Fatalf(
				"incomplete output: %d",
				len(lines),
			)
		}

		counts := make(map[string]int)

		for _, line := range lines {
			counts[line]++
		}

		for index := 0; index < count; index++ {
			if counts[fmt.Sprint(index)] != 1 {
				t.Fatalf(
					"corrupted output: %q",
					output.String(),
				)
			}
		}
	}

	t.Log("Independent output undertakings: 1024")
}

type choirRecoveryPanicWriter struct {
	marker any
}

func (w choirRecoveryPanicWriter) Write(
	data []byte,
) (int, error) {
	panic(w.marker)
}

func TestCanonicalChoirUnexpectedPanic(t *testing.T) {
	marker := &struct{ message string }{
		"unexpected writer defect",
	}

	source := choirRecoveryFixture(`
OMEN "first_failure":
    CHOIR:
        SUMMON WORK Fail
        SUMMON WORK Notice
    CEASE CHOIR
FALLS TO RUIN:
    SIGIL recovered BE TRUE
CEASE OMEN
`)

	defer func() {
		recovered := recover()

		if recovered != marker {
			t.Errorf(
				"implementation panic lost: %v",
				recovered,
			)
		}
	}()

	_ = ExecuteCanonical(
		source,
		"choir_panic.sic",
		choirRecoveryPanicWriter{
			marker: marker,
		},
	)
}

func TestCanonicalChoirSharedScheduler(t *testing.T) {
	const count = 64

	outcomes := make([]int, count)

	var active atomic.Int32
	var maximum atomic.Int32

	runIndexedUndertakings(
		count,
		4,
		func(index int) {
			now := active.Add(1)
			defer active.Add(-1)

			for {
				old := maximum.Load()

				if now <= old ||
					maximum.CompareAndSwap(old, now) {
					break
				}
			}

			// Test-only delay demonstrates callback
			// overlap without asserting CPU speedup.
			time.Sleep(time.Millisecond)

			outcomes[index] = index + 1
		},
	)

	if maximum.Load() < 2 ||
		maximum.Load() > 4 {
		t.Fatalf(
			"incorrect worker concurrency: %d",
			maximum.Load(),
		)
	}

	for index, result := range outcomes {
		if result != index+1 {
			t.Fatalf(
				"indexed undertaking lost: %d",
				index,
			)
		}
	}

	t.Logf(
		"Observed concurrent workers: %d",
		maximum.Load(),
	)
}

func BenchmarkCanonicalHarmonyExecution(b *testing.B) {
	data, err := os.ReadFile(
		"../conformance/canonical/valid/Harmony.sic",
	)

	if err != nil {
		b.Fatal(err)
	}

	source := string(data)

	b.SetBytes(int64(len(source)))
	b.ReportAllocs()
	b.ResetTimer()

	for index := 0; index < b.N; index++ {
		err := ExecuteCanonical(
			source,
			"Harmony.sic",
			io.Discard,
		)

		if err != nil {
			b.Fatal(err)
		}
	}
}
