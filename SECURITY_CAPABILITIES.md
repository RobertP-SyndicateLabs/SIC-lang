# SIC 1.0 — Security & Capability Model

SIC treats state and authority as explicit, inspectable constructs.
A SIC program should make it *obvious* what information is available, where it flows, and what boundaries exist.

This document defines the confidentiality contract of
Sacred Index Code (SIC), its current enforcement boundaries,
and its planned capability primitives.

The runtime remains under stabilization.
Security requirements must not be interpreted as claims
of complete capability enforcement or formal verification.


## Core Principles

1. **Explicit State**
   - All runtime state is carried through SIGILs.
   - No hidden ambient globals (beyond intentional runtime internals).

2. **Deterministic Boundaries**
   - Crossing a boundary (SUMMON, CHOIR task, ALTAR request) must define what is inherited.

3. **Fail Closed**
   - Missing/forbidden access should not degrade silently.
   - Preferred: structured OMEN paths instead of implicit fallbacks.

4. **Non-Exfiltration Defaults**
   - Sensitive values should not leak through output, logs, returns, or HTTP responses unless explicitly allowed.


## SIGIL Classification

SIC recognizes multiple “classes” of sigils:

### Visible SIGIL (default)
- Normal state, inherited by default into child execution environments (unless restricted).

### INVISIBLE SIGIL

INVISIBLE is a confidentiality classification.

- User-declared INVISIBLE bindings may participate in
  protected computation within an environment possessing them.
- INVISIBLE bindings are excluded from default inheritance.
- Explicit SUMMON arguments retain their invisibility.
- Explicit information flow through assignments, expressions,
  and transformations must preserve confidentiality.
- Ordinary output and return expressions derived from
  INVISIBLE values must be redacted or rejected.

Confidentiality classification is not itself an access
authorization mechanism.

Runtime-reserved metadata requires separate access rules.


### EPHEMERAL SIGIL
- A sigil whose temporary binding is **cleaned up when its
  owning lifetime exits**, including normal, error, and OMEN paths.
- Cleanup removes newly created bindings or restores shadowed
  predecessor bindings and their original visibility metadata.
- WORK, explicit EPHEMERAL blocks, and protected OMEN bodies
  establish independent lifetimes. OMEN recovery inherits
  its immediately enclosing lifetime owner.
- Used for secrets, temporary tokens, transient request data,
  and short-lived control state.
- Binding cleanup is logical state restoration, not a guarantee
  of secure physical memory erasure.

### INVISIBLE + EPHEMERAL

Combines confidentiality classification with scoped
lifetime ownership.

- Excluded from default child inheritance.
- Protected during ordinary computation and output.
- Temporary binding cleaned up when its owner exits.
- Shadowed predecessor bindings and metadata restored.

Explicit protected argument transfer remains possible
under the current invocation mechanism.

These properties do not establish physical memory erasure,
complete non-exfiltration, or protection against every
implicit information-flow channel.


## Inheritance & Boundary Rules

### WORK execution (same environment)
- A WORK executes against a sigil table.
- EPHEMERAL bindings owned by the WORK are cleaned up on exit.
- Nested lifetime owners clean up their own bindings.
- Completed ordinary mutations are not rolled back by OMEN recovery.

### SUMMON boundary

SUMMON creates an isolated child SIGIL environment.

Default inheritance:

- Visible bindings are cloned into the child.
- INVISIBLE bindings are excluded.
- Visibility bookkeeping is not ordinary inherited state.

Explicit argument transfer:

- An explicitly passed INVISIBLE argument retains its
  confidentiality classification in the receiving parameter.
- The current mechanism does not require a seal solely
  because the argument is INVISIBLE.
- This behavior is provisional pending stronger capability
  authorization.

Return transfer:

- Protected return expressions are redacted before delivery.
- The caller receives the replacement text, not the raw
  protected result.
- Ordinary child SIGIL mutations remain isolated.
- Unhandled failures propagate to the caller.

Complete runtime metadata isolation remains a security
requirement rather than an established guarantee.

Future capability-authorized protected-value transfer
must preserve confidentiality and require explicit authority.


### CHOIR boundary

CHOIR runs multiple SUMMON statements concurrently.

Default behavior:

- Each task executes in an isolated child SIGIL environment.
- Ordinary visible state is inherited through snapshots.
- Default inheritance excludes INVISIBLE bindings.
- Explicit protected arguments retain their classification.
- Successful statement SUMMON results are discarded.

Nondefault INVISIBLE inheritance and sealed orchestration
require separate capability verification.

Concurrent runtime internals and ownership isolation
remain subject to race-freedom verification.


### SEALED WORK invocation authority (A1.3)

Computational data must not independently confer
invocation authority.

- Seal authority is runtime-owned. It is presented at a
  single invocation boundary and is never stored in,
  read from, or inherited through SIGIL storage.
- A SIGIL may hold a credential value. It confers authority
  only when a SUMMON explicitly presents it
  (`SUMMON WORK X SEAL key.`).
- Bindings named like former internal entries
  (`__SIC_SEAL__<WORK>`, `__SIC_CHOIR_DEFAULT_SEAL`) are
  ordinary data and confer nothing.
