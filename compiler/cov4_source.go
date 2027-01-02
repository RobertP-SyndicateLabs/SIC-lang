// COV.4 producer and independent consuming matcher for the opt-in nested preview.
package compiler

import (
	"fmt"
	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
	"math/big"
)

type cov4Builder struct {
	p       r1Plan
	targets map[string]int
	works   []canonical.Undertaking
	types   []string
	ret     string
}

func (b *cov4Builder) emit(op r1Op, span canonical.Span, slot int, literal string) int {
	i := len(b.p.Code)
	b.p.Code = append(b.p.Code, r1Node{Op: op, Slot: slot, Literal: literal})
	b.p.Spans = append(b.p.Spans, span)
	return i
}
func (b *cov4Builder) expr(x *canonical.Expression, env map[string]int) (string, error) {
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
	case canonical.BooleanExpression:
		switch x.Value {
		case "FALSE":
			b.emit(cov3bFalse, x.Span, 0, "")
		case "TRUE":
			b.emit(cov3bTrue, x.Span, 0, "")
		default:
			return "", r1Unsupported{"BOOLEAN atom"}
		}
		return "BOOLEAN", nil
	case canonical.ReferenceExpression:
		id, ok := env[x.Value]
		if !ok {
			return "", r1Unsupported{"nonlocal reference"}
		}
		b.emit(r1Load, x.Span, id, "")
		return b.types[id], nil
	case canonical.UnaryExpression:
		if x.Operator == canonical.OpNot {
			operand, err := b.expr(x.Right, env)
			if err != nil {
				return "", err
			}
			if operand != "BOOLEAN" {
				return "", r1Unsupported{"NOT operand"}
			}
			b.emit(cov3bNot, x.Span, 0, "")
			return "BOOLEAN", nil
		}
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
		if x.Operator == canonical.OpAnd || x.Operator == canonical.OpOr {
			operand, err := b.expr(x.Left, env)
			if err != nil {
				return "", err
			}
			if operand != "BOOLEAN" {
				return "", r1Unsupported{"logical left operand"}
			}
			op := cov3bAnd
			if x.Operator == canonical.OpOr {
				op = cov3bOr
			}
			skip := b.emit(op, x.Span, 0, "")
			operand, err = b.expr(x.Right, env)
			if err != nil {
				return "", err
			}
			if operand != "BOOLEAN" {
				return "", r1Unsupported{"logical right operand"}
			}
			b.p.Code[skip].Target = len(b.p.Code)
			return "BOOLEAN", nil
		}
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
		if (left != "INTEGER" || right != "INTEGER") && !(left == "BOOLEAN" && right == "BOOLEAN" && (x.Operator == canonical.OpEqual || x.Operator == canonical.OpNotEqual)) {
			break
		}
		b.emit(r1Op(x.Operator), x.Span, 0, "")
		return domain, nil
	}
	return "", r1Unsupported{"expression " + string(x.Kind) + "/" + x.Operator}
}
func (b *cov4Builder) rooted(x *canonical.Expression, env map[string]int, want string) error {
	b.emit(r1Poll, x.Span, 0, "")
	got, err := b.expr(x, env)
	if err != nil {
		return err
	}
	if want != "" && got != want {
		return r1Unsupported{"expression domain " + got}
	}
	return nil
}
func (b *cov4Builder) body(body []canonical.Instruction, env map[string]int) error {
	for _, in := range body {
		if in.Invisible || in.Ephemeral || in.BroadContext || in.Seal != nil || len(in.Context) > 0 {
			return cov4Bad("protected/context/temporary")
		}
		b.emit(r1Charge, in.Span, 0, "")
		switch in.Kind {
		case canonical.Establishment:
			if in.Invisible || in.Ephemeral || (in.Type != "" && !cov4Domain(in.Type)) {
				return r1Unsupported{"binding kind"}
			}
			b.emit(r1Poll, in.Expression.Span, 0, "")
			domain, err := b.expr(in.Expression, env)
			if err != nil {
				return err
			}
			if in.Type != "" && in.Type != domain {
				return cov4Bad("binding type")
			}
			b.types = append(b.types, domain)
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
			if err := b.rooted(in.Expression, env, b.types[slot]); err != nil {
				return err
			}
			b.emit(r2MutationCommit, in.Span, slot, "")
		case canonical.Return:
			b.emit(r1History, in.Span, 0, "")
			if err := b.rooted(in.Expression, env, b.ret); err != nil {
				return err
			}
			b.emit(r1Return, in.Span, 0, "")
		case canonical.Invocation:
			target, ok := b.targets[in.Name]
			if !ok {
				return cov4Bad("unknown target")
			}
			capture := 0
			if in.Capture != "" {
				if _, exists := env[in.Capture]; exists {
					return cov4Bad("capture collision")
				}
				capture = b.p.Slots + 1
			}
			start := b.emit(cov4Precheck, in.Span, capture, "")
			b.p.Code[start].Target = len(in.Arguments)
			for j, arg := range in.Arguments {
				if err := b.rooted(arg, env, b.works[target].Parameters[j].Type); err != nil {
					return err
				}
				stage := b.emit(cov4Stage, arg.Span, start, "")
				b.p.Code[stage].Target = j
			}
			enter := b.emit(cov4Enter, in.Span, target, "")
			b.p.Code[enter].Target = enter + 1
			b.emit(cov4Restore, in.Span, start, "")
			b.emit(cov4Post, in.Span, start, "")
			finish := b.emit(cov4Finish, in.Span, start, "")
			b.p.Code[finish].Target = capture
			if capture != 0 {
				env[in.Capture] = b.p.Slots
				b.types = append(b.types, b.works[target].ReturnType)
				b.p.Slots++
			}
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

type cov4Match struct {
	p          r1Plan
	pos, slots int
	names      []r1Name
	targets    map[string]int
	edges      []int
	types      []string
	works      []canonical.Undertaking
	ret        string
}

func (v *cov4Match) mismatch(reason string) error {
	return fmt.Errorf("R.1c source fidelity at operation %d: %s", v.pos, reason)
}
func (v *cov4Match) consume(n r1Node, sp canonical.Span) error {
	if v.pos >= len(v.p.Code) || v.p.Code[v.pos] != n || v.p.Spans[v.pos] != sp {
		return v.mismatch("operation, operand or provenance mismatch")
	}
	v.pos++
	return nil
}
func (v *cov4Match) simple(op r1Op, sp canonical.Span) error { return v.consume(r1Node{Op: op}, sp) }
func (v *cov4Match) resolve(name string) (int, bool) {
	for i := len(v.names) - 1; i >= 0; i-- {
		if v.names[i].name == name {
			return v.names[i].slot, true
		}
	}
	return 0, false
}
func (v *cov4Match) declare(name, domain string) error {
	if v.slots >= len(v.types) || v.types[v.slots] != domain || !cov4Domain(domain) {
		return v.mismatch("declared slot type")
	}
	if _, ok := v.resolve(name); ok {
		return v.mismatch("duplicate visible binding")
	}
	v.names = append(v.names, r1Name{name, v.slots})
	v.slots++
	return nil
}
func (v *cov4Match) expr(x *canonical.Expression, want string) error {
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
	case canonical.BooleanExpression:
		if want != "BOOLEAN" {
			return v.mismatch("BOOLEAN literal domain")
		}
		if x.Value == "TRUE" {
			return v.simple(cov3bTrue, x.Span)
		}
		if x.Value == "FALSE" {
			return v.simple(cov3bFalse, x.Span)
		}
		return v.mismatch("BOOLEAN literal spelling")
	case canonical.ReferenceExpression:
		slot, ok := v.resolve(x.Value)
		if !ok || want != v.types[slot] {
			return v.mismatch("reference identity/domain")
		}
		return v.consume(r1Node{Op: r1Load, Slot: slot}, x.Span)
	case canonical.UnaryExpression:
		if x.Operator == canonical.OpNot {
			if want != "BOOLEAN" {
				return v.mismatch("logical negation domain")
			}
			if err := v.expr(x.Right, "BOOLEAN"); err != nil {
				return err
			}
			return v.simple(cov3bNot, x.Span)
		}
		if x.Operator != canonical.OpNegate || want != "INTEGER" {
			return v.mismatch("unary domain")
		}
		if err := v.expr(x.Right, "INTEGER"); err != nil {
			return err
		}
		return v.simple(r1Op(canonical.OpNegate), x.Span)
	case canonical.BinaryExpression:
		switch x.Operator {
		case canonical.OpAnd, canonical.OpOr:
			if want != "BOOLEAN" {
				return v.mismatch("logical composition domain")
			}
			if err := v.expr(x.Left, "BOOLEAN"); err != nil {
				return err
			}
			expected := cov3bOr
			if x.Operator == canonical.OpAnd {
				expected = cov3bAnd
			}
			edge, err := v.edge(expected, x.Span)
			if err != nil {
				return err
			}
			if err := v.expr(x.Right, "BOOLEAN"); err != nil {
				return err
			}
			return v.target(edge)
		}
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
		operand := "INTEGER"
		if x.Operator == canonical.OpEqual || x.Operator == canonical.OpNotEqual {
			// Independently infer the checked left operand domain from source.
			if v.sourceDomain(x.Left) == "BOOLEAN" {
				operand = "BOOLEAN"
			}
		}
		if err := v.expr(x.Left, operand); err != nil {
			return err
		}
		if err := v.expr(x.Right, operand); err != nil {
			return err
		}
		return v.simple(r1Op(x.Operator), x.Span)
	}
	return v.mismatch("expression kind")
}
func (v *cov4Match) root(x *canonical.Expression, domain string) error {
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
func (v *cov4Match) edge(op r1Op, sp canonical.Span) (int, error) {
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
func (v *cov4Match) target(i int) error {
	if v.p.Code[i].Target != v.pos || v.pos <= i {
		return v.mismatch("branch target does not match source extent")
	}
	return nil
}
func (v *cov4Match) passage(body []canonical.Instruction) error {
	for _, in := range body {
		if err := v.simple(r1Charge, in.Span); err != nil {
			return err
		}
		if in.Invisible || in.Ephemeral || in.BroadContext || in.Seal != nil || len(in.Context) > 0 {
			return v.mismatch("protected/context/temporary")
		}
		switch in.Kind {
		case canonical.Establishment:
			if in.Invisible || in.Ephemeral || (in.Type != "" && !cov4Domain(in.Type)) {
				return v.mismatch("binding kind")
			}
			domain := v.sourceDomain(in.Expression)
			if !cov4Domain(domain) || in.Type != "" && in.Type != domain {
				return v.mismatch("binding domain")
			}
			if err := v.root(in.Expression, domain); err != nil {
				return err
			}
			if err := v.consume(r1Node{Op: r1Bind, Slot: v.slots}, in.Span); err != nil {
				return err
			}
			if err := v.declare(in.Name, domain); err != nil {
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
			if err := v.root(in.Expression, v.types[slot]); err != nil {
				return err
			}
			if err := v.consume(r1Node{Op: r2MutationCommit, Slot: slot}, in.Span); err != nil {
				return err
			}
		case canonical.Return:
			if err := v.simple(r1History, in.Span); err != nil {
				return err
			}
			if err := v.root(in.Expression, v.ret); err != nil {
				return err
			}
			// Evaluator BESTOW invokes canonical value publication, including its
			// second historical check; this instruction cannot be bypassed by a jump.
			if err := v.simple(r1Return, in.Span); err != nil {
				return err
			}
		case canonical.Invocation:
			target, present := v.targets[in.Name]
			if !present {
				return v.mismatch("call declaration absent")
			}
			capSlot := 0
			if in.Capture != "" {
				if _, exists := v.resolve(in.Capture); exists {
					return v.mismatch("capture exists")
				}
				capSlot = v.slots + 1
			}
			anchor := v.pos
			if err := v.consume(r1Node{Op: cov4Precheck, Slot: capSlot, Target: len(in.Arguments)}, in.Span); err != nil {
				return err
			}
			for argIndex, expr := range in.Arguments {
				if err := v.root(expr, v.works[target].Parameters[argIndex].Type); err != nil {
					return err
				}
				if err := v.consume(r1Node{Op: cov4Stage, Slot: anchor, Target: argIndex}, expr.Span); err != nil {
					return err
				}
			}
			if err := v.consume(r1Node{Op: cov4Enter, Slot: target, Target: v.pos + 1}, in.Span); err != nil {
				return err
			}
			if err := v.consume(r1Node{Op: cov4Restore, Slot: anchor}, in.Span); err != nil {
				return err
			}
			if err := v.consume(r1Node{Op: cov4Post, Slot: anchor}, in.Span); err != nil {
				return err
			}
			if err := v.consume(r1Node{Op: cov4Finish, Slot: anchor, Target: capSlot}, in.Span); err != nil {
				return err
			}
			if capSlot != 0 {
				if err := v.declare(in.Capture, v.works[target].ReturnType); err != nil {
					return err
				}
			}
			v.edges = append(v.edges, target)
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

// Domain inference for the independent consumer, not the producer.
// Malformed expressions fail at the recursive matching gate below.
func (v *cov4Match) sourceDomain(x *canonical.Expression) string {
	if x == nil {
		return ""
	}
	switch x.Kind {
	case canonical.ReferenceExpression:
		id, ok := v.resolve(x.Value)
		if ok {
			return v.types[id]
		}
	case canonical.IntegerExpression:
		return "INTEGER"
	case canonical.BooleanExpression:
		return "BOOLEAN"
	case canonical.UnaryExpression:
		if x.Operator == canonical.OpNot {
			return "BOOLEAN"
		}
		if x.Operator == canonical.OpNegate {
			return "INTEGER"
		}
	case canonical.BinaryExpression:
		switch x.Operator {
		case canonical.OpAnd, canonical.OpOr, canonical.OpEqual, canonical.OpNotEqual, canonical.OpLess, canonical.OpLessEqual, canonical.OpGreater, canonical.OpGreaterEqual:
			return "BOOLEAN"
		case canonical.OpAdd, canonical.OpSubtract, canonical.OpMultiply, canonical.OpDivide, canonical.OpRemainder:
			return "INTEGER"
		}
	}
	return ""
}
