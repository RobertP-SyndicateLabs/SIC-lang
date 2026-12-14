# H.5a.2 - transfer and publication call-site inventory

Source baseline 41ca9d0d8db01398f269ad82b95dd1f75777e157. This extends H57, without changing execution.

## Historical paths (runtime.go)

- execInvisibleSigil / execLet / execEphemeralSigil:
  evalAssignmentInitializer -> qualifyResponseAssignment ->
  assignSigilRepresentation -> storeSigilBinding. EPHEMERAL captures
  predecessor before replacement. Direct SUMMON initializer retains
  the already-admitted return, while general expressions realize text.
- BIND/WRITE JSON and ARCWORK RAISE/LOWER:
  publishComputedMutation checks lifetime before common storage.
  WRITE additionally qualifies response assignment; BIND and arithmetic
  do not grant response eligibility.
- SEND BACK direct SIGIL uses captureSigilBinding and
  retainedExecutionReturn. Compound SEND BACK and textual returns use
  historicalTextReturn. Redacted output is not transferable secret data.
- SUMMON captures explicit argument and marker together, starts with
  visible snapshot, binds parameter with response eligibility cleared,
  and presents seal separately. Default CHOIR snapshots visible state;
  explicit inheritance can include markers. Delegated CHOIR seal belongs
  only to top-level calls. Historical CHOIR does not publish worker
  storage back into its caller; BIND_CHANT runs after successful join.
- Request injection stores bounded protected raw request values.
  Inherited response controls are removed from request snapshots.

## Canonical paths

- Establishment and mutation publish typed payload plus protection;
  reference reads use coherent binding capture. Arguments currently
  carry expressionOutcome; selected context transfers entry and marker;
  broad context excludes protected dependencies and clears eligibility.
- BESTOW rejects protected values and returns typedExecutionReturn.
  Invocation capture establishes a new typed binding from typedValue.
  CHOIR captures follow collective completion and validation.
  CHAMBER validates ownership before return; lifetime blocks restore
  predecessors even on abort. WEAVE adds no ownership or storage scope.
- Protected-effect planner captures exact predecessor snapshots and
  promotes destination union before selecting the branch. Any new
  metadata carrier must remain compatible with snapshot comparison,
  coherent publication and restoration.
- ALTAR activation freezes visible registration state; request handler
  creates independent storage, excludes response controls, and receives
  observation authorization but not registration-time scope.
  ANSWER evaluates in that environment and rejects tainted output.
  Routed WORK uses isolated invocation. Both yield plain TEXT at the
  route adapter; freshness check currently consults request scope.
- deliverGovernedAltarResponse prepares all response controls, checks
  lifetime, then commits; transport errors do not trigger a second
  response. The prepared response carries no observation metadata.

## Concrete H.5e investigation targets

An observation-derived visible value can be retained in a registration
snapshot. The source path copies the payload but not its acquisition
interval; the new request scope has no attempted measurement until
OBSERVE executes. Therefore request-scope freshness alone cannot prove
freshness of inherited registration data. This is a source-derived
candidate defect, not an executed reproduction. Test deterministically
with a controlled clock before changing publication semantics.
Also test expiry during response preparation and distinguish freshness
of actual derived data from unrelated scope-wide acquisition.

## Response authority caution

Historical INVISIBLE response controls may be explicitly qualified from
public initializers. Their invisibility is not identical to protected
data dependency. qualifyResponseAssignment currently takes a boolean
from the caller; WRITE additionally considers destination invisibility.
Do not replace this policy with a blanket marker-based prohibition.
Inventory each qualification rule and test intentional public control,
tainted initializer, replacement, inherited control, parameter transfer
and restoration independently.

## H.5b entry contract

Introduce a small comparable associated metadata carrier first, using
the existing expression outcome as its migration boundary. Keep
sicValue identity unchanged and keep current storage marker policy as
the authority until a coordinated H.5c migration. No dual source of
truth for protection. Distinguish data dependency from binding
visibility, redacted return disposition and response qualification.
Use conservative combination; no implicit declassification. Do not
introduce observation authority into metadata. Freshness metadata
must identify acquisition obligations rather than grant acquisition.
Avoid unbounded provenance histories; define a bounded conservative
representation and test combinations before integration.

H.5a core inventory and named high-risk paths are now mapped. A
mechanical repository-wide caller audit remains a migration requirement
for each changed interface; this record is not an exhaustive proof.
No new grammar, runtime behavior or tests in this checkpoint.
