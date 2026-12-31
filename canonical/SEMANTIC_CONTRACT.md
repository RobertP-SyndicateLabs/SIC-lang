# SIC C1-S1 Experimental Semantic Validation

Status: Experimental implementation candidate.
Authority: Checkpoint II, C1-L1 and C1-P1.
Grammar adoption: Pending.

## Responsibility

Check performs lexical recognition, structural recognition
and bounded static semantic validation.

It does not execute a manuscript.

It does not allocate runtime bindings, evaluate expressions,
implement invocation or replace the qualified R4 runtime.

The resulting AST remains mutable and must not be treated
as an immutable execution certificate.

## Undertakings

Exactly one case-sensitive MAIN is required.

MAIN has no parameters or return contract.
MAIN cannot be invoked by another undertaking.

WORK names are unique.
Signatures are collected before body validation.
Forward references and recursive invocation are recognized.

Runtime recursion limits remain an execution responsibility.

## Binding scope

Each WORK has an independent binding scope.
Parameters establish bindings within that scope.

Nested DISCERN and REPEAT passages have child scopes.
Outer bindings are accessible and may be mutated.

New child-scope bindings do not escape the passage.
Shadowing accessible names is rejected.

Independent sibling branches may establish identical names.

These scope rules are experimental C1 choices and require
behavioral reconciliation with existing R4 storage.

## Types

Initial domains are INTEGER, TEXT and BOOLEAN.

Establishment infers the initializer type when no explicit
type is specified.

Explicit initializer types must match.
Mutation preserves the established type.
Implicit mixed-domain coercion is prohibited.

INTEGER arithmetic operators require INTEGER operands.

TEXT plus TEXT is permitted as a candidate concatenation
operation. Mixed TEXT and INTEGER addition is rejected.

Equality and inequality require identical operand types.
Ordered comparisons initially require INTEGER operands.

Logical operations and conditions require BOOLEAN.

Runtime evaluation and representation must be integrated
with existing R4 facilities and separately qualified.

## Integer integrity

INTEGER literals remain textual in the parsed AST.

Static magnitude checks enforce an experimental 65536-bit
absolute-value ceiling, reflecting the R4 numerical limit.

Go math/big is used solely to verify literal magnitude.
It does not implement a replacement execution engine.

Leading zero digits are accepted.

Arithmetic result bounds, division and remainder behavior
and division-by-zero failures remain runtime obligations.

## Invocation

The target WORK must exist.
Argument count must match the declared parameters.
Argument types must match exactly.

Result capture requires a declared return contract.

TO YIELD SIGIL establishes a new binding.
Existing accessible names cannot be capture destinations.

Successful returned values may be discarded when no
capture is requested.

The actual publication, failure and ownership behavior
must be implemented and qualified at runtime.

## Return obligations

BESTOW requires an explicit MUST YIELD contract.
Its expression type must match that contract.

Every successful terminating path must return the
required value.

The validator conservatively rejects possible fallthrough.

An unconditional BESTOW or RAISE OMEN terminates a path.

DISCERN guarantees termination only when it has a final
OTHERWISE and every branch guarantees termination.

REPEAT is conservatively treated as capable of fallthrough,
even when its condition is a literal TRUE.

Invocation is not assumed to terminate its caller.

These rules are intentionally conservative rather than
a complete control-flow or termination analysis.

Explicit empty TEXT remains a legitimate return value.

## Whole-manuscript integrity

All instructions are validated, including those following
unconditional terminators or inside nonexecuted branches.

Short-circuit evaluation does not exempt operands from
static validation.

Actual short-circuit runtime behavior remains pending.

## Resource guards

Semantic expression and passage depth are limited to 256.

The expression guard addresses deeply nested ASTs produced
by long flat operator sequences despite parser recursion
limits.

No comprehensive execution resource ceiling is asserted.

## Diagnostics

C1-S001 Invalid entry point.
C1-S002 Duplicate WORK.
C1-S003 Duplicate binding.
C1-S004 Unbound SIGIL.
C1-S005 Type mismatch.
C1-S006 Unknown WORK.
C1-S007 Invalid invocation arity.
C1-S008 Invalid return.
C1-S009 Missing mandatory return.
C1-S010 Invalid capture.
C1-S011 Semantic resource limit.
C1-S012 Invalid semantic structure.

Lexical and grammatical diagnostics propagate unchanged.

## Integration boundary

Successful static validation is not successful execution.

The execution bridge must preserve canonical meaning,
exact INTEGER behavior, source correspondence, effects
and all applicable R4 guarantees.

Ownership, visibility, authority, coordination and network
semantics remain subsequent integration responsibilities.

No comparative runtime performance qualification,
canonical grammar adoption or broad release is authorized.


## C1-G1 governance extension

This experimental extension supersedes the ordinary
duplicate-binding rule only for explicitly EPHEMERAL
declarations.

Temporary replacement preserves the predecessor's
computational domain.

