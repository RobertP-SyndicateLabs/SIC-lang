package canonical

import (
	"math/big"
	"strings"
)

const (
	InvalidEntryPoint   DiagnosticCode = "C1-S001"
	DuplicateWork       DiagnosticCode = "C1-S002"
	DuplicateBinding    DiagnosticCode = "C1-S003"
	UnboundSigil        DiagnosticCode = "C1-S004"
	TypeMismatch        DiagnosticCode = "C1-S005"
	UnknownWork         DiagnosticCode = "C1-S006"
	InvalidArity        DiagnosticCode = "C1-S007"
	InvalidReturn       DiagnosticCode = "C1-S008"
	MissingReturn       DiagnosticCode = "C1-S009"
	InvalidCapture      DiagnosticCode = "C1-S010"
	SemanticLimit       DiagnosticCode = "C1-S011"
	InvalidSemanticNode DiagnosticCode = "C1-S012"
)

const maxSemanticDepth = 256
const maxIntegerBits = 65536
const maxIntegerDigits = 19729

type semanticAbort struct {
	diagnostic *Diagnostic
}

const InvalidLifetime DiagnosticCode = "C1-S013"
const InvalidSeal DiagnosticCode = "C1-S014"

const InvalidOwnership DiagnosticCode = "C1-S015"

type bindingScope struct {
	ownsCoreFrame bool
	ownsLifetime  bool
	parent        *bindingScope
	values        map[string]string
	context       map[string]bool
}

func newBindingScope(parent *bindingScope) *bindingScope {
	return &bindingScope{
		parent: parent,
		values: make(map[string]string),
	}
}

func (s *bindingScope) hasCoreFrame() bool {
	for current := s; current != nil; current = current.parent {
		if current.ownsCoreFrame {
			return true
		}
	}

	return false
}

// isContext resolves read-only context through nested lexical scopes.
func (s *bindingScope) isContext(name string) bool {
	for current := s; current != nil; current = current.parent {
		if _, exists := current.values[name]; exists {
			return current.context[name]
		}
	}
	return false
}

func (s *bindingScope) lookup(name string) (string, bool) {
	for current := s; current != nil; current = current.parent {
		if value, ok := current.values[name]; ok {
			return value, true
		}
	}

	return "", false
}

type semanticValidator struct {
	source string
	works  map[string]*Undertaking
}

// Check recognizes and statically validates a manuscript.
// It does not execute SIC.
//
// A successful result is not an immutable execution
// certificate. Subsequent AST mutation would invalidate
// the completed validation.
func Check(source, name string) (
	result *Manuscript,
	err error,
) {
	manuscript, err := Parse(source, name)

	if err != nil {
		return nil, err
	}

	validator := &semanticValidator{
		source: name,
		works:  make(map[string]*Undertaking),
	}

	defer func() {
		if recovered := recover(); recovered != nil {
			if failure, ok := recovered.(semanticAbort); ok {
				result = nil
				err = failure.diagnostic
				return
			}

			panic(recovered)
		}
	}()

	validator.manuscript(manuscript)
	validator.validateRenewalProfile(manuscript)

	return manuscript, nil
}

func (v *semanticValidator) fail(
	code DiagnosticCode,
	span Span,
	message string,
) {
	panic(semanticAbort{
		diagnostic: &Diagnostic{
			Source:  v.source,
			Code:    code,
			Span:    span,
			Message: message,
		},
	})
}

func (v *semanticValidator) requireType(
	actual, expected string,
	span Span,
) {
	if actual != expected {
		v.fail(
			TypeMismatch,
			span,
			"expected "+expected+", received "+actual,
		)
	}
}

func (v *semanticValidator) establish(
	scope *bindingScope,
	name, kind string,
	span Span,
) {
	if _, exists := scope.lookup(name); exists {
		v.fail(
			DuplicateBinding,
			span,
			"binding already exists in accessible scope",
		)
	}

	scope.values[name] = kind
}

