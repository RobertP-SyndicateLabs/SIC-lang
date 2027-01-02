package compiler

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

// Experimental execution limits.
// These are not adopted language-wide limits.
const canonicalMaxCalls = 128
const canonicalMaxSteps = 1000000
const canonicalMaxTextBytes = 4 * 1024 * 1024

// CanonicalRuntimeError retains original source coordinates.
// Cause preserves the underlying computational failure.
type CanonicalRuntimeError struct {
	Source      string
	Code        string
	Span        canonical.Span
	Cause       error
	observation *observationMetadata
}

func (e *CanonicalRuntimeError) Error() string {
	return fmt.Sprintf(
		"%s:%d:%d: %s: %v",
		e.Source,
		e.Span.Start.Line,
		e.Span.Start.Column,
		e.Code,
		e.Cause,
	)
}

func (e *CanonicalRuntimeError) Unwrap() error {
	return e.Cause
}

type canonicalAbort struct {
	err *CanonicalRuntimeError
}

// CanonicalOmen represents an explicitly raised OMEN.
type CanonicalOmen struct {
	Name        string
	observation *observationMetadata
}

func (e *CanonicalOmen) Error() string {
	return "OMEN: " + e.Name
}

// canonicalFrame uses the existing SIC storage table
// and retained sigilEntry representation.
//
// Lexical child frames govern accessibility.
// No independent numerical or value representation
// is introduced.
type canonicalFrame struct {
	activeOmen *CanonicalOmen
	ownedCores map[string]bool
	context    map[string]bool
	temporary  bindingLifetime
	parent     *canonicalFrame
	sigils     sigilTable
}

func newCanonicalFrame(
	parent *canonicalFrame,
) *canonicalFrame {
	return &canonicalFrame{
		parent: parent,
		sigils: newLazySigilTable(),
	}
}

// canonicalChamberSnapshot materializes the accessible
// lexical environment into independent R4 storage.
//
// Existing retained values are immutable. Copying their
// entries does not require rendering or reparsing them.
func canonicalChamberSnapshot(
	frame *canonicalFrame,
) sigilTable {
	if frame.parent == nil {
		return cloneSigils(frame.sigils)
	}

	snapshot := canonicalChamberSnapshot(frame.parent)

	copySigilEntries(snapshot, frame.sigils)

	return snapshot
}

func (f *canonicalFrame) beginLifetime() {
	f.temporary = make(bindingLifetime)
}

func (f *canonicalFrame) captureTemporary(
	owner *canonicalFrame,
	name string,
) {
	f.temporary.scope(owner.sigils).capture(owner.sigils, name)
}

func (f *canonicalFrame) restoreLifetime() {
	f.temporary.restore()
}

// expressionOutcome keeps the evaluated representation associated with
// its explicit-flow protection. Arguments transfer this same outcome.
type expressionOutcome struct {
	value   sicValue
	tainted bool
}

type canonicalArgument = expressionOutcome

// coreFrame locates the nearest enclosing CHAMBER.
// Ordinary WORK invocation starts a new lexical root.
func (f *canonicalFrame) coreFrame() map[string]bool {
	for current := f; current != nil; current = current.parent {
		if current.ownedCores != nil {
			return current.ownedCores
		}
	}

	return nil
}

func (f *canonicalFrame) resolve(
	name string,
) (*canonicalFrame, sigilEntry, bool) {
	for current := f; current != nil; current = current.parent {
		entry, exists := captureSigilEntry(
			current.sigils, name,
		)

		if exists {
			return current, entry, true
		}
	}

	return nil, sigilEntry{}, false
}

// Canonical admission preserves typed values directly.
// The existing legacy write functions remain unchanged.
func canonicalEntry(value sicValue) sigilEntry {
	return sigilEntry{
		canonical: &value,
	}
}

// canonicalIntegerQuotient retains the canonical adapter's existing contract.
func canonicalIntegerQuotient(a, b sicInteger) (sicInteger, error) {
	return a.quo(b)
}

// Both grammatical pathways use the same computational outcome.
// Canonical execution accepts only retained typed returns; historical
// raw text is never implicitly parsed into a canonical value.
type canonicalResult = executionOutcome

type canonicalExecutor struct {
	runicTypedResearch      *cov4Plan   // isolated typed research route
	runicNested             *cov2cPlan  // explicit separately admitted nested route
	runicPreview            *r3bPrivate // non-nil only for explicit named-WORK preview
	ownsCheckedTree         bool
	altarOwner              *CanonicalAltarService
	lifetime                executionLifetime
	boundedSteps            bool
	stepAllowance           int
	choirDepth              int
	observation             *observationMetadata
	expressionObservation   *observationMetadata
	controlObservation      *observationMetadata
	reachabilityObservation *observationMetadata

	name   string
	output io.Writer
	works  map[string]*canonical.Undertaking
	calls  int
	steps  int
}

// ExecuteCanonical validates fresh source before any
// computational effects are permitted.
//
// It never falls back to the legacy parser.
//
// This experimental API supports only the bounded C1
// semantic contract. It does not enable canonical CLI
// execution or complete governance and coordination.
func ExecuteCanonical(
	source, name string,
	output io.Writer,
) error {
	return ExecuteCanonicalContext(
		context.Background(), source, name, output,
	)
}

// ExecuteCanonicalContext supplies host-owned cancellation
// without changing manuscript grammar or invocation authority.
func ExecuteCanonicalContext(
	ctx context.Context,
	source, name string,
	output io.Writer,
) error {
	return executeCanonicalWithOwner(
		ctx, source, name, output, nil,
	)
}