A temporary declaration requires a direct WORK or
EPHEMERAL lifetime owner. Conditional and iterative
temporary declarations remain deferred.

EPHEMERAL blocks establish child lexical scopes.
Ordinary outer mutations remain observable unless
their target has an active temporary replacement.

Temporary restoration reuses the original R4
ephemeralScope and bindingSnapshot mechanisms.

Both explicit and derived invisibility remain attached
through ordinary mutation. Visibility is independent
of the computational value representation.

Protected explicit arguments retain their classification.
Protected BESTOW results fail closed at the typed
return boundary with C1-R012.

Protected return rejection is provisional pending
authority and protected-transfer design reconciliation.

Expression taint follows evaluated operands.
Short-circuited operands are statically validated
but are not dynamically evaluated.

The __SIC_ identifier namespace is reserved.

C1-S013 identifies invalid temporary lifetime placement.
C1-R011 identifies a missing runtime lifetime owner.
C1-R012 identifies denied protected result delivery.

This is explicit-flow confidentiality, not comprehensive
information-flow security. Branch selection, termination,
timing and other implicit channels remain outside its
guarantees.

No secure memory erasure or encryption is claimed.


## C1-G2 authority and containment extension

SEALED BY establishes a WORK authority requirement.

WITH SEAL supplies an explicit TEXT credential,
either a literal or a SIGIL reference.

MAIN cannot require a seal.

An unnecessary seal supplied to an unsealed WORK
is rejected statically with C1-S014.

A missing or incorrect seal produces sealed_work
through C1-R013 before the protected body executes.

The authority check is the shared R4 sealAuthorizes rule
(A1.3). The supplied seal is held as runtime-owned
invocation authority, never as SIGIL state, so no binding
can fabricate it. Comparison is exact: case-sensitive and
without trimming. Empty credentials never authorize.

Identifiers in the reserved internal namespace are
rejected statically (C1-P001).

Seal credentials are not inherited by nested calls.
No credential value is included in authority diagnostics.

Literal seals are experimental manuscript capabilities,
not a cryptographic authentication or secret-management
system. They are visible to readers of the source.

Invocation authority does not remove INVISIBLE
classification or permit protected BESTOW delivery.

CHAMBER creates an independent snapshot of all
accessible SIGIL state, including visibility markers.

Existing R4 cloneSigils and copySigilEntries preserve
retained representations without textual realization.

Contained SIGIL changes are discarded at exit.
External effects already performed remain observable.

Nested chambers establish independent snapshots.
Explicit EPHEMERAL declarations may use CHAMBER
as their direct lifetime owner.

A successful BESTOW propagates through a CHAMBER
subject to the existing typed-return and confidentiality
obligations.

CLAIM and RELEASE ownership obligations are extended
by the experimental C1-G3 contract below.

CHAMBER is not a process sandbox, transactional
rollback system or cryptographic isolation boundary.

The current ordinary WORK invocation retains its
explicit-parameter C1 scope model. Full reconciliation
with legacy visible-only implicit inheritance remains
an integration responsibility.


## C1-G3 ownership extension

CLAIM CORE and RELEASE CORE operate on named logical
cores within an active CHAMBER.

Identifiers are case-sensitive. CORE names occupy the
ownership namespace, independently of SIGIL names.

Acquisition rejects duplicate active ownership.
Release requires ownership by the nearest CHAMBER.

Ordinary lexical child passages use the nearest
enclosing ownership frame. Nested CHAMBER passages
establish independent ownership frames.

Ordinary WORK invocation does not implicitly inherit
a CHAMBER ownership frame in this bounded extension.

Successful CHAMBER completion requires an empty
ownership frame. This obligation is evaluated before
a BESTOW outcome can propagate to its consumer.

Exceptional completion discards the independent
ownership frame. Existing observable external effects
are not rolled back.

Shared ownership primitives are extracted from the
existing R4 acquisition, release and completion rules.

The legacy execution path retains its original global
frame orchestration. Removal of that dependency remains
a separate runtime consolidation responsibility.

Canonical ownership frames are independent between
separate ExecuteCanonical executions.

No hardware allocation, global exclusive resource
registry or cross-CHAMBER contention mechanism is
established by this extension.

C1-S015: ownership outside a CHAMBER.
C1-R014: missing runtime ownership frame.
C1-R015: duplicate active ownership.
C1-R016: release without active ownership.
C1-R017: outstanding ownership at CHAMBER completion.

Legacy diagnostic wording is preserved.

Race-detector qualification remains outstanding.


## C1-G4 consequence extension

OMEN introduces a protected passage and a named
consequence identity.

FALLS TO RUIN introduces its recovery passage.
CEASE OMEN explicitly concludes the construction.

Both passages are structurally required in C1-G4.

Normal protected completion skips recovery.

A matching explicitly raised OMEN, or matching
sealed_work invocation denial, enters recovery.

Named matching uses the shared R4 identity predicate.

