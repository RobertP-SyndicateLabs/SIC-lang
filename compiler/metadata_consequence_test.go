package compiler

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestMetadataRuntimeConsequenceProvenance(t *testing.T) {
	a := newObservationMetadata(
		"MEASURED", time.Unix(1000, 0), time.Second, true,
	)
	b := newObservationMetadata(
		"SIMULATED", time.Unix(1001, 0), time.Second, true,
	)

	e := &canonicalExecutor{
		controlObservation:    a,
		expressionObservation: b,
	}

	cause := errors.New("test consequence")

	defer func() {
		aborted, ok := recover().(canonicalAbort)
		want := combineObservationMetadata(a, b)

		if !ok || aborted.err == nil ||
			aborted.err.Code != "C1-R003" ||
			!errors.Is(aborted.err, cause) {
			t.Fatal("runtime consequence identity changed")
		}

		if aborted.err.observation == nil ||
			*aborted.err.observation != *want {
			t.Fatal("runtime consequence provenance lost")
		}
	}()

	e.fail("C1-R003", canonical.Span{}, cause)
}

func TestMetadataCollectiveConsequenceProvenance(t *testing.T) {
	a := newObservationMetadata(
		"MEASURED", time.Unix(1000, 0), time.Second, true,
	)
	b := newObservationMetadata(
		"SIMULATED", time.Unix(1001, 0), time.Second, true,
	)

	cause := &CanonicalOmen{
		Name:        "RECOVER",
		observation: a,
	}

	original := &CanonicalRuntimeError{
		Code:        "C1-R008",
		Cause:       cause,
		observation: a,
	}

	e := &canonicalExecutor{
		reachabilityObservation: b,
	}

	selected := e.associateCollectiveFailure(
		canonicalAbort{err: original},
	)

	want := combineObservationMetadata(a, b)

	if selected.err == original ||
		original.observation != a ||
		selected.err.Cause != cause ||
		selected.err.Code != original.Code ||
		selected.err.Error() != original.Error() {
		t.Fatal("collective consequence identity changed")
	}

	if selected.err.observation == nil ||
		*selected.err.observation != *want {
		t.Fatal("collective consequence provenance lost")
	}
}

func TestMetadataChoirFailureSelectionProvenance(t *testing.T) {
	for _, selected := range []bool{false, true} {
		frame := newCanonicalFrame(nil)

		dependency := newObservationMetadata(
			"SIMULATED", time.Now(), time.Hour, true,
		)

		decision := valueFromBoolean(selected)
		decision.observation = dependency

		storeSigilBinding(
			frame.sigils,
			"decision",
			canonicalEntry(decision),
			false,
		)

		first := &canonical.Undertaking{
			Name: "First",
			Body: []canonical.Instruction{{
				Kind: canonical.Failure,
				Expression: &canonical.Expression{
					Kind:  canonical.TextExpression,
					Value: "FIRST_FAILURE",
				},
			}},
		}

		second := &canonical.Undertaking{
			Name: "Second",
			Parameters: []canonical.Parameter{{
				Name: "decision",
				Type: "BOOLEAN",
			}},
			Body: []canonical.Instruction{{
				Kind: canonical.Conditional,
				Branches: []canonical.Branch{{
					Condition: &canonical.Expression{
						Kind:  canonical.ReferenceExpression,
						Value: "decision",
					},
					Body: []canonical.Instruction{{
						Kind: canonical.Failure,
						Expression: &canonical.Expression{
							Kind:  canonical.TextExpression,
							Value: "SECOND_FAILURE",
						},
					}},
				}},
			}},
		}

		e := &canonicalExecutor{
			lifetime: newExecutionLifetime(context.Background()),
			output:   io.Discard,
			works: map[string]*canonical.Undertaking{
				"First":  first,
				"Second": second,
			},
		}

		func() {
			defer func() {
				aborted, ok := recover().(canonicalAbort)

				if !ok || aborted.err == nil ||
					aborted.err.Code != "C1-R008" {
					t.Fatal("CHOIR failure identity changed")
				}

				omen, ok := aborted.err.Cause.(*CanonicalOmen)

				if !ok || omen.Name != "FIRST_FAILURE" {
					t.Fatal("CHOIR failure precedence changed")
				}

				if aborted.err.observation != dependency {
					t.Fatal("CHOIR collective provenance lost")
				}
			}()

			e.instruction(canonical.Instruction{
				Kind: canonical.ChoirBlock,
				Body: []canonical.Instruction{
					{
						Kind: canonical.Invocation,
						Name: "First",
					},
					{
						Kind: canonical.Invocation,
						Name: "Second",
						Arguments: []*canonical.Expression{{
							Kind:  canonical.ReferenceExpression,
							Value: "decision",
						}},
					},
				},
			}, frame)
		}()
	}
}
