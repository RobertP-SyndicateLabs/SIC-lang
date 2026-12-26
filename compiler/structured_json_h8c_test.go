package compiler

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

const h8cNested = "[[9007199254740993],[-3,0,[]]]"

func h8cSizedJSON(body string, size int) string {
	return body + strings.Repeat(" ", size-len(body))
}

func TestH8cJSONByteBoundary(t *testing.T) {
	// Pin the actual threshold being qualified; don't move the fixtures
	// along with an accidental change to the threshold.
	if structuredIntegerArrayMaxBytes != 65536 {
		t.Fatalf("unexpected fast eligibility ceiling: %d", structuredIntegerArrayMaxBytes)
	}
	for _, size := range []int{65535, 65536, 65537} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			for _, tc := range []struct {
				body              string
				validIntegerArray bool
			}{
				{h8cNested, true}, {"[]", true}, {"[1,2,3]", true}, {"[true,null]", false},
			} {
				raw := h8cSizedJSON(tc.body, size)
				wantFast := size <= 65536 && tc.validIntegerArray
				if _, eligible := structuredIntegerArrayStart(raw); eligible != wantFast {
					t.Fatalf("fixture %q: fast=%v, want %v", tc.body, eligible, wantFast)
				}
				compareStructuredJSONReaders(t, raw)
			}
		})
	}
}

func TestH8cJSONResourceBoundary(t *testing.T) {
	nested := func(arrays int) string { return strings.Repeat("[", arrays) + "1" + strings.Repeat("]", arrays) }
	flat := func(items int) string { return "[" + strings.Repeat("0,", items-1) + "0]" }
	for _, size := range []int{65535, 65536, 65537} {
		for _, n := range []int{structuredMaxDepth - 1, structuredMaxDepth} {
			t.Run(fmt.Sprintf("size-%d-arrays-%d", size, n), func(t *testing.T) {
				raw := h8cSizedJSON(nested(n), size)
				if _, ok := structuredIntegerArrayStart(raw); ok != (size <= 65536) {
					t.Fatal("wrong decoder for fixture")
				}
				compareStructuredJSONReaders(t, raw)
				_, err := interpretStructuredJSON(raw, nil)
				if n == structuredMaxDepth {
					if !errors.Is(err, errStructuredLimit) {
						t.Fatalf("expected depth refusal, got %v", err)
					}
				} else if err != nil {
					t.Fatal(err)
				}
			})
		}
	}

	// There cannot be more than one node per input byte, and closing
	// delimiters take bytes without starting nodes. The node cap itself is
	// only reachable here on the general path; test it there explicitly.
	for _, n := range []int{structuredMaxNodes - 1, structuredMaxNodes} {
		t.Run(fmt.Sprintf("flat-%d", n), func(t *testing.T) {
			raw := flat(n)
			if _, ok := structuredIntegerArrayStart(raw); ok {
				t.Fatal("node-cap fixture did not use general path")
			}
			compareStructuredJSONReaders(t, raw)
			got, err := interpretStructuredJSON(raw, nil)
			if n == structuredMaxNodes {
				if !errors.Is(err, errStructuredLimit) {
					t.Fatalf("expected root-plus-items refusal, got %v", err)
				}
			} else if err != nil || got.structured == nil || got.structured.nodes != structuredMaxNodes {
				t.Fatalf("node limit inclusive success: err=%v", err)
			}
		})
	}
}

