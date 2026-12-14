# H.5a metadata inventory - source checkpoint

Inspected baseline: 24bc5f660311c34362fafc0eaf18802a75ecaf51.
Qualified production foundation: 8fa07283014a1e5558ce8ffa52c5955f66a2b7d1.
This inventory records source-derived behavior, not new test evidence.

## Carriers and authority

| Carrier | Current responsibility | Migration obligation |
| --- | --- | --- |
| sicValue (value.go) | Immutable domain/payload identity | Keep identity and rendering independent of metadata |
| expressionOutcome (canonical_bridge.go) | Typed value and explicit-flow taint | Extend associated metadata without changing value equality |
| exprValue (runtime.go) | Historical scalar and taint | Preserve adapter coercion and explicit-flow rules |
| sigilEntry (storage.go) | Raw or retained typed payload; response eligibility | Separate associated value facts from destination authority |
| INVISIBLE marker (storage.go/runtime.go) | Presence-based binding protection | Preserve sticky protection and exact predecessor restoration |
| bindingSnapshot (runtime.go) | Entry/marker plus independent existence | Preserve coherent capture and absence versus empty |
| canonicalFrame | Lexical parent, contextual read-only set, CORE ownership, active OMEN, temporary ledger | Do not attach lexical or ownership authority to payload |
| executionOutcome (runtime.go) | Returned flag, raw/retained/inline result, redacted disposition | Preserve explicit return versus completion and historical redaction |
| bindingLifetime / executionLifetime | Restoration ownership / cancellation | Keep independent |
| invocationAuthority (runtime.go) | Explicit presented seal per call | Never inherit through value or storage copying |
| observationScope / canonicalObservation | Host authorization, group outcomes, acquisition interval, provenance | Associate observation obligations with actual derivation; never transfer provider authority |

## Producers and consumers

Canonical literals produce typed values; reference evaluation captures
the nearest binding and ORs its protection into the expression outcome.
ObservationExpression obtains a typed value from the authorized scope
without carrying its provenance in sicValue. Historical exprValue
combines operand taint. Canonical protected dependency inspection
precedes consequential evaluation; payload inspection is not admission.

publishCanonicalBinding and publishComputedMutation ultimately use
storeSigilBinding. A false protect argument retains an existing marker,
not a declassification request. Storage invalidates visible generations
under its existing synchronization contract. Preserve both properties.

bindInvocationParameter clears responseEligible and transfers protection
explicitly. Selected context captures nearest typed binding and records
read-only status in the callee. Broad context admits declared visible
dependencies; a nearer protected binding blocks acquisition. TO ALTER
does not confer caller ownership. CHAMBER/CHOIR materialize independent
environments; their snapshot policy differs from visible-only snapshots.

Canonical BESTOW rejects tainted results (C1-R012); historical returns
may publish redacted text with a separate redacted disposition. A literal
matching the redaction string is not a protected return. Do not unify
these by silently transferring a protected payload or granting authority.
executeOwnedWork restores predecessor bindings before outcome delivery
or failure propagation. CHOIR captures follow collective success;
external effects are not transactional.

SAY/SCRIBE redact before rendering protected payloads. Response
eligibility is destination-specific, not a transferable value attribute.
validateAltarResponseControls rejects unqualified controls and ambiguous
normalized header identities. Historical marker and eligibility policies
must remain jointly enforced during migration.

Observation acquisition uses a shared scope lock and dependency bitset.
The first measured acquisition starts the scope freshness interval;
source/provenance queries need not acquire measurement groups.
Publication checks scope freshness at selected effect boundaries.
Independent requests receive authorization but not MAIN's scope.
Retained values do not currently carry observation derivation metadata.
This is a source-confirmed architectural gap; exact failure paths and
compatibility policy require deterministic H.5e fixtures.

## Migration sequence and acceptance

H.5b starts with associated protection representation and conservative
combination; retain marker adapters until all readers/writers are mapped.
No parallel storage engine. No new manuscript vocabulary.
H.5c reconciles storage, snapshot, eligibility and binding policy.
H.5d traces return, capture, context, restoration and route boundaries.
H.5e adds deterministic freshness/provenance tests with a controlled
clock before modifying acquisition or publication policy.
H.5f addresses value-dependent resource consequences through admission
or proved safe operation; abstract step equality is not physical timing
equivalence. H.5g qualifies all integrated changes.

This inventory is a first source-grounded checkpoint, not a completed
exhaustive call-site audit. Remaining H.5a work: enumerate historical
storage call sites, canonical route delivery, all return/capture adapters,
and observation publication/transfer boundaries before changing carriers.
