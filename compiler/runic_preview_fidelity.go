package compiler

import (
	"crypto/sha256"
	"fmt"
	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
	"math/big"
)

// An independent consuming verifier. It never calls lowering, builds a second
// plan, trusts submitted slot numbers, or follows submitted jump destinations.
// The AST must be a freshly privately checked manuscript for the given source.
// Independent matching does not replace the existing exact-regeneration gate.
type r1Match struct {
	p          r1Plan
	pos, slots int
	names      []r1Name
}
type r1Name struct {
	name string
	slot int
}

func (v *r1Match) mismatch(reason string) error {
	return fmt.Errorf("R.1c source fidelity at operation %d: %s", v.pos, reason)
}
func (v *r1Match) consume(n r1Node, sp canonical.Span) error {
	if v.pos >= len(v.p.Code) || v.p.Code[v.pos] != n || v.p.Spans[v.pos] != sp {
		return v.mismatch("operation, operand or provenance mismatch")
	}
	v.pos++
	return nil
}
func (v *r1Match) simple(op r1Op, sp canonical.Span) error { return v.consume(r1Node{Op: op}, sp) }
func (v *r1Match) resolve(name string) (int, bool) {
	for i := len(v.names) - 1; i >= 0; i-- {
		if v.names[i].name == name {
			return v.names[i].slot, true
		}
	}
	return 0, false
}
func (v *r1Match) declare(name string) error {
	if _, ok := v.resolve(name); ok {
		return v.mismatch("duplicate visible binding")
	}
	v.names = append(v.names, r1Name{name, v.slots})
	v.slots++
	return nil
}
func (v *r1Match) expr(x *canonical.Expression, want string) error {
	if x == nil {
		return v.mismatch("nil operand")
	}
	if err := v.simple(r1Charge, x.Span); err != nil {
		return err
	}
	switch x.Kind {
	case canonical.IntegerExpression:
		// Independent mathematical parsing/normalization; no lowering helper.
		z, ok := new(big.Int).SetString(x.Value, 10)
		if !ok || z.BitLen() > 65536 || want != "INTEGER" {
			return v.mismatch("integer literal domain")
		}
		return v.consume(r1Node{Op: r1Literal, Literal: z.String()}, x.Span)
	case canonical.ReferenceExpression:
		slot, ok := v.resolve(x.Value)
		if !ok || want != "INTEGER" {
			return v.mismatch("reference identity/domain")
		}
		return v.consume(r1Node{Op: r1Load, Slot: slot}, x.Span)
	case canonical.UnaryExpression:
		if x.Operator != canonical.OpNegate || want != "INTEGER" {
			return v.mismatch("unary domain")
		}
		if err := v.expr(x.Right, "INTEGER"); err != nil {
			return err
		}
		return v.simple(r1Op(canonical.OpNegate), x.Span)
	case canonical.BinaryExpression:
		switch x.Operator {
		case canonical.OpAdd, canonical.OpSubtract, canonical.OpMultiply, canonical.OpDivide, canonical.OpRemainder:
			if want != "INTEGER" {
				return v.mismatch("arithmetic domain")
			}
		case canonical.OpEqual, canonical.OpNotEqual, canonical.OpLess, canonical.OpLessEqual, canonical.OpGreater, canonical.OpGreaterEqual:
			if want != "BOOLEAN" {
				return v.mismatch("comparison domain")
			}
		default:
			return v.mismatch("unsupported binary operation")
		}
		if err := v.expr(x.Left, "INTEGER"); err != nil {
			return err
		}
		if err := v.expr(x.Right, "INTEGER"); err != nil {
			return err
		}
		return v.simple(r1Op(x.Operator), x.Span)
	}
	return v.mismatch("expression kind")
}
func (v *r1Match) root(x *canonical.Expression, domain string) error {
	if x == nil {
		return v.mismatch("missing root")
	}
	if err := v.simple(r1Poll, x.Span); err != nil {
		return err
	}
	return v.expr(x, domain)
}

