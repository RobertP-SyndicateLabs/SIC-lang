package compiler

import (
	"fmt"
	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

// Private in-memory preview format, NOT RuneCode.
// One PC per original operation; unpooled spans and constants remain indexed
// by PC. All unused fields must be zero.
type r3bRecord struct {
	Kind, Reserved uint16
	A, B, Span     uint32
}
type r3bStream struct {
	Version           uint16
	Parameters, Slots uint32
	Source            [32]byte
	Work              string
	Code              []r3bRecord
	Spans             []canonical.Span
	Constants         []sicInteger
}

// Ownership root for eventual research execution. No original/decoded plan
// or submitted slices retained. There are no exported field/view APIs.
type r3bPrivate struct {
	stream     r3bStream
	manuscript *canonical.Manuscript
	work       *canonical.Undertaking
}
type r3bFormatError struct{ reason string }

func (e r3bFormatError) Error() string { return "R.3b format: " + e.reason }
func r3bBad(s string) error            { return r3bFormatError{s} }

// COV.1 private numeric format v2; the earlier preview used version 1.
// 24-27 are deliberately not interpreted (reserved by earlier tagged research).
const r3bVersion uint16 = 2
const r3bMaxPC = 4096
const r3bMaxSlots = 512

// Producer-side vocabulary; independently written numeric decoder below.
func r3bEncodeKind(op r1Op) (uint16, bool) {
	switch op {
	case r1Charge:
		return 1, true
	case r1Poll:
		return 2, true
	case r1History:
		return 3, true
	case r1Literal:
		return 4, true
	case r1Load:
		return 5, true
	case r1Bind:
		return 6, true
	case r2MutationBegin:
		return 7, true
	case r2MutationCommit:
		return 8, true
	case r2Back:
		return 9, true
	case r2ScopeExit:
		return 10, true
	case r1JumpFalse:
		return 11, true
	case r1Jump:
		return 12, true
	case r1Return:
		return 13, true
	case r1Op(canonical.OpNegate):
		return 14, true
	case r1Op(canonical.OpAdd):
		return 15, true
	case r1Op(canonical.OpSubtract):
		return 16, true
	case r1Op(canonical.OpMultiply):
		return 17, true
	case r1Op(canonical.OpEqual):
		return 18, true
	case r1Op(canonical.OpNotEqual):
		return 19, true
	case r1Op(canonical.OpLess):
		return 20, true
	case r1Op(canonical.OpLessEqual):
		return 21, true
	case r1Op(canonical.OpGreater):
		return 22, true
	case r1Op(canonical.OpGreaterEqual):
		return 23, true
	case r1Op(canonical.OpDivide):
		return 28, true
	case r1Op(canonical.OpRemainder):
		return 29, true
	default:
		return 0, false
	}
}
func r3bEncode(p r1Plan) (r3bStream, error) {
	// Check original-width indices BEFORE narrowing, even the unused fields.
	n := len(p.Code)
	if n == 0 || n > r3bMaxPC || len(p.Spans) != n || p.Slots < 0 || p.Slots > r3bMaxSlots || p.Parameters < 0 || p.Parameters > p.Slots {
		return r3bStream{}, r3bBad("generic bounds")
	}
	q := r3bStream{Version: r3bVersion, Parameters: uint32(p.Parameters), Slots: uint32(p.Slots), Source: p.Source, Work: p.Work, Code: make([]r3bRecord, n), Spans: append([]canonical.Span(nil), p.Spans...), Constants: make([]sicInteger, n)}
	for pc, v := range p.Code {
		k, ok := r3bEncodeKind(v.Op)
		if !ok {
			return r3bStream{}, r3bBad("generic opcode")
		}
		if v.Slot < 0 || v.Slot > p.Slots || v.Target < 0 || v.Target > max(n, p.Slots) {
			return r3bStream{}, r3bBad("generic operand bounds")
		}
		r := r3bRecord{Kind: k, A: uint32(v.Slot), B: uint32(v.Target), Span: uint32(pc)}
		switch v.Op {
		case r1Literal:
			if v.Slot != 0 || v.Target != 0 {
				return r3bStream{}, r3bBad("generic literal operands")
			}
			x, e := parseInteger(v.Literal)
			if e != nil || x.String() != v.Literal {
				return r3bStream{}, r3bBad("generic literal not normalized")
			}
			q.Constants[pc] = x
		case r1Load, r1Bind, r2MutationBegin, r2MutationCommit:
			if v.Slot >= p.Slots || v.Target != 0 || v.Literal != "" {
				return r3bStream{}, r3bBad("generic slot operands")
			}
		case r2ScopeExit:
			if v.Slot < p.Parameters || v.Target < v.Slot || v.Target > p.Slots || v.Literal != "" {
				return r3bStream{}, r3bBad("generic scope operands")
			}
		case r1Jump, r1JumpFalse:
			if v.Slot != 0 || v.Target <= pc || v.Target > n || v.Literal != "" {
				return r3bStream{}, r3bBad("generic forward operands")
			}
		case r2Back:
			if v.Slot != 0 || v.Target >= pc || v.Literal != "" {
				return r3bStream{}, r3bBad("generic backward operands")
			}
		default:
			if v.Slot != 0 || v.Target != 0 || v.Literal != "" {
				return r3bStream{}, r3bBad("generic unused operands")
			}
		}
		q.Code[pc] = r
	}
	return q, nil
}

// Header is checked before any allocation from caller-controlled counts.
func r3bShape(q r3bStream) error {
	if q.Version != r3bVersion {
		return r3bBad("version")
	}
	n := len(q.Code)
	if n == 0 || n > r3bMaxPC || len(q.Spans) != n || len(q.Constants) != n || q.Slots > r3bMaxSlots || q.Parameters > q.Slots {
		return r3bBad("stream bounds")
	}
	return nil
}

// The checker uses the actual numeric records, not the encoder or its tables.
// Grammar operator names remain the old r1Op semantic identities.
func r3bDecode(q r3bStream) (r1Plan, error) {
	if e := r3bShape(q); e != nil {
		return r1Plan{}, e
	}
	n := len(q.Code)
	p := r1Plan{Parameters: int(q.Parameters), Slots: int(q.Slots), Source: q.Source, Work: q.Work, Code: make([]r1Node, n), Spans: make([]canonical.Span, n)}
	for pc, r := range q.Code {
		if r.Reserved != 0 || r.Span != uint32(pc) {
			return r1Plan{}, r3bBad("reserved or noncanonical span index")
		}
		if r.A > q.Slots || r.B > max(uint32(n), q.Slots) {
			return r1Plan{}, r3bBad("record operand bounds")
		}
		v := r1Node{Slot: int(r.A), Target: int(r.B)}
		switch r.Kind {
		case 1:
			v.Op = r1Charge
		case 2:
			v.Op = r1Poll
		case 3:
			v.Op = r1History
		case 4:
			v.Op = r1Literal
		case 5:
			v.Op = r1Load
		case 6:
			v.Op = r1Bind
		case 7:
			v.Op = r2MutationBegin
		case 8:
			v.Op = r2MutationCommit
		case 9:
			v.Op = r2Back
		case 10:
			v.Op = r2ScopeExit
		case 11:
			v.Op = r1JumpFalse
		case 12:
			v.Op = r1Jump
		case 13:
			v.Op = r1Return
		case 14:
			v.Op = r1Op(canonical.OpNegate)
		case 15:
			v.Op = r1Op(canonical.OpAdd)
		case 16:
			v.Op = r1Op(canonical.OpSubtract)
		case 17:
			v.Op = r1Op(canonical.OpMultiply)
		case 18:
			v.Op = r1Op(canonical.OpEqual)
		case 19:
			v.Op = r1Op(canonical.OpNotEqual)
		case 20:
			v.Op = r1Op(canonical.OpLess)
		case 21:
			v.Op = r1Op(canonical.OpLessEqual)
		case 22:
			v.Op = r1Op(canonical.OpGreater)
		case 23:
			v.Op = r1Op(canonical.OpGreaterEqual)
		case 28:
			v.Op = r1Op(canonical.OpDivide)
		case 29:
			v.Op = r1Op(canonical.OpRemainder)
		default:
			return r1Plan{}, r3bBad("unknown numeric kind")
		}
		c := q.Constants[pc]
		if r.Kind != 4 && (c.large != nil || c.small != 0) {
			return r1Plan{}, r3bBad("unused constant")
		}
		switch r.Kind {
		case 4:
			if r.A != 0 || r.B != 0 {
				return r1Plan{}, r3bBad("literal operands")
			}
			if c.large != nil && (c.small != 0 || c.large.IsInt64() || c.large.BitLen() > sicIntegerMaxBits) {
				return r1Plan{}, r3bBad("noncanonical or oversized integer")
			}
			v.Literal = c.String()
		case 5, 6, 7, 8:
			if r.A >= q.Slots || r.B != 0 {
				return r1Plan{}, r3bBad("slot operands")
			}
		case 9:
			if r.A != 0 || r.B >= uint32(pc) {
				return r1Plan{}, r3bBad("backward operands")
			}
		case 10:
			if r.A < q.Parameters || r.B < r.A || r.B > q.Slots {
				return r1Plan{}, r3bBad("scope operands")
			}
		case 11, 12:
			if r.A != 0 || r.B <= uint32(pc) || r.B > uint32(n) {
				return r1Plan{}, r3bBad("forward operands")
			}
		default:
			if r.A != 0 || r.B != 0 {
				return r1Plan{}, r3bBad("unused operands")
			}
		}
		p.Code[pc] = v
		p.Spans[pc] = q.Spans[r.Span]
	}
	return p, nil
}
func r3bSnapshot(in r3bStream) (r3bStream, error) {
	if e := r3bShape(in); e != nil {
		return r3bStream{}, e
	}
	q := in
	q.Code = make([]r3bRecord, len(in.Code))
	copy(q.Code, in.Code)
	q.Spans = make([]canonical.Span, len(in.Spans))
	copy(q.Spans, in.Spans)
	q.Constants = make([]sicInteger, len(in.Constants))
	for i, c := range in.Constants {
		// Validate before copying, never silently normalize a malformed
		// descriptor. Validate unused wide descriptors in decode as well.
		if c.large == nil {
			q.Constants[i] = c
			continue
		}
		if q.Code[i].Kind != 4 || c.small != 0 || c.large.IsInt64() || c.large.BitLen() > sicIntegerMaxBits {
			return r3bStream{}, r3bBad("noncanonical or oversized integer")
		}
		v, e := integerFromBig(c.large)
		if e != nil {
			return r3bStream{}, r3bBad("noncanonical or oversized integer")
		}
		q.Constants[i] = v
	}
	return q, nil
}

// The actual privately copied compact records are decoded; existing exact
// regeneration and both independent source and CFG/cycle audits inspect
// that decoded stream. No decision based only on the originating plan.
// Caller must not concurrently mutate submitted Go slices during snapshot.
func r3bAdmit(source, file, name string, submitted r3bStream) (*r3bPrivate, error) {
	q, e := r3bSnapshot(submitted)
	if e != nil {
		return nil, e
	}
	actual, e := r3bDecode(q)
	if e != nil {
		return nil, e
	}
	m, _, e := r1VerifyOwned(source, file, name, actual)
	if e != nil {
		return nil, e
	}
	if e = r1Fidelity(source, name, m, actual); e != nil {
		return nil, e
	}
	if e = r1Structural(source, m, actual); e != nil {
		return nil, e
	}
	for i := range m.Works {
		if m.Works[i].Name == name {
			return &r3bPrivate{stream: q, manuscript: m, work: &m.Works[i]}, nil
		}
	}
	return nil, fmt.Errorf("R.1 unsupported: WORK signature")
}
