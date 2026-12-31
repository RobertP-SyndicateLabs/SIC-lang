// COV.2b versioned executable records and admission for the opt-in nested preview.
package compiler

import (
	"crypto/sha256"
	"fmt"
	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
	"math/big"
	"reflect"
	"sort"
)

const (
	cov2MaxSource = 1 << 20
	cov2MaxWorks  = 128
	cov2MaxString = 20000
	cov2MaxText   = 2 << 20

	cov2bPrecheck r1Op = "call-precheck"
	cov2bStage    r1Op = "call-stage"
	cov2bEnter    r1Op = "call-enter"
	cov2bRestore  r1Op = "call-restore"
	cov2bPost     r1Op = "call-post-lifetime"
	cov2bFinish   r1Op = "call-finish"
	// Version 3 adds only transient BOOLEAN guard operations in nested plans.
	cov3bFalse             r1Op   = "guard-false"
	cov3bTrue              r1Op   = "guard-true"
	cov3bNot               r1Op   = "guard-not"
	cov3bAnd               r1Op   = "guard-and"
	cov3bOr                r1Op   = "guard-or"
	cov2bVersion           uint16 = 3
	cov2bMaxPC                    = 16384
	cov2bMaxAggregateSlots        = 8192
	cov2bPolicy                   = "entry:charge-before-depth/fresh-frame/by-value;return:owned-required/restore-on-all-exits;failure:unwind-without-continuation;success:restore-post-lifetime-finish;host:final-lifetime"
)

type cov2bRecord struct {
	Kind, Reserved uint16
	A, B, Span     uint32
}
type cov2bWork struct {
	ID                int
	Name              string
	Span              canonical.Span
	Parameters, Slots int
	Code              []cov2bRecord
	Spans             []canonical.Span
	Constants         []string
}
type cov2bBundle struct {
	Version                uint16
	Source                 [32]byte
	File, RootName, Policy string
	Root                   int
	Works                  []cov2bWork
}

func cov2bBad(s string) error { return fmt.Errorf("COV.2b: %s", s) }
func cov2bKind(op r1Op) (uint16, bool) {
	switch op {
	case cov2bPrecheck:
		return 30, true
	case cov2bStage:
		return 31, true
	case cov2bEnter:
		return 32, true
	case cov2bRestore:
		return 33, true
	case cov2bPost:
		return 34, true
	case cov2bFinish:
		return 35, true
	case cov3bFalse:
		return 36, true
	case cov3bTrue:
		return 37, true
	case cov3bNot:
		return 38, true
	case cov3bAnd:
		return 39, true
	case cov3bOr:
		return 40, true
	}
	return r3bEncodeKind(op)
}

