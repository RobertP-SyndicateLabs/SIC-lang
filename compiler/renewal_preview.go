package compiler

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

const RenewalMaxEvents = 1024
const renewalMaxEventBytes = canonical.RenewalMaxLiteralText + sicIntegerMaxDecimalDigits + 2

// RenewalEvent is a historical acceptance record, never a live capability.
// No external action or callback is invoked during admission or acceptance.
type RenewalEvent struct {
	Generation uint64     `json:"generation"`
	Text       string     `json:"text"`
	Accepted   time.Time  `json:"accepted"`
	Deadline   *time.Time `json:"deadline"`
}
type RenewalReport struct {
	Kind        string         `json:"kind"`
	Steps       int            `json:"steps"`
	Generations uint64         `json:"generations"`
	Events      []RenewalEvent `json:"events"`
}

// ExecuteRenewalPreview explicitly grants the existing platform memory
// observation authority for a bounded historical simulation. It never calls
// an application writer or gives the returned report live action authority.
func ExecuteRenewalPreview(ctx context.Context, source, name string) (RenewalReport, error) {
	return executeRenewalPreview(ctx, source, name, observationAuthorization{provider: observationProvider{filesystem: os.DirFS("/")}, provenance: "MEASURED", maximumAge: observationMaximumAge}, canonicalMaxSteps, nil)
}

type renewalExecution struct {
	base   context.Context
	auth   observationAuthorization
	e      *canonicalExecutor
	frame  *canonicalFrame
	report RenewalReport
	// Count all committed historical slots, including suppressed one-sided SAYs.
	// Slot capacity must not become an observation-dependent continuation limit.
	slots                   int
	suppressDecisionActions bool
	// Fixture-only interference at the final simulated-action boundary.
	beforeAccept func(uint64)
	convergence  *ConvergenceSession
}
type renewalWriter struct {
	s     *renewalExecution
	span  canonical.Span
	value sicValue
}

