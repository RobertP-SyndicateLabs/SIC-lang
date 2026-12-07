SIC Language Semantics

Version: v0.4.0 — Orchestration Canticle
Status: Normative contract under runtime stabilization
Development milestone: Phase 7D / R4 developer preview

This document defines the core execution semantics of SIC (Sacred Index Code).

It specifies:

how SIC scrolls execute,

how state behaves,

how failure propagates,

and what guarantees the runtime provides.


This is not an implementation guide.
This is the semantic contract between the SIC language and its users.

Low-level, version-specific, or experimental behavior is documented separately in SEMANTICS_v0.4.md.




1. Core Execution Model

SIC executes exclusively through WORKs.

A WORK is:

the only executable unit,

entered explicitly,

executed deterministically,

scoped in both state and failure.


There is:

no implicit execution,

no hidden control flow,

no ambient mutation.


Execution proceeds forward, statement by statement, within a WORK body.




2. WORK Semantics

A WORK:

has a name,

may declare SIGIL parameters,

executes sequentially unless an orchestration construct is used,

may return a value via SEND BACK or THUS WE ANSWER.


If a WORK completes without producing a value:

it returns an empty result,

this is not an error.


2.1 WORK Lifetime Ownership

Every WORK owns an EPHEMERAL lifetime, whether or not
the WORK is explicitly declared EPHEMERAL.

Owned temporary bindings are cleaned up on normal
completion, early return, OMEN failure, and runtime error.

Cleanup removes new bindings or restores shadowed
predecessors and their original visibility metadata.

Nested lifetime owners perform their own cleanup.
Logical cleanup does not guarantee physical memory erasure.


3. Sigils (State)

3.1 SIGIL Definition

SIGILs are named state values.

Properties:

values have language-visible textual behavior where required,

raw text and retained canonical representations may coexist
inside the runtime,

expressions may interpret values numerically or logically,

state changes occur through the defined declaration, assignment,
arithmetic and other state-producing constructs.

Internal representation is not itself a new user-visible
type declaration or a change to the established text contract.


There is no global mutable state outside SIGILs.




3.2 Ephemeral Sigils

An EPHEMERAL sigil:

exists only within its declared scope,

cannot outlive the enclosing WORK or EPHEMERAL block,

is removed regardless of how execution terminates.


This behavior is guaranteed and cannot be bypassed.




4. Sigil Visibility

SIGILs exist in two visibility classes.

4.1 Visible Sigils

Visible sigils:

are addressable by user code,

may be read, written, and printed,

participate in expressions,

may be passed into WORKs.


This is the default.




4.2 Invisible Sigils

INVISIBLE is a confidentiality classification.

User-declared INVISIBLE sigils may participate in protected
computation within an environment that possesses them.

Explicit information flow through assignments, expressions,
and transformations must preserve confidentiality.

Invisible sigils are excluded from default child inheritance.
Explicit SUMMON arguments retain their invisibility.

Ordinary output and return expressions derived from
INVISIBLE values are redacted as [REDACTED].

Phase 7D extends verified explicit-flow output coverage to
SCRIBE, LOG and standalone FALLS_TO_RUIN in addition to
the previously established SAY and return boundaries.

Runtime-reserved metadata and response controls require
separate access and authorization rules.

Invisibility does not authorize declassification.
Complete capability enforcement and implicit information-flow
protection are not established by the current runtime.


5. Expressions

Ordinary expression operators and HANDS functions are
side-effect free for fixed operands.

Expressions support arithmetic, boolean logic, comparisons,
text concatenation, grouping, and SUMMON invocation.

Expressions may read visible sigils and accessible
INVISIBLE sigils while preserving confidentiality.

Explicit RAISE OMEN is a statement, not an expression.

Evaluation may fail, including through runtime-generated
OMENs or failures propagated from invoked WORKs.

SUMMON is an invocation operation, not a pure expression
primitive. Its child environment isolates ordinary mutations.

A failed initializer must not commit its target assignment.
Previously completed effects are not implicitly rolled back.

TIME operations depend on their temporal inputs.
Phase 7D verifies selected expression consumption,
coercion, confidentiality and numerical execution paths.

INTEGER arithmetic uses an adaptive exact representation.
Results are not limited to machine-sized signed integers
within the supported arithmetic domain.

This does not establish unrestricted resource consumption,
arbitrary-precision floating-point arithmetic or complete
verification of every expression combination.


6. Control Flow

6.1 IF and WHILE

Control flow is explicit.

IF evaluates its condition once,

WHILE reevaluates its condition on each iteration,

there is no implicit break or continue.