func executeCanonicalWithOwner(
	ctx context.Context,
	source, name string,
	output io.Writer,
	owner *CanonicalAltarService,
) (err error) {
	lifetime := newExecutionLifetime(ctx)

	if err := lifetime.err(); err != nil {
		return err
	}

	manuscript, err := canonical.Check(source, name)

	if err != nil {
		return err
	}

	if canonical.HasRenewal(manuscript) {
		return fmt.Errorf("renewal manuscript requires explicit renewal-preview; no ordinary execution")
	}

	if output == nil {
		return fmt.Errorf("canonical output writer is required")
	}

	executor := &canonicalExecutor{
		ownsCheckedTree: true, // Check above returns a fresh tree, never exposed by this entry point.
		altarOwner:      owner,
		lifetime:        lifetime,
		name:            name,
		output:          output,
		works:           make(map[string]*canonical.Undertaking),
	}

	for i := range manuscript.Works {
		work := &manuscript.Works[i]
		executor.works[work.Name] = work
	}

	defer func() {
		if recovered := recover(); recovered != nil {
			if failure, ok := recovered.(canonicalAbort); ok {
				err = failure.err
				return
			}

			// Unexpected implementation defects must
			// not masquerade as ordinary SIC failures.
			panic(recovered)
		}
	}()

	main := executor.works["MAIN"]

	// Reject unsupported host ownership before
	// executing any manuscript instruction.
	if owner == nil {
		for _, instruction := range main.Body {
			if instruction.Kind == canonical.AltarBlock {
				executor.fail(
					"C1-R019",
					instruction.Span,
					fmt.Errorf("ALTAR requires explicit host ownership"),
				)
			}
		}
	}

	executor.invoke(
		main,
		nil,
		main.Span,
	)

	return lifetime.err()
}

func (e *canonicalExecutor) fail(
	code string,
	span canonical.Span,
	cause error,
) {
	dependency := e.consequenceObservation()
	if omen, ok := cause.(*CanonicalOmen); ok {
		dependency = combineObservationMetadata(dependency, omen.observation)
	}
	panic(canonicalAbort{
		err: &CanonicalRuntimeError{
			Source:      e.name,
			Code:        code,
			Span:        span,
			Cause:       cause,
			observation: dependency,
		},
	})
}

// checkLifetime observes host termination without
// changing computational step accounting.
func (e *canonicalExecutor) checkLifetime(
	span canonical.Span,
) {
	if err := e.lifetime.err(); err != nil {
		e.fail("C1-R018", span, err)
	}
}

func (e *canonicalExecutor) tick(
	span canonical.Span,
) {
	e.charge(1, span)
}

func canonicalValueMatches(
	value sicValue,
	kind string,
) bool {
	switch kind {
	case "FRACTION":
		_, ok := value.asFraction()
		return ok

	case "INTEGER":
		_, ok := value.asInteger()
		return ok

	case "TEXT":
		_, ok := value.asText()
		return ok

	case "BOOLEAN":
		_, ok := value.asBoolean()
		return ok
	case "BYTES":
		return value.kind == valueBytes && len(value.s) <= canonicalMaxBytes
	case "CODEX":
		return value.kind == valueCodex && value.structured != nil
	case "LITANY":
		return value.kind == valueLitany && value.structured != nil
	case "VOID":
		return value.kind == valueVoid
	}

	return false
}

// canonicalReplacementMatches preserves the
// representation domain of an existing typed binding.
// Admission remains instruction-specific.
func canonicalReplacementMatches(
	previous sigilEntry,
	outcome expressionOutcome,
) bool {
	return previous.canonical != nil &&
		previous.canonical.kind == outcome.value.kind
}

// publishCanonicalBinding publishes an admitted
// computational outcome through existing common storage.
func publishCanonicalBinding(
	owner *canonicalFrame,
	name string,
	outcome expressionOutcome,
	invisible bool,
) {
	assignSigilRepresentation(
		owner.sigils,
		name,
		canonicalEntry(outcome.value),
		invisible || outcome.tainted,
	)
}

func (e *canonicalExecutor) establish(
	frame *canonicalFrame,
	name string,
	value sicValue,
	span canonical.Span,
	invisible bool,
) {
	if _, _, exists := frame.resolve(name); exists {
		e.fail(
			"C1-R002", span,
			fmt.Errorf("duplicate runtime binding"),
		)
	}

	if value.kind == valueInvalid {
		e.fail(
			"C1-R003", span,
			fmt.Errorf("invalid runtime value"),
		)
	}

	publishCanonicalBinding(
		frame,
		name,
		expressionOutcome{value: value},
		invisible,
	)
}

func (e *canonicalExecutor) reference(
	frame *canonicalFrame,
	name string,
	span canonical.Span,
) sicValue {
	_, entry, exists := frame.resolve(name)

	if !exists || entry.canonical == nil {
		e.fail(
			"C1-R004",
			span,
			fmt.Errorf("unbound or invalid typed SIGIL"),
		)
	}

	return *entry.canonical
}

func (e *canonicalExecutor) invoke(
	work *canonical.Undertaking,
	arguments []canonicalArgument,
	span canonical.Span,
	suppliedSeal ...string,
) canonicalResult {
	return e.invokeWithContext(work, arguments, span, nil, nil, false, suppliedSeal...)
}