// Producer traverses the checked source closure in queue order; numeric limits
// are independent of the previous descriptor storage limit.
func cov2bEncodeWork(src string, m *canonical.Manuscript, id int, targets map[string]int) (cov2bWork, error) {
	w := m.Works[id]
	if w.Name == "MAIN" || w.ReturnType != "INTEGER" || w.Sealed || w.SealToken != "" || w.BroadContext || len(w.Context) != 0 || len(w.RequiredContext) != 0 {
		return cov2bWork{}, cov2bBad("producer WORK eligibility")
	}
	b := cov2bBuilder{p: r1Plan{Source: sha256.Sum256([]byte(src)), Work: w.Name, Parameters: len(w.Parameters), Slots: len(w.Parameters)}, targets: targets}
	env := map[string]int{}
	for i, p := range w.Parameters {
		if p.Type != "INTEGER" || p.ToAlter {
			return cov2bWork{}, cov2bBad("producer parameter eligibility")
		}
		env[p.Name] = i
	}
	if e := b.body(w.Body, env); e != nil {
		return cov2bWork{}, e
	}
	x := cov2bWork{ID: id, Name: w.Name, Span: w.Span, Parameters: b.p.Parameters, Slots: b.p.Slots, Spans: b.p.Spans, Code: make([]cov2bRecord, len(b.p.Code)), Constants: make([]string, len(b.p.Code))}
	for i, n := range b.p.Code {
		k, ok := cov2bKind(n.Op)
		if !ok || n.Slot < 0 || n.Target < 0 || n.Slot > 1<<24 || n.Target > 1<<24 {
			return cov2bWork{}, cov2bBad("encode bounds")
		}
		x.Code[i] = cov2bRecord{Kind: k, A: uint32(n.Slot), B: uint32(n.Target), Span: uint32(i)}
		x.Constants[i] = n.Literal
	}
	return x, nil
}
func cov2bProduce(src, file, name string) (cov2bBundle, error) {
	m, e := canonical.Check(src, file)
	if e != nil {
		return cov2bBundle{}, e
	}
	if canonical.HasRenewal(m) {
		return cov2bBundle{}, cov2bBad("renewal manuscript")
	}
	if len(src) > cov2MaxSource {
		return cov2bBundle{}, cov2bBad("source bounds")
	}
	targets := map[string]int{}
	for i, w := range m.Works {
		targets[w.Name] = i
	}
	root, ok := targets[name]
	if !ok {
		return cov2bBundle{}, cov2bBad("producer missing root")
	}
	q := cov2bBundle{Version: cov2bVersion, Source: sha256.Sum256([]byte(src)), File: file, RootName: name, Root: root, Policy: cov2bPolicy}
	seen := map[int]bool{root: true}
	queue := []int{root}
	indegrees := map[int]int{root: 0}
	adj := map[int][]int{}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		x, e := cov2bEncodeWork(src, m, id, targets)
		if e != nil {
			return cov2bBundle{}, e
		}
		if len(x.Code) > r3bMaxPC || x.Slots > r3bMaxSlots {
			return cov2bBundle{}, cov2bBad("per-work bounds")
		}
		q.Works = append(q.Works, x)
		for _, r := range x.Code {
			if r.Kind == 32 {
				j := int(r.A)
				adj[id] = append(adj[id], j)
				indegrees[j]++
				if !seen[j] {
					seen[j] = true
					queue = append(queue, j)
					if len(seen) > cov2MaxWorks {
						return cov2bBundle{}, cov2bBad("WORK count")
					}
				}
			}
		}
	}
	// Supplier cycle check via indegree elimination; verifier uses separate DFS.
	queue = nil
	for i, n := range indegrees {
		if n == 0 {
			queue = append(queue, i)
		}
	}
	n := 0
	for len(queue) > 0 {
		i := queue[0]
		queue = queue[1:]
		n++
		for _, j := range adj[i] {
			indegrees[j]--
			if indegrees[j] == 0 {
				queue = append(queue, j)
			}
		}
	}
	if n != len(q.Works) {
		return cov2bBundle{}, cov2bBad("producer cycle")
	}
	sort.Slice(q.Works, func(i, j int) bool { return q.Works[i].ID < q.Works[j].ID })
	if e := cov2bShape(q); e != nil {
		return cov2bBundle{}, e
	}
	return q, nil
}
func cov2bShape(q cov2bBundle) error {
	if q.Version != cov2bVersion || q.Policy != cov2bPolicy || len(q.Works) == 0 || len(q.Works) > cov2MaxWorks || len(q.File) > cov2MaxString || len(q.RootName) > cov2MaxString || q.Root < 0 {
		return cov2bBad("header")
	}
	pc, slots, bytes, prev := 0, 0, 0, -1
	for _, w := range q.Works {
		if w.ID <= prev || len(w.Name) > cov2MaxString || w.Parameters < 0 || w.Parameters > w.Slots || w.Slots > r3bMaxSlots || len(w.Code) == 0 || len(w.Code) > r3bMaxPC || len(w.Spans) != len(w.Code) || len(w.Constants) != len(w.Code) {
			return cov2bBad("work shape")
		}
		prev = w.ID
		pc += len(w.Code)
		slots += w.Slots
		if pc > cov2bMaxPC || slots > cov2bMaxAggregateSlots {
			return cov2bBad("aggregate executable storage")
		}
		for _, c := range w.Constants {
			if len(c) > cov2MaxString {
				return cov2bBad("literal length")
			}
			bytes += len(c)
			if bytes > cov2MaxText {
				return cov2bBad("aggregate constant bytes")
			}
		}
	}
	return nil
}
func cov2bOwn(q cov2bBundle) cov2bBundle {
	q.Works = append([]cov2bWork(nil), q.Works...)
	for i := range q.Works {
		w := &q.Works[i]
		w.Code = append([]cov2bRecord(nil), w.Code...)
		w.Spans = append([]canonical.Span(nil), w.Spans...)
		w.Constants = append([]string(nil), w.Constants...)
	}
	return q
}