func (v *semanticValidator) binding(
	scope *bindingScope,
	name string,
	span Span,
) string {
	kind, exists := scope.lookup(name)

	if !exists {
		v.fail(
			UnboundSigil,
			span,
			"reference requires an established SIGIL",
		)
	}

	return kind
}

func (v *semanticValidator) manuscript(m *Manuscript) {
	// Collect signatures first to permit forward invocation.
	for i := range m.Works {
		work := &m.Works[i]

		if _, exists := v.works[work.Name]; exists {
			v.fail(
				DuplicateWork,
				work.Span,
				"duplicate WORK name",
			)
		}

		v.works[work.Name] = work
	}

	main, exists := v.works["MAIN"]

	if !exists {
		v.fail(
			InvalidEntryPoint,
			m.Span,
			"exactly one MAIN undertaking is required",
		)
	}

	if len(main.Parameters) != 0 || len(main.Context) != 0 ||
		main.BroadContext || len(main.RequiredContext) != 0 ||
		main.ReturnType != "" || main.Sealed {

		v.fail(
			InvalidEntryPoint,
			main.Span,
			"MAIN cannot declare parameters, context, a return obligation or a seal",
		)
	}

	for i := range m.Works {
		v.undertaking(&m.Works[i])
	}
}

func (v *semanticValidator) undertaking(work *Undertaking) {
	v.validateAltarPlacement(
		work.Body, work.Name == "MAIN",
	)
	scope := newBindingScope(nil)
	scope.ownsLifetime = true

	for _, parameter := range work.Parameters {
		v.establish(
			scope,
			parameter.Name,
			parameter.Type,
			parameter.Span,
		)
	}

	if work.BroadContext {
		if len(work.Context) != 0 || len(work.RequiredContext) == 0 {
			v.fail(InvalidSemanticNode, work.Span, "invalid broad contextual contract")
		}
		scope.context = make(map[string]bool, len(work.RequiredContext))
		for _, dependency := range work.RequiredContext {
			v.establish(scope, dependency.Name, dependency.Type, dependency.Span)
			if !dependency.ToAlter {
				scope.context[dependency.Name] = true
			}
		}
	} else if len(work.RequiredContext) != 0 {
		v.fail(InvalidSemanticNode, work.Span, "MUST KNOW requires broad context")
	}

	if len(work.Context) != 0 {
		scope.context = make(map[string]bool, len(work.Context))
		for _, dependency := range work.Context {
			v.establish(scope, dependency.Name, dependency.Type, dependency.Span)
			scope.context[dependency.Name] = true
		}
	}

	terminates := v.passage(
		work.Body,
		scope,
		work.ReturnType,
		0,
	)

	if work.ReturnType != "" && !terminates {
		v.fail(
			MissingReturn,
			work.Span,
			"mandatory return has a possible fallthrough path",
		)
	}
}

// passage reports whether every path is structurally
// guaranteed to terminate through BESTOW or RAISE OMEN.
//
// Iteration is conservatively assumed capable of falling
// through. Invocation does not imply termination.
func (v *semanticValidator) passage(
	instructions []Instruction,
	scope *bindingScope,
	returnType string,
	depth int,
) bool {
	if depth > maxSemanticDepth {
		span := Span{}

		if len(instructions) > 0 {
			span = instructions[0].Span
		}

		v.fail(
			SemanticLimit,
			span,
			"semantic passage depth exceeded",
		)
	}

	terminated := false

	for _, instruction := range instructions {
		// Validate even after an unconditional terminator.
		current := v.instruction(
			instruction,
			scope,
			returnType,
			depth,
		)

		terminated = terminated || current
	}

	return terminated
}