// Reserve only the position of a submitted branch record. Its eventual target
// is checked against the position reached by independent source traversal.
func (v *r1Match) edge(op r1Op, sp canonical.Span) (int, error) {
	i := v.pos
	if i >= len(v.p.Code) {
		return 0, v.mismatch("missing branch")
	}
	actual := v.p.Code[i]
	if err := v.consume(r1Node{Op: op, Target: actual.Target}, sp); err != nil {
		return 0, err
	}
	return i, nil
}
func (v *r1Match) target(i int) error {
	if v.p.Code[i].Target != v.pos || v.pos <= i {
		return v.mismatch("branch target does not match source extent")
	}
	return nil
}
func (v *r1Match) passage(body []canonical.Instruction) error {
	for _, in := range body {
		if err := v.simple(r1Charge, in.Span); err != nil {
			return err
		}
		switch in.Kind {
		case canonical.Establishment:
			if in.Invisible || in.Ephemeral || (in.Type != "" && in.Type != "INTEGER") {
				return v.mismatch("binding kind")
			}
			if err := v.root(in.Expression, "INTEGER"); err != nil {
				return err
			}
			if err := v.consume(r1Node{Op: r1Bind, Slot: v.slots}, in.Span); err != nil {
				return err
			}
			if err := v.declare(in.Name); err != nil {
				return err
			}
		case canonical.Mutation:
			slot, ok := v.resolve(in.Name)
			if !ok {
				return v.mismatch("mutation target identity")
			}
			if err := v.consume(r1Node{Op: r2MutationBegin, Slot: slot}, in.Span); err != nil {
				return err
			}
			if err := v.root(in.Expression, "INTEGER"); err != nil {
				return err
			}
			if err := v.consume(r1Node{Op: r2MutationCommit, Slot: slot}, in.Span); err != nil {
				return err
			}
		case canonical.Return:
			if err := v.simple(r1History, in.Span); err != nil {
				return err
			}
			if err := v.root(in.Expression, "INTEGER"); err != nil {
				return err
			}
			// Evaluator BESTOW invokes canonical value publication, including its
			// second historical check; this instruction cannot be bypassed by a jump.
			if err := v.simple(r1Return, in.Span); err != nil {
				return err
			}
		case canonical.Iteration:
			guard := v.pos
			if err := v.simple(r1Charge, in.Span); err != nil {
				return err
			}
			if err := v.simple(r1Poll, in.Span); err != nil {
				return err
			}
			if err := v.root(in.Expression, "BOOLEAN"); err != nil {
				return err
			}
			skip, err := v.edge(r1JumpFalse, in.Span)
			if err != nil {
				return err
			}
			level, first := len(v.names), v.slots
			if err := v.passage(in.Body); err != nil {
				return err
			}
			v.names = v.names[:level]
			if err := v.consume(r1Node{Op: r2ScopeExit, Slot: first, Target: v.slots}, in.Span); err != nil {
				return err
			}
			if err := v.consume(r1Node{Op: r2Back, Target: guard}, in.Span); err != nil {
				return err
			}
			if err := v.target(skip); err != nil {
				return err
			}
		case canonical.Conditional:
			for _, br := range in.Branches {
				if br.Condition != nil {
					if err := v.simple(r1Poll, br.Span); err != nil {
						return err
					}
				}
			}
			exits := make([]int, 0, len(in.Branches))
			for _, br := range in.Branches {
				skip := -1
				if br.Condition != nil {
					if err := v.simple(r1Poll, br.Span); err != nil {
						return err
					}
					if err := v.root(br.Condition, "BOOLEAN"); err != nil {
						return err
					}
					var err error
					skip, err = v.edge(r1JumpFalse, br.Span)
					if err != nil {
						return err
					}
				}
				level, first := len(v.names), v.slots
				if err := v.passage(br.Body); err != nil {
					return err
				}
				v.names = v.names[:level]
				if first != v.slots {
					if err := v.consume(r1Node{Op: r2ScopeExit, Slot: first, Target: v.slots}, br.Span); err != nil {
						return err
					}
				}
				exit, err := v.edge(r1Jump, br.Span)
				if err != nil {
					return err
				}
				exits = append(exits, exit)
				if skip >= 0 {
					if err := v.target(skip); err != nil {
						return err
					}
				}
			}
			for _, exit := range exits {
				if err := v.target(exit); err != nil {
					return err
				}
			}
		default:
			return v.mismatch("instruction outside R.1 scope")
		}
	}
	return nil
}
func r1Fidelity(source, name string, m *canonical.Manuscript, p r1Plan) error {
	v := r1Match{p: p}
	if m == nil || p.Source != sha256.Sum256([]byte(source)) || p.Work != name || name == "MAIN" || len(p.Code) != len(p.Spans) || len(p.Code) == 0 {
		return v.mismatch("source or plan identity")
	}
	var w *canonical.Undertaking
	for i := range m.Works {
		if m.Works[i].Name == name {
			w = &m.Works[i]
		}
	}
	if w == nil || w.ReturnType != "INTEGER" || w.Sealed || w.BroadContext || len(w.Context) != 0 || len(w.RequiredContext) != 0 || len(w.Parameters) != p.Parameters {
		return v.mismatch("WORK signature")
	}
	for _, p := range w.Parameters {
		if p.Type != "INTEGER" || p.ToAlter {
			return v.mismatch("parameter domain")
		}
		if err := v.declare(p.Name); err != nil {
			return err
		}
	}
	if err := v.passage(w.Body); err != nil {
		return err
	}
	if v.pos != len(p.Code) || v.slots != p.Slots {
		return v.mismatch("trailing operations or binding inventory")
	}
	return nil
}