func (w renewalWriter) Write(p []byte) (int, error) {
	w.s.e.checkValueObservationPublication(w.span, w.value)
	w.s.accept(string(p), true, w.span)
	return len(p), nil
}
func (s *renewalExecution) accept(text string, dependent bool, span canonical.Span) {
	e := s.e
	quota := RenewalMaxEvents
	if s.convergence != nil {
		quota = s.convergence.quota
	}
	if s.slots >= quota || len(text) > renewalMaxEventBytes {
		e.fail("C1-R001", span, fmt.Errorf("renewal historical report capacity exceeded"))
	}
	if s.beforeAccept != nil {
		s.beforeAccept(s.report.Generations)
	}
	if s.convergence != nil {
		s.convergence.mu.Lock()
		defer s.convergence.mu.Unlock()
		b := &s.convergence.buffer
		if len(b.pending) == cap(b.pending) {
			if err := s.convergence.transferLocked(len(b.pending)); err != nil {
				e.fail("C1-R001", span, err)
			}
		}
	}
	e.checkLifetime(span)
	var deadline *time.Time
	if dependent {
		if err := observationPublicationError(e.lifetime.ctx); err != nil {
			e.fail("C1-R020", span, err)
		}
		if e.observation == nil || e.observation.expires.IsZero() {
			e.fail("C1-R020", span, fmt.Errorf("missing observation deadline"))
		}
		d := e.observation.expires
		deadline = &d
	}
	// No lock contention or callback after this final check. The report is
	// private, one owner, preallocated; commit is appending the accepted event.
	now := time.Now()
	if dependent {
		if err := e.observation.freshnessAt(now); err != nil {
			e.fail("C1-R020", span, err)
		}
	}
	e.checkLifetime(span)
	s.slots++
	event := RenewalEvent{s.report.Generations, strings.TrimSuffix(text, "\n"), now, deadline}
	if s.convergence != nil {
		visible := !s.suppressDecisionActions
		if !visible {
			event.Text = ""
		}
		if !s.convergence.buffer.reserve(convergenceSlot{event, visible}) {
			panic("logical slot unavailable after retirement")
		}
		if visible {
			s.convergence.visible++
		}
		s.convergence.notify()
	} else if !s.suppressDecisionActions {
		s.report.Events = append(s.report.Events, event)
	}
}
func (s *renewalExecution) scopeValid() bool {
	q := activeObservationScope(s.e.lifetime.ctx)
	if q == nil {
		return false
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.authorization != &s.auth || !q.attempted || q.acquired != observationMemoryDependency || q.observation == nil || q.generation != s.report.Generations {
		return false
	}
	if q.failure != nil && q.failure != errObservationStale {
		return false
	}
	o := q.observation
	start, end := o.snapshot.started, o.snapshot.completed
	return o.memoryFailure == nil && !start.IsZero() && !end.IsZero() && !end.Before(start) && !end.After(start.Add(s.auth.maximumAge))
}
func (s *renewalExecution) newScope(span canonical.Span) {
	// Always derive directly from the original lifetime, never the retired
	// context. Thus context-chain length is independent of generations.
	e := s.e
	if s.convergence != nil {
		s.convergence.mu.Lock()
		defer s.convergence.mu.Unlock()
		if err := s.base.Err(); err != nil {
			e.fail("C1-R018", span, err)
		}
	}
	e.observation = nil
	e.expressionObservation = nil
	e.lifetime = newExecutionLifetime(withObservationScope(s.base, &s.auth))
	s.report.Generations++
	if s.convergence != nil {
		s.convergence.generation = s.report.Generations
	}
	activeObservationScope(e.lifetime.ctx).generation = s.report.Generations
}
func renewalOrdinaryValue(a canonicalArgument) bool {
	return !a.tainted && a.value.kind == valueInteger && a.value.observation == nil
}
func (s *renewalExecution) invoke(i canonical.Instruction) {
	e := s.e
	e.checkLifetime(i.Span)
	if !s.scopeValid() || e.controlObservation != nil || e.reachabilityObservation != nil {
		e.fail("C1-R020", i.Span, fmt.Errorf("renewal invocation requires accepted prior observation and independent continuation"))
	}
	e.charge(canonicalInstructionCharge, i.Span)
	args := make([]canonicalArgument, 0, len(i.Arguments))
	for _, a := range i.Arguments {
		value := e.evaluateOutcome(a, s.frame)
		if !renewalOrdinaryValue(value) {
			e.fail("C1-R020", a.Span, fmt.Errorf("renewal invocation requires independent ordinary INTEGER arguments"))
		}
		args = append(args, value)
	}
	if e.controlObservation != nil || e.reachabilityObservation != nil {
		e.fail("C1-R020", i.Span, fmt.Errorf("dependent invocation continuation"))
	}
	if i.RenewObservations {
		e.checkLifetime(i.Span)
		// Drop only observed entries from the private root frame. CHECK
		// has retired the names permanently; no independent entry changes.
		snapshot := snapshotSigilEntries(s.frame.sigils)
		for name, entry := range snapshot.entries {
			if entry.canonical == nil || entry.canonical.kind != valueInteger || isInvisibleSigil(snapshot, name) {
				e.fail("C1-R020", i.Span, fmt.Errorf("unexpected binding in renewal frame"))
			}
			if entry.canonical.observation != nil {
				deleteSigilEntry(s.frame.sigils, name)
			}
		}
		// Retired scope is immutable and no chain/list retains its payload.
		s.newScope(i.Span)
	}
	// Canonical invocation owns its local frame and accounting. The checked
	// renewal profile proves exact balanced action-prefix accounting and
	// total data operations; the admitted target cannot return or mutate
	// caller state. The ordinary site still observes the existing scope.
	beforeControl, beforeReach := e.controlObservation, e.reachabilityObservation
	result := e.invokeWithContext(e.works[i.Name], args, i.Span, s.frame, nil, false)
	e.checkLifetime(i.Span)
	if result.returned || !s.scopeValid() {
		e.fail("C1-R020", i.Span, fmt.Errorf("renewal target did not complete an accepted observation"))
	}
	// Discharge only successful target-local control/reachability; restore
	// the exact predecessor marks, never the historical action records.
	e.controlObservation, e.reachabilityObservation = beforeControl, beforeReach
}
func (s *renewalExecution) passage(body []canonical.Instruction) {
	e := s.e
	for _, i := range body {
		switch i.Kind {
		case canonical.Invocation:
			s.invoke(i)
		case canonical.Iteration:
			e.charge(canonicalInstructionCharge, i.Span)
			for {
				e.tick(i.Span)
				outcome := e.evaluateCanonicalControl(i.Expression, s.frame, i.Span)
				if outcome.value.observation != nil || e.reachabilityObservation != nil || e.controlObservation != nil {
					e.fail("C1-R020", i.Span, fmt.Errorf("renewal loop requires independent continuation"))
				}
				if !e.boolean(outcome.value, i.Span) {
					break
				}
				s.passage(i.Body)
			}
		case canonical.Communication:
			before := e.reachabilityObservation
			e.charge(canonicalInstructionCharge, i.Span)
			a := e.evaluateOutcome(i.Expression, s.frame)
			if a.tainted {
				e.fail("C1-R021", i.Span, fmt.Errorf("protected simulated action denied"))
			}
			text, err := a.value.render()
			if err != nil {
				e.fail("C1-R003", i.Span, err)
			}
			dep := e.valuePublicationDependency(a.value) != nil
			if dep {
				e.checkValueObservationPublication(i.Span, a.value)
			}
			// Independent root SAY does not consume stale information. If
			// a prior unresolved consequence existed, dep would be true.
			s.accept(text+"\n", dep, i.Span)
			e.reachabilityObservation = before // proved total display only
		case canonical.Establishment:
			before := e.reachabilityObservation
			if e.instruction(i, s.frame).returned {
				panic("invalid renewal establishment")
			}
			// Static profile proves every observed expression here total,
			// while independent arithmetic has no observation dependency.
			e.reachabilityObservation = before
		case canonical.Mutation, canonical.Suspension:
			if e.instruction(i, s.frame).returned {
				panic("invalid renewal instruction")
			}
			if e.reachabilityObservation != nil || e.controlObservation != nil {
				e.fail("C1-R020", i.Span, fmt.Errorf("independent continuation required"))
			}
		default:
			panic("unexpected unadmitted renewal instruction")
		}
	}
}
func executeRenewalPreview(ctx context.Context, source, name string, auth observationAuthorization, limit int, hook func(uint64)) (RenewalReport, error) {
	return executeRenewalConvergence(ctx, source, name, auth, limit, hook, nil)
}
func executeRenewalConvergence(ctx context.Context, source, name string, auth observationAuthorization, limit int, hook func(uint64), convergence *ConvergenceSession) (report RenewalReport, err error) {
	report = RenewalReport{Kind: "historical-simulated-actions", Events: []RenewalEvent{}}
	if ctx == nil {
		ctx = context.Background()
	}
	if err = ctx.Err(); err != nil {
		return
	}
	if len(source) > StreamMaxSourceBytes || limit < 0 || limit > canonicalMaxSteps || auth.provider.filesystem == nil || auth.maximumAge <= 0 || (auth.provenance != "MEASURED" && auth.provenance != "SIMULATED") {
		return report, fmt.Errorf("invalid renewal preview input or authority")
	}
	m, err := canonical.Check(source, name)
	if err != nil {
		return report, err
	}
	if !canonical.HasRenewal(m) {
		return report, fmt.Errorf("explicit RENEWING OBSERVATIONS clause required")
	}
	if convergence != nil {
		if convergence.quota < 1 || convergence.quota > ConvergenceMaxSlots || cap(convergence.buffer.pending) == 0 || convergence.journal.directory == "" {
			return report, fmt.Errorf("invalid convergence options")
		}
		if err = os.Mkdir(convergence.journal.directory, 0700); err != nil {
			return report, err
		}
	}
	e := &canonicalExecutor{ownsCheckedTree: true, boundedSteps: true, stepAllowance: limit, name: name, works: map[string]*canonical.Undertaking{}, calls: 1, output: io.Discard}
	for j := range m.Works {
		w := &m.Works[j]
		e.works[w.Name] = w
	}
	s := &renewalExecution{base: ctx, auth: auth, e: e, frame: newCanonicalFrame(nil), report: report, beforeAccept: hook, convergence: convergence}
	if convergence == nil {
		s.report.Events = make([]RenewalEvent, 0, RenewalMaxEvents)
	}
	e.output = renewalWriter{s: s}
	defer func() {
		s.report.Steps = e.steps
		report = s.report
		if p := recover(); p != nil {
			if a, ok := p.(canonicalAbort); ok {
				err = a.err
				return
			}
			panic(p)
		}
	}()
	main := e.works["MAIN"]
	s.newScope(main.Span)
	e.tick(main.Span)
	s.passage(main.Body)
	return s.report, ctx.Err()
}
