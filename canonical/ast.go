package canonical

// Manuscript is a structurally recognized C1 source.
// Structural recognition does not certify semantic validity.
type Manuscript struct {
	Language string
	Grammar  string
	Scroll   string
	Mode     string
	Profile  string
	Works    []Undertaking
	Span     Span
}

type Undertaking struct {
	BroadContext    bool
	RequiredContext []Parameter
	Sealed          bool
	SealToken       string
	Name            string
	Parameters      []Parameter
	Context         []Parameter
	ReturnType      string
	Body            []Instruction
	Span            Span
}

type Parameter struct {
	Name    string
	Type    string
	Span    Span
	ToAlter bool
}

// ContextReference selects a named caller binding without
// evaluating or coercing its representation.
type ContextReference struct {
	Name string
	Span Span
}

type InstructionKind string

const (
	Establishment InstructionKind = "ESTABLISH"
	Mutation      InstructionKind = "MUTATE"
	Invocation    InstructionKind = "INVOKE"
	Return        InstructionKind = "RETURN"
	Communication InstructionKind = "SAY"
	Conditional   InstructionKind = "DISCERN"
	Iteration     InstructionKind = "REPEAT"
	Failure       InstructionKind = "RAISE_OMEN"
)

const Suspension InstructionKind = "AWAIT"
const DiagnosticObservation InstructionKind = "SCRIBE"

const LifetimeBlock InstructionKind = "EPHEMERAL_BLOCK"

const ChamberBlock InstructionKind = "CHAMBER_BLOCK"

const ClaimCore InstructionKind = "CLAIM_CORE"
const ReleaseCore InstructionKind = "RELEASE_CORE"

const OmenBlock InstructionKind = "OMEN_BLOCK"

const WeaveBlock InstructionKind = "WEAVE_BLOCK"

const ChoirBlock InstructionKind = "CHOIR_BLOCK"

// MaxChoirUndertakings bounds a direct experimental
// coordination group.
const MaxChoirUndertakings = 256

const AltarBlock InstructionKind = "ALTAR_BLOCK"

const SustainAltar InstructionKind = "SUSTAIN_ALTAR"

type AltarDeclaration struct {
	Address string
	Routes  []AltarRoute
	Span    Span
}

type AltarRoute struct {
	Method string
	Path   string
	Answer *Expression
	Work   string
	Span   Span
}

type Instruction struct {
	RenewObservations bool // explicit contextual invocation clause
	BroadContext      bool
	Altar             *AltarDeclaration
	Recovery          []Instruction
	Seal              *Expression
	Invisible         bool
	Ephemeral         bool
	Kind              InstructionKind
	Name              string
	Type              string
	Expression        *Expression
	Arguments         []*Expression
	Context           []ContextReference
	Capture           string
	Branches          []Branch
	Body              []Instruction
	Span              Span
}

// A nil Condition identifies a final OTHERWISE branch.
type Branch struct {
	Condition *Expression
	Body      []Instruction
	Span      Span
}

type ExpressionKind string

const ObservationExpression ExpressionKind = "OBSERVATION"
const OmenPresenceExpression ExpressionKind = "OMEN_PRESENCE"
const FractionExpression ExpressionKind = "FRACTION_CONSTRUCTION"
const ExactIntegerExpression ExpressionKind = "EXACT_INTEGER_CONVERSION"

const TextRealizationExpression ExpressionKind = "TEXT_REALIZATION"
const TextOperationExpression ExpressionKind = "TEXT_OPERATION"
const JSONRefinementExpression ExpressionKind = "JSON_REFINEMENT"
const JSONInterpretationExpression ExpressionKind = "JSON_INTERPRETATION"
const StructuredExtractionExpression ExpressionKind = "STRUCTURED_EXTRACTION"
const CollectionCountExpression ExpressionKind = "COLLECTION_COUNT"
const CollectionKeysExpression ExpressionKind = "COLLECTION_KEYS"
const CollectionMergeExpression ExpressionKind = "COLLECTION_MERGE"
const NativeDataExpression ExpressionKind = "NATIVE_DATA"
const JSONInscriptionExpression ExpressionKind = "JSON_INSCRIPTION"
const ByteOperationExpression ExpressionKind = "BYTE_OPERATION"

const (
	IntegerExpression   ExpressionKind = "INTEGER"
	TextExpression      ExpressionKind = "TEXT"
	BooleanExpression   ExpressionKind = "BOOLEAN"
	ReferenceExpression ExpressionKind = "REFERENCE"
	UnaryExpression     ExpressionKind = "UNARY"
	BinaryExpression    ExpressionKind = "BINARY"
)

type Expression struct {
	consequenceRoute uint8
	comparisonPlan   *guardPlan
	Kind             ExpressionKind
	Value            string
	Operator         string
	Left             *Expression
	Right            *Expression
	Span             Span
}

// Expression operators identify normalized operations.
// Literal values remain textual until semantic validation.
const (
	OpAdd       = "ADD"
	OpSubtract  = "SUBTRACT"
	OpMultiply  = "MULTIPLY"
	OpDivide    = "DIVIDE"
	OpRemainder = "REMAINDER"
	OpNegate    = "NEGATE"

	OpEqual        = "EQUAL"
	OpNotEqual     = "NOT_EQUAL"
	OpGreater      = "GREATER"
	OpLess         = "LESS"
	OpGreaterEqual = "GREATER_OR_EQUAL"
	OpLessEqual    = "LESS_OR_EQUAL"

	OpContains   = "CONTAINS"
	OpStartsWith = "STARTS_WITH"
	OpEndsWith   = "ENDS_WITH"

	OpNot = "NOT"
	OpAnd = "AND"
	OpOr  = "OR"
)