func (e *canonicalExecutor) invokeWithContext(
	work *canonical.Undertaking,
	arguments []canonicalArgument,
	span canonical.Span,
	caller *canonicalFrame,
	selections []canonical.ContextReference,
	broad bool,
	suppliedSeal ...string,
) canonicalResult {
	e.tick(span)

	if e.calls >= canonicalMaxCalls {
		e.fail(
			"C1-R001",
			span,
			fmt.Errorf("invocation depth limit exceeded"),
		)
	}

	e.calls++

	defer func() {
		e.calls--
	}()

	if work == nil ||
		len(arguments) != len(work.Parameters) {

		e.fail(
			"C1-R005",
			span,
			fmt.Errorf("invalid invocation"),
		)
	}

	// Authority is checked before the target's body
	// or parameter bindings can produce effects.
	//
	// Authority is the explicitly supplied seal only, held
	// as a runtime-owned invocationAuthority value and never
	// placed in SIGIL storage. It is checked by the shared
	// invocationSealAuthorizes rule used by both grammars.
	// No implicit authority is inherited by later calls.
	if work.Sealed {
		authority := noInvocationAuthority

		if len(suppliedSeal) == 1 {
			authority = presentedSeal(suppliedSeal[0])
		}

		if !invocationSealAuthorizes(
			work.Sealed, work.SealToken, authority,
		) {
			e.fail(
				"C1-R013",
				span,
				&CanonicalOmen{Name: sicOmenSealedWork, observation: e.controlObservation},
			)
		}
	}

	if broad != work.BroadContext ||
		(broad && (caller == nil || len(selections) != 0 || len(work.Context) != 0 || len(work.RequiredContext) == 0)) ||
		(!broad && len(work.RequiredContext) != 0) {
		e.fail("C1-R005", span, fmt.Errorf("invalid contextual acquisition"))
	}

	incomingControl := e.controlObservation
	localConvergence := observationWorkConverges(work)
	frame := newCanonicalInvocationFrame(work, arguments)
	if broad {
		e.realizeBroadDependencies(frame, caller, work.RequiredContext, span)
	}
	result, err := executeOwnedWork(func(lifetime bindingLifetime) (executionOutcome, error) {
		frame.temporary = lifetime

		for i, parameter := range work.Parameters {
			if !canonicalValueMatches(
				arguments[i].value, parameter.Type,
			) {
				e.fail(
					"C1-R003",
					span,
					fmt.Errorf("argument type mismatch"),
				)
			}

			if _, _, exists := frame.resolve(parameter.Name); exists {
				e.fail(
					"C1-R002", parameter.Span,
					fmt.Errorf("duplicate runtime binding"),
				)
			}

			// Type matching above excludes invalid values. Preserve the
			// lexical duplicate check and transfer protection without
			// conferring external response-publication eligibility.
			bindInvocationParameter(
				frame.sigils,
				parameter.Name,
				canonicalEntry(arguments[i].value),
				arguments[i].tainted,
			)
		}

		if !broad {
			e.realizeInvocationContext(frame, caller, work, selections, span)
		}

		var result canonicalResult
		if e.runicTypedResearch != nil {
			result = e.runicTypedResearch.execute(e, work, frame)
		} else if e.runicNested != nil {
			result = e.runicNested.execute(e, work, frame)
		} else if e.runicPreview != nil {
			if work != e.runicPreview.work {
				panic("Runic preview unexpected WORK")
			}
			result = e.runicPreview.executePC(e, frame)
		} else {
			result = e.passage(work.Body, frame)
		}

		if work.ReturnType != "" {
			if !result.returned {
				e.fail(
					"C1-R006",
					work.Span,
					fmt.Errorf("mandatory result missing"),
				)
			}

			if !canonicalValueMatches(
				result.typedValue(),
				work.ReturnType,
			) {
				e.fail(
					"C1-R003",
					work.Span,
					fmt.Errorf("returned value type mismatch"),
				)
			}
		} else if result.returned {
			e.fail(
				"C1-R006",
				work.Span,
				fmt.Errorf("unexpected returned value"),
			)
		}

		return result, nil
	})
	if err != nil {
		e.fail("C1-R005", span, err)
	}
	// A qualified local return has already retained its dependencies.
	// Release only after successful owned-WORK completion and restoration.
	if localConvergence {
		e.controlObservation = incomingControl
	}
	return result
}

func (e *canonicalExecutor) passage(
	body []canonical.Instruction,
	frame *canonicalFrame,
) canonicalResult {
	for _, instruction := range body {
		result := e.instruction(
			instruction,
			frame,
		)

		if result.returned {
			return result
		}
	}

	return canonicalResult{}
}

