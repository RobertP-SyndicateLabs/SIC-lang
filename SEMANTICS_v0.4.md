SIC v0.4 Runtime Semantics

Extended and Operational Specification

Language: SIC (Sacred Index Code)
Version: v0.4.0
Scope: Runtime-level, operational semantics
Status: Operational contract under runtime stabilization
Development milestone: Phase 7D / R4 developer preview

This document extends SEMANTICS.md by defining the precise operational behavior of SIC v0.4 constructs.

Where SEMANTICS.md defines what must be true,
this document defines how the runtime enforces it.




1. Execution Context Model

Every executing WORK operates within an Execution Context consisting of:

A sigil environment containing visible and INVISIBLE
bindings with associated visibility metadata

An ephemeral sigil registry

A failure boundary

An ownership ledger (for CHAMBER)


Execution contexts form a tree, not a graph.

Child contexts:

inherit visible sigils by value,

inherit invisible sigils by rule,

isolate ordinary child SIGIL mutations.

This is a logical execution-context model.
Complete isolation of runtime internals and concurrent
ownership state remains subject to verification.




2. Sigil Inheritance Rules

2.1 Visible Sigils

When a child WORK environment is established:

visible sigils are cloned into the child context,

mutations affect only the child,

parent state is never mutated implicitly.


This applies to:

SUMMON

ALTAR route execution

WEAVE and CHOIR orchestration units




2.2 Invisible Sigils

INVISIBLE bindings are excluded from default inheritance.

User-declared INVISIBLE bindings may be read and processed
within an environment that possesses them.

Explicit SUMMON arguments preserve invisibility when bound
to the receiving parameter.

The current explicit argument mechanism does not require
a seal solely because the argument is INVISIBLE.

This is provisional behavior, not complete capability
authorization.

ALTAR injects request-specific INVISIBLE bindings directly
into the request environment.

Explicit information flow must preserve confidentiality.

Runtime-reserved metadata requires separate access rules.
Complete internal metadata isolation and nondefault CHOIR
inheritance rules remain subject to security verification.


3. Expression Evaluation Order

Ordinary expressions evaluate operands eagerly according
to operator precedence and expression grouping.

Ordinary expression primitives do not directly mutate
SIGIL bindings.

SUMMON inside expressions:

- executes the invoked WORK before expression continuation;
- isolates ordinary child SIGIL mutations;
- propagates unhandled execution failures;
- captures the successful child result;
- exposes an empty string for normal completion without
  a return or an explicit empty return.

An INVISIBLE argument retains its confidentiality
classification in the receiving parameter.

Protected return expressions are redacted before transfer
to the caller.

Explicit RAISE OMEN is a statement.
Expression evaluation may generate or propagate failures.

A failed initializer must not commit its target assignment.

Phase 7D establishes verified expression, numerical and
representation behavior within the executed regression scope.

Raw textual bindings and retained canonical integer
representations coexist in SIGIL storage. Representation-aware
operations avoid unnecessary conversion where supported.

Expression combinations outside the verified scope remain
subject to further stabilization.


4. OMEN Propagation Semantics

When an OMEN is raised:

1. The current execution path halts immediately.

2. The failure propagates toward the nearest enclosing
   matching OMEN block with a FALLS_TO_RUIN handler.

3. EPHEMERAL bindings owned by exited scopes are cleaned up
   before recovery begins. Shadowed predecessor bindings
   and their visibility metadata are restored.

4. Exited ownership frames must be restored.
   Simultaneous ownership violations and existing failures
   require further precedence verification.

A protected OMEN body owns an independent EPHEMERAL lifetime.
Its recovery handler inherits the immediately enclosing
lifetime owner.

Nonmatching and handlerless OMEN blocks propagate failure.
Failures raised during recovery propagate outward.

If no eligible handler exists, the OMEN propagates upward
and execution terminates at top-level.

OMEN handling:

- does not rewind execution;
- does not roll back completed ordinary mutations;
- restores shadowed bindings as part of lifetime cleanup;
- does not suppress cleanup.

