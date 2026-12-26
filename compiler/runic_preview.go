package compiler

import (
	"context"
	"fmt"
	"io"
)

// RunicPreview is a privately admitted, opt-in named INTEGER WORK.
// A zero value is not admitted; an admitted value may be invoked concurrently.
type RunicPreview struct {
	plan *r3bPrivate
	name string
}

// PrepareRunicPreview fully checks the manuscript, lowers the selected WORK,
// copies/decodes the numerical stream and independently verifies the actual
// private records against regenerated source, fidelity and structural checks.
// It does not execute MAIN or confer any authority on the named WORK.
func PrepareRunicPreview(source, file, work string) (*RunicPreview, error) {
	_, p, e := r1Lower(source, file, work)
	if e != nil {
		return nil, e
	}
	q, e := r3bEncode(p)
	if e != nil {
		return nil, e
	}
	private, e := r3bAdmit(source, file, work, q)
	if e != nil {
		return nil, e
	}
	return &RunicPreview{plan: private, name: file}, nil
}

// Invoke accepts explicit plain decimal INTEGER inputs, never raw language
// values, observation-bearing or protected arguments. It returns only the
// completed exact result, and no effects or automatic canonical fallback.
func (p *RunicPreview) Invoke(ctx context.Context, args []string) (string, error) {
	return p.invoke(ctx, args, canonicalMaxSteps)
}
func (p *RunicPreview) invoke(ctx context.Context, args []string, budget int) (out string, err error) {
	life := newExecutionLifetime(ctx)
	if err = life.err(); err != nil {
		return "", err
	}
	if p == nil || p.plan == nil {
		return "", fmt.Errorf("Runic preview is not admitted")
	}
	if len(args) != int(p.plan.stream.Parameters) {
		return "", fmt.Errorf("Runic preview INTEGER argument count")
	}
	typed := make([]canonicalArgument, len(args))
	for i, a := range args {
		v, e := parseInteger(a)
		if e != nil {
			return "", fmt.Errorf("Runic preview argument %d: %w", i+1, e)
		}
		typed[i] = canonicalArgument{value: valueFromInteger(v)}
	}
	e := &canonicalExecutor{ownsCheckedTree: true, name: p.name, output: io.Discard, lifetime: life, boundedSteps: true, stepAllowance: budget, runicPreview: p.plan}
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
	result := e.invoke(p.plan.work, typed, p.plan.work.Span)
	v, ok := result.typedValue().asInteger()
	if !result.returned || !ok {
		panic("Runic preview result invariant")
	}
	// Host capture boundary: do not expose a result after observed cancellation.
	e.checkLifetime(p.plan.work.Span)
	return v.String(), nil
}