func (e *canonicalExecutor) instruction(
	instruction canonical.Instruction,
	frame *canonicalFrame,
) canonicalResult {
	e.charge(canonicalInstructionCharge, instruction.Span)

	switch instruction.Kind {

	case canonical.SustainAltar:
		e.sustainCanonicalAltar(instruction)
		return canonicalResult{}

	case canonical.AltarBlock:
		e.activateCanonicalAltar(
			instruction, frame,
		)
		return canonicalResult{}

	case canonical.Establishment:
		if owner, _, exists := frame.resolve(instruction.Name); exists && owner.context[instruction.Name] {
			e.fail("C1-R002", instruction.Span, fmt.Errorf("contextual binding cannot be replaced"))
		}
		outcome := e.evaluateOutcome(
			instruction.Expression,
			frame,
		)

		if instruction.Type != "" &&
			!canonicalValueMatches(
				outcome.value, instruction.Type,
			) {
			e.fail(
				"C1-R003",
				instruction.Span,
				fmt.Errorf("initializer type mismatch"),
			)
		}

		invisible := instruction.Invisible || outcome.tainted

		if instruction.Ephemeral {
			if frame.temporary == nil {
				e.fail(
					"C1-R011",
					instruction.Span,
					fmt.Errorf("missing lifetime owner"),
				)
			}

			owner, previous, exists := frame.resolve(
				instruction.Name,
			)

			if exists && owner.context[instruction.Name] {
				e.fail("C1-R003", instruction.Span, fmt.Errorf("contextual binding is read-only"))
			}
			if !exists {
				owner = frame
			} else if !canonicalReplacementMatches(previous, outcome) {
				e.fail(
					"C1-R003",
					instruction.Span,
					fmt.Errorf("temporary binding changes type"),
				)
			}

			// Evaluation succeeds before predecessor
			// capture or publication.
			frame.captureTemporary(
				owner, instruction.Name,
			)

			publishCanonicalBinding(
				owner,
				instruction.Name,
				outcome,
				instruction.Invisible,
			)

			return canonicalResult{}
		}

		e.establish(
			frame,
			instruction.Name,
			outcome.value,
			instruction.Span,
			invisible,
		)

	case canonical.Mutation:
		owner, previous, exists := frame.resolve(
			instruction.Name,
		)

		if !exists || previous.canonical == nil {
			e.fail(
				"C1-R004",
				instruction.Span,
				fmt.Errorf("mutation requires existing binding"),
			)
		}

		outcome := e.evaluateOutcome(
			instruction.Expression,
			frame,
		)

		if !canonicalReplacementMatches(previous, outcome) {
			e.fail(
				"C1-R003",
				instruction.Span,
				fmt.Errorf("mutation changes binding type"),
			)
		}

		if owner.context[instruction.Name] {
			e.fail("C1-R003", instruction.Span, fmt.Errorf("contextual binding is read-only"))
		}

		// R4 assignment preserves preexisting invisibility.
		if err := publishComputedMutation(e.lifetime, owner.sigils, instruction.Name, canonicalEntry(outcome.value), outcome.tainted); err != nil {
			e.fail("C1-R018", instruction.Span, err)
		}

	case canonical.ClaimCore, canonical.ReleaseCore:
		ownership := frame.coreFrame()

		if ownership == nil {
			e.fail(
				"C1-R014",
				instruction.Span,
				fmt.Errorf("CORE ownership requires CHAMBER"),
			)
		}

		if instruction.Kind == canonical.ClaimCore {
			if !claimCoreOwnership(
				ownership,
				instruction.Name,
			) {
				e.fail(
					"C1-R015",
					instruction.Span,
					fmt.Errorf("CORE already claimed"),
				)
			}
		} else {
			if !releaseCoreOwnership(
				ownership,
				instruction.Name,
			) {
				e.fail(
					"C1-R016",
					instruction.Span,
					fmt.Errorf("CORE not owned by active CHAMBER"),
				)
			}
		}

	case canonical.ChamberBlock:
		// No parent pointer: all contained mutation
		// resolves into the independent snapshot.
		child := newCanonicalFrame(nil)
		child.sigils = canonicalChamberSnapshot(frame)
		child.context = canonicalContextSnapshot(frame)
		child.ownedCores = make(map[string]bool)

		child.beginLifetime()
		defer child.restoreLifetime()

		result := e.passage(instruction.Body, child)

		// Completion validation precedes return propagation
		// and publication into the caller's environment.
		if !coreOwnershipComplete(child.ownedCores) {
			e.fail(
				"C1-R017",
				instruction.Span,
				fmt.Errorf("outstanding CORE ownership at CHAMBER exit"),
			)
		}

		return result

	case canonical.LifetimeBlock:
		child := newCanonicalFrame(frame)
		child.beginLifetime()
		defer child.restoreLifetime()

		return e.passage(instruction.Body, child)

	case canonical.ChoirBlock:
		e.choir(instruction, frame)
		return canonicalResult{}

	case canonical.WeaveBlock:
		// WEAVE coordinates invocation order.
		// It does not introduce a new binding scope,
		// ownership frame or lifetime registry.
		if len(instruction.Body) == 0 {
			e.fail(
				"C1-R009",
				instruction.Span,
				fmt.Errorf("empty WEAVE passage"),
			)
		}

		for _, undertaking := range instruction.Body {
			if undertaking.Kind != canonical.Invocation {
				e.fail(
					"C1-R009",
					undertaking.Span,
					fmt.Errorf("invalid WEAVE undertaking"),
				)
			}
		}

		// Existing passage execution accounts for each
		// instruction, preserves source order and stops
		// immediately when an invocation fails.
		return e.passage(instruction.Body, frame)

	case canonical.Invocation:
		if instruction.Capture != "" {
			if _, _, exists := frame.resolve(
				instruction.Capture,
			); exists {
				e.fail(
					"C1-R002",
					instruction.Span,
					fmt.Errorf("duplicate result capture"),
				)
			}
		}

		var inlineArguments [4]canonicalArgument
		arguments := inlineArguments[:0]
		for _, argument := range instruction.Arguments {
			arguments = append(arguments, e.evaluateOutcome(argument, frame))
		}

		target := e.works[instruction.Name]

		var suppliedSeal []string

		if instruction.Seal != nil {
			// Credential consumption is an existing explicit authority operation.
			// It does not authorize publication or general declassification.
			outcome := e.evaluateOutcome(instruction.Seal, frame)
			credential, ok := outcome.value.asText()

			if !ok {
				e.fail(
					"C1-R003",
					instruction.Seal.Span,
					fmt.Errorf("seal requires TEXT"),
				)
			}

			suppliedSeal = append(
				suppliedSeal,
				credential,
			)
			// Admission success may depend on the presented credential.
			e.controlObservation = combineObservationMetadata(e.controlObservation, outcome.value.observation)
			e.retainObservationReachability(outcome.value.observation)
		}

		result := e.invokeWithContext(
			target,
			arguments,
			instruction.Span,
			frame,
			instruction.Context,
			instruction.BroadContext,
			suppliedSeal...,
		)

		e.checkLifetime(instruction.Span)

		// A failed invocation cannot reach publication.
		if instruction.Capture != "" {
			if !result.returned {
				e.fail(
					"C1-R006",
					instruction.Span,
					fmt.Errorf("captured result missing"),
				)
			}

			e.establish(
				frame,
				instruction.Capture,
				result.typedValue(),
				instruction.Span,
				false,
			)
		}

	case canonical.Return:
		e.checkObservationPublication(instruction.Span)
		value, tainted := e.evaluate(
			instruction.Expression, frame,
		)

		if tainted {
			e.fail(
				"C1-R012",
				instruction.Span,
				fmt.Errorf("protected result delivery denied"),
			)
		}

		e.checkValueObservationPublication(instruction.Span, value)

		return typedExecutionReturn(value)

	case canonical.Suspension:
		outcome := e.evaluateCanonicalControl(instruction.Expression, frame, instruction.Span)
		e.retainObservationReachability(outcome.value.observation)
		duration, err := exactTemporalDuration(e.integer(outcome.value, instruction.Span), instruction.Type)
		if err != nil {
			e.fail("C1-R003", instruction.Span, err)
		}
		if err := e.lifetime.wait(duration); err != nil {
			e.fail("C1-R018", instruction.Span, err)
		}
		e.checkLifetime(instruction.Span)

	case canonical.Communication, canonical.DiagnosticObservation:
		if instruction.Kind == canonical.DiagnosticObservation {
			e.checkObservationPublication(instruction.Span)
		}
		value, tainted := e.evaluate(
			instruction.Expression, frame,
		)

		// Protected output must not require rendering
		// the protected computational payload.
		text := redactIfTainted("", tainted)

		if !tainted {
			rendered, err := value.render()

			if err != nil {
				e.fail(
					"C1-R003",
					instruction.Span,
					err,
				)
			}

			text = rendered
		}

		e.checkLifetime(instruction.Span)

		e.checkValueObservationPublication(instruction.Span, value)
		output := e.publicationWriter(instruction.Span, value)
		var publicationErr error
		if instruction.Kind == canonical.DiagnosticObservation {
			publicationErr = publishScribe(e.lifetime, output, text, tainted)
		} else {
			_, publicationErr = fmt.Fprintln(output, text)
		}
		if publicationErr != nil {
			e.checkLifetime(instruction.Span)
			e.fail(
				"C1-R007",
				instruction.Span,
				publicationErr,
			)
		}

	case canonical.OmenBlock:
		result, failure := e.protectedPassage(
			instruction.Body,
			frame,
		)

		// Either completion or recovery can determine whether a write occurs.
		// Complex passages retain historical coverage until reachability is qualified.
		dependency := e.observation
		if failure != nil && len(instruction.Body) == 1 && instruction.Body[0].Kind == canonical.Failure {
			if omen, ok := failure.Cause.(*CanonicalOmen); ok && failure.Code == "C1-R008" {
				dependency = omen.observation
			}
		}
		markObservationDestinations(frame, instruction.Body, dependency)
		markObservationDestinations(frame, instruction.Recovery, dependency)
		if failure == nil {
			return result
		}

		// Accept only known manuscript consequence
		// codes, not arbitrary wrapped Go errors.
		switch failure.Code {
		case "C1-R008", "C1-R013":
		default:
			panic(canonicalAbort{err: failure})
		}

		omen, ok := failure.Cause.(*CanonicalOmen)

		if !ok ||
			!omenIdentityMatches(
				omen.Name,
				instruction.Name,
			) {
			panic(canonicalAbort{err: failure})
		}

		// Retain explicit consequence provenance. Complex passages still
		// require the historical fallback until reachability is qualified.
		e.controlObservation = combineObservationMetadata(e.controlObservation, dependency)
		e.retainObservationReachability(dependency)

		// The protected lifetime has already unwound.
		// Recovery executes outside its catch boundary. The matching
		// consequence is visible only through this lexical recovery frame.
		recovery := newCanonicalFrame(frame)
		// The lexical consequence also carries recovery-selection provenance.
		// Copy rather than mutate a possibly shared error object.
		active := *omen
		active.observation = combineObservationMetadata(omen.observation, e.controlObservation)
		recovery.activeOmen = &active
		return e.passage(instruction.Recovery, recovery)

	case canonical.Failure:
		outcome := e.evaluateCanonicalControl(
			instruction.Expression,
			frame,
			instruction.Span,
		)
		name, ok := outcome.value.asText()

		if !ok {
			e.fail(
				"C1-R003",
				instruction.Span,
				fmt.Errorf("OMEN requires TEXT"),
			)
		}

		e.fail(
			"C1-R008",
			instruction.Span,
			&CanonicalOmen{Name: name, observation: outcome.value.observation},
		)

	case canonical.Conditional:
		for _, branch := range instruction.Branches {
			if canonicalProtectedDependency(
				branch.Condition, frame,
			) {
				return e.executeProtectedConditional(
					instruction, frame,
				)
			}
		}

		for _, branch := range instruction.Branches {
			if branch.Condition != nil {
				e.admitCanonicalControl(
					branch.Condition,
					frame,
					branch.Span,
				)
			}
		}

		incoming := e.controlObservation
		converges := observationBranchesConverge(instruction.Branches)
		for _, branch := range instruction.Branches {
			selected := branch.Condition == nil
			if !selected {
				condition := e.evaluateCanonicalControl(branch.Condition, frame, branch.Span)
				e.controlObservation = combineObservationMetadata(e.controlObservation, condition.value.observation)
				e.retainObservationReachability(condition.value.observation)
				for _, alternative := range instruction.Branches {
					markObservationDestinations(frame, alternative.Body, e.controlObservation)
				}
				selected = e.boolean(condition.value, branch.Span)
			}
			// Explicit renewal preview alone may admit a one-sided decision.
			// On the false side evaluate its proven-total private SAY path
			// with exactly the same charges, checks and virtual slot usage;
			// the owned historical sink suppresses the records. No external
			// writer can enter this route. Preserve all continuation gates.
			if w, ok := e.output.(renewalWriter); ok && len(instruction.Branches) == 1 && !selected {
				func() {
					previous := w.s.suppressDecisionActions
					w.s.suppressDecisionActions = true
					defer func() { w.s.suppressDecisionActions = previous }()
					e.passage(branch.Body, newCanonicalFrame(frame))
				}()
				if converges {
					e.controlObservation = incoming
				}
				return canonicalResult{}
			}
			if selected {
				result := e.passage(branch.Body, newCanonicalFrame(frame))
				if converges && !result.returned {
					e.controlObservation = incoming
				}
				return result
			}
		}
		if converges {
			e.controlObservation = incoming
		}

	case canonical.Iteration:
		incoming := e.controlObservation
		converges := observationPassageConverges(instruction.Body)
		needsFrame := canonicalLoopNeedsFrame(instruction.Body)
		compactCapture := needsFrame && canonicalCompactCaptureLoop(instruction.Body)
		privateReads := e.ownsCheckedTree && needsFrame && !compactCapture && privateIterationBody(instruction.Body)
		for {
			// Empty bodies cannot bypass the step guard.
			e.tick(instruction.Span)

			condition := e.evaluateCanonicalControl(
				instruction.Expression,
				frame,
				instruction.Span,
			)

			e.controlObservation = combineObservationMetadata(e.controlObservation, condition.value.observation)
			e.retainObservationReachability(condition.value.observation)
			markObservationDestinations(frame, instruction.Body, e.controlObservation)
			if !e.boolean(condition.value, instruction.Span) {
				if converges {
					e.controlObservation = incoming
				}
				break
			}

			result := e.passage(
				instruction.Body,
				privateIterationStorage(frame, needsFrame, compactCapture, privateReads),
			)

			if result.returned {
				return result
			}
		}

	default:
		e.fail(
			"C1-R009",
			instruction.Span,
			fmt.Errorf("unsupported canonical operation"),
		)
	}

	return canonicalResult{}
}

