# Semantic Contract

Status: Preliminary design; existing R4 semantics remain
the behavioral reference until changes are qualified.

## Semantic domains

Values, identity, mutation, scope, lifetime, visibility,
authority, invocation, concurrency, failure, effects,
determinism.

A SIGIL is conceptually a named computational binding.
Its type, value, visibility, lifetime and mutation properties
are distinct from its physical representation.

## Sixteen semantic laws

M01 Meaning: every valid construct has defined semantics.
M02 Fidelity: transformations preserve observable behavior.
M03 Precision: operations respect their computational domains.
M04 Identity: binding resolution is unambiguous.
M05 Mutation: state changes follow defined operations.
M06 Scope: accessibility follows specified boundaries.
M07 Lifetime: existence and restoration are defined.
M08 Visibility: observation follows specified restrictions.
M09 Authority: restricted operations require authorization.
M10 Invocation: parameter and result transfer are predictable.
M11 Coordination: concurrent interaction follows defined rules.
M12 Failure: exceptional circumstances propagate predictably.
M13 Effects: observable effects cannot be silently discarded.
M14 Integrity: static invalidity prevents execution.
M15 Portability: conforming targets preserve specified semantics.
M16 Economy: implementation freedom remains within fidelity.

## Candidate semantic refinements

LET establishes a new binding.
SET mutates an existing binding.
Accidental same-scope redeclaration should be rejected.
Undeclared mutation should not silently create bindings.

These proposals require compatibility analysis.

## Existing architectural considerations

R4 retains raw and canonical value representations.
Exact integer representation is adaptive.
CHAMBER uses snapshot-based containment.
EPHEMERAL includes binding capture and restoration.
SUMMON and ALTAR employ visible snapshot mechanisms.
CHOIR includes worker isolation and coordination.

These descriptions do not replace the production source
or established semantic documentation.

## Governed execution

INVISIBLE: specified visibility boundaries.
SEALED: specified authorization boundaries.
EPHEMERAL: specified binding lifetime.
ENTANGLE: defined binding relationships.

Visibility is not comprehensive information-flow security.
Lifetime termination does not guarantee secure memory erasure.
Authority does not imply immutability or determinism.

Alternative visibility propagation policies remain unresolved:
independent classification, automatic propagation,
explicit transfer authorization.

## Invocation and effects

Resolve parameter identity, domains, results and effects.
Distinguish pure computations from effectful undertakings.
Optimization must preserve observable failures as well as
output, mutation, logging and network effects.

## Concurrency

Specify isolation, mutation, scheduling, completion,
result ordering, failure, authority and resource bounds.

Source-ordered result coordination is a candidate.
It does not guarantee deterministic external effects.

## Failure

Lexical, grammatical and static semantic invalidity should
prevent canonical execution.

Runtime computation, authority, environment and explicit
OMEN failures require defined handling.

Exception handling is not transactional rollback.

## Portability

Specify allowed environmental nondeterminism.
Do not require identical timing or memory layouts.
Preserve specified observable meaning across supported targets.