// Separate numeric decoder; not the producer's encoding table.
func cov2bDecode(q cov2bBundle, w cov2bWork) (r1Plan, error) {
	p := r1Plan{Source: q.Source, Work: w.Name, Parameters: w.Parameters, Slots: w.Slots, Code: make([]r1Node, len(w.Code)), Spans: w.Spans}
	ordinary := []r1Op{"", r1Charge, r1Poll, r1History, r1Literal, r1Load, r1Bind, r2MutationBegin, r2MutationCommit, r2Back, r2ScopeExit, r1JumpFalse, r1Jump, r1Return, r1Op(canonical.OpNegate), r1Op(canonical.OpAdd), r1Op(canonical.OpSubtract), r1Op(canonical.OpMultiply), r1Op(canonical.OpEqual), r1Op(canonical.OpNotEqual), r1Op(canonical.OpLess), r1Op(canonical.OpLessEqual), r1Op(canonical.OpGreater), r1Op(canonical.OpGreaterEqual)}
	for i, r := range w.Code {
		if r.Reserved != 0 || r.Span != uint32(i) || r.A > 1<<24 || r.B > 1<<24 {
			return r1Plan{}, cov2bBad("record shape")
		}
		n := r1Node{Slot: int(r.A), Target: int(r.B), Literal: w.Constants[i]}
		if r.Kind >= 1 && r.Kind <= 23 {
			n.Op = ordinary[r.Kind]
		} else {
			switch r.Kind {
			case 28:
				n.Op = r1Op(canonical.OpDivide)
			case 29:
				n.Op = r1Op(canonical.OpRemainder)
			case 30:
				n.Op = cov2bPrecheck
			case 31:
				n.Op = cov2bStage
			case 32:
				n.Op = cov2bEnter
			case 33:
				n.Op = cov2bRestore
			case 34:
				n.Op = cov2bPost
			case 35:
				n.Op = cov2bFinish
			case 36:
				n.Op = cov3bFalse
			case 37:
				n.Op = cov3bTrue
			case 38:
				n.Op = cov3bNot
			case 39:
				n.Op = cov3bAnd
			case 40:
				n.Op = cov3bOr
			default:
				return r1Plan{}, cov2bBad("unknown numeric kind")
			}
		}
		if n.Op == r1Literal {
			z, ok := new(big.Int).SetString(n.Literal, 10)
			if !ok || z.String() != n.Literal || z.BitLen() > 65536 {
				return r1Plan{}, cov2bBad("noncanonical literal")
			}
		} else if n.Literal != "" {
			return r1Plan{}, cov2bBad("unused constant")
		}
		p.Code[i] = n
	}
	return p, nil
}
func cov2bAdmit(src, file, name string, submitted cov2bBundle) (cov2bBundle, error) {
	m, e := canonical.Check(src, file)
	if e != nil {
		return cov2bBundle{}, e
	}
	if canonical.HasRenewal(m) {
		return cov2bBundle{}, cov2bBad("renewal manuscript")
	}
	if len(src) > cov2MaxSource {
		return cov2bBundle{}, cov2bBad("source bounds")
	}
	if e := cov2bShape(submitted); e != nil {
		return cov2bBundle{}, e
	}
	q := cov2bOwn(submitted)
	targets := map[string]int{}
	for i, w := range m.Works {
		targets[w.Name] = i
	}
	root, ok := targets[name]
	if !ok || q.Source != sha256.Sum256([]byte(src)) || q.File != file || q.RootName != name || q.Root != root {
		return cov2bBundle{}, cov2bBad("stale root/source")
	}
	arities := map[int]int{}
	for _, w := range q.Works {
		arities[w.ID] = w.Parameters
	}
	adj := map[int][]int{}
	for _, w := range q.Works {
		if w.ID >= len(m.Works) {
			return cov2bBundle{}, cov2bBad("unknown ordinal")
		}
		s := m.Works[w.ID]
		if s.Name != w.Name || s.Span != w.Span || s.Name == "MAIN" || s.ReturnType != "INTEGER" || s.Sealed || s.SealToken != "" || s.BroadContext || len(s.Context) != 0 || len(s.RequiredContext) != 0 || len(s.Parameters) != w.Parameters {
			return cov2bBundle{}, cov2bBad("work authority/signature")
		}
		p, e := cov2bDecode(q, w)
		if e != nil {
			return cov2bBundle{}, e
		}
		v := cov2bMatch{p: p, targets: targets}
		for _, param := range s.Parameters {
			if param.Type != "INTEGER" || param.ToAlter {
				return cov2bBundle{}, cov2bBad("parameter authority")
			}
			if e = v.declare(param.Name); e != nil {
				return cov2bBundle{}, e
			}
		}
		if e = v.passage(s.Body); e != nil {
			return cov2bBundle{}, e
		}
		if v.pos != len(p.Code) || v.slots != w.Slots {
			return cov2bBundle{}, cov2bBad("trailing or omitted records/slots")
		}
		if e = cov2bFlow(p, arities); e != nil {
			return cov2bBundle{}, e
		}
		adj[w.ID] = v.edges
	}
	// Distinct DFS active-path proof of cycle freedom and exact closure.
	colors := map[int]uint8{}
	seen := 0
	var visit func(int) error
	visit = func(i int) error {
		if colors[i] == 1 {
			return cov2bBad("cycle")
		}
		if colors[i] == 2 {
			return nil
		}
		edges, ok := adj[i]
		if !ok {
			return cov2bBad("missing executable member")
		}
		colors[i] = 1
		seen++
		for _, c := range edges {
			if e := visit(c); e != nil {
				return e
			}
		}
		colors[i] = 2
		return nil
	}
	if e := visit(root); e != nil {
		return cov2bBundle{}, e
	}
	if seen != len(q.Works) {
		return cov2bBundle{}, cov2bBad("unreferenced executable member")
	}
	return q, nil
}