func (e *canonicalExecutor) integer(
	value sicValue,
	span canonical.Span,
) sicInteger {
	result, ok := value.asInteger()

	if !ok {
		e.fail(
			"C1-R003",
			span,
			fmt.Errorf("INTEGER operand required"),
		)
	}

	return result
}

func (e *canonicalExecutor) boolean(
	value sicValue,
	span canonical.Span,
) bool {
	result, ok := value.asBoolean()

	if !ok {
		e.fail(
			"C1-R003",
			span,
			fmt.Errorf("BOOLEAN operand required"),
		)
	}

	return result
}

func (e *canonicalExecutor) integerResult(
	value sicInteger,
	err error,
	span canonical.Span,
) sicValue {
	if err != nil {
		code := "C1-R010"
		if errors.Is(err, errIntegerLimit) {
			code = "C1-R001"
		}
		e.fail(code, span, err)
	}

	return valueFromInteger(value)
}

// evaluate preserves computational identity independently
// from expression confidentiality.
func (e *canonicalExecutor) evaluate(
	expression *canonical.Expression,
	frame *canonicalFrame,
) (sicValue, bool) {
	outcome := e.evaluateOutcome(expression, frame)
	return outcome.value, outcome.tainted
}

// evaluateOutcome is the associated expression and argument contract.
// The pair-returning adapter preserves existing internal callers during
// convergence. Control-flow consumers must explicitly select the value
// until the protected-control policy is implemented.
func (e *canonicalExecutor) evaluateOutcome(
	expression *canonical.Expression,
	frame *canonicalFrame,
) expressionOutcome {
	e.admitCanonicalConsequences(expression, frame)
	previous := e.expressionObservation
	e.expressionObservation = nil
	defer func() { e.expressionObservation = previous }()
	var outcome expressionOutcome
	outcome.value = e.expressionValue(expression, frame, &outcome.tainted)
	outcome.value.observation = combineObservationMetadata(outcome.value.observation, e.controlObservation)
	return outcome
}

