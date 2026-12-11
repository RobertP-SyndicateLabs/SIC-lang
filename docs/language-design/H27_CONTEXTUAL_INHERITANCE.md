# H.2.7 - Governed Contextual Inheritance

Status: Creator-agreed vocabulary direction; proposed semantic
contract for qualification. No production grammar adoption.

Foundation: a594e7c3a7d285afc38f5cbb33a3175926f33e8f
H.2.6 native qualification evidence:
SIC-H26-QUALIFICATION.SXhRIZ.txt
SHA256: 24af248554ce5981a36867b01a86fbaa46ebf2d213214f893c7cfb3c4d11ceb6

## Vocabulary decision

DRAWING UPON is the Creator-agreed linguistic direction for
deliberately accessible computational context. It is distinct
from WITH (explicit parameters), SEAL (invocation authority),
MUST YIELD (result obligation), and TO YIELD (result capture).

The Creator agreed to the vocabulary on 2026-12-11. The detailed
grammar and semantics below are proposed, not independently ratified.

## Architectural objective

Converge historical and canonical execution into one authoritative
computational architecture. Preserve qualified historical capabilities
through explicit compatibility reconciliation. Do not retire historical
execution wholesale or silently alter accepted manuscripts.

## Proposed selective context contract

    WORK AssessCapacity
        WITH SIGIL demand AS INTEGER
        DRAWING UPON SIGIL capacity AS INTEGER
        MUST YIELD INTEGER:

        BESTOW capacity - demand

    CEASE WORK.

    SUMMON WORK AssessCapacity
        WITH SIGIL demand
        DRAWING UPON SIGIL capacity
        TO YIELD SIGIL reserve

1. A WORK declares its named typed contextual dependencies independently
   of its positional parameters.
2. An invocation explicitly supplies the matching contextual names.
   Initial selective context uses exact name matching without aliases.
3. The validator rejects absent, duplicate, undeclared, unavailable in
   lexical scope, or incompatible typed dependencies. Parameter and
   context names cannot collide.
4. WORK begins with an independent lexical root. No undeclared caller
   context enters the initial selective context environment.
5. Context is a snapshot of immutable computational representations,
   not a live reference to mutable caller bindings.
6. The initial proposed context bindings are locally read-only. Their
   mutation, temporary replacement, and shadowing require explicit
   treatment by the validator and runtime, including nested passages.
   This rule is not a change to existing historical snapshot semantics.
7. Existing visible/invisible protection survives transfer. Explicit
   selection of a protected binding cannot declassify it. Existing
   canonical taint and publication obligations continue to apply.
8. Context does not convey execution authority, ownership, response
   eligibility, or a caller lifetime ledger.
9. Authority admission precedes context realization. Missing or invalid
   dependencies must prevent callee effects. Diagnostic precedence,
   evaluation order and resource accounting must be specified and tested.
10. Context snapshots require coherent representation/protection capture.
    Preserve retained immutable identity without rendering or reparsing.
11. Context does not silently propagate through nested WORK invocations.
    Any further transfer requires the corresponding declared contract.
12. Ordinary invocations without contextual clauses preserve their current
    canonical semantics. Historical invocations retain their existing
    behavior pending explicit reconciliation.

## Broad inheritance capability

DRAWING UPON VISIBLE SIGILS is a vocabulary candidate for deliberately
requested broad visible-context inheritance. Its complete semantics
remain unresolved: declaration and validation, binding collisions,
local mutation, forwarding, reserved metadata, and external response
eligibility. It is not part of the first selective-context increment.

Historical visible-context snapshots remain a compatibility obligation.
Do not treat the existing general storage snapshot operation as a
complete governed invocation snapshot without inspecting metadata
and response-eligibility behavior.

## Integration boundaries

Canonical AST and grammar: distinguish parameters from named context
dependencies and invocation context selection.

Static validation: validate declaration uniqueness, matching names and
types, accessible caller bindings, mutation restrictions, and entry
point restrictions. Routed WORK, CHOIR and WEAVE require explicit
context-handling contracts; unsupported combinations must fail closed.

Runtime: use existing governed binding/storage mechanisms, independent
scope, lifetime enforcement and authority admission. Do not create a
third executor or an independent storage model.

Compatibility: preserve historical behavior and all established
diagnostic and protection obligations. No automatic fallback.

## Qualification gates

- Lexical phrase recognition, continuation and complete token consumption.
- Declaration and invocation parsing, formatter round trip.
- Missing, extra, duplicate and incompatible context rejection.
- Parameter/context collision and undeclared dependency rejection.
- Protected context propagation and publication refusal.
- No implicit caller mutation, authority, ownership or response eligibility.
- Nested invocation isolation, lifetime restoration and coordination.
- MAIN and routed WORK admission boundaries.
- Exact raw/typed representation and expanded INTEGER fidelity.
- Complete existing regression and static analysis.
- Comparative cost proportional to selected context rather than an
  unnecessary full caller snapshot, measured before claims of improvement.
- Explicit Creator adoption of semantic and grammatical contract.

No production source or authoritative grammar is changed by this record.
