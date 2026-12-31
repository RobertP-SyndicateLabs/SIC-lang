package canonical

import (
	"math/big"
	"slices"
)

// HasRenewal detects the explicit clause even in unreachable syntax. The
// existing named-WORK and streaming routes must not silently discard it.
func HasRenewal(m *Manuscript) bool {
	for _, w := range m.Works {
		if renewalIn(w.Body) {
			return true
		}
	}
	return false
}
func renewalIn(body []Instruction) bool {
	for _, i := range body {
		if i.RenewObservations || renewalIn(i.Body) || renewalIn(i.Recovery) {
			return true
		}
		for _, b := range i.Branches {
			if renewalIn(b.Body) {
				return true
			}
		}
	}
	return false
}

const RenewalMaxLiteralText = 4096

func renewalObservation(x *Expression) bool {
	return x != nil && x.Kind == ObservationExpression && x.Value == "memory.available"
}
func renewalPlain(w *Undertaking) bool {
	if w == nil || w.Sealed || w.BroadContext || len(w.Context) != 0 || len(w.RequiredContext) != 0 || w.ReturnType != "" {
		return false
	}
	for _, p := range w.Parameters {
		if p.ToAlter || p.Type != "INTEGER" {
			return false
		}
	}
	return true
}
func renewalOrdinary(i Instruction) bool {
	return !i.Invisible && !i.Ephemeral && i.Seal == nil && !i.BroadContext && len(i.Context) == 0 && i.Capture == ""
}

type renewalBindings map[string]uint8

const (
	renewalIndependent uint8 = iota + 1
	renewalObserved
	renewalRetired
)

func copyRenewalBindings(b renewalBindings) renewalBindings {
	n := make(renewalBindings, len(b))
	for k, v := range b {
		n[k] = v
	}
	return n
}

// All bindings in this restricted profile are ordinary INTEGER. A static
// retired marker is never repaired by equal payload, mutation or a new read.
func renewalRef(x *Expression, b renewalBindings) bool {
	return x != nil && x.Kind == ReferenceExpression && b[x.Value] != 0 && b[x.Value] != renewalRetired
}
func renewalIntAtom(x *Expression, b renewalBindings) bool {
	return x != nil && (x.Kind == IntegerExpression || renewalRef(x, b))
}
func renewalLiteralInteger(x *Expression) (*big.Int, bool) {
	if x == nil {
		return nil, false
	}
	if x.Kind == IntegerExpression {
		return new(big.Int).SetString(x.Value, 10)
	}
	if x.Kind == UnaryExpression && x.Operator == OpNegate && x.Right != nil && x.Right.Kind == IntegerExpression {
		z, ok := new(big.Int).SetString(x.Right.Value, 10)
		if ok {
			z.Neg(z)
		}
		return z, ok
	}
	return nil, false
}