// expressionValue combines only dependencies of evaluated subexpressions.
// The independent execution summary remains a publication safeguard.
// Restore the enclosing accumulator on failure as well as success.
func (e *canonicalExecutor) expressionValue(
	expression *canonical.Expression,
	frame *canonicalFrame,
	tainted *bool,
) sicValue {
	parent := e.expressionObservation
	e.expressionObservation = nil
	defer func() {
		e.expressionObservation = combineObservationMetadata(parent, e.expressionObservation)
	}()

	value := e.expressionValueCore(expression, frame, tainted)
	e.retainExpressionConsequence(expression, e.expressionObservation)
	value.observation = combineObservationMetadata(e.expressionObservation, value.observation)
	e.expressionObservation = value.observation
	e.observation = combineObservationMetadata(e.observation, value.observation)
	return value
}

func (e *canonicalExecutor) expressionValueCore(
	expression *canonical.Expression,
	frame *canonicalFrame,
	tainted *bool,
) sicValue {
	e.charge(canonicalExpressionCharge, expression.Span)

	switch expression.Kind {

	case canonical.ExactIntegerExpression:
		var protected bool
		value := e.expressionValue(expression.Right, frame, &protected)
		if protected {
			e.fail("C1-R021", expression.Span, fmt.Errorf("protected fractional conversion requires governed admission"))
		}
		fraction, ok := value.asFraction()
		if !ok {
			e.fail("C1-R003", expression.Span, fmt.Errorf("INTEGER conversion requires FRACTION"))
		}
		integer, exact := fraction.exactInteger()
		e.checkLifetime(expression.Span)
		if !exact {
			e.fail("C1-R003", expression.Span, fmt.Errorf("fraction is not an exact INTEGER"))
		}
		return valueFromInteger(integer)

	case canonical.FractionExpression:
		var protected bool
		left := e.expressionValue(expression.Left, frame, &protected)
		right := e.expressionValue(expression.Right, frame, &protected)
		if protected {
			e.fail("C1-R021", expression.Span, fmt.Errorf("protected fractional computation requires governed admission"))
		}
		f, err := fractionFromIntegers(e.integer(left, expression.Left.Span), e.integer(right, expression.Right.Span))
		return e.fractionResult(f, err, expression.Span)

	case canonical.ByteOperationExpression:
		return e.byteOperation(expression, frame)

	case canonical.JSONInscriptionExpression:
		var protected bool
		operand := e.expressionValue(expression.Right, frame, &protected)
		if protected {
			e.fail("C1-R021", expression.Span, fmt.Errorf("protected JSON requires governed admission"))
		}
		result, err := inscribeStructuredJSON(operand, func() {
			e.checkLifetime(expression.Span)
		})
		e.checkLifetime(expression.Span)
		if err != nil {
			if errors.Is(err, errStructuredLimit) {
				e.fail("C1-R001", expression.Span, fmt.Errorf("JSON inscription resource limit exceeded"))
			}
			e.fail("C1-R003", expression.Span, fmt.Errorf("unsupported inscription value"))
		}
		return valueFromText(result)

	case canonical.NativeDataExpression:
		var protected bool
		var left sicValue
		if expression.Left != nil {
			left = e.expressionValue(expression.Left, frame, &protected)
		}
		right := e.expressionValue(expression.Right, frame, &protected)
		if protected {
			e.fail("C1-R021", expression.Span, fmt.Errorf("protected extraction requires governed admission"))
		}
		check := func() { e.checkLifetime(expression.Span) }
		result, err := evaluateNativeData(expression.Operator, left, right, check)
		check()
		if err != nil {
			if errors.Is(err, errStructuredLimit) || errors.Is(err, errIntegerLimit) || errors.Is(err, errFractionLimit) {
				e.fail("C1-R001", expression.Span, fmt.Errorf("structured resource limit exceeded"))
			}
			e.fail("C1-R003", expression.Span, fmt.Errorf("native data operand or representation invalid"))
		}
		return result

	case canonical.CollectionCountExpression, canonical.CollectionKeysExpression, canonical.CollectionMergeExpression:
		var protected bool
		var left sicValue
		if expression.Kind == canonical.CollectionMergeExpression {
			left = e.expressionValue(expression.Left, frame, &protected)
		}
		right := e.expressionValue(expression.Right, frame, &protected)
		if protected {
			e.fail("C1-R021", expression.Span, fmt.Errorf("protected extraction requires governed admission"))
		}
		check := func() { e.checkLifetime(expression.Span) }
		var result sicValue
		var err error
		switch expression.Kind {
		case canonical.CollectionCountExpression:
			result, err = countCollection(right)
		case canonical.CollectionKeysExpression:
			result, err = collectionKeys(right, check)
		case canonical.CollectionMergeExpression:
			result, err = mergeCollections(left, right, check)
		}
		check()
		if err != nil {
			if errors.Is(err, errStructuredLimit) {
				e.fail("C1-R001", expression.Span, fmt.Errorf("structured resource limit exceeded"))
			}
			e.fail("C1-R003", expression.Span, fmt.Errorf("collection operand domain mismatch"))
		}
		return result

	case canonical.StructuredExtractionExpression:
		var protected bool
		selector := e.expressionValue(expression.Left, frame, &protected)
		source := e.expressionValue(expression.Right, frame, &protected)
		if protected {
			e.fail("C1-R021", expression.Span, fmt.Errorf("protected extraction requires governed admission"))
		}
		var result sicValue
		var found bool
		switch source.kind {
		case valueCodex:
			name, ok := selector.asText()
			if !ok {
				e.fail("C1-R003", expression.Span, fmt.Errorf("CODEX selector requires TEXT"))
			}
			result, found = source.codexField(name)
			if !found {
				e.fail("C1-R008", expression.Span, &CanonicalOmen{Name: "missing_member"})
			}
		case valueLitany:
			index, ok := selector.asInteger()
			if !ok {
				e.fail("C1-R003", expression.Span, fmt.Errorf("LITANY selector requires INTEGER"))
			}
			// Reject negative or expanded indices before host conversion.
			if index.sign() >= 0 && index.large == nil && index.small < structuredMaxNodes {
				result, found = source.litanyItem(int(index.small))
			}
			if !found {
				e.fail("C1-R008", expression.Span, &CanonicalOmen{Name: "index_out_of_range"})
			}
		default:
			e.fail("C1-R003", expression.Span, fmt.Errorf("EXTRACT requires CODEX or LITANY"))
		}
		e.checkLifetime(expression.Span)
		if !canonicalValueMatches(result, expression.Value) {
			e.fail("C1-R008", expression.Span, &CanonicalOmen{Name: "member_domain_mismatch"})
		}
		return result

	case canonical.JSONInterpretationExpression:
		var protected bool
		operand := e.expressionValue(expression.Right, frame, &protected)
		if protected {
			e.fail("C1-R021", expression.Span, fmt.Errorf("protected JSON requires governed admission"))
		}
		raw, ok := operand.asText()
		if !ok {
			e.fail("C1-R003", expression.Span, fmt.Errorf("JSON interpretation requires TEXT"))
		}
		result, err := interpretStructuredJSON(raw, func() {
			e.checkLifetime(expression.Span)
		})
		e.checkLifetime(expression.Span)
		if err != nil {
			if errors.Is(err, errStructuredLimit) || errors.Is(err, errIntegerLimit) {
				e.fail("C1-R001", expression.Span, fmt.Errorf("structured resource limit exceeded"))
			}
			e.fail("C1-R008", expression.Span, &CanonicalOmen{Name: "invalid_json"})
		}
		if !canonicalValueMatches(result, expression.Value) {
			e.fail("C1-R008", expression.Span, &CanonicalOmen{Name: "json_domain_mismatch"})
		}
		return result

	case canonical.JSONRefinementExpression:
		// Check this operand independently of accumulated sibling taint.
		var protected bool
		operand := e.expressionValue(expression.Right, frame, &protected)
		if protected {
			e.fail("C1-R021", expression.Span, fmt.Errorf("protected JSON requires governed admission"))
		}
		if operand.kind != valueText {
			e.fail("C1-R003", expression.Span, fmt.Errorf("JSON refinement requires TEXT"))
		}
		result, err := refineJSONWithLifetime(e.lifetime, operand.s)
		e.checkLifetime(expression.Span)
		if err != nil {
			e.fail("C1-R008", expression.Span, &CanonicalOmen{Name: "invalid_json"})
		}
		if len(result) > canonicalMaxTextBytes {
			e.fail("C1-R001", expression.Span, fmt.Errorf("TEXT resource limit exceeded"))
		}
		return valueFromText(result)

	case canonical.TextOperationExpression:
		operand := e.expressionValue(expression.Right, frame, tainted)
		if operand.kind != valueText {
			e.fail("C1-R003", expression.Span, fmt.Errorf("TEXT operand required"))
		}
		result, ok := applyTextOperation(expression.Operator, operand.s)
		if !ok {
			e.fail("C1-R009", expression.Span, fmt.Errorf("unsupported TEXT operation"))
		}
		if result.kind == valueText && len(result.s) > canonicalMaxTextBytes {
			e.fail("C1-R001", expression.Span, fmt.Errorf("TEXT resource limit exceeded"))
		}
		e.checkLifetime(expression.Span)
		return result

	case canonical.TextRealizationExpression:
		operand := e.expressionValue(
			expression.Right, frame, tainted,
		)

		var rendered string
		if operand.kind == valueFraction {
			// The checked consequence route rejects any potential protected
			// fractional dependency before evaluation. Retain a runtime
			// taint defense for a manually supplied or malformed expression.
			if *tainted {
				e.fail("C1-R021", expression.Span, fmt.Errorf("protected fractional computation requires governed admission"))
			}
			fraction, ok := operand.asFraction()
			if !ok {
				e.fail("C1-R003", expression.Span, errFractionInvalid)
			}
			// Legitimate retained components are normalized and bounded by
			// private fraction constructors. This is not a raw-pair decoder.
			var err error
			rendered, err = fraction.renderExact()
			if err != nil {
				e.fail("C1-R003", expression.Span, err)
			}
		} else {
			integer := e.integer(
				operand, expression.Span,
			)
			rendered = integer.String()
		}

		if len(rendered) > canonicalMaxTextBytes {
			e.fail(
				"C1-R001",
				expression.Span,
				fmt.Errorf("TEXT resource limit exceeded"),
			)
		}

		e.checkLifetime(expression.Span)

		return valueFromText(rendered)

	case canonical.OmenPresenceExpression:
		// Both matching and nonmatching identities convey information.
		// Preserve the provenance of every consequence examined, without
		// changing the lexical search or its short-circuit behavior.
		var dependency *observationMetadata
		for current := frame; current != nil; current = current.parent {
			if current.activeOmen == nil {
				continue
			}
			dependency = combineObservationMetadata(dependency, current.activeOmen.observation)
			if omenIdentityMatches(current.activeOmen.Name, expression.Value) {
				value := valueFromBoolean(true)
				value.observation = dependency
				return value
			}
		}
		value := valueFromBoolean(false)
		value.observation = dependency
		return value

	case canonical.ObservationExpression:
		return e.observationValue(expression)

	case canonical.IntegerExpression:
		value, err := parseInteger(expression.Value)
		return e.integerResult(
			value,
			err,
			expression.Span,
		)

	case canonical.TextExpression:
		if len(expression.Value) > canonicalMaxTextBytes {
			e.fail(
				"C1-R001",
				expression.Span,
				fmt.Errorf("TEXT resource limit exceeded"),
			)
		}

		return valueFromText(expression.Value)

	case canonical.BooleanExpression:
		return valueFromBoolean(
			expression.Value == "TRUE",
		)

	case canonical.ReferenceExpression:
		for current := frame; current != nil; current = current.parent {
			entry, exists, protected := readSigilBinding(current.sigils, expression.Value)
			if !exists {
				continue
			}
			if entry.canonical == nil {
				break
			}
			*tainted = *tainted || protected
			return *entry.canonical
		}

		e.fail("C1-R004", expression.Span, fmt.Errorf("unbound or invalid typed SIGIL"))

	case canonical.UnaryExpression:
		right := e.expressionValue(expression.Right, frame, tainted)

		switch expression.Operator {
		case canonical.OpNot:
			return valueFromBoolean(
				!e.boolean(right, expression.Span),
			)

		case canonical.OpNegate:
			if right.kind == valueFraction {
				if *tainted {
					e.fail("C1-R021", expression.Span, fmt.Errorf("protected fractional computation requires governed admission"))
				}
				f, ok := right.asFraction()
				if !ok {
					e.fail("C1-R003", expression.Span, errFractionInvalid)
				}
				n, err := f.numerator.neg()
				if err != nil {
					return e.fractionResult(sicFraction{}, err, expression.Span)
				}
				result, err := fractionFromIntegers(n, f.denominator)
				return e.fractionResult(result, err, expression.Span)
			}
			value, err := e.integer(
				right,
				expression.Span,
			).neg()

			return e.integerResult(
				value,
				err,
				expression.Span,
			)
		}

	case canonical.BinaryExpression:
		return e.binary(expression, frame, tainted)
	}

	e.fail(
		"C1-R009",
		expression.Span,
		fmt.Errorf("unsupported expression operation"),
	)

	return sicValue{}
}

