// COV.4 numeric execution for explicitly admitted nested WORK plans.
package compiler

import (
	"fmt"
	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

type cov4Plan struct {
	root      *canonical.Undertaking
	streams   map[*canonical.Undertaking]cov4Work
	targets   map[int]*canonical.Undertaking
	constants map[*canonical.Undertaking][]sicInteger
}
type cov4Pending struct {
	anchor       int
	capture      uint32
	args         []canonicalArgument
	arity, phase int
	result       canonicalResult
}

func cov4Prepare(src, file, name string) (*cov4Plan, error) {
	b, err := cov4Produce(src, file, name)
	if err != nil {
		return nil, err
	}
	b, err = cov4Admit(src, file, name, b)
	if err != nil {
		return nil, err
	}
	m, err := canonical.Check(src, file)
	if err != nil {
		return nil, err
	}
	p := &cov4Plan{streams: map[*canonical.Undertaking]cov4Work{}, targets: map[int]*canonical.Undertaking{}, constants: map[*canonical.Undertaking][]sicInteger{}}
	for _, w := range b.Works {
		target := &m.Works[w.ID]
		p.targets[w.ID] = target
		p.streams[target] = w
		v := make([]sicInteger, len(w.Code))
		for i, r := range w.Code {
			if r.Kind == 4 {
				n, err := parseInteger(w.Constants[i])
				if err != nil {
					return nil, err
				}
				v[i] = n
			}
		}
		p.constants[target] = v
	}
	p.root = p.targets[b.Root]
	return p, nil
}
func (p *cov4Plan) execute(e *canonicalExecutor, work *canonical.Undertaking, frame *canonicalFrame) canonicalResult {
	stream, exists := p.streams[work]
	if !exists {
		panic("unadmitted work")
	}
	var pending *cov4Pending
	slots := make([]sicValue, stream.Slots)
	live := make([]bool, stream.Slots)
	load := func(i int) sicValue {
		if !live[i] {
			panic("uninitialized typed slot")
		}
		return slots[i]
	}
	bind := func(i int, v sicValue) {
		if live[i] || !canonicalValueMatches(v, stream.Types[i]) {
			panic("typed bind invariant")
		}
		slots[i] = v
		live[i] = true
	}
	for i, param := range work.Parameters {
		entry, ok, protected := readSigilBinding(frame.sigils, param.Name)
		if !ok || protected || entry.canonical == nil || entry.canonical.observation != nil {
			panic("typed parameter authority")
		}
		bind(i, *entry.canonical)
	}
	stack := make([]sicValue, 0, 16)
	pop := func() sicValue { v := stack[len(stack)-1]; stack = stack[:len(stack)-1]; return v }
	isTrue := func(v sicValue) bool {
		b, ok := v.asBoolean()
		if !ok {
			panic("nonboolean condition")
		}
		return b
	}
	integer := func(v sicValue) sicInteger {
		n, ok := v.asInteger()
		if !ok {
			panic("noninteger arithmetic")
		}
		return n
	}

	for pc := 0; pc < len(stream.Code); pc++ {
		op := stream.Code[pc]
		span := stream.Spans[op.Span]
		switch op.Kind {
		case 1: // r1Charge
			e.charge(1, span)
		case 2: // r1Poll
			e.checkLifetime(span)
		case 3: // r1History
			e.checkObservationPublication(span)
		case 4: // r1Literal
			stack = append(stack, valueFromInteger(p.constants[work][pc]))
		case 5: // r1Load
			stack = append(stack, load(int(op.A)))
		case 6: // r1Bind
			bind(int(op.A), pop())
		case 10: // r2ScopeExit
			for i := int(op.A); i < int(op.B); i++ {
				slots[i] = sicValue{}
				live[i] = false
			}
		case 9: // r2Back
			pc = int(op.B) - 1
		case 7: // r2MutationBegin
			load(int(op.A))
		case 8: // r2MutationCommit
			next := pop()
			// Match publishComputedMutation's uncharged lifetime checkpoint.
			// No assignment occurs on expression error or cancellation here.
			if err := e.lifetime.err(); err != nil {
				e.fail("C1-R018", span, err)
			}
			if !live[int(op.A)] || !canonicalValueMatches(next, stream.Types[int(op.A)]) {
				panic("typed mutation invariant")
			}
			slots[int(op.A)] = next
		case 12: // r1Jump
			pc = int(op.B) - 1
		case 11: // r1JumpFalse
			if !isTrue(pop()) {
				pc = int(op.B) - 1
			}
		case 30:
			if pending != nil || (op.A != 0 && live[op.A-1]) {
				panic("pending/capture conflict")
			}
			pending = &cov4Pending{anchor: pc, capture: op.A, args: make([]canonicalArgument, 0, op.B), arity: int(op.B)}
		case 31:
			if pending == nil || pending.phase != 0 || pending.anchor != int(op.A) || len(pending.args) != int(op.B) || len(pending.args) >= pending.arity {
				panic("stage state")
			}
			pending.args = append(pending.args, canonicalArgument{value: pop()})
		case 32:
			if pending == nil || pending.phase != 0 || len(pending.args) != pending.arity || int(op.B) != pc+1 {
				panic("entry state")
			}
			target := p.targets[int(op.A)]
			pending.result = e.invokeWithContext(target, pending.args, span, frame, nil, false)
			if !pending.result.returned {
				panic("unreturned result")
			}
			pending.args = nil
			pending.phase = 1
			pc = int(op.B) - 1
		case 33:
			if pending == nil || pending.phase != 1 || pending.anchor != int(op.A) {
				panic("restore state")
			}
			pending.phase = 2
		case 34:
			if pending == nil || pending.phase != 2 || pending.anchor != int(op.A) {
				panic("post state")
			}
			e.checkLifetime(span)
			pending.phase = 3
		case 35:
			if pending == nil || pending.phase != 3 || pending.anchor != int(op.A) || pending.capture != op.B {
				panic("finish state")
			}
			if pending.capture != 0 {
				bind(int(pending.capture-1), pending.result.typedValue())
			}
			pending = nil
		case 36: // guard FALSE
			stack = append(stack, valueFromBoolean(false))
		case 37: // guard TRUE
			stack = append(stack, valueFromBoolean(true))
		case 38: // guard NOT
			stack = append(stack, valueFromBoolean(!isTrue(pop())))
		case 39: // guard AND: false suppresses the right expression
			v := pop()
			if !isTrue(v) {
				stack = append(stack, v)
				pc = int(op.B) - 1
			}
		case 40: // guard OR: true suppresses the right expression
			v := pop()
			if isTrue(v) {
				stack = append(stack, v)
				pc = int(op.B) - 1
			}
		case 13: // r1Return
			if pending != nil {
				panic("pending return")
			}
			value := pop()
			e.checkValueObservationPublication(span, value)
			return typedExecutionReturn(value)
		case 14: // r1Op(canonical.OpNegate)
			n, err := integer(pop()).neg()
			v := e.integerResult(n, err, span)
			stack = append(stack, v)
		default:
			rightValue, leftValue := pop(), pop()
			if op.Kind == 18 || op.Kind == 19 {
				if leftValue.kind != rightValue.kind {
					panic("cross-domain equality")
				}
				equal := leftValue.identical(rightValue)
				stack = append(stack, valueFromBoolean(equal == (op.Kind == 18)))
				continue
			}
			right, left := integer(rightValue), integer(leftValue)
			var n sicInteger
			var err error
			switch op.Kind {
			case 15: // r1Op(canonical.OpAdd)
				n, err = left.add(right)
			case 16: // r1Op(canonical.OpSubtract)
				n, err = left.sub(right)
			case 17: // r1Op(canonical.OpMultiply)
				n, err = left.mul(right)
			case 28: // r1Op(canonical.OpDivide)
				n, err = canonicalIntegerQuotient(left, right)
			case 29: // r1Op(canonical.OpRemainder)
				n, err = left.rem(right)
			case 18: // r1Op(canonical.OpEqual)
				stack = append(stack, valueFromBoolean(left.cmp(right) == 0))
				continue
			case 19: // r1Op(canonical.OpNotEqual)
				stack = append(stack, valueFromBoolean(left.cmp(right) != 0))
				continue
			case 20: // r1Op(canonical.OpLess)
				stack = append(stack, valueFromBoolean(left.cmp(right) < 0))
				continue
			case 21: // r1Op(canonical.OpLessEqual)
				stack = append(stack, valueFromBoolean(left.cmp(right) <= 0))
				continue
			case 22: // r1Op(canonical.OpGreater)
				stack = append(stack, valueFromBoolean(left.cmp(right) > 0))
				continue
			case 23: // r1Op(canonical.OpGreaterEqual)
				stack = append(stack, valueFromBoolean(left.cmp(right) >= 0))
				continue
			default:
				panic(fmt.Sprintf("unverified numeric operation %d", op.Kind))
			}
			v := e.integerResult(n, err, span)
			stack = append(stack, v)
		}
	}
	return canonicalResult{}
}