// Fully typed INTEGER totality over the complete supported signed domain.
// Exact quotient by a nonzero literal cannot increase magnitude. In contrast,
// arbitrary addition, multiplication and variable division can fail.
func renewalTotalInt(x *Expression, b renewalBindings) bool {
	if renewalIntAtom(x, b) {
		return true
	}
	if _, ok := renewalLiteralInteger(x); ok {
		return true
	}
	if x == nil || x.Kind != BinaryExpression || !renewalIntAtom(x.Left, b) {
		return false
	}
	if n, ok := renewalLiteralInteger(x.Right); ok {
		return (x.Operator == OpAdd && n.Sign() == 0) || (x.Operator == OpDivide && n.Sign() != 0)
	}
	return x.Operator == OpSubtract && renewalRef(x.Left, b) && renewalRef(x.Right, b) && x.Left.Value == x.Right.Value
}
func renewalDisplay(x *Expression, b renewalBindings) bool {
	if x == nil {
		return false
	}
	if renewalTotalInt(x, b) {
		return true
	}
	if x.Kind == TextExpression {
		return len(x.Value) <= RenewalMaxLiteralText
	}
	if x.Kind == TextRealizationExpression {
		return renewalTotalInt(x.Right, b)
	}
	if x.Kind == BinaryExpression && x.Operator == OpAdd {
		literal := func(y *Expression) bool {
			return y != nil && y.Kind == TextExpression && len(y.Value) <= RenewalMaxLiteralText
		}
		rendering := func(y *Expression) bool {
			return y != nil && y.Kind == TextRealizationExpression && renewalTotalInt(y.Right, b)
		}
		return (literal(x.Left) && rendering(x.Right)) || (rendering(x.Left) && literal(x.Right))
	}
	return false
}
func renewalComparison(x *Expression, b renewalBindings) bool {
	if x == nil || x.Kind != BinaryExpression {
		return false
	}
	switch x.Operator {
	case OpEqual, OpNotEqual, OpGreater, OpGreaterEqual, OpLess, OpLessEqual:
		return renewalIntAtom(x.Left, b) && renewalIntAtom(x.Right, b)
	}
	return false
}
func renewalCost(x *Expression) int {
	if x == nil {
		return 0
	}
	return 1 + renewalCost(x.Left) + renewalCost(x.Right)
}
func renewalDep(x *Expression, b renewalBindings) bool {
	if x == nil {
		return false
	}
	return x.Kind == ObservationExpression || (x.Kind == ReferenceExpression && b[x.Value] != renewalIndependent) || renewalDep(x.Left, b) || renewalDep(x.Right, b)
}
func renewalIndependentInt(x *Expression, b renewalBindings) bool {
	if x == nil || renewalDep(x, b) {
		return false
	}
	if renewalIntAtom(x, b) {
		return true
	}
	if x.Kind == UnaryExpression && x.Operator == OpNegate {
		return renewalIndependentInt(x.Right, b)
	}
	if x.Kind != BinaryExpression {
		return false
	}
	switch x.Operator {
	case OpAdd, OpSubtract, OpMultiply, OpDivide, OpRemainder:
		return renewalIndependentInt(x.Left, b) && renewalIndependentInt(x.Right, b)
	}
	return false
}

func (v *semanticValidator) renewalReject(span Span, msg string) {
	v.fail(InvalidSemanticNode, span, "renewal preview: "+msg)
}
func (v *semanticValidator) renewalRefs(x *Expression, b renewalBindings) {
	if x == nil {
		return
	}
	if x.Kind == ReferenceExpression && b[x.Value] == renewalRetired {
		v.renewalReject(x.Span, "retired observation SIGIL cannot be used after renewal")
	}
	v.renewalRefs(x.Left, b)
	v.renewalRefs(x.Right, b)
}