func cov2bFlow(p r1Plan, arities map[int]int) error {
	bad := cov2bBad
	if len(p.Code) == 0 || len(p.Spans) != len(p.Code) || p.Slots < 0 || p.Slots > r3bMaxSlots || p.Parameters < 0 || p.Parameters > p.Slots {
		return bad("flow bounds")
	}
	interior := map[int]bool{}
	anchor := -1
	for pc, n := range p.Code {
		if n.Op == cov2bPrecheck {
			if anchor >= 0 {
				return bad("nested pending region")
			}
			if pc == 0 || p.Code[pc-1].Op != r1Charge || p.Spans[pc-1] != p.Spans[pc] {
				return bad("precheck lacks instruction charge")
			}
			anchor = pc
		}
		if anchor >= 0 && pc > anchor {
			interior[pc] = true
		}
		if n.Op == cov2bFinish {
			if anchor < 0 || anchor != n.Slot {
				return bad("unpaired pending region")
			}
			anchor = -1
		}
		switch n.Op {
		case r1Load, r1Bind, r2MutationBegin, r2MutationCommit:
			if n.Slot < 0 || n.Slot >= p.Slots || n.Target != 0 {
				return bad("slot bounds")
			}
		case r2ScopeExit:
			if n.Slot < p.Parameters || n.Slot > n.Target || n.Target > p.Slots {
				return bad("scope bounds")
			}
		case r1Jump, r1JumpFalse, cov3bAnd, cov3bOr:
			if n.Slot != 0 || n.Target <= pc || n.Target > len(p.Code) {
				return bad("forward edge")
			}
		case r2Back:
			if n.Slot != 0 || n.Target < 0 || n.Target >= pc || p.Code[n.Target].Op != r1Charge {
				return bad("back edge")
			}
		case cov2bPrecheck:
			if n.Slot < 0 || n.Slot > p.Slots || n.Target < 0 || n.Target > r3bMaxSlots {
				return bad("capture/arity bounds")
			}
		case cov2bStage:
			if anchor < 0 || n.Slot != anchor || n.Target < 0 || n.Target >= r3bMaxSlots {
				return bad("stage bounds")
			}
		case cov2bEnter:
			if _, ok := arities[n.Slot]; anchor < 0 || !ok || n.Target != pc+1 || n.Target >= len(p.Code) {
				return bad("entry bounds")
			}
		case cov2bRestore, cov2bPost:
			if anchor < 0 || n.Slot != anchor || n.Target != 0 {
				return bad("restore/post bounds")
			}
		case cov2bFinish:
			if n.Slot < 0 || n.Slot >= pc || n.Target < 0 || n.Target > p.Slots {
				return bad("finish bounds")
			}
		case cov3bFalse, cov3bTrue, cov3bNot, r1Charge, r1Poll, r1History, r1Literal, r1Return, r1Op(canonical.OpNegate), r1Op(canonical.OpAdd), r1Op(canonical.OpSubtract), r1Op(canonical.OpMultiply), r1Op(canonical.OpDivide), r1Op(canonical.OpRemainder), r1Op(canonical.OpEqual), r1Op(canonical.OpNotEqual), r1Op(canonical.OpLess), r1Op(canonical.OpLessEqual), r1Op(canonical.OpGreater), r1Op(canonical.OpGreaterEqual):
			if n.Slot != 0 || n.Target != 0 {
				return bad("unused operands")
			}
		default:
			return bad("flow operation")
		}
	}
	if anchor >= 0 {
		return bad("unterminated pending region")
	}
	for pc, n := range p.Code {
		if n.Op == r1Jump || n.Op == r1JumpFalse || n.Op == r2Back || n.Op == cov3bAnd || n.Op == cov3bOr {
			if interior[n.Target] || interior[pc] || n.Target < len(p.Code) && p.Code[n.Target].Op == cov2bPrecheck {
				return bad("edge enters/exits pending region")
			}
		}
	}
	type state struct {
		depth, mutation                     int
		pending, phase, capture, argc, next int
		cond, history                       bool
		init                                []bool
	}
	states := make([]*state, len(p.Code)+1)
	initial := &state{init: make([]bool, p.Slots), mutation: -1, pending: -1}
	for i := 0; i < p.Parameters; i++ {
		initial.init[i] = true
	}
	states[0] = initial
	merge := func(pc int, s state) error {
		if old := states[pc]; old != nil {
			if old.depth != s.depth || old.cond != s.cond || old.history != s.history || old.mutation != s.mutation || old.pending != s.pending || old.phase != s.phase || old.capture != s.capture || old.argc != s.argc || old.next != s.next {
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
		if s.cond && n.Op != r1JumpFalse && n.Op != cov3bAnd && n.Op != cov3bOr && n.Op != cov3bNot {
			return bad("unconsumed BOOLEAN")
		}
		pop := func(k int) bool {
			if s.depth < k {
				return false
			}
			s.depth -= k
			return true
		}
		if s.pending >= 0 {
			if s.phase == 1 && !(n.Op == r1Poll || n.Op == r1Charge || n.Op == r1Load || n.Op == r1Literal || n.Op == r1Op(canonical.OpNegate) || n.Op == r1Op(canonical.OpAdd) || n.Op == r1Op(canonical.OpSubtract) || n.Op == r1Op(canonical.OpMultiply) || n.Op == r1Op(canonical.OpDivide) || n.Op == r1Op(canonical.OpRemainder) || n.Op == cov2bStage || n.Op == cov2bEnter) {
				return bad("interrupted argument staging")
			}
			if s.phase == 2 && n.Op != cov2bRestore || s.phase == 3 && n.Op != cov2bPost || s.phase == 4 && n.Op != cov2bFinish {
				return bad("interrupted return/capture obligations")
			}
		}
		switch n.Op {
		case cov2bPrecheck:
			if s.pending != -1 || s.depth != 0 || s.history || s.mutation != -1 || n.Slot < 0 || n.Slot > p.Slots || n.Target < 0 || n.Target > r3bMaxSlots || n.Slot > 0 && s.init[n.Slot-1] {
				return bad("precheck state")
			}
			s.pending = pc
			s.phase = 1
			s.capture = n.Slot
			s.argc = n.Target
			s.next = 0
		case cov2bStage:
			if s.pending != n.Slot || s.phase != 1 || n.Target != s.next || s.next >= s.argc || !pop(1) || s.depth != 0 {
				return bad("argument order/state")
			}
			s.next++
		case cov2bEnter:
			arity, ok := arities[n.Slot]
			if !ok || s.phase != 1 || s.pending < 0 || s.next != s.argc || arity != s.argc || s.depth != 0 || n.Target != pc+1 || n.Target >= len(p.Code) {
				return bad("call entry/continuation")
			}
			s.phase = 2
		case cov2bRestore:
			if s.pending != n.Slot || s.phase != 2 || s.depth != 0 {
				return bad("owned return restoration")
			}
			s.phase = 3
		case cov2bPost:
			if s.pending != n.Slot || s.phase != 3 || s.depth != 0 {
				return bad("post-call lifetime")
			}
			s.phase = 4
		case cov2bFinish:
			if s.pending != n.Slot || s.phase != 4 || n.Target != s.capture || s.depth != 0 {
				return bad("pending capture")
			}
			if s.capture > 0 {
				if s.init[s.capture-1] {
					return bad("capture aliases active local")
				}
				s.init[s.capture-1] = true
			}
			s.pending = -1
			s.phase = 0
			s.capture = 0
			s.argc = 0
			s.next = 0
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
		case cov3bFalse, cov3bTrue:
			if s.cond || s.depth != 0 || s.history || s.pending >= 0 || s.mutation >= 0 {
				return bad("BOOLEAN literal state")
			}
			s.cond = true
		case cov3bNot:
			if !s.cond || s.depth != 0 || s.history || s.pending >= 0 || s.mutation >= 0 {
				return bad("logical negation state")
			}
		case cov3bAnd, cov3bOr:
			if !s.cond || s.depth != 0 || s.history || s.pending >= 0 || s.mutation >= 0 {
				return bad("short-circuit state")
			}
			// Skipped RHS retains the left BOOLEAN. Evaluated RHS begins
			// with no live BOOLEAN and must establish one before the join.
			if err := merge(n.Target, s); err != nil {
				return err
			}
			s.cond = false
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
