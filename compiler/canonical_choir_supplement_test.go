package compiler

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestCanonicalChoirSupplementSnapshotIdentity(
	t *testing.T,
) {
	root := newCanonicalFrame(nil)

	executor := &canonicalExecutor{
		name:   "snapshot_identity.sic",
		output: io.Discard,
	}

	number, err := parseInteger(
		"922337203685477580812345678901234567890",
	)

	if err != nil {
		t.Fatal(err)
	}

	executor.establish(
		root,
		"expanded",
		valueFromInteger(number),
		canonical.Span{},
		false,
	)

	executor.establish(
		root,
		"credential",
		valueFromText("private"),
		canonical.Span{},
		true,
	)

	child := newCanonicalFrame(root)

	executor.establish(
		child,
		"local",
		valueFromInt64(35),
		canonical.Span{},
		false,
	)

	snapshot := canonicalChamberSnapshot(child)

	for _, name := range []string{
		"expanded",
		"credential",
		"local",
	} {
		_, original, exists := child.resolve(name)

		copied, copiedExists := captureSigilEntry(
			snapshot, name,
		)

		if !exists || !copiedExists ||
			original.canonical == nil ||
			copied.canonical == nil {
			t.Fatalf("missing retained entry: %s", name)
		}

		if original.canonical != copied.canonical {
			t.Fatalf(
				"snapshot reconstructed retained value: %s",
				name,
			)
		}
	}

	if !isInvisibleSigil(snapshot, "credential") {
		t.Fatal("snapshot lost visibility metadata")
	}

	snapshotFrame := &canonicalFrame{
		sigils: snapshot,
	}

	executor.establish(
		snapshotFrame,
		"snapshotOnly",
		valueFromInt64(7),
		canonical.Span{},
		false,
	)

	if _, _, exists := child.resolve(
		"snapshotOnly",
	); exists {
		t.Fatal("snapshot mutation escaped")
	}

	deleteSigilEntry(snapshot, "expanded")
	unmarkInvisibleSigil(snapshot, "credential")

	if _, _, exists := root.resolve(
		"expanded",
	); !exists {
		t.Fatal("snapshot deletion escaped")
	}

	if !isInvisibleSigil(root.sigils, "credential") {
		t.Fatal("snapshot visibility mutation escaped")
	}
}

func TestCanonicalChoirSupplementNestedAccounting(
	t *testing.T,
) {
	works := choirRecoveryDefinitions(t, `
CHOIR:
    SUMMON WORK Nested TO YIELD SIGIL first
    SUMMON WORK Nested TO YIELD SIGIL second
CEASE CHOIR
SAY: first + second
`)

	var successful int
	var rejected int

	for allowance := 0; allowance <= 256; allowance++ {
		var output bytes.Buffer

		executor := &canonicalExecutor{
			name:          "nested_accounting.sic",
			works:         works,
			output:        &output,
			boundedSteps:  true,
			stepAllowance: allowance,
		}

		frame := newCanonicalFrame(nil)

		failure := choirRecoveryExecuteFrame(
			executor,
			works["MAIN"].Body,
			frame,
		)

		if executor.steps > allowance {
			t.Fatalf(
				"budget %d exceeded: %d",
				allowance, executor.steps,
			)
		}

		if executor.calls != 0 {
			t.Fatalf(
				"parent invocation depth leaked: %d",
				executor.calls,
			)
		}

		if failure != nil {
			rejected++

			if failure.Code != "C1-R001" {
				t.Fatalf(
					"incorrect budget failure: %v",
					failure,
				)
			}

			if output.Len() != 0 {
				t.Fatalf(
					"unexpected output on exhaustion: %q",
					output.String(),
				)
			}

			_, _, first := frame.resolve("first")
			_, _, second := frame.resolve("second")

			// A later SAY may exhaust the remaining
			// budget after successful group publication.
			// But the group may never publish partially.
			if first != second {
				t.Fatal("partial nested publication")
			}

			continue
		}

		successful++

		if output.String() != "140\n" {
			t.Fatalf(
				"incorrect nested result: %q",
				output.String(),
			)
		}
	}

	if successful == 0 || rejected == 0 {
		t.Fatal("budget sweep missed a boundary")
	}

	t.Logf(
		"Nested budget sweep: %d successful, %d rejected",
		successful,
		rejected,
	)
}

