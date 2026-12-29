# Semantic integrity design checkpoint: CONF.1 / FRESH.1

Disposition: **design qualified as bounded research only**. Independently gated:
neither design authorizes the other. No production patch, semantic change,
automatic refresh, Runic admission, or default-path change. No external model
calls. Main 4d7748b59a3b36973155a69b9e769979c104ae1c; exact tree
081c3091acdfac0df599c51605bf41e133902e7b; Go 1.26.4 Linux AMD64.

## Source reconciliation

Maintained H30_INFORMATION_GOVERNANCE H.3.3c.4 already specifies full-domain
bounds and preserves ordinary arithmetic pending a sound consequence contract.
H57/H59 explicitly leave ordinary protected size-dependent resource
consequences open. H.5f is only a restriction of observation-dependent atoms
in fixed-cost proof. No complete H.5f-D1/D2 implementation was found in the
pinned public research head's filename inventory; no claim of superseding
private design work. The existing proof is in canonical_expression_bounds.go
and canonical_protected_effects.go; ordinary consequence admission in
canonical_consequence_admission.go covers protected denominators, fractions,
JSON, extraction and short circuit shapes but not all resource ceilings.
The existing proof is a useful reference, not an independent proof checker.

OBSERVATION_MIGRATION.md explicitly preserves historical publication authority.
observation_generation.go and observation_generation_acquisition.go implement
test-only internal generation transitions; the only non-test generationValueFor
occurrence is its definition. observation_scope.go retains a single accepted
acquisition in the ordinary route, with production maximum age five seconds.
observation_publication.go preserves historical scope validation and comparison;
observation_publication_comparison.go retains historical rejection precedence.
Observation identity, active control, resource continuation, historical
publication summary and authority are distinct.

## CONF.1: strict protected computational resource admission

Threat/observer boundary: compare two executions with identical checked
manuscript, public state, declared domain and metadata types/protection markers,
scope, logical budget, and deterministic external/cancellation schedule; vary
only valid protected payloads. Compare exact public output, effect order,
success/refusal classification, diagnostic code/span/cause as visible under
the applicable adapter, logical completed charges, and allowed public state.
Protected internal return values may differ; authorized release is outside this
initial profile. Physical time, allocation, CPU/cache, scheduling, OS resource
failure, process termination and host environment are NOT shown equivalent.
Operational resource allocation still needs independent limits and side-channel
research; no security guarantee for arbitrary deployed processes.

### Reproduced baseline

The isolated witness calls the maintained evaluator with the same expression
shape and protected binding metadata, different synthetic valid values within
domain. INTEGER domain magnitude ceiling 65,536 bits; TEXT maximum 4 MiB.
Three pairs (INTEGER addition, multiplication, TEXT concatenation) have ordinary
success on the low variant and C1-R001 on the boundary variant, each at three
completed logical steps. All six admission-proof observations uniformly refuse.
Literal nonzero remainder pair gives success on both, taint preserved, proof
accepts both. Therefore matching charges and payload redaction do not imply
matching refusal behavior. These are direct internal canonical evaluator tests,
not independent process-level confidentiality evidence, and do not claim
a plaintext leak or a host crash. No secret payload is logged.

The current proof can be safe yet incomplete: full domain plus 1 may overflow;
full domain divided by a public literal 2 is total; multiplying by literal 1
can conservatively refuse because bit-length sum overestimates. Text + empty
is total at the full byte ceiling; concatenation with a nonempty literal
cannot be universally admitted. Signed quotient truncation has no two's
complement trap because exact magnitude semantics apply; protected divisors
remain refused even if a current value happens to be nonzero. Structured data,
fractions, dynamic calls, loops, context/protected observations and arbitrary
side effects are deliberately not new admissions.

### Proposed next gate (D1, design; implement proof-only before enforcement)

Operate only on a complete canonical CHECK result privately owned by the
executor; do not trust externally supplied AST annotations or proof objects.
Admission proof must use stable typed binding identities, declared public
domains, immutable source literals, public policy configuration and source
spans only. Never inspect protected magnitude, length, sign, zero-ness,
underlying representation, validity, value equality or protected derived
bounds. Public literals are checked by exact parsing before proof, with
maximum source/AST/depth/record/literal limits. Unknown operator or domain,
ambiguous alias, unproved destination, observation-bearing value, mutation
that invalidates binding assumptions, or unbound descriptor => refuse uniformly.
For initial gate allow only pure INTEGER expression trees (ordinary typed
references, checked literals, negation/add/sub/mul, public literal nonzero
divide/rem); leave TEXT, fractions and structured data closed until separate
domain proof. Bound arithmetic is independent of actual values:
bitlength add/sub <= max(L,R)+1 except zero-bound operand, multiplication
<= L+R unless zero-bound operand; quotient magnitude <= numerator, remainder
<= min(numerator,divisor) bit lengths. Negation preserves magnitude. Checked
bound arithmetic itself must not wrap. Unknown proof rejects, not retries
with payload inspection. Admit more shapes only after independent proof
qualification (e.g. exact interval, not payload-derived range).

