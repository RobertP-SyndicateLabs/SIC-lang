package compiler

import (
	"context"
	"fmt"
	"io"
)

// RunicTypedResearch is a privately admitted, opt-in named INTEGER/BOOLEAN WORK.
// A zero value is not admitted; an admitted value may be invoked concurrently.
type RunicTypedResearch struct {
	plan *cov4Plan
	name string
}

// PrepareRunicTypedResearch fully checks the manuscript, lowers the selected WORK,
// copies/decodes the numerical stream and independently verifies the actual
// private records against regenerated source, fidelity and structural checks.
// It does not execute MAIN or confer any authority on the named WORK.
func PrepareRunicTypedResearch(source, file, work string) (*RunicTypedResearch, error) {
	p, e := cov4Prepare(source, file, work)
	if e != nil {
		return nil, e
	}
	return &RunicTypedResearch{plan: p, name: file}, nil
}

// Invoke accepts exact decimal INTEGER or lowercase Boolean inputs, never raw language
// values, observation-bearing or protected arguments. It returns only the
// completed exact result, and no effects or automatic canonical fallback.
func (p *RunicTypedResearch) Invoke(ctx context.Context, args []string) (string, error) {
	return p.invoke(ctx, args, canonicalMaxSteps)
}
func (p *RunicTypedResearch) invoke(ctx context.Context, args []string, budget int) (out string, err error) {
	life := newExecutionLifetime(ctx)
	if err = life.err(); err != nil {
		return "", err
	}
	if p == nil || p.plan == nil {
		return "", fmt.Errorf("Runic typed research is not admitted")
	}
	if len(args) != len(p.plan.root.Parameters) {
		return "", fmt.Errorf("Runic typed research typed argument count")
	}
	typed := make([]canonicalArgument, len(args))
	for i, a := range args {
		switch p.plan.root.Parameters[i].Type {
		case "INTEGER":
			v, e := parseInteger(a)
			if e != nil {
				return "", fmt.Errorf("Runic typed argument %d: %w", i+1, e)
			}
			typed[i] = canonicalArgument{value: valueFromInteger(v)}
		case "BOOLEAN":
			if a != "true" && a != "false" {
				return "", fmt.Errorf("Runic typed argument %d: exact Boolean true/false required", i+1)
			}
			typed[i] = canonicalArgument{value: valueFromBoolean(a == "true")}
		default:
			panic("unadmitted parameter domain")
		}
	}
	e := &canonicalExecutor{ownsCheckedTree: true, name: p.name, output: io.Discard, lifetime: life, boundedSteps: true, stepAllowance: budget, runicTypedResearch: p.plan}
	defer func() {
		if x := recover(); x != nil {
			if f, ok := x.(canonicalAbort); ok {
				out = ""
				err = f.err
				return
			}
			panic(x)
		}
	}()
	result := e.invoke(p.plan.root, typed, p.plan.root.Span)
	v := result.typedValue()
	if !result.returned || !canonicalValueMatches(v, p.plan.root.ReturnType) {
		panic("Runic typed research result invariant")
	}
	// Host capture boundary: do not expose a result after observed cancellation.
	e.checkLifetime(p.plan.root.Span)
	return v.render()
}