func TestCanonicalChoirSupplementIndependentExecutions(
	t *testing.T,
) {
	data, err := os.ReadFile(
		"../conformance/canonical/valid/Harmony.sic",
	)

	if err != nil {
		t.Fatal(err)
	}

	harmony := string(data)

	failureSource := choirRecoveryFixture(`
CHOIR:
    SUMMON WORK Number TO YIELD SIGIL first
    SUMMON WORK Fail
CEASE CHOIR
SAY: "unreachable"
`)

	const count = 256

	results := make([]error, count)

	var wg sync.WaitGroup
	wg.Add(count)

	for index := 0; index < count; index++ {
		go func(index int) {
			defer wg.Done()

			var output bytes.Buffer

			if index%2 == 0 {
				err := ExecuteCanonical(
					harmony,
					"independent_harmony.sic",
					&output,
				)

				if err != nil {
					results[index] = err
					return
				}

				if output.String() !=
					"120\n85\n42\n35\nSTABLE\n" {
					results[index] = fmt.Errorf(
						"Harmony result corrupted: %q",
						output.String(),
					)
				}

				return
			}

			err := ExecuteCanonical(
				failureSource,
				"independent_failure.sic",
				&output,
			)

			var omen *CanonicalOmen

			if !errors.As(err, &omen) ||
				omen.Name != "first_failure" ||
				output.String() != "failure reached\n" {
				results[index] = fmt.Errorf(
					"failure isolation violated: %v %q",
					err, output.String(),
				)
			}
		}(index)
	}

	wg.Wait()

	for index, err := range results {
		if err != nil {
			t.Errorf("execution %d: %v", index, err)
		}
	}

	t.Logf(
		"Independent canonical executions: %d",
		count,
	)
}

type choirSupplementFailingWriter struct {
	err error
}

func (w choirSupplementFailingWriter) Write(
	data []byte,
) (int, error) {
	return 0, w.err
}

func TestCanonicalChoirSupplementWriterFailure(
	t *testing.T,
) {
	// A writer error carrying a named OMEN must remain
	// an output failure, not become recoverable SIC
	// consequence authority.
	marker := &CanonicalOmen{
		Name: "writer_failure",
	}

	works := choirRecoveryDefinitions(t, `
OMEN "writer_failure":
    CHOIR:
        SUMMON WORK Number TO YIELD SIGIL first
        SUMMON WORK Notice
    CEASE CHOIR
FALLS TO RUIN:
    SIGIL recovered BE TRUE
CEASE OMEN
SAY: "unreachable"
`)

	executor := &canonicalExecutor{
		name:  "writer_failure.sic",
		works: works,
		output: choirSupplementFailingWriter{
			err: marker,
		},
	}

	frame := newCanonicalFrame(nil)

	failure := choirRecoveryExecuteFrame(
		executor,
		works["MAIN"].Body,
		frame,
	)

	if failure == nil || failure.Code != "C1-R007" {
		t.Fatalf(
			"writer error misclassified: %v",
			failure,
		)
	}

	if !errors.Is(failure, marker) {
		t.Fatal("underlying writer cause was lost")
	}

	// Direct inspection of publication without
	// an enclosing protected lexical passage.
	works = choirRecoveryDefinitions(t, `
CHOIR:
    SUMMON WORK Number TO YIELD SIGIL first
    SUMMON WORK Notice
    SUMMON WORK Number TO YIELD SIGIL last
CEASE CHOIR
`)

	executor.works = works

	frame = newCanonicalFrame(nil)

	failure = choirRecoveryExecuteFrame(
		executor,
		works["MAIN"].Body,
		frame,
	)

	if failure == nil || failure.Code != "C1-R007" {
		t.Fatalf("incorrect writer failure: %v", failure)
	}

	for _, name := range []string{"first", "last"} {
		if _, _, exists := frame.resolve(name); exists {
			t.Fatalf("capture escaped failure: %s", name)
		}
	}
}