func (v *semanticValidator) instruction(
	instruction Instruction,
	scope *bindingScope,
	returnType string,
	depth int,
) bool {
	switch instruction.Kind {

	case SustainAltar:
		// Placement and predecessor validation
		// are handled by validateAltarPlacement.
		return false

	case AltarBlock:
		v.validateAltar(instruction, scope)
		return false

	case Establishment:
		if scope.isContext(instruction.Name) {
			v.fail(DuplicateBinding, instruction.Span, "contextual binding cannot be replaced")
		}
		actual := v.expression(
			instruction.Expression, scope, 0,
		)

		if instruction.Type != "" {
			v.requireType(
				actual,
				instruction.Type,
				instruction.Span,
			)
		}

		if instruction.Ephemeral {
			if !scope.ownsLifetime {
				v.fail(
					InvalidLifetime,
					instruction.Span,
					"temporary declaration requires a direct lifetime owner",
				)
			}

			if previous, exists := scope.lookup(
				instruction.Name,
			); exists {
				v.requireType(
					actual,
					previous,
					instruction.Span,
				)

				// Existing bindings retain their domain.
				return false
			}
		}

		v.establish(
			scope,
			instruction.Name,
			actual,
			instruction.Span,
		)

	case ClaimCore, ReleaseCore:
		if !scope.hasCoreFrame() {
			v.fail(
				InvalidOwnership,
				instruction.Span,
				"CORE ownership requires a CHAMBER",
			)
		}

	case OmenBlock:
		// The protected passage owns a temporary lifetime.
		protected := newBindingScope(scope)
		protected.ownsLifetime = true

		normalTerminates := v.passage(
			instruction.Body,
			protected,
			returnType,
			depth+1,
		)

		// Recovery cannot depend on declarations that
		// belonged exclusively to the protected passage.
		recovery := newBindingScope(scope)

		recoveryTerminates := v.passage(
			instruction.Recovery,
			recovery,
			returnType,
			depth+1,
		)

		// Conservative mandatory-return analysis.
		// A matching OMEN may enter the recovery path.
		return normalTerminates && recoveryTerminates

	case LifetimeBlock, ChamberBlock:
		child := newBindingScope(scope)
		child.ownsLifetime = true
		child.ownsCoreFrame = instruction.Kind == ChamberBlock

		return v.passage(
			instruction.Body,
			child,
			returnType,
			depth+1,
		)

	case Mutation:
		if scope.isContext(instruction.Name) {
			v.fail(InvalidSemanticNode, instruction.Span, "contextual binding is read-only")
		}
		expected := v.binding(
			scope,
			instruction.Name,
			instruction.Span,
		)

		actual := v.expression(
			instruction.Expression,
			scope,
			0,
		)

		v.requireType(
			actual,
			expected,
			instruction.Span,
		)

	case ChoirBlock:
		if len(instruction.Body) == 0 ||
			len(instruction.Body) > MaxChoirUndertakings {
			v.fail(
				InvalidSemanticNode,
				instruction.Span,
				"invalid CHOIR undertaking count",
			)
		}

		destinations := make(map[string]bool)

		// Validate all invocations against the same
		// initial enclosing lexical environment.
		for _, undertaking := range instruction.Body {
			if undertaking.Kind != Invocation {
				v.fail(
					InvalidSemanticNode,
					undertaking.Span,
					"CHOIR permits only SUMMON WORK",
				)
			}

			if undertaking.Capture != "" {
				if destinations[undertaking.Capture] {
					v.fail(
						InvalidCapture,
						undertaking.Span,
						"duplicate CHOIR capture",
					)
				}

				destinations[undertaking.Capture] = true
			}

			v.invocation(
				undertaking,
				newBindingScope(scope),
			)
		}

		// No sibling result is visible during the
		// preceding validation phase.
		for _, undertaking := range instruction.Body {
			if undertaking.Capture != "" {
				target := v.works[undertaking.Name]

				v.establish(
					scope,
					undertaking.Capture,
					target.ReturnType,
					undertaking.Span,
				)
			}
		}

		return false

	case WeaveBlock:
		if len(instruction.Body) == 0 {
			v.fail(
				InvalidSemanticNode,
				instruction.Span,
				"WEAVE requires at least one invocation",
			)
		}

		for _, undertaking := range instruction.Body {
			if undertaking.Kind != Invocation {
				v.fail(
					InvalidSemanticNode,
					undertaking.Span,
					"WEAVE permits only SUMMON WORK",
				)
			}

			// Reuse the ordinary invocation contract.
			// Successful capture declarations are visible
			// to subsequent undertakings and to the
			// enclosing lexical passage.
			v.invocation(undertaking, scope)
		}

		// Invoking WORK does not itself satisfy
		// the enclosing WORK's return obligation.
		return false

	case Invocation:
		v.invocation(instruction, scope)

	case Return:
		if returnType == "" {
			v.fail(
				InvalidReturn,
				instruction.Span,
				"BESTOW requires an explicit return contract",
			)
		}

		actual := v.expression(
			instruction.Expression,
			scope,
			0,
		)

		v.requireType(
			actual,
			returnType,
			instruction.Span,
		)

		return true

	case Communication, DiagnosticObservation:
		if v.expression(instruction.Expression, scope, 0) == "BYTES" {
			v.fail(InvalidSemanticNode, instruction.Span, "BYTES output requires explicit INSCRIBE ... AS HEX")
		}

	case Failure:
		actual := v.expression(
			instruction.Expression,
			scope,
			0,
		)

		v.requireType(
			actual,
			"TEXT",
			instruction.Span,
		)

		return true

	case Conditional:
		allTerminate := len(instruction.Branches) > 0
		hasOtherwise := false

		for _, branch := range instruction.Branches {
			if branch.Condition == nil {
				hasOtherwise = true
			} else {
				actual := v.expression(
					branch.Condition,
					scope,
					0,
				)

				v.requireType(
					actual,
					"BOOLEAN",
					branch.Condition.Span,
				)
			}

			branchTerminates := v.passage(
				branch.Body,
				newBindingScope(scope),
				returnType,
				depth+1,
			)

			allTerminate = allTerminate && branchTerminates
		}

		return hasOtherwise && allTerminate

	case Suspension:
		v.requireType(v.expression(instruction.Expression, scope, 0), "INTEGER", instruction.Span)
		return false

	case Iteration:
		actual := v.expression(
			instruction.Expression,
			scope,
			0,
		)

		v.requireType(
			actual,
			"BOOLEAN",
			instruction.Span,
		)

		v.passage(
			instruction.Body,
			newBindingScope(scope),
			returnType,
			depth+1,
		)

	default:
		v.fail(
			InvalidSemanticNode,
			instruction.Span,
			"unsupported semantic instruction",
		)
	}

	return false
}