- A CHOIR default SEAL is explicitly delegated to that
  CHOIR's own SUMMON statements only. An explicit SEAL on a
  SUMMON takes precedence. Delegation does not reach nested
  invocations.
- Authority does not persist after an invocation and is not
  inherited by WORKs the authorized WORK summons.
- Invocation paths that present no credential, including
  ALTAR routes mapped to a SEALED WORK, are always rejected
  with the `sealed_work` OMEN.

Scope: SEALED establishes explicit invocation authority and
authority integrity. It does not establish credential
confidentiality: a seal written as a literal in readable
source is known to anyone who can read that source. It is
not cryptographic authentication.

Intentional semantic change: previously, a SEALED WORK
mapped to an ALTAR route could execute if the parent
environment contained a matching internal seal binding.
Such routes now always fail closed.


### WEAVE
WEAVE is sequential orchestration; it still uses SUMMON semantics per summon statement.


## Output & Exfiltration Rules

Relevant information-disclosure channels include:

- SAY output.
- SCRIBE output.
- LOG output.
- Standalone FALLS_TO_RUIN expression output.
- SEND BACK and THUS WE ANSWER return values.
- SUMMON result transfer.
- ALTAR mapped WORK response expressions.
- ALTAR inline SEND BACK response expressions.
- ALTAR response overrides, headers, status, and content type.
- Diagnostics, logging, and tracing.

### Redaction Policy

Ordinary output and return expressions derived from
INVISIBLE values must not reveal their raw protected value.

The current replacement text is:

`[REDACTED]`

Redaction applies to the complete tainted expression,
not merely the original protected substring.

Protected WORK returns are redacted before transfer
to the caller.

There is no implicit declassification authority.

Potential future configurable policies include rejection
or replacement with an empty value.

These policies are not currently configurable.

### Enforcement Scope

Phase 7C verifies ordinary return-expression confidentiality
across WORK, SUMMON, orchestration, and ALTAR boundaries.

Phase 7D extends explicit-flow confidentiality verification
to SCRIBE, LOG and standalone FALLS_TO_RUIN output, and
addresses selected ARCWORK and representation-transfer paths.

R4 preserves the established visibility classification model
while optimizing marker lookup and visible snapshot construction.

These changes do not constitute a new capability authorization
system or a comprehensive information-flow security proof.

This does not establish comprehensive information-flow
security.

Implicit flows through branching, timing, diagnostics,
runtime metadata, and privileged response controls
require additional verification and enforcement.


## ALTAR Boundary Model

ALTAR creates a long-lived HTTP boundary that invokes WORK handlers.

### Request injection

ALTAR injects request-specific INVISIBLE bindings,
including:

- REQUEST_METHOD
- REQUEST_PATH
- REQUEST_QUERY
- Q_* query parameter bindings
- REQUEST_BODY

These bindings belong to the request environment.
Request data is untrusted input.

Request values may participate in protected computation.

Mapped WORK returns and inline SEND BACK expressions
derived from request bindings are redacted.

Request-local state isolation does not establish
comprehensive concurrent request isolation or physical
memory erasure.

### ALTAR registration authority

ALTAR sealing controls route-registration modifications.
A matching SEAL is required to modify an already sealed ALTAR.
This mechanism does not authenticate HTTP clients or authorize
individual HTTP requests.

Registration is incremental rather than transactional.
A declaration failure may leave previously registered routes
in place, including routes registered earlier in that declaration.
Listener activation and complete declaration validation
are not atomic.

These limitations remain subject to runtime and capability
stabilization.

### Response control

The current runtime recognizes response controls including:

- RESPONSE_BODY
- RESPONSE_STATUS
- RESPONSE_CONTENT_TYPE
- RESPONSE_HEADER_* bindings

A present RESPONSE_BODY override takes precedence over
the ordinary computed response, including an explicitly
empty override.

Required lifetime cleanup and ownership validation
precede successful response selection.

Unhandled execution failures reject the successful
return and its response controls.

### Authorization Boundary

Response controls are distinct from ordinary return
expressions.

The current runtime reads these controls through internal
lookup mechanisms.

Complete authorization and provenance enforcement for
these controls is not established.

Naming a SIGIL RESPONSE_BODY or another response-control
identifier must not constitute declassification authority
in the intended capability model.

Raw response overrides and derived headers, status,
and content type require further security enforcement.

These limitations are explicit Phase 7E work items.


## Planned Capability Primitives

### INVISIBLE Blocks
A block-level construct to mark all sigils created inside as invisible by default.

Example:
```sic
INVISIBLE:
    LET SIGIL SECRET BE "doom".
ENDINVISIBLE.
```

This example describes a planned construct.
It is not currently implemented or verified.

Future syntax remains subject to canonical language
vocabulary and structural-delimiter specification.

## Representation and Memory Boundaries

Retained canonical values must preserve the confidentiality
classification associated with their SIGIL bindings.

Visibility lookup does not require rendering the marker value.

Environment construction excludes invisible bindings and
reserved visibility markers where the default visible-only
inheritance rule applies.

Logical cleanup and bounded retained-heap observations
must not be interpreted as secure memory erasure.

Complete diagnostic containment, implicit-flow protection,
response-control authorization and concurrent isolation
remain separate security objectives.
