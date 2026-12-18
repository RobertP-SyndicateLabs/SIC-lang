package compiler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

type h6CostCase struct {
	ID     string
	Source string
	Output string
	Code   string
	Steps  int
	Limit  int
}

func h6CostCapture(run func()) (failure *CanonicalRuntimeError) {
	defer func() {
		if p := recover(); p != nil {
			a, ok := p.(canonicalAbort)
			if !ok || a.err == nil {
				panic(p)
			}
			failure = a.err
		}
	}()
	run()
	return nil
}

func TestH6CostManuscripts(t *testing.T) {
	var c struct {
		Schema   int
		Unit     string
		Charges  map[string]int
		MaxSteps int `json:"max_steps"`
		MaxCalls int `json:"max_calls"`
		Cases    []h6CostCase
	}
	raw, err := os.ReadFile("../docs/language-design/H63_LOGICAL_COST.json")
	if err != nil {
		t.Fatal(err)
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(&c); err != nil {
		t.Fatal(err)
	}
	if d.Decode(new(any)) != io.EOF || c.Schema != 1 || c.Unit != "logical-step" || len(c.Cases) != 25 || len(c.Charges) != 6 || c.MaxSteps != canonicalMaxSteps || c.MaxCalls != canonicalMaxCalls {
		t.Fatal("logical cost inventory drift")
	}
	for _, key := range []string{"instruction", "expression", "invocation", "loop_check", "choir_preparation", "protected_skipped_atom"} {
		if c.Charges[key] != 1 {
			t.Fatalf("invalid charge for %s", key)
		}
	}
	seen := map[string]bool{}
	for _, tc := range c.Cases {
		if tc.ID == "" || seen[tc.ID] || tc.Limit < 0 || tc.Steps < 0 || tc.Steps > tc.Limit || tc.Limit > 1000 {
			t.Fatalf("invalid case: %+v", tc)
		}
		seen[tc.ID] = true
		t.Run(tc.ID, func(t *testing.T) {
			name := tc.ID + ".sic"
			m, err := canonical.Check(tc.Source, name)
			if err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			e := &canonicalExecutor{name: name, lifetime: newExecutionLifetime(context.Background()), output: &out, works: make(map[string]*canonical.Undertaking), boundedSteps: true, stepAllowance: tc.Limit}
			for i := range m.Works {
				w := &m.Works[i]
				e.works[w.Name] = w
			}
			main := e.works["MAIN"]
			if main == nil {
				t.Fatal("missing MAIN")
			}
			failure := h6CostCapture(func() { e.invoke(main, nil, main.Span) })
			code := ""
			if failure != nil {
				code = failure.Code
				if code == "" || failure.Source != name || failure.Cause == nil || failure.Span.Start.Line < 1 {
					t.Fatalf("bad failure: %v", failure)
				}
			}
			if code != tc.Code || out.String() != tc.Output || e.calls != 0 {
				t.Fatalf("got error %v, output %q, calls %d; wanted %q, %q, 0", failure, out.String(), e.calls, tc.Code, tc.Output)
			}
			if e.steps != tc.Steps {
				t.Fatalf("H6C_COST_MISMATCH got=%d want=%d", e.steps, tc.Steps)
			}
			if tc.Code == "" {
				var ordinary bytes.Buffer
				if err := ExecuteCanonical(tc.Source, name, &ordinary); err != nil || ordinary.String() != tc.Output {
					t.Fatalf("ordinary execution: %v / %q", err, ordinary.String())
				}
			}
		})
	}
	for _, id := range []string{"literal", "zero-budget", "quota-before-division", "protected-true", "protected-false", "choir-even", "choir-no-borrow", "choir-remainder-first", "choir-reversed"} {
		if !seen[id] {
			t.Fatalf("missing required case %s", id)
		}
	}
}

func TestH6CostChargePrecedence(t *testing.T) {
	for _, cancelled := range []bool{false, true} {
		ctx, cancel := context.WithCancel(context.Background())
		if cancelled {
			cancel()
		}
		e := &canonicalExecutor{lifetime: newExecutionLifetime(ctx), boundedSteps: true, stepAllowance: 4, steps: 3}
		failure := h6CostCapture(func() { e.charge(2, canonical.Span{}) })
		cancel()
		want := "C1-R001"
		if cancelled {
			want = "C1-R018"
		}
		if failure == nil || failure.Code != want || e.steps != 3 || (cancelled && !errors.Is(failure, context.Canceled)) {
			t.Fatalf("cancelled=%t steps=%d failure=%v", cancelled, e.steps, failure)
		}
	}
}

func TestH6CostDepthBoundary(t *testing.T) {
	e := &canonicalExecutor{lifetime: newExecutionLifetime(context.Background()), calls: canonicalMaxCalls}
	failure := h6CostCapture(func() { e.invoke(&canonical.Undertaking{Name: "DepthProbe"}, nil, canonical.Span{}) })
	if failure == nil || failure.Code != "C1-R001" || e.calls != canonicalMaxCalls || e.steps != 1 {
		t.Fatalf("depth check: steps=%d calls=%d failure=%v", e.steps, e.calls, failure)
	}
}
