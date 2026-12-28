// Isolated research COV.2a. This file is deliberately test-only. A verified
// descriptor is not executable code and never reaches a maintained dispatcher.
package compiler

import (
	"crypto/sha256"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

const (
	cov2Version    = "COV.2a-structural-1"
	cov2MaxRecords = 4096
	cov2MaxSlots   = 512
	cov2Phases     = "charge-invoke;capture-precheck;arguments-left-to-right;charge-entry;depth-check;fresh-frame;owned-return;restore;post-call-lifetime;optional-capture"
)

type cov2Record struct {
	Path, Kind, Domain, Name, Operator, Literal, Binding string
	Span                                                 canonical.Span
}
type cov2Site struct {
	Record, Caller, Target, Arity               int
	TargetName, Capture, CaptureBinding, Phases string
	Span, TargetSpan                            canonical.Span
	Arguments                                   []int
}
type cov2Work struct {
	ID      int
	Name    string
	Span    canonical.Span
	Records []cov2Record
	Sites   []cov2Site
	Slots   int
}
type cov2Bundle struct {
	Version, File, RootName string
	Source                  [32]byte
	Root                    int
	Works                   []cov2Work
}

func cov2Unsupported(s string) error { return fmt.Errorf("COV.2a unsupported or malformed: %s", s) }

// Supplier: closure queue and a flat source-order preorder record tree.
// Binding identity is WORK-scoped by table ordinal and exact declaration path.
type cov2Supply struct {
	m     *canonical.Manuscript
	total int
	plan  cov2Work
}

func (a *cov2Supply) emit(r cov2Record) int {
	a.total++
	a.plan.Records = append(a.plan.Records, r)
	return len(a.plan.Records) - 1
}
func cov2CloneEnv(m map[string]string) map[string]string {
	c := map[string]string{}
	for k, v := range m {
		c[k] = v
	}
	return c
}
func (a *cov2Supply) expr(x *canonical.Expression, path string, env map[string]string) (string, error) {
	if x == nil {
		return "", cov2Unsupported("missing expression")
	}
	r := cov2Record{Path: path, Kind: "E:" + string(x.Kind), Span: x.Span}
	domain := "INTEGER"
	switch x.Kind {
	case canonical.IntegerExpression:
		r.Literal = x.Value
	case canonical.ReferenceExpression:
		r.Name = x.Value
		r.Binding = env[x.Value]
		if r.Binding == "" {
			return "", cov2Unsupported("nonlexical reference")
		}
	case canonical.UnaryExpression:
		if x.Operator != canonical.OpNegate {
			return "", cov2Unsupported("unary")
		}
		r.Operator = x.Operator
	case canonical.BinaryExpression:
		r.Operator = x.Operator
		switch x.Operator {
		case canonical.OpAdd, canonical.OpSubtract, canonical.OpMultiply:
		case canonical.OpEqual, canonical.OpNotEqual, canonical.OpLess, canonical.OpLessEqual, canonical.OpGreater, canonical.OpGreaterEqual:
			domain = "BOOLEAN"
		default:
			return "", cov2Unsupported("binary " + x.Operator)
		}
	default:
		return "", cov2Unsupported("expression " + string(x.Kind))
	}
	r.Domain = domain
	a.emit(r)
	if x.Kind == canonical.BinaryExpression {
		d, e := a.expr(x.Left, path+"/l", env)
		if e != nil {
			return "", e
		}
		if d != "INTEGER" {
			return "", cov2Unsupported("left domain")
		}
	}
	if x.Kind == canonical.BinaryExpression || x.Kind == canonical.UnaryExpression {
		d, e := a.expr(x.Right, path+"/r", env)
		if e != nil {
			return "", e
		}
		if d != "INTEGER" {
			return "", cov2Unsupported("right domain")
		}
	}
	return domain, nil
}
func (a *cov2Supply) root(x *canonical.Expression, path, want string, env map[string]string) error {
	got, e := a.expr(x, path, env)
	if e != nil {
		return e
	}
	if got != want {
		return cov2Unsupported("root domain")
	}
	return nil
}
func (a *cov2Supply) body(body []canonical.Instruction, path string, env map[string]string) error {
	for i, in := range body {
		if a.total >= cov2MaxRecords {
			return cov2Unsupported("aggregate descriptor limit")
		}
		k := fmt.Sprintf("%s/%d", path, i)
		if in.Invisible || in.Ephemeral || in.BroadContext || in.Seal != nil || len(in.Context) > 0 {
			return cov2Unsupported("protected/context/temporary")
		}
		r := cov2Record{Path: k, Kind: "I:" + string(in.Kind), Span: in.Span, Name: in.Name}
		switch in.Kind {
		case canonical.Establishment:
			if in.Type != "" && in.Type != "INTEGER" || env[in.Name] != "" {
				return cov2Unsupported("establish")
			}
			r.Domain = "INTEGER"
			r.Binding = k
			a.emit(r)
			if e := a.root(in.Expression, k+"/expr", "INTEGER", env); e != nil {
				return e
			}
			env[in.Name] = k
			a.plan.Slots++
		case canonical.Mutation:
			r.Domain = "INTEGER"
			r.Binding = env[in.Name]
			if r.Binding == "" {
				return cov2Unsupported("mutation")
			}
			a.emit(r)
			if e := a.root(in.Expression, k+"/expr", "INTEGER", env); e != nil {
				return e
			}
		case canonical.Return:
			r.Domain = "INTEGER"
			a.emit(r)
			if e := a.root(in.Expression, k+"/expr", "INTEGER", env); e != nil {
				return e
			}
		case canonical.Invocation:
			r.Domain = "INTEGER"
			if in.Capture != "" {
				r.Binding = k + "/capture"
				if env[in.Capture] != "" {
					return cov2Unsupported("capture")
				}
			}
			idx := a.emit(r)
			target := -1
			for j := range a.m.Works {
				if a.m.Works[j].Name == in.Name {
					target = j
					break
				}
			}
			if target < 0 {
				return cov2Unsupported("target absent")
			}
			w := a.m.Works[target]
			if len(w.Parameters) != len(in.Arguments) {
				return cov2Unsupported("arity")
			}
			site := cov2Site{Record: idx, Caller: a.plan.ID, Target: target, Arity: len(in.Arguments), TargetName: in.Name, Capture: in.Capture, CaptureBinding: r.Binding, Phases: cov2Phases, Span: in.Span, TargetSpan: w.Span}
			for j, arg := range in.Arguments {
				site.Arguments = append(site.Arguments, len(a.plan.Records))
				if e := a.root(arg, fmt.Sprintf("%s/arg/%d", k, j), "INTEGER", env); e != nil {
					return e
				}
			}
			a.plan.Sites = append(a.plan.Sites, site)
			if in.Capture != "" {
				env[in.Capture] = r.Binding
				a.plan.Slots++
			}
		case canonical.Iteration:
			a.emit(r)
			if e := a.root(in.Expression, k+"/guard", "BOOLEAN", env); e != nil {
				return e
			}
			if e := a.body(in.Body, k+"/body", cov2CloneEnv(env)); e != nil {
				return e
			}
		case canonical.Conditional:
			a.emit(r)
			for j, b := range in.Branches {
				bp := fmt.Sprintf("%s/branch/%d", k, j)
				a.emit(cov2Record{Path: bp, Kind: "BRANCH", Span: b.Span})
				if b.Condition != nil {
					if e := a.root(b.Condition, bp+"/guard", "BOOLEAN", env); e != nil {
						return e
					}
				}
				if e := a.body(b.Body, bp+"/body", cov2CloneEnv(env)); e != nil {
					return e
				}
			}
		default:
			return cov2Unsupported("instruction " + string(in.Kind))
		}
		if a.plan.Slots > cov2MaxSlots || a.total > cov2MaxRecords {
			return cov2Unsupported("descriptor or slot limit")
		}
	}
	return nil
}
func cov2Produce(src, file, name string) (cov2Bundle, error) {
	m, err := canonical.Check(src, file)
	if err != nil {
		return cov2Bundle{}, err
	}
	if len(src) > cov2MaxSource || len(file) > cov2MaxString || len(name) > cov2MaxString {
		return cov2Bundle{}, cov2Unsupported("header size")
	}
	root := -1
	for i, w := range m.Works {
		if w.Name == name {
			root = i
			break
		}
	}
	if root < 0 {
		return cov2Bundle{}, cov2Unsupported("unknown root")
	}
	b := cov2Bundle{Version: cov2Version, File: file, RootName: name, Source: sha256.Sum256([]byte(src)), Root: root}
	a := cov2Supply{m: m}
	seen := map[int]bool{root: true}
	queue := []int{root}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		w := m.Works[id]
		if w.Name == "MAIN" || w.ReturnType != "INTEGER" || w.Sealed || w.BroadContext || len(w.RequiredContext) > 0 || len(w.Context) > 0 {
			return cov2Bundle{}, cov2Unsupported("work signature")
		}
		a.plan = cov2Work{ID: id, Name: w.Name, Span: w.Span, Slots: len(w.Parameters)}
		env := map[string]string{}
		for i, param := range w.Parameters {
			if param.ToAlter || param.Type != "INTEGER" || env[param.Name] != "" {
				return cov2Bundle{}, cov2Unsupported("parameter")
			}
			key := fmt.Sprintf("param/%d", i)
			env[param.Name] = key
			a.emit(cov2Record{Path: key, Kind: "PARAM", Domain: "INTEGER", Name: param.Name, Binding: key, Span: param.Span})
		}
		if e := a.body(w.Body, "body", env); e != nil {
			return cov2Bundle{}, e
		}
		if a.total > cov2MaxRecords || a.plan.Slots > cov2MaxSlots {
			return cov2Bundle{}, cov2Unsupported("descriptor limit")
		}
		for _, s := range a.plan.Sites {
			if !seen[s.Target] {
				seen[s.Target] = true
				queue = append(queue, s.Target)
				if len(seen) > cov2MaxWorks {
					return cov2Bundle{}, cov2Unsupported("work count")
				}
			}
		}
		b.Works = append(b.Works, a.plan)
	}
	sort.Slice(b.Works, func(i, j int) bool { return b.Works[i].ID < b.Works[j].ID })
	// Supplier may build a cyclic graph; the separate admission gate decides.
	return b, nil
}