Nonmatching failures retain original diagnostic
identity and source coordinates.

Recovery executes outside the protected catch
boundary. A newly raised consequence may propagate
to an applicable enclosing OMEN.

The protected passage owns a temporary lifetime.
Temporary predecessors and visibility metadata are
restored before recovery begins.

Both passages have independent lexical declaration
scopes. Ordinary mutation of accessible outer
bindings remains observable.

Recovery is not transactional rollback.

Previously exited CHAMBER state and ownership
frames remain discarded. Ownership held by a still
active enclosing CHAMBER remains its responsibility.

Valid BESTOW outcomes propagate normally.
Failed invocations publish no captured result.

Mandatory-return analysis conservatively requires
both passages to terminate before an OMEN block
itself establishes guaranteed termination.

Arithmetic failures, resource failures, ownership
violations, protected return denial, writer errors
and unexpected implementation panics are not
ordinary recoverable named OMENs in this increment.

No persistent legacy OMEN metadata is introduced
into canonical storage.

Legacy IF OMEN IS PRESENT behavior and standalone
FALLS_TO_RUIN remain separate reconciliation duties.

Recovery does not reset execution resource budgets.

This remains a bounded experimental contract.


## Experimental WEAVE coordination extension

WEAVE coordinates one or more ordinary invocations
in manuscript order.

Each direct undertaking uses the existing SUMMON WORK
instruction, including its existing input, authority
and typed result capture clauses.

CEASE WEAVE explicitly concludes coordination.

A successful result capture establishes its binding
in the enclosing lexical scope. The binding becomes
available to later undertakings and remains accessible
after CEASE WEAVE, subject to the enclosing scope.

WEAVE does not introduce an independent lifetime,
containment or ownership frame.

Each summoned WORK retains its ordinary invocation,
authority, confidentiality, lifetime, return and
ownership obligations.

Invocation failure stops subsequent undertakings.

No failed invocation publishes a result binding.
Previously completed bindings and ordinary effects
are not transactionally rolled back by WEAVE.

An enclosing OMEN may handle an eligible consequence.
Its existing scope and lifetime rules remain applicable.

Each undertaking consumes the existing execution
resource budget. WEAVE does not reset that budget.

Successful invocation does not satisfy an enclosing
WORK's own mandatory return obligation.

Empty WEAVE passages and direct non-invocation
instructions are rejected in this bounded increment.

WEAVE capture accessibility remains an experimental
semantic decision pending formal grammar adoption.

CHOIR, concurrent capture publication and legacy
BIND_CHANT reconciliation remain separate duties.

The existing R4 runtime and canonical bridge retain
their current execution paths. No complete runtime
consolidation or grammar adoption is asserted.


## Experimental CHOIR coordination extension

CHOIR coordinates ordinary SUMMON WORK instructions
against an independent initial input state.

Sibling captures are unavailable during computation.
Capture destinations must be unique and previously unbound.

All undertakings complete before collective validation.

Requested captures are published into the enclosing
lexical scope only when every undertaking succeeds.

Ordinary effects are not transactionally rolled back.
Output ordering between undertakings is unspecified.

Failure selection prioritizes unexpected implementation
panics, then computational resource-limit failures,
then other language failures.

Within each category, the first failure in manuscript
order is selected.

Recoverable named consequences cannot conceal a
resource-limit failure from another undertaking.

Existing invocation authority, visibility, lifetime,
containment, ownership, numerical and return obligations
remain applicable.

The initial bounded policy permits 1 through 256 direct
undertakings and at most four workers per outermost
canonical CHOIR group.

Nested CHOIR groups execute serially without constructing
additional worker pools.

Preparation charges the enclosing execution allowance.
Remaining steps are divided deterministically among
undertakings, distributing remainder units in source order.

Actual consumption is charged before outcome propagation.
Unused allowance remains available to the parent.

A task may exhaust its allocated share despite another
task having unused allowance.

Invocation depth is inherited rather than reset.

Writer calls are synchronized within coordinated
execution. Independently initiated executions sharing
an external writer remain the caller's responsibility.

R4 and canonical CHOIR share indexed worker orchestration.
Historical R4 modifiers, worker-count configuration and
BIND_CHANT remain supported by the compatibility path.

Canonical CHOIR introduces no default seal inheritance
or broad invisible environment inheritance.

These are bounded experimental policies, not adopted
language-wide requirements.

Compatible-host race qualification and complete runtime
consolidation remain outstanding.

### Candidate bounded observation renewal

The contextual invocation clause `RENEWING OBSERVATIONS` is admitted by
CHECK only under the explicit bounded renewal preview profile documented
in [RENEWAL_PREVIEW.md](../docs/RENEWAL_PREVIEW.md). Ordinary execution
must refuse such a manuscript before effects; existing observation
semantics and the default execution route are unchanged. Retired-name
checking is a profile obligation, not general scope mutation semantics.
