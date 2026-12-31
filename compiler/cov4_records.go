// COV.4 versioned executable records and admission for the opt-in nested preview.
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
	cov4MaxSource = 1 << 20
	cov4MaxWorks  = 128
	cov4MaxString = 20000
	cov4MaxText   = 2 << 20

	cov4Precheck r1Op = "call-precheck"
	cov4Stage    r1Op = "call-stage"
	cov4Enter    r1Op = "call-enter"
	cov4Restore  r1Op = "call-restore"
	cov4Post     r1Op = "call-post-lifetime"
	cov4Finish   r1Op = "call-finish"
	// Version 4 changes BOOLEAN to a typed stack value; never decode v3.
	cov4Version           uint16 = 4
	cov4MaxPC                    = 16384
	cov4MaxAggregateSlots        = 8192
	cov4Policy                   = "typed-boolean-v4;entry:charge-before-depth/fresh-frame/by-value;return:owned-required/restore-on-all-exits;failure:unwind-without-continuation;success:restore-post-lifetime-finish;host:final-lifetime"
)

type cov4Record struct {
	Kind, Reserved uint16
	A, B, Span     uint32
}
type cov4Work struct {
	ID                int
	Name              string
	Span              canonical.Span
	Parameters, Slots int
	Code              []cov4Record
	Spans             []canonical.Span
	Constants         []string
	Types             []string
	Return            string
}
type cov4Bundle struct {
	Version                uint16
	Source                 [32]byte
	File, RootName, Policy string
	Root                   int
	Works                  []cov4Work
}