See SEMANTICS.md, section 6.2, for the detailed contract.




5. WEAVE Execution Semantics

Inside a WEAVE:

only SUMMON statements are valid

each SUMMON executes in a fresh child context

execution is strictly sequential


Failure behavior:

the first failing SUMMON halts the WEAVE

no subsequent SUMMONs execute

failure propagates immediately

Successful child return values are discarded by statement
SUMMON. They do not terminate the enclosing WEAVE or WORK.




6. CHOIR Execution Semantics (v0.4)

CHOIR provides parallel isolated orchestration.

In v0.4:

SUMMONs execute through a bounded worker pool

each task receives the same isolated sigil snapshot

no SUMMON can observe another’s mutations

errors are collected and reported deterministically in source order

BIND_CHANT, when present, runs only after all CHOIR SUMMONs complete


This design guarantees:

parallel task execution

deterministic error reporting

absence of shared mutable state between CHOIR tasks

source-order error selection for post-CHOIR continuation

Worker output ordering is not guaranteed.

Successful child return values are discarded.
A return executed by BIND_CHANT propagates to its owning
WORK.

Concurrent runtime internals require further isolation
and race-freedom verification.




7. CHAMBER Ownership Semantics

CHAMBER establishes a resource ownership boundary.

7.1 ENTANGLE

ENTANGLE:

registers a sigil as owned by the CHAMBER

marks the sigil as requiring explicit release


7.2 RELEASE

RELEASE:

removes ownership responsibility

permits scope exit without error


7.3 Leak Detection

If a CHAMBER exits while:

one or more entangled sigils remain unreleased


Then:

execution fails immediately

a runtime error is raised

EPHEMERAL cleanup still occurs


A successful return does not bypass leak detection.

An unreleased entanglement invalidates an otherwise
successful return.

The enclosing ownership frame is restored before exit.
Rejected return values are not emitted.

Existing failure propagation is preserved.
Simultaneous failure precedence and concurrent ownership
isolation remain subject to further verification.




8. ALTAR Runtime Model

The current runtime uses a process-level ALTAR singleton.

Independent simultaneous services at multiple addresses
are not established by this implementation.

the first ALTAR binds the address

subsequent ALTAR blocks reuse the same server

route registration mutates server state deterministically


ALTAR execution:

does not block the calling WORK

does not terminate automatically

persists for process lifetime




9. ALTAR Request Execution

Each incoming HTTP request:

1. Creates a fresh request SIGIL environment.
2. Clones eligible visible parent bindings.
3. Injects request-specific INVISIBLE sigils.
4. Executes the mapped WORK or inline SEND BACK expression.
5. Completes required execution cleanup and validation.
6. Selects and emits the HTTP response.

Ordinary request-local SIGIL mutations do not propagate
back to the parent environment.

Mapped and inline return expressions redact values
derived from INVISIBLE sigils.

Successful mapped WORK response selection:

- An explicit return supplies its computed result.
- Normal completion without a return supplies OK.
- A present RESPONSE_BODY override takes precedence.
- An empty selected body produces zero response bytes.
- A nonempty selected body receives a trailing newline.

Inline SEND BACK uses its evaluated result, including
an explicitly empty result.

Unhandled evaluation or WORK execution failures produce
HTTP 500 with the body internal error followed by a newline.

Rejected successful-response controls are not applied
after an unhandled execution failure.

Response status, headers, content type, and body overrides
require separate capability and provenance enforcement.

Concurrent request isolation and complete response-control
authorization are not established by these return rules.


10. ALTAR Sealing Semantics

ALTAR sealing rules are strict.

10.1 Sealing on First Bind

If an ALTAR is sealed on first bind:

a seal value is permanently associated with the server


10.2 Modification Rules

If an ALTAR is sealed:

any modification attempt must supply a matching SEAL

mismatches raise a deterministic OMEN


10.3 Header-Only Enforcement

SEAL / SEALED:

are valid only in the ALTAR header

are illegal inside the ALTAR body


If encountered in the body:

execution fails immediately

