package compiler

import (
	"context"
	"fmt"
	"io"
)

// RunicNested is a privately admitted, opt-in named INTEGER WORK.
// A zero value is not admitted; an admitted value may be invoked concurrently.
type RunicNested struct {
	plan *cov2cPlan
	name string
}

// PrepareRunicNested fully checks the manuscript, lowers the selected WORK,
// copies/decodes the numerical stream and independently verifies the actual
// private records against regenerated source, fidelity and structural checks.
// It does not execute MAIN or confer any authority on the named WORK.
func PrepareRunicNested(source, file, work string) (*RunicNested, error) {
	p, e := cov2cPrepare(source, file, work)
	if e != nil {
		return nil, e
	}
	return &RunicNested{plan: p, name: file}, nil
}

// Invoke accepts explicit plain decimal INTEGER inputs, never raw language
// values, observation-bearing or protected arguments. It returns only the
// completed exact result, and no effects or automatic canonical fallback.
func (p *RunicNested) Invoke(ctx context.Context, args []string) (string, error) {
	return p.invoke(ctx, args, canonicalMaxSteps)
}
func (p *RunicNested) invoke(ctx context.Context, args []string, budget int) (out string, err error) {
	life := newExecutionLifetime(ctx)
	if err = life.err(); err != nil {
		return "", err
	}
	if p == nil || p.plan == nil {
		return "", fmt.Errorf("Runic nested is not admitted")
	}
	if len(args) != len(p.plan.root.Parameters) {
		return "", fmt.Errorf("Runic nested INTEGER argument count")
	}
	typed := make([]canonicalArgument, len(args))
	for i, a := range args {
		v, e := parseInteger(a)
		if e != nil {
			return "", fmt.Errorf("Runic nested argument %d: %w", i+1, e)
		}
		typed[i] = canonicalArgument{value: valueFromInteger(v)}
	}
	e := &canonicalExecutor{ownsCheckedTree: true, name: p.name, output: io.Discard, lifetime: life, boundedSteps: true, stepAllowance: budget, runicNested: p.plan}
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
	v, ok := result.typedValue().asInteger()
	if !result.returned || !ok {
		panic("Runic nested result invariant")
	}
	// Host capture boundary: do not expose a result after observed cancellation.
	e.checkLifetime(p.plan.root.Span)
	return v.String(), nil
}