Trusted producer creates typed ordered proof records with source identity,
binding namespace/lexical identity, domain type, operation, literal IDs,
span/poll/charge sequence, premise identities and conservative bounds.
Independent consuming checker recomputes every premise and result using
separate traversal of actual source/checked AST; validates exact canonical
source fidelity, complete record consumption, bounds, no skipped nodes,
terminating traversal and binding-generation identity. It verifies mathematical
totality before touching payloads and rejects mismatched/stale/forged certificates.
A proof does NOT authorize an effect or supersede canonical admission,
historical confidentiality, exact arithmetic ceiling, cancellation or
resource accounting. Model Python enumeration uses reduced 4-bit domain
and literal operand; 4,805 input combinations, 1,953 admitted, 2,852 uniform
conservative refusals. This is independent finite checking of the mathematical
bound rules, not machine proof for the real domain/checker or noninterference.

D2 (not authorized here): opt-in strict execution profile, with admission
before first payload-dependent evaluation including any possible prior partial
effect. Preflight the whole initially supported pure operation, not merely
the final output. Revalidate owned storage/authority and lifetime at consumption;
if preflight cannot isolate unknown work, refuse the entire strict request.
Ordinary source/legacy behavior must remain compatible. Preserve current
canonical logical charges on admitted route, fixed public accounting of any
new preflight cost only under separately approved rule; do not silently omit
costs or overwrite ordinary diagnostic identity. Host cancellation precedence
unchanged. Same deterministic checkpoints for admitted equivalent pairs;
secret-dependent physical elapsed time remains unqualified. No automatic
fallback into a less strict profile. Proposed new strict refusal classification
requires diagnostic contract review; do not repurpose an existing code silently.

### Falsifiable CONF.1 qualification matrix

- Same AST, all signed small/wide/extreme INTEGER pairs; exact positive/negative
  endpoints, 0/1/-1, 63/64-bit transitions, literal divisors ±1/±2, zero,
  intermediate overflow despite final in-range result; complete independent
  arithmetic oracle. Compare all approved observations, not just status.
- Every static supported/unsupported shape at low/high payload; public
  capability flags fixed; uniform refusal before payload access, no output,
  allocation from secret payload, mutation or precondition bypass.
- Check bounds on intermediate nodes, reject unproved zero divisor and
  forged bound, truncated/duplicated/swapped record, stale source/binding
  identity, changed type, shadowing, observation association, stale plan,
  altered diagnostic span and malformed source. Independent checker detects
  each mutation; reject proof if checker is not sensitive.
- Complete budget/cancellation prefix observations including co-occurring
  events, owner/frame cleanup, capture and refused side effects. Test
  actual synchronized cancellation ordering and race; physical-time
  noninterference remains separate. Strict gate initially rejects calls.
- Existing ordinary and legacy source/API/CLI compatibility regressions,
  independent Linux and physical Fold reproduction; source diagnostic map,
  exact checked tree, rollback rehearsal, separate explicit Creator approval.

## FRESH.1: certified explicit continuation and observation generation

Threat/boundary: a stale observed value or stale decision influences a
publication after a replacement; a fresh value is not sufficient if its
existence, choice, destination, order, or continuation depends on an old
measurement. Authority may be lost during rotation; retained value metadata,
aliases, captures, OMEN failures, CHOIR workers, external response and
persistent effects cannot be silently reset. No automatic refresh and no
wall-clock retry authority. Reacquisition changes only current generation,
NOT historical observation metadata, provenance or rights.

### Reproduced maintained path

Existing natural-expiry fixture uses actual monotonic wall time and simulated
provider with one-second test authority; normal scope acquisition refuses
memory/thermal re-observation after expiry, original acquisition unchanged,
one provider read, scope freshness rejects. Actual candidate replacement
fixture obtains old then new generation via internal candidate path; old
retained value stale, new value fresh, two provider reads. Historical-only
rejection still blocks publication of fresh result after old computation;
after a fallible old-dependent arithmetic operation, conservative resource
continuation rejects even an otherwise independent literal. Only separate
executor consuming fresh value alone passes. Neither witness is a production
activation or proof that arbitrary continuation is safe. Existing tests also
verify concurrent replacement, immutable original expiry, persistent failures,
host cancellation and overflow. No test uses actual system secrets.

### Proposed first boundary (design only)