func TestH8cJSONNestedCancellation(t *testing.T) {
	// These fixtures contain only ASCII and no quoted JSON strings, so
	// the scalar preflight accounts for exactly len(raw) callbacks.
	// The next callbacks are deterministic preorder node checkpoints.
	stop := new(int)
	for _, size := range []int{65535, 65536, 65537} {
		raw := h8cSizedJSON(h8cNested, size)
		nodes := 0
		_, err := interpretStructuredJSON(raw, func() { nodes++ })
		if err != nil {
			t.Fatal(err)
		}
		if nodes-size != 7 {
			t.Fatalf("unexpected nested traversal count: %d", nodes-size)
		}
		for stopAt := size - 1; stopAt <= nodes+1; stopAt++ {
			check := func(read func(string, func()) (sicValue, error)) (canceled bool, calls int, value sicValue) {
				defer func() {
					if v := recover(); v != nil {
						if v != stop {
							panic(v)
						}
						canceled = true
					}
				}()
				var err error
				value, err = read(raw, func() {
					calls++
					if calls == stopAt {
						panic(stop)
					}
				})
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			cancel, got, v := check(interpretStructuredJSON)
			wantCancel, want, w := check(readGeneralStructuredJSONForTest)
			if cancel != (stopAt <= nodes) || cancel != wantCancel || got != want || (!cancel && !v.identical(w)) {
				t.Fatalf("size %d cutoff %d: dispatch (%v,%d), general (%v,%d)", size, stopAt, cancel, got, wantCancel, want)
			}
		}
	}
}

type h8cPollContext struct {
	context.Context
	seen, stopAt int
}

func (c *h8cPollContext) Err() error {
	c.seen++
	if c.stopAt > 0 && c.seen >= c.stopAt {
		return context.Canceled
	}
	return c.Context.Err()
}

func TestH8cJSONDiagnosticAndObservation(t *testing.T) {
	dependency := newObservationMetadata("SIMULATED", time.Unix(1000, 0), time.Second, true)
	pos := canonical.Position{Line: 3, Column: 7}
	span := canonical.Span{Start: pos, End: pos}
	for _, fixture := range []struct {
		name, raw, domain, code string
	}{
		{"accepted", h8cNested, "LITANY", ""},
		{"domain", h8cNested, "CODEX", "C1-R008"},
		{"depth", strings.Repeat("[", structuredMaxDepth) + "1" + strings.Repeat("]", structuredMaxDepth), "LITANY", "C1-R001"},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			run := func(size int) (expressionOutcome, *CanonicalRuntimeError, int, *observationMetadata) {
				input := valueFromText(h8cSizedJSON(fixture.raw, size))
				input.observation = dependency
				f := q36Frame(input, sicValue{})
				e := &canonicalExecutor{name: "h8c.sic"}
				ref := &canonical.Expression{Kind: canonical.ReferenceExpression, Value: "a", Span: span}
				x := &canonical.Expression{Kind: canonical.JSONInterpretationExpression, Value: fixture.domain, Right: ref, Span: span}
				out, fault := q36Run(e, x, f)
				return out, fault, e.steps, e.observation
			}
			a, ae, as, ao := run(65536)
			b, be, bs, bo := run(65537)
			if as != bs || !q36Same(ao, bo) || !q36Same(ao, dependency) {
				t.Fatalf("execution accounting or provenance drift: %d/%d, %v/%v", as, bs, ao, bo)
			}
			if fixture.code == "" {
				if ae != nil || be != nil || !a.value.identical(b.value) || !q36Same(a.value.observation, dependency) || !q36Same(a.value.observation, b.value.observation) {
					t.Fatalf("success identity/provenance mismatch: %v / %v", ae, be)
				}
			} else if ae == nil || be == nil || ae.Code != fixture.code || ae.Error() != be.Error() || ae.Span != span || be.Span != span ||
				!q36Same(ae.observation, dependency) || !q36Same(ae.observation, be.observation) {
				t.Fatalf("fault identity/span/provenance mismatch: %v / %v", ae, be)
			}
		})
	}
}

func TestH8cJSONCanceledProgramDoesNotPublish(t *testing.T) {
	source := canonicalFixture("SIGIL readings BE INTERPRET \"" + h8cNested + "\" AS JSON TO YIELD LITANY\nSAY: 7")
	plain := &h8cPollContext{Context: context.Background()}
	var out bytes.Buffer
	if err := ExecuteCanonicalContext(plain, source, "h8c.sic", &out); err != nil || out.String() != "7\n" {
		t.Fatalf("unexpected success: %v / %q", err, out.String())
	}
	// On cancellation, check the diagnostic identifies the interpretation
	// expression and no later output crosses the writer boundary.
	interpretFaults := 0
	for at := 1; at <= plain.seen; at++ {
		c := &h8cPollContext{Context: context.Background(), stopAt: at}
		out.Reset()
		err := ExecuteCanonicalContext(c, source, "h8c.sic", &out)
		var fault *CanonicalRuntimeError
		if errors.As(err, &fault) && fault.Code == "C1-R018" && fault.Span.Start.Line == 7 && fault.Span.Start.Column > 15 {
			interpretFaults++
			if out.Len() != 0 || c.seen != at {
				t.Fatalf("cancel at %d: unexpected output or poll count", at)
			}
		}
	}
	if interpretFaults < 8 {
		t.Fatalf("only %d interpretation checkpoint cancellations exercised", interpretFaults)
	}
}
