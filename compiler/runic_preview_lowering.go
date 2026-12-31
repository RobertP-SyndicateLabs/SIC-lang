package compiler

// Opt-in preview: pinned R.2b lowering, not the default executor.
import (
	"crypto/sha256"
	"fmt"
	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
	"reflect"
)

type r1Op string

const (
	r1Charge         r1Op = "charge"
	r1Poll           r1Op = "lifetime"
	r1History        r1Op = "historical-publication"
	r1Literal        r1Op = "integer"
	r1Load           r1Op = "read-binding"
	r1Bind           r1Op = "establish-binding"
	r2MutationBegin  r1Op = "mutation-begin"
	r2MutationCommit r1Op = "mutation-commit"
	r2Back           r1Op = "repeat-back"
	r2ScopeExit      r1Op = "scope-exit"
	r1JumpFalse      r1Op = "branch-false"
	r1Jump           r1Op = "jump"
	r1Return         r1Op = "bestow"
)

type r1Node struct {
	Op           r1Op
	Slot, Target int
	Literal      string
}
type r1Plan struct {
	Parameters int
	Slots      int
	Code       []r1Node
	Spans      []canonical.Span
	Source     [32]byte
	Work       string
}
type r1Unsupported struct{ reason string }

func (e r1Unsupported) Error() string { return "R.1 unsupported: " + e.reason }

type r1Builder struct{ p r1Plan }

func (b *r1Builder) emit(op r1Op, span canonical.Span, slot int, literal string) int {
	i := len(b.p.Code)
	b.p.Code = append(b.p.Code, r1Node{Op: op, Slot: slot, Literal: literal})
	b.p.Spans = append(b.p.Spans, span)
	return i
}
func (b *r1Builder) expr(x *canonical.Expression, env map[string]int) (string, error) {
	if x == nil {
		return "", r1Unsupported{"missing expression"}
	}
	b.emit(r1Charge, x.Span, 0, "")
	switch x.Kind {
	case canonical.IntegerExpression:
		n, err := parseInteger(x.Value)
		if err != nil {
			return "", err
		}
		b.emit(r1Literal, x.Span, 0, n.String())
		return "INTEGER", nil
	case canonical.ReferenceExpression:
		id, ok := env[x.Value]
		if !ok {
			return "", r1Unsupported{"nonlocal reference"}
		}
		b.emit(r1Load, x.Span, id, "")
		return "INTEGER", nil
	case canonical.UnaryExpression:
		if x.Operator != canonical.OpNegate {
			break
		}
		domain, err := b.expr(x.Right, env)
		if err != nil {
			return "", err
		}
		if domain != "INTEGER" {
			break
		}
		b.emit(r1Op(x.Operator), x.Span, 0, "")
		return "INTEGER", nil
	case canonical.BinaryExpression:
		domain := "INTEGER"
		switch x.Operator {
		case canonical.OpAdd, canonical.OpSubtract, canonical.OpMultiply, canonical.OpDivide, canonical.OpRemainder:
		case canonical.OpEqual, canonical.OpNotEqual, canonical.OpLess, canonical.OpLessEqual, canonical.OpGreater, canonical.OpGreaterEqual:
			domain = "BOOLEAN"
		default:
			return "", r1Unsupported{"operator " + x.Operator}
		}
		left, err := b.expr(x.Left, env)
		if err != nil {
			return "", err
		}
		right, err := b.expr(x.Right, env)
		if err != nil {
			return "", err
		}
		if left != "INTEGER" || right != "INTEGER" {
			break
		}
		b.emit(r1Op(x.Operator), x.Span, 0, "")
		return domain, nil
	}
	return "", r1Unsupported{"expression " + string(x.Kind) + "/" + x.Operator}
}
func (b *r1Builder) rooted(x *canonical.Expression, env map[string]int, want string) error {
	b.emit(r1Poll, x.Span, 0, "")
	got, err := b.expr(x, env)
	if err != nil {
		return err
	}
	if got != want {
		return r1Unsupported{"expression domain " + got}
	}
	return nil
}
func (b *r1Builder) body(body []canonical.Instruction, env map[string]int) error {
	for _, in := range body {
		b.emit(r1Charge, in.Span, 0, "")
		switch in.Kind {
		case canonical.Establishment:
			if in.Invisible || in.Ephemeral || (in.Type != "" && in.Type != "INTEGER") {
				return r1Unsupported{"binding kind"}
			}
			if err := b.rooted(in.Expression, env, "INTEGER"); err != nil {
				return err
			}
			slot := b.p.Slots
			b.p.Slots++
			env[in.Name] = slot
			b.emit(r1Bind, in.Span, slot, "")
		case canonical.Mutation:
			slot, ok := env[in.Name]
			if !ok {
				return r1Unsupported{"nonlocal mutation"}
			}
			b.emit(r2MutationBegin, in.Span, slot, "")
			if err := b.rooted(in.Expression, env, "INTEGER"); err != nil {
				return err
			}
			b.emit(r2MutationCommit, in.Span, slot, "")
		case canonical.Return:
			b.emit(r1History, in.Span, 0, "")
			if err := b.rooted(in.Expression, env, "INTEGER"); err != nil {
				return err
			}
			b.emit(r1Return, in.Span, 0, "")
		case canonical.Iteration:
			// Instruction entry was charged above; the back edge excludes it.
			guard := b.emit(r1Charge, in.Span, 0, "")
			b.emit(r1Poll, in.Span, 0, "")
			if err := b.rooted(in.Expression, env, "BOOLEAN"); err != nil {
				return err
			}
			skip := b.emit(r1JumpFalse, in.Span, 0, "")
			first := b.p.Slots
			child := make(map[string]int, len(env))
			for k, v := range env {
				child[k] = v
			}
			if err := b.body(in.Body, child); err != nil {
				return err
			}
			// Include every declaration in the body, including nested scopes.
			exit := b.emit(r2ScopeExit, in.Span, first, "")
			b.p.Code[exit].Target = b.p.Slots
			back := b.emit(r2Back, in.Span, 0, "")
			b.p.Code[back].Target = guard
			b.p.Code[skip].Target = len(b.p.Code)
		case canonical.Conditional:
			// Ordinary canonical control preflights ALL nonempty guards.
			for _, branch := range in.Branches {
				if branch.Condition != nil {
					b.emit(r1Poll, branch.Span, 0, "")
				}
			}
			var exits []int
			for _, branch := range in.Branches {
				next := -1
				if branch.Condition != nil {
					b.emit(r1Poll, branch.Span, 0, "")
					if err := b.rooted(branch.Condition, env, "BOOLEAN"); err != nil {
						return err
					}
					next = b.emit(r1JumpFalse, branch.Span, 0, "")
				}
				child := make(map[string]int, len(env))
				for k, v := range env {
					child[k] = v
				}
				first := b.p.Slots
				if err := b.body(branch.Body, child); err != nil {
					return err
				}
				if first != b.p.Slots {
					exit := b.emit(r2ScopeExit, branch.Span, first, "")
					b.p.Code[exit].Target = b.p.Slots
				}
				exits = append(exits, b.emit(r1Jump, branch.Span, 0, ""))
				if next >= 0 {
					b.p.Code[next].Target = len(b.p.Code)
				}
			}
			for _, i := range exits {
				b.p.Code[i].Target = len(b.p.Code)
			}
		default:
			return r1Unsupported{"instruction " + string(in.Kind)}
		}
	}
	return nil
}
func r1Lower(source, file, name string) (*canonical.Manuscript, r1Plan, error) {
	m, err := canonical.Check(source, file)
	if err != nil {
		return nil, r1Plan{}, err
	}
	return r1LowerChecked(source, name, m)
}