Initially separate execution/request boundaries are the safe mechanism:
finish or fail the old computational scope without renewing its values; a new
explicit authorized request uses a new independently checked executor and
scope, no implicit import of prior values/policy, no silent retry of failed
provider. For a within-workflow continuation, require a separately approved
explicit epoch/cut contract; vocabulary and grammar are intentionally not
proposed here. Host authentication of source/checkpoint and authority is
separate from certificate validation, no automatic transition.

The first candidate in-scope cut is deliberately restrictive: quiescent
single-writer boundary, all workers joined, no pending call/capture, no
outstanding restoration/temporary ledgers, sealed or contextual state,
opaque/shared aliases, effects or writer buffers, no live value/control/
reachability dependencies on retired generation, and independent proof that
the prefix reaches the cut irrespective of retired values (total, no
observable or hidden effect and fixed admissible schedule). If past data
affected branch selection, refusal or reaching this cut, simply dropping
old variables is insufficient. If any condition is unknown, reject cut;
preserve historical gate. The narrow initial candidate proves no reliance
on old measurements rather than inventing a method for erasing authority.

Proposed independent continuation certificate: exact source and CHECK identity,
unique owner/frame/storage identities, cut source span, scope/provider
authority token identity/version, original generation, full typed reachable
store closure (including pending values/captures/metadata), control and
continuation obligation set, quiescence and total-prefix evidence, old
effect inventory, destination/publication boundary. Recompute closure and
prefix obligations from actual checked source, compare structural proof,
invalidate on any mutation/cancellation/authority change. No unchecked
certificate field is authority. Need explicitly verified state transition
and atomic validation under one scope lock (or demonstrated linearizable
protocol); do not retain a mutable pointer to a retired snapshot or hold
unbounded provider calls under a lock without cancellation tests.

Generation replacement remains age-expiry-only: authorize provider first,
preserve valid fresh acquisitions, reject invalid/incomplete/negative-time,
overflow, persistent failure including acquired group errors; memory failure
before thermal per existing candidate. Preserve host cancellation precedence
at every existing boundary; the independent toy model's coarse failure
order is a design sketch, not a proof of the full Go precedence.
Fresh generation measurement may start only after certified cut and
authoritative lifetime/authorization validation. Retired values keep original
immutable expiry and provenance; combined metadata earliest applicable expiry.
New snapshot incomplete/failure/cancellation => no new value or publication,
no rollback to stale authority; exact failed transition state policy requires
independent qualification. A generation number alone never grants publication.
Historical comparison and existing canonical publication checks remain active
until separately qualified and authorized retirement; first executable
prototype would be shadow-only. Even an admitted cut is no permission to
emit stale data. The Python finite gate model examines all 8,192 Boolean
states, one replace state for its strict specification; seven removed guard
mutants are contradicted by individually corrupted valid-cut cases. This is
a logical gate witness, not a complete timestamp model, authority mechanism,
or implementation theorem.

### Falsifiable FRESH.1 qualification matrix

- Clock before/start/equal expiry/after expiry; unknown/negative duration;
  false/partial/malformed acquisition, zero groups, stale vs persistent
  provider error, simultaneous memory/thermal failures; no automatic retry.
- Host cancellation before authorization, across lock wait, before/after
  transition/acquisition/validation and before publication; race/linearization
  tests with two concurrent contenders, CHOIR joins, old references and
  mutation-before-use, cancellation and budget coincidence.
- Fresh retention no additional provider accesses; expired replacement
  one new generation, coherent group snapshots, no counter wrap; verify
  provider/authority identity and generation, old snapshot unchanged.
- Retired values, aliases, nested structured data, return/capture, restoration,
  resource continuation, predicate choosing cut, branch-specific destination,
  OMEN/raise/refusal, CHOIR shared lifetime, deferred writers, ALTAR response.
  Force each to reject a cut unless independent proof excludes all dependency.
- Negative controls: omit old dependency, totality, effect, quiescence or
  authority check; mutate proof source, generation or scope; permit old
  metadata renewal; force mixed generation earliest-expiry bypass; cancel
  during provider acquisition. Independent checker must detect.
- Route-specific publication tests: SAY/SCRIBE/diagnostics/return/ALTAR/CHOIR
  with no premature output; compare historical and candidate decisions under
  same instant. Historical-only rejection never authorizes delivery in
  shadow mode. No blanket historical gate removal or old-value renewal.
- Maintain ordinary batch freshness limit and diagnostics; separate full
  source-level/API/CLI route review, performance, race, physical Fold,
  external consequence classification and Creator approval before activation.

No claims of general confidentiality, formal proof, application production
readiness or solving the existing batch limitation are made. Both designs
only prepare independently gated bounded implementation experiments.

Focused Linux race qualification also passed the four selected witness/freshness tests, matching Go witness rows byte-for-byte. No Android test or full regression claimed.