// Independent submitted-record verifier. It never calls the supplier or
// rebuilds the producer's bundle. Linear consumption is checked against fresh
// source, with a distinct stack of lexical scopes and independent graph proof.
type cov2Scope struct {
	parent       *cov2Scope
	declarations map[string]string
}

func (s *cov2Scope) lookup(n string) string {
	for q := s; q != nil; q = q.parent {
		if k, ok := q.declarations[n]; ok {
			return k
		}
	}
	return ""
}

type cov2Match struct {
	plan                *cov2Work
	record, site, slots int
	byName              map[string]int
	m                   *canonical.Manuscript
}

func (v *cov2Match) require(r cov2Record) error {
	if v.record >= len(v.plan.Records) || v.plan.Records[v.record] != r {
		return cov2Unsupported(fmt.Sprintf("record %s/%d", v.plan.Name, v.record))
	}
	v.record++
	return nil
}
func (v *cov2Match) expression(e *canonical.Expression, path, want string, s *cov2Scope) error {
	if e == nil {
		return cov2Unsupported("missing expression")
	}
	check := cov2Record{Path: path, Kind: "E:" + string(e.Kind), Domain: want, Span: e.Span}
	switch e.Kind {
	case canonical.IntegerExpression:
		if want != "INTEGER" || e.Left != nil || e.Right != nil {
			return cov2Unsupported("literal kind")
		}
		check.Literal = e.Value
	case canonical.ReferenceExpression:
		check.Name = e.Value
		check.Binding = s.lookup(e.Value)
		if want != "INTEGER" || check.Binding == "" {
			return cov2Unsupported("reference")
		}
	case canonical.UnaryExpression:
		if want != "INTEGER" || e.Operator != canonical.OpNegate || e.Left != nil {
			return cov2Unsupported("unary domain")
		}
		check.Operator = e.Operator
	case canonical.BinaryExpression:
		check.Operator = e.Operator
		isArithmetic := e.Operator == canonical.OpAdd || e.Operator == canonical.OpSubtract || e.Operator == canonical.OpMultiply
		isComparison := e.Operator == canonical.OpEqual || e.Operator == canonical.OpNotEqual || e.Operator == canonical.OpGreater || e.Operator == canonical.OpLess || e.Operator == canonical.OpGreaterEqual || e.Operator == canonical.OpLessEqual
		if !(isArithmetic && want == "INTEGER" || isComparison && want == "BOOLEAN") {
			return cov2Unsupported("operator domain")
		}
	default:
		return cov2Unsupported("expression feature")
	}
	if err := v.require(check); err != nil {
		return err
	}
	if e.Kind == canonical.BinaryExpression {
		if err := v.expression(e.Left, path+"/l", "INTEGER", s); err != nil {
			return err
		}
	}
	if e.Kind == canonical.BinaryExpression || e.Kind == canonical.UnaryExpression {
		return v.expression(e.Right, path+"/r", "INTEGER", s)
	}
	return nil
}
func (v *cov2Match) declare(s *cov2Scope, name, key string) error {
	if name == "" || s.lookup(name) != "" {
		return cov2Unsupported("invalid binding")
	}
	s.declarations[name] = key
	v.slots++
	if v.slots > cov2MaxSlots {
		return cov2Unsupported("slot count")
	}
	return nil
}
func (v *cov2Match) passage(xs []canonical.Instruction, path string, s *cov2Scope) error {
	for i, x := range xs {
		k := fmt.Sprintf("%s/%d", path, i)
		if x.Invisible || x.Ephemeral || x.BroadContext || x.Seal != nil || len(x.Context) != 0 || len(x.Recovery) != 0 || x.Altar != nil {
			return cov2Unsupported("instruction boundary")
		}
		r := cov2Record{Path: k, Kind: "I:" + string(x.Kind), Name: x.Name, Span: x.Span}
		// Verify instruction shape and independent lexical/environment obligations.
		switch x.Kind {
		case canonical.Establishment:
			if (x.Type != "" && x.Type != "INTEGER") || s.lookup(x.Name) != "" {
				return cov2Unsupported("declaration")
			}
			r.Domain = "INTEGER"
			r.Binding = k
			if err := v.require(r); err != nil {
				return err
			}
			if err := v.expression(x.Expression, k+"/expr", "INTEGER", s); err != nil {
				return err
			}
			if err := v.declare(s, x.Name, k); err != nil {
				return err
			}
		case canonical.Mutation, canonical.Return:
			r.Domain = "INTEGER"
			if x.Kind == canonical.Mutation {
				r.Binding = s.lookup(x.Name)
				if r.Binding == "" {
					return cov2Unsupported("mutation destination")
				}
			}
			if err := v.require(r); err != nil {
				return err
			}
			if err := v.expression(x.Expression, k+"/expr", "INTEGER", s); err != nil {
				return err
			}
		case canonical.Invocation:
			target, ok := v.byName[x.Name]
			if !ok || x.Name == "MAIN" {
				return cov2Unsupported("call target")
			}
			work := v.m.Works[target]
			if work.ReturnType != "INTEGER" || len(work.Parameters) != len(x.Arguments) {
				return cov2Unsupported("call contract")
			}
			if x.Capture != "" {
				if s.lookup(x.Capture) != "" {
					return cov2Unsupported("duplicate capture")
				}
				r.Binding = k + "/capture"
			}
			r.Domain = "INTEGER"
			idx := v.record
			if err := v.require(r); err != nil {
				return err
			}
			if v.site >= len(v.plan.Sites) {
				return cov2Unsupported("missing site")
			}
			b := v.plan.Sites[v.site]
			v.site++
			if b.Record != idx || b.Caller != v.plan.ID || b.Target != target || b.TargetName != x.Name || b.Arity != len(x.Arguments) || len(b.Arguments) != len(x.Arguments) || b.Capture != x.Capture || b.CaptureBinding != r.Binding || b.Span != x.Span || b.TargetSpan != work.Span || b.Phases != cov2Phases {
				return cov2Unsupported("call identity or phases")
			}
			for j, arg := range x.Arguments {
				if work.Parameters[j].Type != "INTEGER" || work.Parameters[j].ToAlter || b.Arguments[j] != v.record {
					return cov2Unsupported("argument root/order")
				}
				if err := v.expression(arg, fmt.Sprintf("%s/arg/%d", k, j), "INTEGER", s); err != nil {
					return err
				}
			}
			if x.Capture != "" {
				if err := v.declare(s, x.Capture, r.Binding); err != nil {
					return err
				}
			}
		case canonical.Iteration:
			if err := v.require(r); err != nil {
				return err
			}
			if err := v.expression(x.Expression, k+"/guard", "BOOLEAN", s); err != nil {
				return err
			}
			if err := v.passage(x.Body, k+"/body", &cov2Scope{s, map[string]string{}}); err != nil {
				return err
			}
		case canonical.Conditional:
			if err := v.require(r); err != nil {
				return err
			}
			for j, b := range x.Branches {
				bp := fmt.Sprintf("%s/branch/%d", k, j)
				if err := v.require(cov2Record{Path: bp, Kind: "BRANCH", Span: b.Span}); err != nil {
					return err
				}
				if b.Condition != nil {
					if err := v.expression(b.Condition, bp+"/guard", "BOOLEAN", s); err != nil {
						return err
					}
				}
				if err := v.passage(b.Body, bp+"/body", &cov2Scope{s, map[string]string{}}); err != nil {
					return err
				}
			}
		default:
			return cov2Unsupported("unsupported instruction")
		}
	}
	return nil
}