// This is called only with private source-checked trees in R.1c research.
func r1LowerChecked(source, name string, m *canonical.Manuscript) (*canonical.Manuscript, r1Plan, error) {
	if canonical.HasRenewal(m) {
		return nil, r1Plan{}, r1Unsupported{"renewal manuscript"}
	}
	var work *canonical.Undertaking
	for i := range m.Works {
		if m.Works[i].Name == name {
			work = &m.Works[i]
		}
	}
	// A missing host-selected name is not a present but unsupported WORK.
	// CHECK already succeeded; there is no source invocation span to diagnose.
	if work == nil {
		return nil, r1Plan{}, fmt.Errorf("WORK %q not found", name)
	}
	if name == "MAIN" || work.ReturnType != "INTEGER" || work.Sealed || work.BroadContext || len(work.Context) != 0 || len(work.RequiredContext) != 0 {
		return nil, r1Plan{}, r1Unsupported{"WORK signature"}
	}
	b := r1Builder{p: r1Plan{Source: sha256.Sum256([]byte(source)), Work: name, Parameters: len(work.Parameters), Slots: len(work.Parameters)}}
	env := map[string]int{}
	for i, p := range work.Parameters {
		if p.Type != "INTEGER" || p.ToAlter {
			return nil, r1Plan{}, r1Unsupported{"parameter kind"}
		}
		env[p.Name] = i
	}
	if err := b.body(work.Body, env); err != nil {
		return nil, r1Plan{}, err
	}
	return m, b.p, nil
}

// Verification is deliberately exact regeneration from privately checked source,
// not a general IR verifier or authorization for caller-edited executable plans.
func r1VerifyOwned(source, file, name string, p r1Plan) (*canonical.Manuscript, r1Plan, error) {
	m, want, err := r1Lower(source, file, name)
	if err != nil {
		return nil, r1Plan{}, err
	}
	if !reflect.DeepEqual(want, p) {
		return nil, r1Plan{}, fmt.Errorf("R.1 invalid or stale plan")
	}
	return m, want, nil
}