func (e *canonicalExecutor) binary(
	expression *canonical.Expression,
	frame *canonicalFrame,
	tainted *bool,
) sicValue {
	fixedProtectedLogical := canonicalProtectedLogical(expression, frame)
	left := e.expressionValue(expression.Left, frame, tainted)

	op := expression.Operator

	// Canonical short-circuit evaluation.
	// Static checking has already inspected both operands.
	if op == canonical.OpAnd {
		e.retainObservationReachability(left.observation)
		if !e.boolean(left, expression.Left.Span) {
			if fixedProtectedLogical {
				// Admission proved the skipped operand is a total
				// BOOLEAN atom. Charge it without executing it.
				e.charge(canonicalExpressionCharge, expression.Right.Span)
			}
			return valueFromBoolean(false)
		}

		return valueFromBoolean(
			e.boolean(
				e.expressionValue(expression.Right, frame, tainted),
				expression.Right.Span,
			),
		)
	}

	if op == canonical.OpOr {
		e.retainObservationReachability(left.observation)
		if e.boolean(left, expression.Left.Span) {
			if fixedProtectedLogical {
				e.charge(canonicalExpressionCharge, expression.Right.Span)
			}
			return valueFromBoolean(true)
		}

		return valueFromBoolean(
			e.boolean(
				e.expressionValue(expression.Right, frame, tainted),
				expression.Right.Span,
			),
		)
	}

	right := e.expressionValue(expression.Right, frame, tainted)

	if left.kind == valueFraction || right.kind == valueFraction {
		if *tainted {
			e.fail("C1-R021", expression.Span, fmt.Errorf("protected fractional computation requires governed admission"))
		}
		return e.fractionBinary(left, right, expression)
	}

	switch op {
	case canonical.OpContains, canonical.OpStartsWith, canonical.OpEndsWith:
		a, aText := left.asText()
		b, bText := right.asText()
		if !aText || !bText {
			e.fail("C1-R003", expression.Span, fmt.Errorf("TEXT operands required"))
		}
		result, _ := applyTextPredicate(op, a, b)
		e.checkLifetime(expression.Span)
		return valueFromBoolean(result)
	}

	if op == canonical.OpEqual ||
		op == canonical.OpNotEqual {

		if left.kind != right.kind {
			e.fail(
				"C1-R003",
				expression.Span,
				fmt.Errorf("comparison domain mismatch"),
			)
		}

		// Identity and equality coincide for the
		// bounded INTEGER, TEXT and BOOLEAN domains.
		equal := left.identical(right)

		if op == canonical.OpNotEqual {
			equal = !equal
		}

		return valueFromBoolean(equal)
	}

	if op == canonical.OpAdd {
		a, aText := left.asText()
		b, bText := right.asText()

		if aText && bText {
			if len(a) > canonicalMaxTextBytes-len(b) {
				e.fail(
					"C1-R001",
					expression.Span,
					fmt.Errorf("TEXT resource limit exceeded"),
				)
			}

			return valueFromText(a + b)
		}
	}

	a := e.integer(left, expression.Left.Span)
	b := e.integer(right, expression.Right.Span)

	var result sicInteger
	var err error

	switch op {

	case canonical.OpAdd:
		result, err = a.add(b)

	case canonical.OpSubtract:
		result, err = a.sub(b)

	case canonical.OpMultiply:
		result, err = a.mul(b)

	case canonical.OpDivide:
		result, err = canonicalIntegerQuotient(a, b)

	case canonical.OpRemainder:
		result, err = a.rem(b)

	case canonical.OpGreater:
		return valueFromBoolean(a.cmp(b) > 0)

	case canonical.OpLess:
		return valueFromBoolean(a.cmp(b) < 0)

	case canonical.OpGreaterEqual:
		return valueFromBoolean(a.cmp(b) >= 0)

	case canonical.OpLessEqual:
		return valueFromBoolean(a.cmp(b) <= 0)

	default:
		e.fail(
			"C1-R009",
			expression.Span,
			fmt.Errorf("unsupported binary operation"),
		)
	}

	return e.integerResult(
		result,
		err,
		expression.Span,
	)
}

// protectedPassage separates manuscript execution
// failures from unexpected implementation panics.
//
// The independently owned temporary lifetime is
// restored before the enclosing OMEN handles a failure.
func (e *canonicalExecutor) protectedPassage(
	instructions []canonical.Instruction,
	parent *canonicalFrame,
) (
	result canonicalResult,
	failure *CanonicalRuntimeError,
) {
	child := newCanonicalFrame(parent)
	child.beginLifetime()

	defer func() {
		if recovered := recover(); recovered != nil {
			aborted, ok := recovered.(canonicalAbort)

			if !ok {
				panic(recovered)
			}

			result = canonicalResult{}
			failure = aborted.err
		}
	}()

	defer child.restoreLifetime()

	result = e.passage(instructions, child)
	return
}