// Validate shape before copying/subsequent record traversal. The submitted
// table is in-memory research data, not a decoder for untrusted wire input.
func cov2Shape(b cov2Bundle) error {
	if b.Version != cov2Version || len(b.File) > cov2MaxString || len(b.RootName) > cov2MaxString || len(b.Works) == 0 || len(b.Works) > cov2MaxWorks {
		return cov2Unsupported("header")
	}
	total := 0
	textBytes := len(b.File) + len(b.RootName) + len(b.Version)
	for i, w := range b.Works {
		if w.ID < 0 || (i > 0 && w.ID <= b.Works[i-1].ID) || w.Slots < 0 || w.Slots > cov2MaxSlots || len(w.Records) == 0 || len(w.Records) > cov2MaxRecords-total || len(w.Sites) > len(w.Records) || len(w.Name) > cov2MaxString {
			return cov2Unsupported("work shape/bounds")
		}
		total += len(w.Records)
		textBytes += len(w.Name)
		for _, r := range w.Records {
			for _, s := range []string{r.Path, r.Kind, r.Domain, r.Name, r.Operator, r.Literal, r.Binding} {
				if len(s) > cov2MaxString {
					return cov2Unsupported("record text bounds")
				}
				textBytes += len(s)
				if textBytes > cov2MaxText {
					return cov2Unsupported("aggregate text bytes")
				}
			}
		}
		for _, s := range w.Sites {
			if s.Record < 0 || s.Record >= len(w.Records) || s.Arity < 0 || s.Arity > cov2MaxSlots || len(s.Arguments) != s.Arity {
				return cov2Unsupported("site bounds")
			}
			for _, id := range s.Arguments {
				if id < 0 || id >= len(w.Records) {
					return cov2Unsupported("argument bounds")
				}
			}
			for _, str := range []string{s.TargetName, s.Capture, s.CaptureBinding, s.Phases} {
				if len(str) > cov2MaxString {
					return cov2Unsupported("site text bounds")
				}
				textBytes += len(str)
				if textBytes > cov2MaxText {
					return cov2Unsupported("aggregate text bytes")
				}
			}
		}
	}
	return nil
}
func cov2Own(b cov2Bundle) cov2Bundle {
	b.Works = append([]cov2Work(nil), b.Works...)
	for i := range b.Works {
		w := &b.Works[i]
		w.Records = append([]cov2Record(nil), w.Records...)
		w.Sites = append([]cov2Site(nil), w.Sites...)
		for j := range w.Sites {
			w.Sites[j].Arguments = append([]int(nil), w.Sites[j].Arguments...)
		}
	}
	return b
}