func cov4Bad(s string) error { return fmt.Errorf("COV.4: %s", s) }
func cov4Kind(op r1Op) (uint16, bool) {
	switch op {
	case cov4Precheck:
		return 30, true
	case cov4Stage:
		return 31, true
	case cov4Enter:
		return 32, true
	case cov4Restore:
		return 33, true
	case cov4Post:
		return 34, true
	case cov4Finish:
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
func cov4EncodeWork(src string, m *canonical.Manuscript, id int, targets map[string]int) (cov4Work, error) {
	w := m.Works[id]
	if w.Name == "MAIN" || !cov4Domain(w.ReturnType) || w.Sealed || w.SealToken != "" || w.BroadContext || len(w.Context) != 0 || len(w.RequiredContext) != 0 {
		return cov4Work{}, cov4Bad("producer WORK eligibility")
	}
	b := cov4Builder{p: r1Plan{Source: sha256.Sum256([]byte(src)), Work: w.Name, Parameters: len(w.Parameters), Slots: len(w.Parameters)}, targets: targets, works: m.Works, ret: w.ReturnType}
	env := map[string]int{}
	for i, p := range w.Parameters {
		if !cov4Domain(p.Type) || p.ToAlter {
			return cov4Work{}, cov4Bad("producer parameter eligibility")
		}
		env[p.Name] = i
		b.types = append(b.types, p.Type)
	}
	if e := b.body(w.Body, env); e != nil {
		return cov4Work{}, e
	}
	x := cov4Work{ID: id, Name: w.Name, Span: w.Span, Parameters: b.p.Parameters, Slots: b.p.Slots, Spans: b.p.Spans, Code: make([]cov4Record, len(b.p.Code)), Constants: make([]string, len(b.p.Code)), Types: b.types, Return: w.ReturnType}
	for i, n := range b.p.Code {
		k, ok := cov4Kind(n.Op)
		if !ok || n.Slot < 0 || n.Target < 0 || n.Slot > 1<<24 || n.Target > 1<<24 {
			return cov4Work{}, cov4Bad("encode bounds")
		}
		x.Code[i] = cov4Record{Kind: k, A: uint32(n.Slot), B: uint32(n.Target), Span: uint32(i)}
		x.Constants[i] = n.Literal
	}
	return x, nil
}
func cov4Produce(src, file, name string) (cov4Bundle, error) {
	m, e := canonical.Check(src, file)
	if e != nil {
		return cov4Bundle{}, e
	}
	if canonical.HasRenewal(m) {
		return cov4Bundle{}, cov4Bad("renewal manuscript")
	}
	if len(src) > cov4MaxSource {
		return cov4Bundle{}, cov4Bad("source bounds")
	}
	targets := map[string]int{}
	for i, w := range m.Works {
		targets[w.Name] = i
	}
	root, ok := targets[name]
	if !ok {
		return cov4Bundle{}, cov4Bad("producer missing root")
	}
	q := cov4Bundle{Version: cov4Version, Source: sha256.Sum256([]byte(src)), File: file, RootName: name, Root: root, Policy: cov4Policy}
	seen := map[int]bool{root: true}
	queue := []int{root}
	indegrees := map[int]int{root: 0}
	adj := map[int][]int{}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		x, e := cov4EncodeWork(src, m, id, targets)
		if e != nil {
			return cov4Bundle{}, e
		}
		if len(x.Code) > r3bMaxPC || x.Slots > r3bMaxSlots {
			return cov4Bundle{}, cov4Bad("per-work bounds")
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
					if len(seen) > cov4MaxWorks {
						return cov4Bundle{}, cov4Bad("WORK count")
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
		return cov4Bundle{}, cov4Bad("producer cycle")
	}
	sort.Slice(q.Works, func(i, j int) bool { return q.Works[i].ID < q.Works[j].ID })
	if e := cov4Shape(q); e != nil {
		return cov4Bundle{}, e
	}
	return q, nil
}
func cov4Shape(q cov4Bundle) error {
	if q.Version != cov4Version || q.Policy != cov4Policy || len(q.Works) == 0 || len(q.Works) > cov4MaxWorks || len(q.File) > cov4MaxString || len(q.RootName) > cov4MaxString || q.Root < 0 {
		return cov4Bad("header")
	}
	pc, slots, bytes, prev := 0, 0, 0, -1
	for _, w := range q.Works {
		if w.ID <= prev || len(w.Name) > cov4MaxString || w.Parameters < 0 || w.Parameters > w.Slots || w.Slots > r3bMaxSlots || len(w.Code) == 0 || len(w.Code) > r3bMaxPC || len(w.Spans) != len(w.Code) || len(w.Constants) != len(w.Code) || len(w.Types) != w.Slots || !cov4Domain(w.Return) {
			return cov4Bad("work shape")
		}
		for _, d := range w.Types {
			if !cov4Domain(d) {
				return cov4Bad("slot type")
			}
		}
		prev = w.ID
		pc += len(w.Code)
		slots += w.Slots
		if pc > cov4MaxPC || slots > cov4MaxAggregateSlots {
			return cov4Bad("aggregate executable storage")
		}
		for _, c := range w.Constants {
			if len(c) > cov4MaxString {
				return cov4Bad("literal length")
			}
			bytes += len(c)
			if bytes > cov4MaxText {
				return cov4Bad("aggregate constant bytes")
			}
		}
	}
	return nil
}
func cov4Own(q cov4Bundle) cov4Bundle {
	q.Works = append([]cov4Work(nil), q.Works...)
	for i := range q.Works {
		w := &q.Works[i]
		w.Code = append([]cov4Record(nil), w.Code...)
		w.Spans = append([]canonical.Span(nil), w.Spans...)
		w.Constants = append([]string(nil), w.Constants...)
		w.Types = append([]string(nil), w.Types...)
	}
	return q
}

// Separate numeric decoder; not the producer's encoding table.
func cov4Decode(q cov4Bundle, w cov4Work) (r1Plan, error) {
	p := r1Plan{Source: q.Source, Work: w.Name, Parameters: w.Parameters, Slots: w.Slots, Code: make([]r1Node, len(w.Code)), Spans: w.Spans}
	ordinary := []r1Op{"", r1Charge, r1Poll, r1History, r1Literal, r1Load, r1Bind, r2MutationBegin, r2MutationCommit, r2Back, r2ScopeExit, r1JumpFalse, r1Jump, r1Return, r1Op(canonical.OpNegate), r1Op(canonical.OpAdd), r1Op(canonical.OpSubtract), r1Op(canonical.OpMultiply), r1Op(canonical.OpEqual), r1Op(canonical.OpNotEqual), r1Op(canonical.OpLess), r1Op(canonical.OpLessEqual), r1Op(canonical.OpGreater), r1Op(canonical.OpGreaterEqual)}
	for i, r := range w.Code {
		if r.Reserved != 0 || r.Span != uint32(i) || r.A > 1<<24 || r.B > 1<<24 {
			return r1Plan{}, cov4Bad("record shape")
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
				n.Op = cov4Precheck
			case 31:
				n.Op = cov4Stage
			case 32:
				n.Op = cov4Enter
			case 33:
				n.Op = cov4Restore
			case 34:
				n.Op = cov4Post
			case 35:
				n.Op = cov4Finish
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
				return r1Plan{}, cov4Bad("unknown numeric kind")
			}
		}
		if n.Op == r1Literal {
			z, ok := new(big.Int).SetString(n.Literal, 10)
			if !ok || z.String() != n.Literal || z.BitLen() > 65536 {
				return r1Plan{}, cov4Bad("noncanonical literal")
			}
		} else if n.Literal != "" {
			return r1Plan{}, cov4Bad("unused constant")
		}
		p.Code[i] = n
	}
	return p, nil
}
func cov4Admit(src, file, name string, submitted cov4Bundle) (cov4Bundle, error) {
	m, e := canonical.Check(src, file)
	if e != nil {
		return cov4Bundle{}, e
	}
	if canonical.HasRenewal(m) {
		return cov4Bundle{}, cov4Bad("renewal manuscript")
	}
	if len(src) > cov4MaxSource {
		return cov4Bundle{}, cov4Bad("source bounds")
	}
	if e := cov4Shape(submitted); e != nil {
		return cov4Bundle{}, e
	}
	q := cov4Own(submitted)
	targets := map[string]int{}
	for i, w := range m.Works {
		targets[w.Name] = i
	}
	root, ok := targets[name]
	if !ok || q.Source != sha256.Sum256([]byte(src)) || q.File != file || q.RootName != name || q.Root != root {
		return cov4Bundle{}, cov4Bad("stale root/source")
	}
	signatures := map[int]cov4Signature{}
	for _, w := range q.Works {
		signatures[w.ID] = cov4Signature{append([]string(nil), w.Types[:w.Parameters]...), w.Return}
	}
	adj := map[int][]int{}
	for _, w := range q.Works {
		if w.ID >= len(m.Works) {
			return cov4Bundle{}, cov4Bad("unknown ordinal")
		}
		s := m.Works[w.ID]
		if s.Name != w.Name || s.Span != w.Span || s.Name == "MAIN" || s.ReturnType != w.Return || !cov4Domain(s.ReturnType) || s.Sealed || s.SealToken != "" || s.BroadContext || len(s.Context) != 0 || len(s.RequiredContext) != 0 || len(s.Parameters) != w.Parameters {
			return cov4Bundle{}, cov4Bad("work authority/signature")
		}
		p, e := cov4Decode(q, w)
		if e != nil {
			return cov4Bundle{}, e
		}
		v := cov4Match{p: p, targets: targets, types: w.Types, works: m.Works, ret: s.ReturnType}
		for _, param := range s.Parameters {
			if !cov4Domain(param.Type) || param.ToAlter {
				return cov4Bundle{}, cov4Bad("parameter authority")
			}
			if e = v.declare(param.Name, param.Type); e != nil {
				return cov4Bundle{}, e
			}
		}
		if e = v.passage(s.Body); e != nil {
			return cov4Bundle{}, e
		}
		if v.pos != len(p.Code) || v.slots != w.Slots {
			return cov4Bundle{}, cov4Bad("trailing or omitted records/slots")
		}
		if e = cov4Flow(p, w.Types, w.Return, signatures); e != nil {
			return cov4Bundle{}, e
		}
		adj[w.ID] = v.edges
	}
	// Distinct DFS active-path proof of cycle freedom and exact closure.
	colors := map[int]uint8{}
	seen := 0
	var visit func(int) error
	visit = func(i int) error {
		if colors[i] == 1 {
			return cov4Bad("cycle")
		}
		if colors[i] == 2 {
			return nil
		}
		edges, ok := adj[i]
		if !ok {
			return cov4Bad("missing executable member")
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
		return cov4Bundle{}, e
	}
	if seen != len(q.Works) {
		return cov4Bundle{}, cov4Bad("unreferenced executable member")
	}
	regen, err := cov4Produce(src, file, name)
	if err != nil || !reflect.DeepEqual(regen, q) {
		return cov4Bundle{}, cov4Bad("exact regeneration")
	}
	return q, nil
}

type cov4Signature struct {
	params []string
	ret    string
}

func cov4Domain(d string) bool { return d == "INTEGER" || d == "BOOLEAN" }
func cov4Flow(p r1Plan, types []string, ret string, signatures map[int]cov4Signature) error {
	bad := cov4Bad
	if len(p.Code) == 0 || len(p.Spans) != len(p.Code) || p.Slots < 0 || p.Slots > r3bMaxSlots || p.Parameters < 0 || p.Parameters > p.Slots || len(types) != p.Slots || !cov4Domain(ret) {
		return bad("flow bounds")
	}
	interior := map[int]bool{}
	regions := map[int]int{}
	anchor := -1
	for pc, n := range p.Code {
		if n.Op == cov4Precheck {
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
			regions[pc] = anchor + 1
		}
		if n.Op == cov4Finish {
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
		case cov4Precheck:
			if n.Slot < 0 || n.Slot > p.Slots || n.Target < 0 || n.Target > r3bMaxSlots {
				return bad("capture/arity bounds")
			}
		case cov4Stage:
			if anchor < 0 || n.Slot != anchor || n.Target < 0 || n.Target >= r3bMaxSlots {
				return bad("stage bounds")
			}
		case cov4Enter:
			if _, ok := signatures[n.Slot]; anchor < 0 || !ok || n.Target != pc+1 || n.Target >= len(p.Code) {
				return bad("entry bounds")
			}
		case cov4Restore, cov4Post:
			if anchor < 0 || n.Slot != anchor || n.Target != 0 {
				return bad("restore/post bounds")
			}
		case cov4Finish:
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
			if (interior[n.Target] || interior[pc]) && !((n.Op == cov3bAnd || n.Op == cov3bOr) && regions[n.Target] != 0 && regions[n.Target] == regions[pc]) || n.Target < len(p.Code) && p.Code[n.Target].Op == cov4Precheck {
				return bad("edge enters/exits pending region")
			}
		}
	}
	type state struct {
		stack                                         string // typed stack, I or B
		staged                                        string
		result                                        string
		mutation, pending, phase, capture, argc, next int
		history                                       bool
		init                                          []bool
	}
	typ := func(s string) string {
		if s == "INTEGER" {
			return "I"
		}
		if s == "BOOLEAN" {
			return "B"
		}
		return "?"
	}
	for _, d := range types {
		if !cov4Domain(d) {
			return bad("invalid static slot type")
		}
	}
	states := make([]*state, len(p.Code)+1)
	initial := &state{init: make([]bool, p.Slots), mutation: -1, pending: -1}
	for i := 0; i < p.Parameters; i++ {
		initial.init[i] = true
	}
	states[0] = initial
	merge := func(pc int, s state) error {
		if old := states[pc]; old != nil {
			if !reflect.DeepEqual(*old, s) {
				return bad("inconsistent typed join")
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
		pop := func(w string) bool {
			if len(s.stack) < len(w) || s.stack[len(s.stack)-len(w):] != w {
				return false
			}
			s.stack = s.stack[:len(s.stack)-len(w)]
			return true
		}
		if s.mutation >= 0 && (n.Op == r1Jump || n.Op == r2Back || n.Op == r2ScopeExit || n.Op == r1JumpFalse || n.Op == r1Return || n.Op == r1Bind || n.Op == r1History || n.Op == cov4Precheck) {
			return bad("interrupted mutation")
		}
		if s.pending >= 0 {
			if s.phase == 1 {
				switch n.Op {
				case r1Poll, r1Charge, r1Load, r1Literal, cov3bFalse, cov3bTrue, cov3bNot, cov3bAnd, cov3bOr, r1Op(canonical.OpNegate), r1Op(canonical.OpAdd), r1Op(canonical.OpSubtract), r1Op(canonical.OpMultiply), r1Op(canonical.OpDivide), r1Op(canonical.OpRemainder), r1Op(canonical.OpEqual), r1Op(canonical.OpNotEqual), r1Op(canonical.OpLess), r1Op(canonical.OpLessEqual), r1Op(canonical.OpGreater), r1Op(canonical.OpGreaterEqual), cov4Stage, cov4Enter:
				default:
					return bad("interrupted typed argument staging")
				}
			}
			if s.phase == 2 && n.Op != cov4Restore || s.phase == 3 && n.Op != cov4Post || s.phase == 4 && n.Op != cov4Finish {
				return bad("interrupted return/capture obligations")
			}
		}
		switch n.Op {
		case cov4Precheck:
			if s.pending != -1 || s.stack != "" || s.history || s.mutation != -1 || n.Slot > 0 && s.init[n.Slot-1] {
				return bad("precheck state")
			}
			s.pending = pc
			s.phase = 1
			s.capture = n.Slot
			s.argc = n.Target
			s.next = 0
		case cov4Stage:
			if s.pending != n.Slot || s.phase != 1 || n.Target != s.next || s.next >= s.argc || len(s.stack) != 1 {
				return bad("argument order/type shape")
			}
			s.staged += s.stack
			s.stack = ""
			s.next++
		case cov4Enter:
			sig, ok := signatures[n.Slot]
			argtypes := ""
			for _, d := range sig.params {
				argtypes += typ(d)
			}
			if !ok || s.phase != 1 || s.pending < 0 || s.next != s.argc || len(sig.params) != s.argc || argtypes != s.staged || s.stack != "" || !cov4Domain(sig.ret) {
				return bad("typed call entry")
			}
			s.phase = 2
			s.result = typ(sig.ret)
		case cov4Restore:
			if s.pending != n.Slot || s.phase != 2 || s.stack != "" {
				return bad("return restore")
			}
			s.phase = 3
		case cov4Post:
			if s.pending != n.Slot || s.phase != 3 || s.stack != "" {
				return bad("post lifetime")
			}
			s.phase = 4
		case cov4Finish:
			if s.pending != n.Slot || s.phase != 4 || n.Target != s.capture || s.stack != "" {
				return bad("capture obligations")
			}
			if s.capture > 0 {
				id := s.capture - 1
				if s.init[id] || typ(types[id]) != s.result {
					return bad("capture domain")
				}
				s.init[id] = true
			}
			s.pending = -1
			s.phase = 0
			s.capture = 0
			s.argc = 0
			s.next = 0
			s.result = ""
			s.staged = ""
		case r1Charge, r1Poll:
		case r1History:
			if s.history || s.stack != "" {
				return bad("duplicated history")
			}
			s.history = true
		case r1Literal:
			s.stack += "I"
		case cov3bFalse, cov3bTrue:
			s.stack += "B"
		case r1Load:
			if !s.init[n.Slot] {
				return bad("uninitialized or escaped binding")
			}
			s.stack += typ(types[n.Slot])
		case r1Bind:
			if s.init[n.Slot] || !pop(typ(types[n.Slot])) || s.stack != "" || s.history {
				return bad("binding domain")
			}
			s.init[n.Slot] = true
		case r2MutationBegin:
			if !s.init[n.Slot] || s.stack != "" || s.history || s.mutation != -1 {
				return bad("mutation begin")
			}
			s.mutation = n.Slot
		case r2MutationCommit:
			if !s.init[n.Slot] || !pop(typ(types[n.Slot])) || s.stack != "" || s.history || s.mutation != n.Slot {
				return bad("mutation commit domain")
			}
			s.mutation = -1
		case r1Op(canonical.OpNegate):
			if !pop("I") {
				return bad("integer unary operand")
			}
			s.stack += "I"
		case r1Op(canonical.OpAdd), r1Op(canonical.OpSubtract), r1Op(canonical.OpMultiply), r1Op(canonical.OpDivide), r1Op(canonical.OpRemainder):
			if !pop("II") {
				return bad("integer operands")
			}
			s.stack += "I"
		case r1Op(canonical.OpEqual), r1Op(canonical.OpNotEqual):
			if !pop("II") && !pop("BB") {
				return bad("equality domains")
			}
			s.stack += "B"
		case r1Op(canonical.OpLess), r1Op(canonical.OpLessEqual), r1Op(canonical.OpGreater), r1Op(canonical.OpGreaterEqual):
			if !pop("II") {
				return bad("integer order operands")
			}
			s.stack += "B"
		case cov3bNot:
			if !pop("B") {
				return bad("logical negation")
			}
			s.stack += "B"
		case cov3bAnd, cov3bOr:
			if !pop("B") {
				return bad("logical operand")
			}
			skip := s
			skip.stack += "B"
			if err := merge(n.Target, skip); err != nil {
				return err
			}
		case r1JumpFalse:
			if !pop("B") || s.stack != "" || s.history {
				return bad("branch operand")
			}
			if err := merge(n.Target, s); err != nil {
				return err
			}
		case r2ScopeExit:
			if s.stack != "" || s.history || s.mutation != -1 {
				return bad("scope exit")
			}
			for j := n.Slot; j < n.Target; j++ {
				s.init[j] = false
			}
		case r2Back:
			if s.stack != "" || s.history || s.mutation != -1 || states[n.Target] == nil || !reflect.DeepEqual(*states[n.Target], s) {
				return bad("cycle mismatch")
			}
			continue
		case r1Jump:
			if s.stack != "" || s.history {
				return bad("jump stack")
			}
			if err := merge(n.Target, s); err != nil {
				return err
			}
			continue
		case r1Return:
			if !s.history || !pop(typ(ret)) || s.stack != "" || s.pending != -1 || s.mutation != -1 {
				return bad("typed return obligations")
			}
			returns++
			continue
		default:
			return bad("unexpected flow record")
		}
		if len(s.stack) > r3bMaxPC {
			return bad("operand stack bound")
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