func (v *semanticValidator) invocation(
	instruction Instruction,
	scope *bindingScope,
) {
	target, exists := v.works[instruction.Name]

	if !exists {
		v.fail(
			UnknownWork,
			instruction.Span,
			"invocation target is not defined",
		)
	}

	if target.Name == "MAIN" {
		v.fail(
			InvalidEntryPoint,
			instruction.Span,
			"MAIN is not an invocation target",
		)
	}

	if instruction.Seal != nil {
		if !target.Sealed {
			v.fail(
				InvalidSeal,
				instruction.Span,
				"seal supplied to unsealed WORK",
			)
		}

		actual := v.expression(
			instruction.Seal, scope, 0,
		)

		v.requireType(
			actual, "TEXT", instruction.Seal.Span,
		)
	}

	if len(instruction.Arguments) != len(target.Parameters) {
		v.fail(
			InvalidArity,
			instruction.Span,
			"invocation argument count does not match WORK",
		)
	}

	for i, argument := range instruction.Arguments {
		actual := v.expression(argument, scope, 0)

		v.requireType(
			actual,
			target.Parameters[i].Type,
			argument.Span,
		)
	}

	if instruction.BroadContext != target.BroadContext ||
		(instruction.BroadContext && len(instruction.Context) != 0) {
		v.fail(InvalidArity, instruction.Span, "context acquisition does not match WORK")
	}
	if instruction.BroadContext {
		for _, dependency := range target.RequiredContext {
			actual := v.binding(scope, dependency.Name, instruction.Span)
			v.requireType(actual, dependency.Type, instruction.Span)
			if dependency.ToAlter && scope.isContext(dependency.Name) {
				v.fail(InvalidSemanticNode, instruction.Span, "TO ALTER requires a writable contextual source")
			}
		}
	}

	if len(instruction.Context) != len(target.Context) {
		v.fail(InvalidArity, instruction.Span, "context selection count does not match WORK")
	}
	if len(target.Context) != 0 {
		required := make(map[string]string, len(target.Context))
		for _, dependency := range target.Context {
			required[dependency.Name] = dependency.Type
		}
		for _, selection := range instruction.Context {
			kind, exists := required[selection.Name]
			if !exists {
				v.fail(InvalidSemanticNode, selection.Span, "undeclared or duplicate contextual selection")
			}
			actual := v.binding(scope, selection.Name, selection.Span)
			v.requireType(actual, kind, selection.Span)
			delete(required, selection.Name)
		}
	}

	if instruction.Capture == "" {
		return
	}

	if target.ReturnType == "" {
		v.fail(
			InvalidCapture,
			instruction.Span,
			"result capture requires a return contract",
		)
	}

	v.establish(
		scope,
		instruction.Capture,
		target.ReturnType,
		instruction.Span,
	)
}