// Fresh source CHECK first; no actual executable plan published on success.
func cov2Admit(src, file, name string, submitted cov2Bundle) (cov2Bundle, error) {
	m, err := canonical.Check(src, file)
	if err != nil {
		return cov2Bundle{}, err
	}
	if len(src) > cov2MaxSource {
		return cov2Bundle{}, cov2Unsupported("source size")
	}
	if err := cov2Shape(submitted); err != nil {
		return cov2Bundle{}, err
	}
	b := cov2Own(submitted)
	if b.Source != sha256.Sum256([]byte(src)) || b.File != file || b.RootName != name {
		return cov2Bundle{}, cov2Unsupported("stale source/file/root")
	}
	byName := map[string]int{}
	for i, w := range m.Works {
		byName[w.Name] = i
	}
	id, ok := byName[name]
	if !ok || id != b.Root {
		return cov2Bundle{}, cov2Unsupported("root identity")
	}
	included := map[int]*cov2Work{}
	for i := range b.Works {
		p := &b.Works[i]
		if p.ID >= len(m.Works) {
			return cov2Bundle{}, cov2Unsupported("work ID")
		}
		w := m.Works[p.ID]
		if p.Name != w.Name || p.Span != w.Span || w.Name == "MAIN" || w.Sealed || w.SealToken != "" || w.BroadContext || len(w.Context) != 0 || len(w.RequiredContext) != 0 || w.ReturnType != "INTEGER" {
			return cov2Bundle{}, cov2Unsupported("work identity/signature")
		}
		v := cov2Match{plan: p, byName: byName, m: m}
		s := &cov2Scope{nil, map[string]string{}}
		for j, param := range w.Parameters {
			key := fmt.Sprintf("param/%d", j)
			if param.Type != "INTEGER" || param.ToAlter {
				return cov2Bundle{}, cov2Unsupported("param kind")
			}
			if err := v.require(cov2Record{Path: key, Kind: "PARAM", Domain: "INTEGER", Name: param.Name, Binding: key, Span: param.Span}); err != nil {
				return cov2Bundle{}, err
			}
			if err := v.declare(s, param.Name, key); err != nil {
				return cov2Bundle{}, err
			}
		}
		if err := v.passage(w.Body, "body", s); err != nil {
			return cov2Bundle{}, err
		}
		if v.record != len(p.Records) || v.site != len(p.Sites) || v.slots != p.Slots {
			return cov2Bundle{}, cov2Unsupported("omitted/excess nodes or slots")
		}
		included[p.ID] = p
	}
	// A separate reachable-set traversal followed by indegree elimination.
	reach := map[int]bool{b.Root: true}
	q := []int{b.Root}
	for len(q) > 0 {
		u := q[0]
		q = q[1:]
		w := included[u]
		if w == nil {
			return cov2Bundle{}, cov2Unsupported("missing graph member")
		}
		for _, s := range w.Sites {
			if !reach[s.Target] {
				reach[s.Target] = true
				q = append(q, s.Target)
			}
		}
	}
	if len(reach) != len(b.Works) {
		return cov2Bundle{}, cov2Unsupported("unreferenced graph member")
	}
	indeg := map[int]int{}
	for id := range included {
		indeg[id] = 0
	}
	for _, w := range included {
		for _, s := range w.Sites {
			indeg[s.Target]++
		}
	}
	q = nil
	for id, n := range indeg {
		if n == 0 {
			q = append(q, id)
		}
	}
	processed := 0
	for len(q) > 0 {
		u := q[0]
		q = q[1:]
		processed++
		for _, s := range included[u].Sites {
			indeg[s.Target]--
			if indeg[s.Target] == 0 {
				q = append(q, s.Target)
			}
		}
	}
	if processed != len(included) {
		return cov2Bundle{}, cov2Unsupported("cyclic call graph")
	}
	return b, nil
}