// A branch must consist solely of total display instructions. Exact per-action
// charges are matched, not merely total cost, so remaining budget cannot
// select a different continuation after an otherwise equal branch.
func (v *semanticValidator) renewalBranch(body []Instruction, b renewalBindings) []int {
	costs := []int{}
	for _, i := range body {
		v.renewalRefs(i.Expression, b)
		if !renewalOrdinary(i) || i.Kind != Communication || !renewalDisplay(i.Expression, b) {
			v.renewalReject(i.Span, "decision branches require only total simulated SAY actions")
		}
		costs = append(costs, 1+renewalCost(i.Expression))
	}
	return costs
}
func (v *semanticValidator) renewalTarget(w *Undertaking, span Span) {
	if !renewalPlain(w) || len(w.Body) == 0 {
		v.renewalReject(span, "target requires an ordinary void WORK")
	}
	initial := w.Body[0]
	if !renewalOrdinary(initial) || initial.Kind != Establishment || !renewalObservation(initial.Expression) {
		v.renewalReject(span, "target must begin with ordinary OBSERVE memory.available")
	}
	b := renewalBindings{}
	for _, p := range w.Parameters {
		b[p.Name] = renewalIndependent
	}
	b[initial.Name] = renewalObserved
	// No target state escapes. Remaining instructions have fixed successful
	// accounting and no payload-dependent failure except governed host gates.
	for _, i := range w.Body[1:] {
		if !renewalOrdinary(i) {
			v.renewalReject(i.Span, "protected, contextual or lifetime effects excluded")
		}
		switch i.Kind {
		case Establishment:
			if !renewalTotalInt(i.Expression, b) {
				v.renewalReject(i.Span, "target binding must be a proven-total INTEGER expression")
			}
			if renewalDep(i.Expression, b) {
				b[i.Name] = renewalObserved
			} else {
				b[i.Name] = renewalIndependent
			}
		case Communication:
			if !renewalDisplay(i.Expression, b) {
				v.renewalReject(i.Span, "target SAY must be proven total")
			}
		case Conditional:
			if (len(i.Branches) != 1 && len(i.Branches) != 2) || (len(i.Branches) == 2 && i.Branches[1].Condition != nil) || !renewalComparison(i.Branches[0].Condition, b) {
				v.renewalReject(i.Span, "target decision requires one total INTEGER comparison and optional OTHERWISE")
			}
			l := v.renewalBranch(i.Branches[0].Body, b)
			// For a one-sided decision the private preview evaluates the same
			// total display checks and reserves the same historical slots on
			// both choices. The false choice publishes no event.
			if len(i.Branches) == 1 {
				continue
			}
			r := v.renewalBranch(i.Branches[1].Body, b)
			if !slices.Equal(l, r) {
				v.renewalReject(i.Span, "decision branches require equal per-action logical charges and count")
			}
		default:
			v.renewalReject(i.Span, "target operation not in qualified total subset")
		}
	}
}
func (v *semanticValidator) renewalMain(body []Instruction, b renewalBindings, loop bool, acquired *bool, targets map[string]bool) {
	for _, i := range body {
		if !renewalOrdinary(i) {
			v.renewalReject(i.Span, "protected, contextual, captured or lifetime effects excluded")
		}
		v.renewalRefs(i.Expression, b)
		switch i.Kind {
		case Establishment:
			if loop {
				v.renewalReject(i.Span, "loop-local establishment excluded")
			}
			if renewalObservation(i.Expression) {
				if *acquired {
					v.renewalReject(i.Span, "MAIN permits one initial observation")
				}
				*acquired = true
				b[i.Name] = renewalObserved
			} else if renewalTotalInt(i.Expression, b) || renewalIndependentInt(i.Expression, b) {
				if renewalDep(i.Expression, b) {
					b[i.Name] = renewalObserved
				} else {
					b[i.Name] = renewalIndependent
				}
			} else {
				v.renewalReject(i.Span, "binding must be ordinary INTEGER; observation-dependent expression must be total")
			}
		case Mutation:
			if b[i.Name] == renewalRetired {
				v.renewalReject(i.Span, "retired observation SIGIL cannot be mutated")
			}
			if b[i.Name] != renewalIndependent || !renewalIndependentInt(i.Expression, b) {
				v.renewalReject(i.Span, "only independent INTEGER mutation in MAIN")
			}
		case Communication:
			if !renewalDisplay(i.Expression, b) {
				v.renewalReject(i.Span, "MAIN SAY must be proven total")
			}
		case Suspension:
			if !renewalIndependentInt(i.Expression, b) {
				v.renewalReject(i.Span, "AWAIT requires observation-independent INTEGER duration")
			}
		case Invocation:
			if !*acquired {
				v.renewalReject(i.Span, "initial observation required before invocation")
			}
			for _, a := range i.Arguments {
				v.renewalRefs(a, b)
				if !renewalIndependentInt(a, b) {
					v.renewalReject(a.Span, "invocation argument must be independent INTEGER")
				}
			}
			if !targets[i.Name] {
				v.renewalTarget(v.works[i.Name], i.Span)
				targets[i.Name] = true
			}
			if i.RenewObservations {
				for k, d := range b {
					if d == renewalObserved {
						b[k] = renewalRetired
					}
				}
			}
		case Iteration:
			if loop || !renewalComparison(i.Expression, b) || renewalDep(i.Expression, b) {
				v.renewalReject(i.Span, "loop requires independent comparison; nested loops excluded")
			}
			n := copyRenewalBindings(b)
			a := *acquired
			v.renewalMain(i.Body, n, true, &a, targets)
			// A loop may execute zero or many times. A retirement on any
			// iteration forbids use after the loop and on the next iteration.
			for k, d := range n {
				if d == renewalRetired {
					b[k] = renewalRetired
				}
			}
			n = copyRenewalBindings(b)
			a = *acquired
			v.renewalMain(i.Body, n, true, &a, targets)
		default:
			v.renewalReject(i.Span, "MAIN operation outside bounded renewal profile")
		}
	}
}
func (v *semanticValidator) validateRenewalProfile(m *Manuscript) {
	if !HasRenewal(m) {
		return
	}
	targets := map[string]bool{}
	for _, w := range m.Works {
		if w.Name != "MAIN" && renewalIn(w.Body) {
			v.renewalReject(w.Span, "explicit renewal is allowed only directly in MAIN and its bounded loop")
		}
	}
	a := false
	v.renewalMain(v.works["MAIN"].Body, renewalBindings{}, false, &a, targets)
}