func (v *semanticValidator) integerLiteral(e *Expression) {
	digits := strings.TrimLeft(e.Value, "0")

	if digits == "" {
		return
	}

	// Avoid unbounded big integer construction.
	if len(digits) > maxIntegerDigits {
		v.fail(
			SemanticLimit,
			e.Span,
			"INTEGER literal exceeds the magnitude ceiling",
		)
	}

	value, valid := new(big.Int).SetString(digits, 10)

	if !valid {
		v.fail(
			InvalidSemanticNode,
			e.Span,
			"invalid INTEGER literal representation",
		)
	}

	if value.BitLen() > maxIntegerBits {
		v.fail(
			SemanticLimit,
			e.Span,
			"INTEGER literal exceeds the magnitude ceiling",
		)
	}
}

func (v *semanticValidator) expression(e *Expression, scope *bindingScope, depth int) string {
	kind := v.validateExpression(e, scope, depth)
	annotateConsequenceRoute(e)
	return kind
}

func (v *semanticValidator) validateExpression(
	e *Expression,
	scope *bindingScope,
	depth int,
) string {
	if e == nil {
		position := initialPosition()

		v.fail(
			InvalidSemanticNode,
			Span{Start: position, End: position},
			"missing expression structure",
		)
	}

	// Parser recursion limits do not bound the depth
	// of a long left-associative expression tree.
	if depth > maxSemanticDepth {
		v.fail(
			SemanticLimit,
			e.Span,
			"semantic expression depth exceeded",
		)
	}

	switch e.Kind {

	case ExactIntegerExpression:
		v.requireType(v.expression(e.Right, scope, depth+1), "FRACTION", e.Span)
		return "INTEGER"

	case FractionExpression:
		v.requireType(v.expression(e.Left, scope, depth+1), "INTEGER", e.Left.Span)
		v.requireType(v.expression(e.Right, scope, depth+1), "INTEGER", e.Right.Span)
		return "FRACTION"

	case ByteOperationExpression:
		spec, ok := ByteOperationSpec(e.Operator)
		if !ok {
			v.fail(InvalidSemanticNode, e.Span, "unsupported BYTES operation")
		}
		first := e.Right
		if spec.Second != "" {
			first = e.Left
		}
		v.requireType(v.expression(first, scope, depth+1), spec.First, first.Span)
		if spec.Second != "" {
			v.requireType(v.expression(e.Right, scope, depth+1), spec.Second, e.Right.Span)
		} else if e.Left != nil {
			v.fail(InvalidSemanticNode, e.Span, "unexpected BYTES operand")
		}
		return spec.Result

	case JSONInscriptionExpression:
		actual := v.expression(e.Right, scope, depth+1)
		switch actual {
		case "CODEX", "LITANY", "VOID", "TEXT", "INTEGER", "BOOLEAN":
			return "TEXT"
		default:
			v.fail(InvalidSemanticNode, e.Span, "unsupported inscription domain")
		}

	case NativeDataExpression:
		arity := NativeDataArity(e.Operator)
		if arity == 0 || (arity == 1 && e.Left != nil) || (arity == 2 && e.Left == nil) {
			v.fail(InvalidSemanticNode, e.Span, "invalid native data operation")
		}
		var left string
		if arity == 2 {
			left = v.expression(e.Left, scope, depth+1)
		}
		right := v.expression(e.Right, scope, depth+1)
		switch e.Operator {
		case "DECIMAL":
			v.requireType(right, "TEXT", e.Right.Span)
			return "FRACTION"
		case "SPLIT":
			v.requireType(left, "TEXT", e.Left.Span)
			v.requireType(right, "TEXT", e.Right.Span)
			return "LITANY"
		case "FIELD", "APPEND":
			switch right {
			case "CODEX", "LITANY", "VOID", "TEXT", "INTEGER", "BOOLEAN":
			default:
				v.fail(InvalidSemanticNode, e.Right.Span, "native member requires JSON domain")
			}
			if e.Operator == "FIELD" {
				v.requireType(left, "TEXT", e.Left.Span)
				return "CODEX"
			}
			v.requireType(left, "LITANY", e.Left.Span)
			return "LITANY"
		}

	case CollectionCountExpression:
		domain := v.expression(e.Right, scope, depth+1)
		if domain != "CODEX" && domain != "LITANY" {
			v.fail(InvalidSemanticNode, e.Span, "COUNT requires CODEX or LITANY")
		}
		return "INTEGER"

	case CollectionKeysExpression:
		v.requireType(v.expression(e.Right, scope, depth+1), "CODEX", e.Right.Span)
		return "LITANY"

	case CollectionMergeExpression:
		v.requireType(v.expression(e.Left, scope, depth+1), "CODEX", e.Left.Span)
		v.requireType(v.expression(e.Right, scope, depth+1), "CODEX", e.Right.Span)
		return "CODEX"

	case StructuredExtractionExpression:
		selector := v.expression(e.Left, scope, depth+1)
		source := v.expression(e.Right, scope, depth+1)
		switch source {
		case "CODEX":
			v.requireType(selector, "TEXT", e.Left.Span)
		case "LITANY":
			v.requireType(selector, "INTEGER", e.Left.Span)
		default:
			v.fail(InvalidSemanticNode, e.Span, "EXTRACT requires CODEX or LITANY")
		}
		switch e.Value {
		case "CODEX", "LITANY", "VOID", "TEXT", "INTEGER", "BOOLEAN":
			return e.Value
		default:
			v.fail(InvalidSemanticNode, e.Span, "unsupported extraction domain")
		}

	case JSONInterpretationExpression:
		actual := v.expression(e.Right, scope, depth+1)
		v.requireType(actual, "TEXT", e.Span)
		switch e.Value {
		case "CODEX", "LITANY", "VOID", "TEXT", "INTEGER", "BOOLEAN":
			return e.Value
		default:
			v.fail(InvalidSemanticNode, e.Span, "unsupported interpretation domain")
		}

	case JSONRefinementExpression:
		actual := v.expression(e.Right, scope, depth+1)
		v.requireType(actual, "TEXT", e.Span)
		return "TEXT"

	case TextOperationExpression:
		if TextOperationArity(e.Operator) != 1 {
			v.fail(InvalidSemanticNode, e.Span, "unsupported TEXT operation")
		}
		actual := v.expression(e.Right, scope, depth+1)
		v.requireType(actual, "TEXT", e.Span)
		if e.Operator == "LENGTH" {
			return "INTEGER"
		}
		return "TEXT"

	case TextRealizationExpression:
		actual := v.expression(
			e.Right,
			scope,
			depth+1,
		)

		// FR.1 adds only explicit exact realization of retained FRACTION.
		// Keep existing wrong-domain diagnostics for all other operands.
		if actual != "FRACTION" {
			v.requireType(
				actual,
				"INTEGER",
				e.Span,
			)
		}

		return "TEXT"

	case OmenPresenceExpression:
		return "BOOLEAN"

	case ObservationExpression:
		kind, valid := ObservationMetricType(e.Value)

		if !valid {
			v.fail(
				InvalidObservation,
				e.Span,
				"unknown observation identity",
			)
		}

		return kind

	case IntegerExpression:
		v.integerLiteral(e)
		return "INTEGER"

	case TextExpression:
		return "TEXT"

	case BooleanExpression:
		return "BOOLEAN"

	case ReferenceExpression:
		return v.binding(scope, e.Value, e.Span)

	case UnaryExpression:
		actual := v.expression(
			e.Right,
			scope,
			depth+1,
		)

		switch e.Operator {
		case OpNegate:
			if actual == "FRACTION" {
				return "FRACTION"
			}
			v.requireType(actual, "INTEGER", e.Span)
			return "INTEGER"

		case OpNot:
			v.requireType(actual, "BOOLEAN", e.Span)
			return "BOOLEAN"
		}

	case BinaryExpression:
		left := v.expression(
			e.Left,
			scope,
			depth+1,
		)

		right := v.expression(
			e.Right,
			scope,
			depth+1,
		)

		switch e.Operator {

		case OpAdd:
			if left == "FRACTION" && right == "FRACTION" {
				return "FRACTION"
			}
			if left == "TEXT" && right == "TEXT" {
				return "TEXT"
			}

			v.requireType(left, "INTEGER", e.Left.Span)
			v.requireType(right, "INTEGER", e.Right.Span)
			return "INTEGER"

		case OpSubtract, OpMultiply, OpDivide:
			if left == "FRACTION" && right == "FRACTION" {
				return "FRACTION"
			}
			fallthrough
		case OpRemainder:
			v.requireType(left, "INTEGER", e.Left.Span)
			v.requireType(right, "INTEGER", e.Right.Span)
			return "INTEGER"

		case OpContains, OpStartsWith, OpEndsWith:
			v.requireType(left, "TEXT", e.Left.Span)
			v.requireType(right, "TEXT", e.Right.Span)
			return "BOOLEAN"

		case OpEqual, OpNotEqual:
			if left == "BYTES" || right == "BYTES" {
				v.fail(InvalidSemanticNode, e.Span, "BYTES equality requires explicit MATCH OCTETS ... WITH ...")
			}
			v.requireType(right, left, e.Right.Span)
			return "BOOLEAN"

		case OpGreater, OpLess,
			OpGreaterEqual, OpLessEqual:

			if left == "FRACTION" && right == "FRACTION" {
				return "BOOLEAN"
			}
			v.requireType(left, "INTEGER", e.Left.Span)
			v.requireType(right, "INTEGER", e.Right.Span)
			return "BOOLEAN"

		case OpAnd, OpOr:
			v.requireType(left, "BOOLEAN", e.Left.Span)
			v.requireType(right, "BOOLEAN", e.Right.Span)
			if depth == 0 {
				prepareGuardPlan(e)
			}
			return "BOOLEAN"
		}
	}

	v.fail(
		InvalidSemanticNode,
		e.Span,
		"unsupported semantic expression",
	)

	return ""
}