const cov2File = "cov2-witness.sic"

func cov2Source(works string) string {
	return "LANGUAGE \"SIC 1.0\".\nGRAMMAR CANONICAL.\nSCROLL COVCalls.\nMODE CHANT.\nPROFILE CIVIL.\n" + works + "\nWORK MAIN:\nCEASE WORK.\n"
}

const cov2ParentBody = `WORK Parent
WITH SIGIL x AS INTEGER
MUST YIELD INTEGER:
SIGIL local AS INTEGER BE x + 2
SUMMON WORK Child WITH SIGIL local TO YIELD SIGIL result
BESTOW local + result
CEASE WORK.
WORK Child
WITH SIGIL local AS INTEGER
MUST YIELD INTEGER:
local BECOMES local * 3
BESTOW local
CEASE WORK.`

func cov2Want(t *testing.T, src string) cov2Bundle {
	t.Helper()
	b, e := cov2Produce(src, cov2File, "Parent")
	if e != nil {
		t.Fatal(e)
	}
	owned, e := cov2Admit(src, cov2File, "Parent", b)
	if e != nil || !reflect.DeepEqual(b, owned) {
		t.Fatal("admit", e)
	}
	return b
}
func TestCOV2Representation(t *testing.T) {
	src := cov2Source(cov2ParentBody)
	b := cov2Want(t, src)
	if len(b.Works) != 2 || len(b.Works[0].Sites) != 1 || b.Works[0].Sites[0].CaptureBinding != "body/1/capture" {
		t.Fatal(b)
	}
	original := cov2Own(b)
	owned, e := cov2Admit(src, cov2File, "Parent", b)
	if e != nil {
		t.Fatal(e)
	}
	b.Works[0].Sites[0].Arguments[0] = 999999
	b.Works[0].Records[0].Binding = "stale"
	b.Works[1].Name = "stale"
	if !reflect.DeepEqual(owned, original) {
		t.Fatal("submitted ownership alias")
	}
	// Multiple distinct actual submitted-field mutations, no evaluator route.
	faults := []struct {
		name   string
		change func(*cov2Bundle)
	}{
		{"version", func(b *cov2Bundle) { b.Version = "v0" }}, {"source", func(b *cov2Bundle) { b.Source[0] ^= 1 }},
		{"file", func(b *cov2Bundle) { b.File = "other.sic" }}, {"root", func(b *cov2Bundle) { b.Root = 1 }},
		{"root name", func(b *cov2Bundle) { b.RootName = "Child" }}, {"work id", func(b *cov2Bundle) { b.Works[1].ID = 999 }},
		{"work name", func(b *cov2Bundle) { b.Works[1].Name = "Other" }}, {"work span", func(b *cov2Bundle) { b.Works[1].Span.Start.Column++ }},
		{"slots", func(b *cov2Bundle) { b.Works[1].Slots++ }}, {"missing work", func(b *cov2Bundle) { b.Works = b.Works[:1] }},
		{"duplicate work", func(b *cov2Bundle) { b.Works = append(b.Works, b.Works[1]) }},
		{"missing site", func(b *cov2Bundle) { b.Works[0].Sites = nil }}, {"duplicate site", func(b *cov2Bundle) { b.Works[0].Sites = append(b.Works[0].Sites, b.Works[0].Sites[0]) }},
		{"caller", func(b *cov2Bundle) { b.Works[0].Sites[0].Caller = 1 }}, {"target", func(b *cov2Bundle) { b.Works[0].Sites[0].Target = 0 }},
		{"target name", func(b *cov2Bundle) { b.Works[0].Sites[0].TargetName = "Parent" }},
		{"target span", func(b *cov2Bundle) { b.Works[0].Sites[0].TargetSpan.End.Offset++ }},
		{"site span", func(b *cov2Bundle) { b.Works[0].Sites[0].Span.Start.Offset++ }},
		{"record index", func(b *cov2Bundle) { b.Works[0].Sites[0].Record++ }},
		{"arity", func(b *cov2Bundle) { b.Works[0].Sites[0].Arity = 0 }},
		{"argument root", func(b *cov2Bundle) { b.Works[0].Sites[0].Arguments[0]-- }},
		{"capture", func(b *cov2Bundle) { b.Works[0].Sites[0].Capture = "" }},
		{"capture binding", func(b *cov2Bundle) { b.Works[0].Sites[0].CaptureBinding = "param/0" }},
		{"phase", func(b *cov2Bundle) { b.Works[0].Sites[0].Phases = "arguments-before-precheck" }},
		{"missing node", func(b *cov2Bundle) { b.Works[0].Records = b.Works[0].Records[:len(b.Works[0].Records)-1] }},
		{"extra node", func(b *cov2Bundle) { b.Works[0].Records = append(b.Works[0].Records, b.Works[0].Records[0]) }},
	}
	for _, x := range faults {
		t.Run(x.name, func(t *testing.T) {
			q := cov2Own(original)
			x.change(&q)
			if _, e := cov2Admit(src, cov2File, "Parent", q); e == nil {
				t.Fatal("accepted malformed")
			}
		})
	}
	n := 0
	for i, w := range original.Works {
		for j := range w.Records {
			for _, field := range []string{"path", "kind", "domain", "span", "binding", "name", "op", "literal"} {
				q := cov2Own(original)
				r := &q.Works[i].Records[j]
				switch field {
				case "path":
					r.Path += "!"
				case "kind":
					r.Kind += "!"
				case "domain":
					r.Domain += "!"
				case "span":
					r.Span.End.Column++
				case "binding":
					r.Binding += "!"
				case "name":
					r.Name += "!"
				case "op":
					r.Operator += "!"
				case "literal":
					r.Literal += "!"
				}
				if _, e := cov2Admit(src, cov2File, "Parent", q); e == nil {
					t.Fatal("accepted altered", i, j, field)
				}
				n++
			}
		}
	}
	if _, e := cov2Admit(strings.Replace(src, "local * 3", "local * 4", 1), cov2File, "Parent", original); e == nil {
		t.Fatal("stale source")
	}
	if _, e := cov2Admit(src, "alias.sic", "Parent", original); e == nil {
		t.Fatal("stale filename")
	}
	t.Logf("COV2_REPRESENTATION exact records=%d sites=1 malformed=%d ownership=PASS stale_source_and_file=PASS", len(original.Works[0].Records)+len(original.Works[1].Records), len(faults)+n)
}
