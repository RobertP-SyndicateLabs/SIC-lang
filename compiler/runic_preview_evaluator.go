package compiler

import (
	"fmt"
)

// Static declaration identity is the slot index; live is the incarnation.
type r2Slot struct {
	value sicInteger
	live  bool
}

func (s *r2Slot) bind(v sicInteger) {
	if s.live {
		panic("Runic binding already live")
	}
	s.value = v
	s.live = true
}
func (s *r2Slot) read() sicInteger {
	if !s.live {
		panic("Runic binding not live")
	}
	return s.value
}
func (s *r2Slot) replace(v sicInteger) {
	if !s.live {
		panic("Runic mutation target not live")
	}
	s.value = v
}
func (s *r2Slot) invalidate() { *s = r2Slot{} }

// Execute the private admitted numeric records, never a decoded generic plan.
// Same one-PC semantics, immutable values, unpooled spans/constants.
func (p *r3bPrivate) executePC(e *canonicalExecutor, frame *canonicalFrame) canonicalResult {
	slots := make([]r2Slot, p.stream.Slots)
	for i, param := range p.work.Parameters {
		entry, ok, protected := readSigilBinding(frame.sigils, param.Name)
		if !ok || protected || entry.canonical == nil || entry.canonical.observation != nil {
			panic("R.1 adapter invariant")
		}
		n, ok := entry.canonical.asInteger()
		if !ok {
			panic("R.1 adapter domain")
		}
		slots[i].bind(n)
	}
	stack := make([]sicInteger, 0, 16)
	pop := func() sicInteger { v := stack[len(stack)-1]; stack = stack[:len(stack)-1]; return v }
	var condition bool

	for pc := 0; pc < len(p.stream.Code); pc++ {
		op := p.stream.Code[pc]
		span := p.stream.Spans[pc]
		switch op.Kind {
		case 1: // r1Charge
			e.charge(1, span)
		case 2: // r1Poll
			e.checkLifetime(span)
		case 3: // r1History
			e.checkObservationPublication(span)
		case 4: // r1Literal
			stack = append(stack, p.stream.Constants[pc])
		case 5: // r1Load
			stack = append(stack, slots[int(op.A)].read())
		case 6: // r1Bind
			slots[int(op.A)].bind(pop())
		case 10: // r2ScopeExit
			for i := int(op.A); i < int(op.B); i++ {
				slots[i].invalidate()
			}
		case 9: // r2Back
			pc = int(op.B) - 1
		case 7: // r2MutationBegin
			slots[int(op.A)].read()
		case 8: // r2MutationCommit
			next := pop()
			// Match publishComputedMutation's uncharged lifetime checkpoint.
			// No assignment occurs on expression error or cancellation here.
			if err := e.lifetime.err(); err != nil {
				e.fail("C1-R018", span, err)
			}
			slots[int(op.A)].replace(next)
		case 12: // r1Jump
			pc = int(op.B) - 1
		case 11: // r1JumpFalse
			if !condition {
				pc = int(op.B) - 1
			}
		case 13: // r1Return
			value := valueFromInteger(pop())
			e.checkValueObservationPublication(span, value)
			return typedExecutionReturn(value)
		case 14: // r1Op(canonical.OpNegate)
			n, err := pop().neg()
			v := e.integerResult(n, err, span)
			stack = append(stack, v.i)
		default:
			right, left := pop(), pop()
			var n sicInteger
			var err error
			switch op.Kind {
			case 15: // r1Op(canonical.OpAdd)
				n, err = left.add(right)
			case 16: // r1Op(canonical.OpSubtract)
				n, err = left.sub(right)
			case 17: // r1Op(canonical.OpMultiply)
				n, err = left.mul(right)
			case 28: // r1Op(canonical.OpDivide); version 2
				n, err = canonicalIntegerQuotient(left, right)
			case 29: // r1Op(canonical.OpRemainder); version 2
				n, err = left.rem(right)
			case 18: // r1Op(canonical.OpEqual)
				condition = left.cmp(right) == 0
				continue
			case 19: // r1Op(canonical.OpNotEqual)
				condition = left.cmp(right) != 0
				continue
			case 20: // r1Op(canonical.OpLess)
				condition = left.cmp(right) < 0
				continue
			case 21: // r1Op(canonical.OpLessEqual)
				condition = left.cmp(right) <= 0
				continue
			case 22: // r1Op(canonical.OpGreater)
				condition = left.cmp(right) > 0
				continue
			case 23: // r1Op(canonical.OpGreaterEqual)
				condition = left.cmp(right) >= 0
				continue
			default:
				panic(fmt.Sprintf("unverified numeric operation %d", op.Kind))
			}
			v := e.integerResult(n, err, span)
			stack = append(stack, v.i)
		}
	}
	return canonicalResult{}
}
