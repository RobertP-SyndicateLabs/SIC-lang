package compiler

import (
	"crypto/sha256"
	"fmt"
	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
	"reflect"
)

// Research-only supplemental verifier: independent AST obligation inventory
// plus forward-flow and exact loop-entry cycle-state checks. It is not
// a source equivalence verifier or an admission replacement.
type r1AuditEvent struct {
	Op   r1Op
	Span canonical.Span
}

func r1Structural(source string, m *canonical.Manuscript, p r1Plan) error {
	bad := func(s string) error { return fmt.Errorf("R.1 structural audit: %s", s) }
	if p.Source != sha256.Sum256([]byte(source)) || len(p.Code) != len(p.Spans) || len(p.Code) == 0 || len(p.Code) > 4096 || p.Slots < 0 || p.Slots > 512 || p.Parameters < 0 || p.Parameters > p.Slots {
		return bad("identity or research bounds")
	}
	var w *canonical.Undertaking
	for i := range m.Works {
		if m.Works[i].Name == p.Work {
			w = &m.Works[i]
		}
	}
	if w == nil || p.Parameters != len(w.Parameters) || w.ReturnType != "INTEGER" {
		return bad("signature")
	}
	allowed := map[canonical.Span]bool{}
	var expected []r1AuditEvent
	add := func(op r1Op, span canonical.Span) {
		allowed[span] = true
		expected = append(expected, r1AuditEvent{op, span})
	}
	var expression func(*canonical.Expression)
	expression = func(x *canonical.Expression) {
		add(r1Charge, x.Span)
		if x.Left != nil {
			expression(x.Left)
		}
		if x.Right != nil {
			expression(x.Right)
		}
	}
	root := func(x *canonical.Expression) { add(r1Poll, x.Span); expression(x) }
	decls := 0
	var walk func([]canonical.Instruction) error
	walk = func(body []canonical.Instruction) error {
		for _, in := range body {
			add(r1Charge, in.Span)
			switch in.Kind {
			case canonical.Establishment:
				root(in.Expression)
				decls++
			case canonical.Mutation:
				add(r2MutationBegin, in.Span)
				root(in.Expression)
				add(r2MutationCommit, in.Span)
			case canonical.Return:
				add(r1History, in.Span)
				root(in.Expression)
				add(r1Return, in.Span)
			case canonical.Iteration:
				add(r1Charge, in.Span)
				add(r1Poll, in.Span)
				root(in.Expression)
				if err := walk(in.Body); err != nil {
					return err
				}
				add(r2ScopeExit, in.Span)
				add(r2Back, in.Span)
			case canonical.Conditional:
				for _, br := range in.Branches {
					allowed[br.Span] = true
					if br.Condition != nil {
						add(r1Poll, br.Span)
					}
				}
				for _, br := range in.Branches {
					if br.Condition != nil {
						add(r1Poll, br.Span)
						root(br.Condition)
					}
					first := decls
					if err := walk(br.Body); err != nil {
						return err
					}
					if first != decls {
						add(r2ScopeExit, br.Span)
					}
				}
			default:
				return bad("unsupported instruction")
			}
		}
		return nil
	}
	if err := walk(w.Body); err != nil {
		return err
	}
	var actual []r1AuditEvent
	seen := make([]bool, p.Slots)
	for i := 0; i < p.Parameters; i++ {
		seen[i] = true
	}
	for pc, n := range p.Code {
		sp := p.Spans[pc]
		if !allowed[sp] || sp.Start.Offset < 0 || sp.End.Offset > len(source) || sp.End.Offset <= sp.Start.Offset {
			return bad("provenance")
		}
		switch n.Op {
		case r1Charge, r1Poll, r1History, r1Return:
			actual = append(actual, r1AuditEvent{n.Op, sp})
		case r2MutationBegin, r2MutationCommit:
			if n.Slot < 0 || n.Slot >= p.Slots {
				return bad("mutation slot range")
			}
			actual = append(actual, r1AuditEvent{n.Op, sp})
		case r1Literal:
			if x, err := parseInteger(n.Literal); err != nil || x.String() != n.Literal {
				return bad("constant domain")
			}
		case r1Load:
			if n.Slot < 0 || n.Slot >= p.Slots {
				return bad("slot range")
			}
		case r1Bind:
			if n.Slot < 0 || n.Slot >= p.Slots || seen[n.Slot] {
				return bad("immutable slot identity")
			}
			seen[n.Slot] = true
		case r2ScopeExit:
			if n.Slot < p.Parameters || n.Target < n.Slot || n.Target > p.Slots {
				return bad("scope range")
			}
			actual = append(actual, r1AuditEvent{n.Op, sp})
		case r2Back:
			if n.Target < 0 || n.Target >= pc || p.Code[n.Target].Op != r1Charge || p.Spans[n.Target] != sp {
				return bad("backward destination")
			}
			actual = append(actual, r1AuditEvent{n.Op, sp})
		case r1Jump, r1JumpFalse:
			if n.Target <= pc || n.Target > len(p.Code) {
				return bad("forward destination")
			}
		case r1Op(canonical.OpAdd), r1Op(canonical.OpSubtract), r1Op(canonical.OpMultiply), r1Op(canonical.OpDivide), r1Op(canonical.OpRemainder), r1Op(canonical.OpNegate), r1Op(canonical.OpEqual), r1Op(canonical.OpNotEqual), r1Op(canonical.OpLess), r1Op(canonical.OpLessEqual), r1Op(canonical.OpGreater), r1Op(canonical.OpGreaterEqual):
		default:
			return bad("operation domain")
		}
	}
	if !reflect.DeepEqual(actual, expected) {
		return bad("ordered source obligations")
	}
	for _, ok := range seen {
		if !ok {
			return bad("undeclared slot")
		}
	}
	type state struct {
		depth, mutation int
		cond, history   bool
		init            []bool
	}
	states := make([]*state, len(p.Code)+1)
	initial := &state{init: make([]bool, p.Slots), mutation: -1}
	for i := 0; i < p.Parameters; i++ {
		initial.init[i] = true
	}
	states[0] = initial
	merge := func(pc int, s state) error {
		if old := states[pc]; old != nil {
			if old.depth != s.depth || old.cond != s.cond || old.history != s.history || old.mutation != s.mutation {
				return bad("inconsistent join")
			}
			if !reflect.DeepEqual(old.init, s.init) {
				return bad("inconsistent live bindings at join")
			}
		} else {
			s.init = append([]bool(nil), s.init...)
			states[pc] = &s
		}
		return nil
	}
	returns := 0
	for pc, n := range p.Code {
		prev := states[pc]
		if prev == nil {
			continue
		}
		s := *prev
		s.init = append([]bool(nil), prev.init...)
		if s.mutation >= 0 && (n.Op == r1Jump || n.Op == r2Back || n.Op == r2ScopeExit || n.Op == r1JumpFalse || n.Op == r1Return || n.Op == r1Bind || n.Op == r1History) {
			return bad("interrupted mutation")
		}
		if s.cond && n.Op != r1JumpFalse {
			return bad("unconsumed BOOLEAN")
		}
		pop := func(k int) bool {
			if s.depth < k {
				return false
			}
			s.depth -= k
			return true
		}
		switch n.Op {
		case r1Charge, r1Poll:
		case r1History:
			if s.history {
				return bad("duplicated history")
			}
			s.history = true
		case r1Literal:
			s.depth++
		case r1Load:
			if !s.init[n.Slot] {
				return bad("uninitialized or escaped binding")
			}
			s.depth++
		case r1Bind:
			if s.init[n.Slot] || !pop(1) || s.depth != 0 || s.history {
				return bad("binding stack")
			}
			s.init[n.Slot] = true
		case r2MutationBegin:
			if !s.init[n.Slot] || s.depth != 0 || s.history || s.mutation != -1 {
				return bad("mutation begin")
			}
			s.mutation = n.Slot
		case r2MutationCommit:
			if !s.init[n.Slot] || !pop(1) || s.depth != 0 || s.history || s.mutation != n.Slot {
				return bad("mutation commit")
			}
			s.mutation = -1
		case r1Op(canonical.OpNegate):
			if s.depth < 1 {
				return bad("negation underflow")
			}
		case r1Op(canonical.OpAdd), r1Op(canonical.OpSubtract), r1Op(canonical.OpMultiply), r1Op(canonical.OpDivide), r1Op(canonical.OpRemainder):
			if !pop(2) {
				return bad("integer underflow")
			}
			s.depth++
		case r1Op(canonical.OpEqual), r1Op(canonical.OpNotEqual), r1Op(canonical.OpLess), r1Op(canonical.OpLessEqual), r1Op(canonical.OpGreater), r1Op(canonical.OpGreaterEqual):
			if !pop(2) || s.depth != 0 {
				return bad("comparison stack")
			}
			s.cond = true
		case r1JumpFalse:
			if !s.cond || s.depth != 0 || s.history {
				return bad("branch operand")
			}
			s.cond = false
			if err := merge(n.Target, s); err != nil {
				return err
			}
		case r2ScopeExit:
			if s.depth != 0 || s.history || s.mutation != -1 {
				return bad("scope exit stack")
			}
			for i := n.Slot; i < n.Target; i++ {
				s.init[i] = false
			}
		case r2Back:
			// Forward predecessors have already been processed. A cycle is
			// accepted only if its state exactly reproduces the entry state.
			// No fixed point is inferred from a weaker intersection.
			if s.depth != 0 || s.history || s.mutation != -1 || states[n.Target] == nil || !reflect.DeepEqual(*states[n.Target], s) {
				return bad("cycle state mismatch")
			}
			continue
		case r1Jump:
			if s.depth != 0 || s.history {
				return bad("jump stack")
			}
			if err := merge(n.Target, s); err != nil {
				return err
			}
			continue
		case r1Return:
			if !s.history || !pop(1) || s.depth != 0 {
				return bad("return obligations")
			}
			returns++
			continue
		}
		if err := merge(pc+1, s); err != nil {
			return err
		}
	}
	if states[len(p.Code)] != nil || returns == 0 {
		return bad("reachable fallthrough")
	}
	return nil
}