6.2 Failure and OMEN

Failure is structured and intentional.

An OMEN is a named failure that may be explicitly raised
or generated by a runtime operation.

- RAISE OMEN immediately interrupts the current execution path.
- Statements following the failure on that path are not executed.
- Recovery is performed by the nearest enclosing OMEN block
  with a matching name and a FALLS_TO_RUIN handler.
- A nonmatching or handlerless OMEN block propagates the failure.
- A failure raised during recovery propagates outward.
- An OMEN that reaches top-level execution unhandled terminates
  execution with an error.

### State and lifetime ownership

OMEN recovery does not rewind execution or roll back completed
ordinary SIGIL mutations.

The protected body owns an independent EPHEMERAL lifetime.
Its temporary bindings are cleaned up on every exit, including
successful completion and failure, before recovery begins.

Cleanup removes newly created EPHEMERAL bindings or restores
shadowed predecessor bindings together with their original
visibility metadata.

FALLS_TO_RUIN inherits the immediately enclosing lifetime owner.
EPHEMERAL bindings created during recovery remain active until
that owner exits, unless a nested construct establishes its
own lifetime.

Successful recovery permits execution to continue after the
OMEN block.

Cleanup is mandatory on normal and exceptional scope exits.
Logical binding cleanup does not imply secure physical
memory erasure.




7. SUMMON

SUMMON invokes a WORK.

SUMMON semantics:

clone visible sigils into a child environment,

bind declared parameters,

execute the target WORK,

return its result (if any).


SUMMON isolates ordinary child SIGIL mutations.

Explicit INVISIBLE arguments retain their confidentiality
classification in the child environment.

A protected return is redacted before transfer to the caller.
Capability-authorized transfer of raw protected results
is reserved for a future security model.

Expression SUMMON captures the child result.
Statement SUMMON discards the result.

A child return does not terminate its caller.
An unhandled child failure propagates to the caller.




8. WEAVE

WEAVE defines sequential orchestration.

Inside a WEAVE:

only SUMMON statements are allowed,

SUMMONs execute strictly in order,

failure halts the WEAVE immediately.


WEAVE introduces no concurrency.

A successful child return completes only that invocation.
The next SUMMON may then execute.




9. CHOIR

CHOIR defines parallel orchestrated isolation.

Inside a CHOIR:

only SUMMON statements are allowed before BIND_CHANT,

each SUMMON receives an identical isolated snapshot of eligible sigils,

SUMMONs execute through a bounded worker pool,

no SUMMON can observe another SUMMON's mutations.


CHOIR Guarantees

no shared mutable state between SUMMON tasks,

no sigil leakage between SUMMONs,

errors are collected and reported deterministically in source order,

BIND_CHANT, when present, runs only after all CHOIR SUMMONs complete.

Child returns do not terminate the enclosing WORK.
Worker output ordering is not guaranteed to follow source order.
A return executed by BIND_CHANT terminates its owning WORK.




10. Ownership and Scoped Discipline

10.1 CHAMBER

A CHAMBER defines an isolated ownership scope.

Inside a CHAMBER:

sigils may be entangled,

ownership rules are enforced by the runtime,

state cannot leak unless explicitly released.





10.2 ENTANGLE and RELEASE

ENTANGLE:

binds a sigil to the current scope,

establishes ownership responsibility.


RELEASE:

explicitly relinquishes ownership.


If a CHAMBER exits with unreleased entanglements:

execution fails with a runtime error,

cleanup still occurs.


A successful return cannot bypass ownership validation.

An unreleased entanglement invalidates an otherwise
successful return. No rejected return value is emitted.

The enclosing ownership frame must be restored on exit.
Existing failure propagation and cleanup remain mandatory.

Concurrent ownership isolation and simultaneous failure
precedence require further verification.




11. ALTAR (HTTP Services)

ALTAR defines HTTP service bindings.

An ALTAR:

binds to a single address,

registers routes deterministically,

starts a server if one is not already running.





11.1 ALTAR Lifetime

ALTAR does not control process lifetime.

activation returns control to the calling WORK,

the server runs alongside execution,

repeated ALTAR invocations at the same address operate on the same service instance.





11.2 ROUTE Semantics

Each ROUTE:

binds an HTTP method and path,

maps to either:

a WORK, or

an inline SEND BACK expression.



Duplicate routes are rejected.

Each request:

executes in a fresh sigil environment,

receives injected INVISIBLE request sigils,

isolates ordinary request-local SIGIL mutations.

Mapped WORK returns and inline SEND BACK expressions
redact values derived from INVISIBLE sigils.