func TestCanonicalChoirSupplementDepthAccounting(
	t *testing.T,
) {
	works := choirRecoveryDefinitions(t, `
CHOIR:
    SUMMON WORK Number TO YIELD SIGIL first
    SUMMON WORK Number TO YIELD SIGIL second
CEASE CHOIR
`)

	for _, depth := range []int{
		canonicalMaxCalls - 1,
		canonicalMaxCalls,
	} {
		executor := &canonicalExecutor{
			name:   "depth_accounting.sic",
			output: io.Discard,
			works:  works,
			calls:  depth,
		}

		frame := newCanonicalFrame(nil)

		failure := choirRecoveryExecuteFrame(
			executor,
			works["MAIN"].Body,
			frame,
		)

		if executor.calls != depth {
			t.Fatal("parent depth counter changed")
		}

		if depth == canonicalMaxCalls {
			if failure == nil ||
				failure.Code != "C1-R001" {
				t.Fatalf(
					"depth boundary bypassed: %v",
					failure,
				)
			}

			for _, name := range []string{
				"first", "second",
			} {
				if _, _, exists := frame.resolve(name); exists {
					t.Fatal("rejected depth published a capture")
				}
			}
		} else if failure != nil {
			t.Fatal(failure)
		}
	}

	// Also inspect rejection in an individual executor.
	executor := &canonicalExecutor{
		name:   "individual_depth.sic",
		output: io.Discard,
		works:  works,
		calls:  canonicalMaxCalls,
	}

	frame := newCanonicalFrame(nil)

	group := works["MAIN"].Body[0]

	failure := choirRecoveryExecuteFrame(
		executor,
		group.Body[:1],
		frame,
	)

	if failure == nil || failure.Code != "C1-R001" {
		t.Fatalf("direct depth rejection failed: %v", failure)
	}

	if executor.calls != canonicalMaxCalls {
		t.Fatal("rejected invocation leaked depth")
	}
}

func TestCanonicalChoirSupplementProtectedInput(
	t *testing.T,
) {
	works := choirRecoveryDefinitions(t, `
INVISIBLE SIGIL protected BE 9223372036854775808
CHOIR:
    SUMMON WORK Twice
        WITH SIGIL protected
        TO YIELD SIGIL first

    SUMMON WORK Twice
        WITH SIGIL protected
        TO YIELD SIGIL second
CEASE CHOIR
`)

	executor := &canonicalExecutor{
		name:   "protected_input.sic",
		works:  works,
		output: io.Discard,
	}

	frame := newCanonicalFrame(nil)

	body := works["MAIN"].Body

	failure := choirRecoveryExecuteFrame(
		executor,
		body[:1],
		frame,
	)

	if failure != nil {
		t.Fatal(failure)
	}

	_, original, exists := frame.resolve("protected")

	if !exists || original.canonical == nil {
		t.Fatal("protected predecessor missing")
	}

	failure = choirRecoveryExecuteFrame(
		executor,
		body[1:],
		frame,
	)

	if failure == nil || failure.Code != "C1-R012" {
		t.Fatalf(
			"protected return misclassified: %v",
			failure,
		)
	}

	_, retained, exists := frame.resolve("protected")

	if !exists ||
		retained.canonical != original.canonical ||
		!isInvisibleSigil(frame.sigils, "protected") {
		t.Fatal("protected predecessor corrupted")
	}

	for _, name := range []string{"first", "second"} {
		if _, _, exists := frame.resolve(name); exists {
			t.Fatal("protected capture published")
		}
	}
}
