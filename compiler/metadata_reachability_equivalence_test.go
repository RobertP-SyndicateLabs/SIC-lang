package compiler

import (
	"bytes"
	"context"
	"io"
	"testing"
	"time"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestMetadataReachabilityEquivalenceClassifier(t *testing.T) {
	reference := &canonical.Expression{
		Kind:  canonical.ReferenceExpression,
		Value: "decision",
	}

	empty := canonical.Branch{
		Condition: reference,
	}

	otherwise := canonical.Branch{}

	specimens := []struct {
		name        string
		instruction canonical.Instruction
		eligible    bool
	}{
		{
			name: "empty conditional",
			instruction: canonical.Instruction{
				Kind:     canonical.Conditional,
				Branches: []canonical.Branch{empty},
			},
			eligible: true,
		},
		{
			name: "empty alternative pair",
			instruction: canonical.Instruction{
				Kind: canonical.Conditional,
				Branches: []canonical.Branch{
					empty,
					otherwise,
				},
			},
			eligible: true,
		},
		{
			name: "missing branches",
			instruction: canonical.Instruction{
				Kind: canonical.Conditional,
			},
		},
		{
			name: "unconditional alternative",
			instruction: canonical.Instruction{
				Kind: canonical.Conditional,
				Branches: []canonical.Branch{
					otherwise,
				},
			},
		},
		{
			name: "additional predicate",
			instruction: canonical.Instruction{
				Kind: canonical.Conditional,
				Branches: []canonical.Branch{
					empty,
					empty,
				},
			},
		},
		{
			name: "three alternatives",
			instruction: canonical.Instruction{
				Kind: canonical.Conditional,
				Branches: []canonical.Branch{
					empty,
					empty,
					otherwise,
				},
			},
		},
		{
			name: "nonreference predicate",
			instruction: canonical.Instruction{
				Kind: canonical.Conditional,
				Branches: []canonical.Branch{{
					Condition: &canonical.Expression{
						Kind:  canonical.TextExpression,
						Value: "not a reference",
					},
				}},
			},
		},
		{
			name: "unnamed reference",
			instruction: canonical.Instruction{
				Kind: canonical.Conditional,
				Branches: []canonical.Branch{{
					Condition: &canonical.Expression{
						Kind: canonical.ReferenceExpression,
					},
				}},
			},
		},
		{
			name: "nonconditional operation",
			instruction: canonical.Instruction{
				Kind:     canonical.Iteration,
				Branches: []canonical.Branch{empty},
			},
		},
	}

	for _, specimen := range specimens {
		t.Run(specimen.name, func(t *testing.T) {
			actual := observationEmptyConditionalEquivalent(
				specimen.instruction,
			)

			if actual != specimen.eligible {
				t.Fatalf(
					"expected eligibility %v, received %v",
					specimen.eligible,
					actual,
				)
			}
		})
	}
}

func TestMetadataReachabilityEquivalenceEffectExclusion(t *testing.T) {
	reference := &canonical.Expression{
		Kind:  canonical.ReferenceExpression,
		Value: "decision",
	}

	excluded := []canonical.InstructionKind{
		canonical.Establishment,
		canonical.Mutation,
		canonical.Return,
		canonical.Failure,
		canonical.Iteration,
		canonical.Suspension,
		canonical.Invocation,
		canonical.ChoirBlock,
		canonical.ChamberBlock,
		canonical.OmenBlock,
		canonical.Communication,
		canonical.DiagnosticObservation,
		canonical.Conditional,
	}

	for _, kind := range excluded {
		for _, alternative := range []bool{false, true} {
			branches := []canonical.Branch{
				{Condition: reference},
				{},
			}

			index := 0

			if alternative {
				index = 1
			}

			branches[index].Body = []canonical.Instruction{
				{Kind: kind},
			}

			instruction := canonical.Instruction{
				Kind:     canonical.Conditional,
				Branches: branches,
			}

			if observationEmptyConditionalEquivalent(
				instruction,
			) {
				t.Fatalf(
					"effectful alternative admitted: %v",
					kind,
				)
			}
		}
	}
}

func TestMetadataReachabilityEquivalenceLogicalCost(t *testing.T) {
	for _, explicitAlternative := range []bool{false, true} {
		dependency := newObservationMetadata(
			"SIMULATED",
			time.Now(),
			time.Hour,
			true,
		)

		var expectedSteps int

		for index, selected := range []bool{false, true} {
			frame := newCanonicalFrame(nil)

			decision := valueFromBoolean(selected)
			decision.observation = dependency

			storeSigilBinding(
				frame.sigils,
				"decision",
				canonicalEntry(decision),
				false,
			)

			var output bytes.Buffer

			e := &canonicalExecutor{
				lifetime: newExecutionLifetime(
					context.Background(),
				),
				output: &output,
			}

			branches := []canonical.Branch{{
				Condition: &canonical.Expression{
					Kind:  canonical.ReferenceExpression,
					Value: "decision",
				},
			}}

			if explicitAlternative {
				branches = append(
					branches,
					canonical.Branch{},
				)
			}

			instruction := canonical.Instruction{
				Kind:     canonical.Conditional,
				Branches: branches,
			}

			if !observationEmptyConditionalEquivalent(
				instruction,
			) {
				t.Fatal("empty conditional not recognized")
			}

			before := e.steps

			result := e.instruction(
				instruction,
				frame,
			)

			consumed := e.steps - before

			if index == 0 {
				expectedSteps = consumed
			} else if consumed != expectedSteps {
				t.Fatalf(
					"logical cost differs: %d vs %d",
					expectedSteps,
					consumed,
				)
			}

			if result.returned {
				t.Fatal("unexpected continuation return")
			}

			if output.Len() != 0 {
				t.Fatal("empty alternatives produced output")
			}

			if e.controlObservation != nil {
				t.Fatal("ordinary control did not converge")
			}

			if e.observation != dependency ||
				e.reachabilityObservation != dependency {
				t.Fatal(
					"enforced historical obligations changed",
				)
			}

			candidate := observationReachabilityDischargeCandidate(
				nil,
				e.reachabilityObservation,
				true,
			)

			if candidate != nil {
				t.Fatal("equivalent candidate retained local dependency")
			}

			if e.reachabilityObservation != dependency {
				t.Fatal("candidate discharge modified runtime state")
			}

			entry, ok := captureSigilEntry(
				frame.sigils,
				"decision",
			)

			if !ok || entry.canonical == nil ||
				!entry.canonical.identical(decision) ||
				entry.canonical.observation != dependency {
				t.Fatal("conditional modified the observed value")
			}
		}

		t.Logf(
			"explicit alternative=%v logical steps=%d",
			explicitAlternative,
			expectedSteps,
		)
	}
}

func TestMetadataReachabilityEquivalencePreservesIncoming(t *testing.T) {
	now := time.Unix(2000, 0)

	incoming := newObservationMetadata(
		"MEASURED",
		now.Add(-time.Hour),
		time.Second,
		true,
	)

	local := newObservationMetadata(
		"SIMULATED",
		now.Add(-time.Second),
		time.Minute,
		true,
	)

	retained := combineObservationMetadata(
		incoming,
		local,
	)

	candidate := observationReachabilityDischargeCandidate(
		incoming,
		retained,
		true,
	)

	if candidate != incoming {
		t.Fatal("candidate erased incoming obligations")
	}

	if candidate.freshnessAt(now) == nil {
		t.Fatal("candidate renewed incoming expired dependency")
	}

	unqualified := observationReachabilityDischargeCandidate(
		incoming,
		retained,
		false,
	)

	if unqualified == nil ||
		*unqualified != *retained {
		t.Fatal("unqualified continuation discharged dependency")
	}

	sameOrigin := observationReachabilityDischargeCandidate(
		incoming,
		incoming,
		true,
	)

	if sameOrigin != incoming {
		t.Fatal("shared dependency identity was erased")
	}
}

func TestMetadataReachabilityEquivalenceInvalidPredicate(t *testing.T) {
	dependency := newObservationMetadata(
		"SIMULATED",
		time.Now(),
		time.Hour,
		true,
	)

	for _, missing := range []bool{false, true} {
		frame := newCanonicalFrame(nil)

		if !missing {
			value := valueFromText("NOT BOOLEAN")
			value.observation = dependency

			storeSigilBinding(
				frame.sigils,
				"decision",
				canonicalEntry(value),
				false,
			)
		}

		e := &canonicalExecutor{
			lifetime: newExecutionLifetime(
				context.Background(),
			),
			output: io.Discard,
		}

		instruction := canonical.Instruction{
			Kind: canonical.Conditional,
			Branches: []canonical.Branch{{
				Condition: &canonical.Expression{
					Kind:  canonical.ReferenceExpression,
					Value: "decision",
				},
			}},
		}

		if !observationEmptyConditionalEquivalent(
			instruction,
		) {
			t.Fatal("structural candidate unexpectedly rejected")
		}

		func() {
			defer func() {
				aborted, ok := recover().(canonicalAbort)

				if !ok || aborted.err == nil {
					t.Fatal("invalid predicate did not abort")
				}

				if !missing &&
					aborted.err.observation != dependency {
					t.Fatal("predicate failure lost provenance")
				}

				candidate := observationReachabilityDischargeCandidate(
					nil,
					e.reachabilityObservation,
					false,
				)

				if candidate != e.reachabilityObservation {
					t.Fatal("failed predicate authorized discharge")
				}
			}()

			e.instruction(instruction, frame)
		}()
	}
}

func TestMetadataReachabilityEquivalencePublicationShadow(t *testing.T) {
	now := time.Unix(2000, 0)

	stale := newObservationMetadata(
		"SIMULATED",
		now.Add(-time.Minute),
		time.Second,
		true,
	)

	independent := valueFromText("SERVICE READY")

	dependent := valueFromText("OBSERVED RESULT")
	dependent.observation = stale

	production := &canonicalExecutor{
		observation:             stale,
		reachabilityObservation: stale,
	}

	actual := production.compareObservationPublication(
		independent,
		now,
	)

	if actual.agreement() != observationPublicationBothReject {
		t.Fatal("production continuation safeguard changed")
	}

	shadow := *production

	shadow.reachabilityObservation =
		observationReachabilityDischargeCandidate(
			nil,
			production.reachabilityObservation,
			true,
		)

	comparison := shadow.compareObservationPublication(
		independent,
		now,
	)

	if comparison.agreement() != observationPublicationHistoricalOnlyReject {
		t.Fatal("candidate did not isolate independent publication")
	}

	if comparison.enforcedError() == nil {
		t.Fatal("candidate bypassed historical enforcement")
	}

	comparison = shadow.compareObservationPublication(
		dependent,
		now,
	)

	if comparison.agreement() != observationPublicationBothReject {
		t.Fatal("candidate discharged actual value provenance")
	}

	if production.observation != stale ||
		production.reachabilityObservation != stale {
		t.Fatal("shadow assessment modified production state")
	}
}
