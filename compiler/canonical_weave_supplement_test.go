package compiler

import (
	"bytes"
	"errors"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

// Inspect the actual enclosing runtime frame after
// propagation, rather than inferring publication
// solely from rendered manuscript output.
func TestCanonicalWeavePublicationBoundary(t *testing.T) {
	cases := []struct {
		name           string
		invocation     string
		code           string
		expectedOutput string
	}{
		{
			"named consequence",
			"SUMMON WORK Fail TO YIELD SIGIL failed",
			"C1-R008",
			"failure reached\n",
		},
		{
			"authority denial",
			"SUMMON WORK Guard TO YIELD SIGIL failed",
			"C1-R013",
			"",
		},
		{
			"protected return",
			"SUMMON WORK Protected TO YIELD SIGIL failed",
			"C1-R012",
			"",
		},
		{
			"ownership violation",
			"SUMMON WORK InvalidOwnership TO YIELD SIGIL failed",
			"C1-R017",
			"",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := weaveFixture(`
WEAVE:
    SUMMON WORK Number TO YIELD SIGIL completed
    ` + tc.invocation + `
    SUMMON WORK Number TO YIELD SIGIL unreached
    SUMMON WORK Notice
CEASE WEAVE
`)

			manuscript, err := canonical.Check(
				source, "weave_publication.sic",
			)

			if err != nil {
				t.Fatal(err)
			}

			works := make(
				map[string]*canonical.Undertaking,
			)

			for i := range manuscript.Works {
				work := &manuscript.Works[i]
				works[work.Name] = work
			}

			var output bytes.Buffer

			executor := &canonicalExecutor{
				name:   "weave_publication.sic",
				output: &output,
				works:  works,
			}

			frame := newCanonicalFrame(nil)
			frame.beginLifetime()
			defer frame.restoreLifetime()

			var runtimeFailure *CanonicalRuntimeError

			func() {
				defer func() {
					recovered := recover()

					if recovered == nil {
						return
					}

					abort, ok := recovered.(canonicalAbort)

					if !ok {
						panic(recovered)
					}

					runtimeFailure = abort.err
				}()

				executor.passage(
					works["MAIN"].Body,
					frame,
				)
			}()

			if runtimeFailure == nil ||
				runtimeFailure.Code != tc.code {
				t.Fatalf(
					"incorrect runtime failure: %v",
					runtimeFailure,
				)
			}

			_, completed, ok := frame.resolve("completed")

			if !ok || completed.canonical == nil {
				t.Fatal("completed typed capture missing")
			}

			rendered, err := completed.canonical.render()

			if err != nil || rendered != "35" {
				t.Fatalf(
					"completed capture corrupted: %q %v",
					rendered, err,
				)
			}

			if _, ok := completed.canonical.asInteger(); !ok {
				t.Fatal("completed capture lost INTEGER domain")
			}

			for _, name := range []string{
				"failed",
				"unreached",
			} {
				if _, _, exists := frame.resolve(name); exists {
					t.Errorf(
						"invalid destination published: %s",
						name,
					)
				}
			}

			if output.String() != tc.expectedOutput {
				t.Fatalf(
					"unexpected ordinary effects: %q",
					output.String(),
				)
			}
		})
	}
}

func TestCanonicalWeaveResourceBoundary(t *testing.T) {
	source := canonicalTestHeader + weaveWorks + `
WORK Exhaust:
    REPEAT WHILE TRUE:
        SIGIL local BE 1
    CEASE REPEAT
CEASE WORK.

WORK MAIN:
    WEAVE:
        SUMMON WORK Observe WITH 35
        SUMMON WORK Exhaust
        SUMMON WORK Notice
    CEASE WEAVE
    SAY: "unreachable"
CEASE WORK.
`

	var output bytes.Buffer

	err := ExecuteCanonical(
		source,
		"weave_resource.sic",
		&output,
	)

	var failure *CanonicalRuntimeError

	if !errors.As(err, &failure) ||
		failure.Code != "C1-R001" {
		t.Fatalf(
			"incorrect resource consequence: %v",
			err,
		)
	}

	if output.String() != "35\n" {
		t.Fatalf(
			"execution continued after exhaustion: %q",
			output.String(),
		)
	}
}

func TestCanonicalWeaveAuthorityRecovery(t *testing.T) {
	canonicalExecuteFixture(
		t,
		weaveFixture(`
OMEN "sealed_work":
    WEAVE:
        SUMMON WORK Observe WITH 35
        SUMMON WORK Guard TO YIELD SIGIL rejected
        SUMMON WORK Notice
    CEASE WEAVE
FALLS TO RUIN:
    WEAVE:
        SUMMON WORK Guard
            WITH SEAL "credential"
            TO YIELD SIGIL restored
        SUMMON WORK Observe WITH SIGIL restored
    CEASE WEAVE
CEASE OMEN
SAY: "recovered"
`),
		"35\n120\nrecovered\n",
	)
}