no routes after the violation are processed




11. WORK Return Semantics

SEND BACK and THUS WE ANSWER share the same WORK
termination and return propagation contract.

Successful return evaluation establishes an explicit
return outcome containing its result.

This outcome propagates through nested control flow
to the owning WORK.

Owned EPHEMERAL bindings are restored or removed before
successful result delivery.

CHAMBER ownership validation may reject a pending return.

Normal completion without a return remains distinct
internally from an explicit empty return.

Expression SUMMON captures the result.
Statement SUMMON discards the result.
Top-level execution emits explicit successful returns.
ALTAR uses the outcome for HTTP response selection.

An unhandled failure takes precedence over successful
result delivery.

Protected return values are redacted as [REDACTED].

Missing explicit SIGIL references fail instead of
manufacturing an empty return.

SEND BACK retains its standalone explicit SIGIL text
behavior, including leading-zero numeric text.
Phase 7D verifies selected coercion and representation paths.
The established standalone textual return contract remains.

Explicit SIGIL references with following operators
are evaluated as expressions rather than silently
discarding their suffix.


12. Determinism Contract

Equivalent deterministic computations under equivalent
inputs and execution conditions must produce equivalent
results.

External inputs and TIME operations are explicit
dependencies of execution.

CHOIR selects errors deterministically in source order.
Concurrent worker output may appear in different orders.

Comprehensive race freedom, concurrent ownership
isolation, and deterministic external behavior remain
runtime stabilization requirements.

Passing sequential and repeated regression tests does
not establish these broader guarantees.


13. Compatibility and Evolution

This document defines v0.4 operational semantics.

Future versions may:

add constructs,

extend orchestration,

introduce new dialects,

introduce alternative execution engines.


They must not:

reinterpret existing constructs,

weaken determinism,

invalidate existing scrolls.




Final Note

SIC is not designed to be clever.

It is designed to be correct, explicit, and trustworthy.

Execution is ceremony.
State is responsibility.
Failure is acknowledged — not ignored.

14. HANDS Runtime Semantics

HANDS calls are parsed by the runtime expression walker as function-like expression primaries.

Evaluation rules:

arguments are evaluated eagerly from left to right,

arguments are separated by commas,

the call completes before surrounding operators continue,

wrong arity is a runtime error,

results are ordinary expression values.

Text functions return text values: LOWER, UPPER, TRIM.

LENGTH returns an integer character count.

Predicate functions return boolean values: CONTAINS, STARTS_WITH, ENDS_WITH.

HANDS functions are expression-only and do not introduce parser-level statements or collection semantics.

15. MIRRORS Runtime Semantics

The v0.4 MIRRORS runtime stores JSON as canonical compact text in SIGILs.

BIND JSON FROM <expr> AS [SIGIL] name evaluates <expr>, validates it with the runtime JSON parser, compacts it, and assigns the compact text to name.

WRITE JSON <expr> AS TEXT INTO SIGIL name evaluates <expr>, validates and compacts it, and writes the compact text to name.

Invalid JSON produces the stable OMEN name invalid_json.

No JSON object graph is exposed to user code in this phase. Field access, mutation, LIST, COLLECTION, FILE, HTTP client, VM, analyzer, SPLIT, and JOIN semantics are outside this runtime patch.

## 16. R4 Operational Representation

The adopted SIGIL table stores entries containing raw text
or a retained canonical value reference.

Visibility metadata remains in the unified SIGIL table.

Visibility checks inspect marker existence directly rather
than rendering the marker's stored value.

Selected SUMMON and ALTAR child-environment construction
paths discover the eligible visible binding count before
allocating and populating a new SIGIL table.

Complete snapshots and binding restoration preserve
representation and visibility metadata.

CHOIR retains its established snapshot and worker construction
strategy. R4 does not replace the CHOIR inheritance model.

The runtime continues to rely on Go-managed memory reclamation.
No secure physical erasure or independent SIC garbage collector
is established by this implementation.

See [Runtime Architecture](docs/RUNTIME_ARCHITECTURE.md).