An explicit empty return produces a zero-byte response body.
Normal mapped WORK completion without a return or body
override produces the default body OK followed by a newline.

An explicitly present RESPONSE_BODY override takes precedence,
including empty and whitespace-only values.

Nonempty response bodies currently receive a trailing newline.

Required cleanup and ownership validation occur before
successful response selection and emission.

An unhandled execution failure produces an error response
instead of the rejected return or response controls.

Response-control authorization is not yet complete.
Raw response overrides, headers, status, and content type
require separate capability and provenance enforcement.

Concurrent request isolation remains subject to verification.





11.3 ALTAR Sealing

An ALTAR may be sealed at first bind.

If sealed:

further modification requires a matching SEAL,

unsealed or mismatched attempts fail deterministically,

SEAL and SEALED are valid only in the ALTAR header.


SEAL usage inside the ALTAR body is a runtime error.




12. Determinism Contract

SIC requires explicit execution, structured failure,
and controlled state ownership.

Deterministic computation must produce equivalent results
for equivalent inputs and execution conditions.

External inputs, TIME operations, and concurrent worker
output must be distinguished from pure computation.

Deterministic CHOIR error selection does not imply
deterministic ordering of worker output.

The current runtime has not established comprehensive
race freedom or deterministic concurrent behavior.

These remain requirements for runtime stabilization,
not claims of completed verification.


13. Completion Semantics

SEND BACK and THUS WE ANSWER terminate the current
owning WORK after successful expression evaluation,
regardless of whether its result is captured.

Returns propagate through nested control flow and
lifetime boundaries without executing later statements
on the terminated execution path.

Required lifetime cleanup and ownership validation
must complete before a successful result is delivered.

A successful explicit empty return is distinct internally
from normal completion without a return.

SUMMON expressions currently expose an empty string
for either of these outcomes.

Statement invocations discard successful child results.
Top-level execution emits successful explicit returns.

An unhandled failure is not a successful return.

Missing explicit SIGIL references must fail rather than
silently manufacture an empty return value.

An explicit SIGIL reference followed by expression
operators must not discard the remaining expression.

Protected return values are redacted before delivery.


14. Semantic Stability

This document defines the stable core semantics of SIC v0.4.0.

Future versions may:

extend semantics,

introduce new constructs,

add dialects (e.g. SIC_D).


They will not retroactively alter the meaning of constructs defined here.




SIC is a language of intention.
What is written is what executes.
What executes is what was written.

15. HANDS Expression Functions

HANDS functions are pure expression-level text operations.

They may appear anywhere a value expression is accepted, including SAY, LET, IF, WHILE, SEND BACK, and other expression contexts.

HANDS functions:

do not mutate SIGILs,

do not perform I/O,

do not create collections,

do not alter execution order.

Defined HANDS functions:

LOWER(text) returns text lowercased.

UPPER(text) returns text uppercased.

TRIM(text) removes leading and trailing whitespace.

LENGTH(text) returns the number of Unicode characters.

CONTAINS(text, value) returns true if text contains value.

STARTS_WITH(text, prefix) returns true if text begins with prefix.

ENDS_WITH(text, suffix) returns true if text ends with suffix.

HANDS does not define LIST, COLLECTION, SPLIT, JOIN, FIELD, OBSERVE, FRAME, JSON, FILE, or HTTP behavior.

16. MIRRORS Minimal JSON

MIRRORS provides minimal JSON validation and text serialization.

Supported forms:

BIND JSON FROM <expr> AS [SIGIL] name.

WRITE JSON <expr> AS TEXT INTO SIGIL name.

Both forms evaluate the source expression as text, validate it as JSON, compact it into canonical JSON text, and store that text in the target SIGIL.

Invalid JSON raises the stable OMEN name invalid_json.

MIRRORS does not define an object model, field access, JSON mutation, LIST, COLLECTION, FILE, HTTP client, FIELD, OBSERVE, FRAME, VM, analyzer, SPLIT, or JOIN behavior.

## 17. Representation Integrity

SIGIL storage may retain canonical integer values internally
rather than repeatedly rendering and parsing numeric text.

Raw textual bindings remain distinct from retained canonical
representations. Textual observations must preserve the
applicable language contract, including established standalone
explicit SIGIL return behavior.

Representation transfer, environment snapshots and lifetime
restoration must preserve the relevant value and visibility
semantics.

Implementation details are documented in
[Runtime Architecture](docs/RUNTIME_ARCHITECTURE.md).

The completed verification scope is documented in
[Research and Validation](docs/RESEARCH_VALIDATION.md).
