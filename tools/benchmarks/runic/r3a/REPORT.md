# R.3a — Intrinsic Runic Representation: architectural feasibility

**Design proposal only / independent review required.** No evaluator,
grammar, opcode assignment, RuneCode serialization or production integration
is authorized by this document. R.2b/R.2c and the optimized canonical
reference remain the comparison authority. All experiments in
[R.2d.5 closeout](../r2d5/REPORT.md) are deferred, not combined.

## Executive finding

The viable next step is a **single authoritative, immutable execution
representation with a separately checkable semantic interpretation**. The
term authoritative here means the one admitted record stream the research
executor uses; the source and Semantic Authority remain authoritative for
meaning. The compact representation is not a second source of authority,
nor a commitment to the final Runic or RuneCode binary format.

Start with a lossless representation-only experiment, retaining the existing
stack/control sequence and every charged operation. Verify it against an
independently regenerated generic reference, then retain only the compact
plan, private invocation manuscript, exact constants and provenance.
Subsequent specialization is earned by independently verified facts at each
program point, not by an observed operand shape. Keep generic exact operations
whenever facts are incomplete. This is fundamentally different from adding a
runtime eligibility test on every ADD or keeping a second hot array forever.

A key finding: type INTEGER is static within the admitted subset; width is
not. Even two provably small operands can overflow signed 64-bit and require
promotion. A specialization that skips promotion checks needs a proof of
the *result range*, not just operand widths. Conversely, a small-input
specialization can retain the exact promotion path. Live protection, logical
budget, cancellation and publication remain dynamic. No performance target
justifies weakening them.

## 1. Existing authority, scope and source-level cost

Read [Runic Architecture](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/ef70e8da56827e913befd8228362f090f64dc88d/docs/language-design/RUNIC_ARCHITECTURE.md)
(see [source index](SOURCE-MAP.md)), the original
[distillation fidelity specification](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/ef70e8da56827e913befd8228362f090f64dc88d/docs/language-design/checkpoint-II/DISTILLATION_FIDELITY.md),
the sixteen semantic laws, and the pinned runtime/research sources.
Preserve all fourteen Runic laws R01–R14, all sixteen semantic laws M01–M16,
and all nine provisional semantic families (LAMBDA Binding; DELTA
Transformation; PSI Discernment; OMEGA Undertaking; PHI Authority; SIGMA
Coordination; THETA Exception; XI Communication; TAU Temporality). Not all
families have executable support. Symbolic presentation, normalized typed
meaning, concrete execution and serialized target representation stay distinct.

Current supported slice: one named ordinary INTEGER-returning WORK with
typed ordinary INTEGER parameters, local establishment and mutation,
unary negation, +,-,*, six comparisons, conditional and nested REPEAT WHILE,
BESTOW; no protected or observation-bearing/raw input, seal, context, nested
WORK, division, compound logical expression, concurrency or external effects.
No expansion in these candidates. Other source constructs are classified
before effects by the existing canonical boundary. MAIN and invocation rules
remain unchanged.

Source review at R.2b: lowering uses a string opcode, two machine-word
indices and decimal literal text in a 48-B record on AMD64; a parallel
48-B span holds start and end byte/line/code-point-column. The private
plan retains per-PC prepared constants (a 16-B sicInteger inline descriptor
on that host, including nil entries), private checked manuscript and pointer
to WORK. These are distinct storage categories; 96 B per PC is *not* full
plan memory. Execution allocates slots plus an operand stack per invocation,
copies op and span at each PC, switches on string opcodes, re-resolves
parameter entries at the canonical invocation boundary, and uses shared
exact integer helpers. Fixed stack capacity 16 is not a proof of stack depth;
structural audit determines a valid depth, dynamic growth remains possible.

Exact regeneration currently independently CHECKs and lowers source, compares
whole old plan with reflect.DeepEqual, and retains its privately regenerated
plan. Independent consuming fidelity matcher compares expected source-derived
operator, literal, binding, exact phase and target, span and full consumption;
does not call lowerer. Structural audit builds an obligation inventory,
validates ranges and per-PC CFG structure, and checks stack depth, liveness,
pending mutation, comparison state and publication state on joins/cycles.
It allocates per-state pointer and bool slice, including copied live masks.
It is **not** independently sufficient to authorize input plans or changed
semantics. Regeneration alone could repeat a systematic lowering defect.

Measured costs, not projections: R.2d.1 separate preparations (counter/nested):
CHECK 15.12/37.89 us, regeneration+compare 27.75/75.88 us, fidelity
1.54/4.67 us, structural 12.31/41.17 us, total 61.93/193.57 us (overlapping
boundaries). Operation/span fetch line had ~21–27% of samples on ordinary
small-INTEGER cases; samples overlap and compiler attribution is imperfect.
Wide INTEGER addition accounted for 99.8% sampled allocation bytes, mostly
owned result limbs; small operand conversion ~3.95% bytes. See R.2d.5 for
the tradeoffs and dataset counts. No new timing or predicted gain is claimed.

### Eliminate versus retain

| Decision | Static / prepared | Dynamic / retained |
|---|---|---|
| Semantic operation and exact normalized literal | derive and independently match once | no recurring parsing |
| Lexical identity and physical slot address | exact resolved declaration and scope range | initialization/expiration and commits still executed |
| Branch targets and guard charge ordering | verify exact CFG once | actual branch selection, every attempt including false |
| Span identity | exact immutable value/ID verified once | access exact span at obligation/failure; no loss |
| Operand type and stack shape | established for bounded subset | admission checks and invocation transfer remain |
| Operand width/result range | infer sound facts per reachable PC | generic where unknown; no proof from a sample |
| Allocation ownership | only a uniquely owned unpublished temporary may be reused | aliases, retained values, result transfer and cancellation require enforcement |
| Authorization, observation and termination | eligibility restrictions on syntax/type | live governance, charges, polls, publication remain |
| Budget | charge sites known | remaining balance and cancellation precedence always live |

The goal is eliminating duplicate physical work, not skipped semantic work.

## 2. Representation alternatives (not a format assignment)

**A. Fixed-width numeric stack record (recommended first candidate).**
Illustrative Go memory-layout target: 16 B per PC: symbolic internal
numeric kind (u16), reserved flags (u16), two u32 operands and u32 span ID.
Not a predetermined binary opcode space; no unsafe, packed pointers,
truncation or unvalidated byte reinterpretation. Values and flags not used
by an operation must be canonical zero, with unknown kind/reserved bits,
noncanonical literal, malformed operand/target rejected. Index bounds must
be checked in original width *before* any narrowing; branch target
end sentinel permitted only if existing verifier and source correspondence
allow it, never reachable fallthrough. Scope endpoints are half-open.
Retain the current bound (4096 operations/512 slots); test inclusive limits.
All opcode names remain conceptual ASCII with existing rune presentation
available; no new language tokens.

One immutable exact-span pool, interned in deterministic first-use order,
with one original six-field Span per distinct value; instructions point by
ID. Retaining line/column as well as byte offsets is mandatory: Unicode
columns are code-point columns, endpoints are exclusive. Do not reconstruct
positions from approximate character counts or normalize source bytes.
Validate source digest, WORK identity, source/profile/semantic version,
span/constant index, table uniqueness/canonical ordering and every use.
An exact normalized INTEGER constant pool retains only independent typed
values normalized to the existing adaptive representation, not a decimal
payload on every PC. Dedup only where canonical value identity is established
and no raw textual observation exists. Literal spelling/provenance remains
in checked source, not reconstructed from its number. Distinct source
spellings can share the normalized constant without merging provenance.
Reject unsupported raw/observed domains before effects.

Illustrative storage model (payload only, measured 64-bit host record
sizes, not actual result of layout/build):

- old: 96*N bytes for records+spans, plus 16*N constant descriptors;
- previous hot projection: 120*N for records+spans/projection, plus
  same descriptors and implementation-specific overhead;
- proposed A: 16*N + 48*S + 16*C, S=unique full spans, C=unique typed
  constants, plus pool/index/slice/header/limb/checked-tree costs. At
  S=N, C=N, payload is 80*N vs old 112*N; at S=N/2, C=N/10,
  41.6*N vs 112*N. Examples not measured and do not include preparation
  peaks, overcapacity, garbage collection, external source storage or
  maps. Ensure no hidden retained generic plan; measure actual retained
  object graph as well as allocation traffic. Interning and exact decoding
  may increase time or transient memory. A simpler A0 with unpooled exact
  spans/constant indexing and numeric records is a useful isolated control.

Numeric dispatch can remove repeated string comparisons. Direct indexing
can remove redundant fetch/copy, not logical operations. Measure
machine code and actual branch/CPU profiles; a Go switch may compile quite
differently on AMD64 and ARM64. Do not assume density alone is faster.

**B. Register-oriented execution representation.** Explicit typed source
and destination registers, potential reduced stack movement; carry
declaration/liveness separately from temporary register lifetime. Would
require a new checked correspondence between stack operations, SSA-like
definitions, control edges and kept obligations. More operands/record size,
phi/merge handling and proof cost; register reuse must not alias retained
values. Original documents already identify SSA-oriented semantic IR and
register-oriented RuneCode as candidates. This is credible later research;
not the first experiment. Do not fuse/reorder or replace the stack now.

**C. Variable-width or split executable format.** Dense immediate bytes for
common forms, extended records for larger fields, or separate arrays for
hot numeric kinds/operands with one authoritative span pool. Can reduce
bandwidth but variable decode, boundary maps, alignment, branch relocation,
versioning, adversarial length validation and duplicated index tables may
cost more. No serialization yet. Use A as conservative comparator before
exploring C. Do not label any Go memory layout as RuneCode.

**D. Verified specialization as a property of A, not a simultaneous change.**
After lossless A is accepted, introduce distinct internal exact operation
forms with explicit preconditions. Generic ADD remains default. Candidate
instructions may encode only facts that the independent checker establishes;
no run-time quickening or self-modifying plan. Design separate static analysis
experiment first, then evaluator experiment; do not combine with B/C,
width-adaptive audit or ownership optimizations.

## 3. Exact admission and independent evidence

Retain source-checked ownership. An external candidate artifact is untrusted,
including malformed indices and unreferenced pool entries. Private ownership
means an internal checked tree tied to exact manuscript bytes and immutable
prepared arrays: taking a source digest of a mutable caller AST is insufficient.

Proposed sequence (A1 initially):

1. CHECK source; lower to generic reference; independently CHECK/lower again
   and exact compare as today. Run existing independent source fidelity and
   structural/cycle audit on private regenerated plan.
2. Build compact candidate in isolated scratch from verified plan. A second
   implementation walks compact records and verifies *all* opcode/operand,
   literal, identity, span, control destinations, scopes and obligation
   correspondence, including canonical encodings and full consumption.
   For A1 preserve one PC per original operation. Structural verification of
   actual compact records (decode-stream to old audit or directly dedicated
   audit) and independent consuming source matcher must inspect the
   executable record stream, not a separately retained trusted lookalike.
3. Seal only private compact arrays, exact constants, private invocation
   manuscript and checked descriptor; no mutable views, no retained old
   plan array or literal-string projection, no unchecked plan entry. Generic
   reference may exist transiently during admission, then discarded.
4. Reuse admitted plan for changing eligible ordinary typed input, fresh
   slots/lifetime/authority each invocation. Select any permissible alternative
   backend before first execution effect. Invalid/stale plan rejects before
   effects; unsupported source classified separately. No post-effect fallback.

This first experiment may cost more in fresh admission; measure it honestly.
A2, separately, can lower directly into compact records and regenerate old
generic stream from a *separately* checked source. Decode/compare exact
normalized operations one by one or compare normalized finite records
including literal value and source spans. Retain every existing verifier
obligation; independent matcher consumes compact stream, structural audit on
decoded sequence retains exact invariants. No replacing exact regeneration
with hash equality, certificate alone or an already verified generic plan
that never examines executable bytes. Compare candidate and private
regenerated reference exact admission before effects.

For specialization, two correspondence questions:
1. Erase specialized encoding to exact generic meaning (one-to-one operation
   at this stage) and independently verify exact source/canonical regeneration.
2. Independently check every specialized precondition against all reachable
   incoming states; erasure alone cannot validate proof fact. A malicious
   plan could replace ADD with specialized unchecked ADD yet erase correctly.

Only the private, verified representation executes. Keep historical reference
files and test result records; don't retain an extra plan in every invocation.
No cross-WORK caches, no weakened diagnostics, no arbitrary source
admission or format version changes.

## 4. Required facts and validity across control flow

Consider conceptual domains (not new public grammar). Current value v is
exact mathematical integer satisfying abs(v) <= 2^65536 - 1. Small S =
[-2^63, 2^63-1]; Wide W is the union of the permitted negative and positive
values outside S. Note asymmetry: -2^63 fits; +2^63 does not. Every retained
wide value is immutable and normalized by canonical integer constructors.
The representation class depends on membership in S, not just magnitude
BitLen or sign. Width heuristics alone cannot establish a useful fact.

A minimal proof prototype could use interval facts over mathematical integers,
with optionally disjoint negative/positive wide intervals. At each reachable
PC record slots and expression operands with abstract range or TOP (entire
admitted INTEGER domain). Definite binding liveness and operand stack/condition
remain separate exact structural state. Arithmetic transfer uses sound
outward bounds on successful outcomes: ADD [a,b]+[c,d]=[a+c,b+d]; SUB
[a-d,b-c]; MUL min/max of four products; NEG [-b,-a]. Do bounded exact
calculation or widen to TOP when complexity exceeds analysis budget. Do not
use host wrapping arithmetic or clip away a possible refusal. Successful
post-state may be intersected with the permitted domain only after preserving
the exact intermediate ceiling failure branch at its original span.
No claim that all values in an interval are actually reachable.

- Initial parameters are TOP unless a premise is universally established
  by source or validated before candidate effects in a later separately
  approved guarded specialization. R.3 baseline proposes no width-specialized
  entry guard. Compile-time literal exact; ordinary local initialized on
  successful establishment. A read transfers a fact; it does not grant
  authority or prove future mutations unchanged.
- Mutation: use old fact in expression; update the target only along
  successful commit edge after canonical lifetime checkpoint. Failure and
  interruption retain old value. Re-establishment in a fresh incarnation
  invalidates prior slot fact; scope exit kills facts for exact range.
- Branch refinement: initially only simple comparison against exact constant;
  true/false paths may narrow intervals (strict bounds use math integers,
  not overflowed +-1). Facts at joins cover the union of all feasible incoming
  paths. Hull or TOP is safe if union is inconvenient. Do not infer correlation
  or unreachable edge from samples. An unsupported predicate leaves facts
  unchanged. Initial conservative analysis can decline refinement entirely.
- Loop back edge must exactly reproduce liveness/stack/condition/history/pending
  state. For **values**, equality is not expected: independently verified
  inductive header invariant I must cover preheader and every reachable
  back-edge successful state. Use widening to TOP after a fixed analysis
  work limit; verify preheader and each back-edge inclusion locally rather
  than trusting convergence, and check false guard exit. Invalidate range of
  loop locals every iteration. Nontermination is not assumed impossible.
  Finite resource limit does not authorize deleting fails or batching charges.
- Calls/observation/authority unsupported in the internal subset; never
  generalize facts to them by inference. Immutable prepared arithmetic facts
  are not live facts about host clock, authorization, cancellation or resource
  availability.

Independent proof-checking design: each claimed block-entry state is a
conservative overapproximation of all concrete states reaching it. A checker
with its own range arithmetic and explicit transfer rules verifies entry TOP,
every instruction, every branch successor, joins and back-edge inclusions;
it doesn't trust analysis annotations or recompute the same heuristic as
a certificate generator. Check exact binding identity/version/liveness
at each reference and mutation, and all operands at the PC for specialization.
Unreachable claims must be independently justified; initial prototype
treats uncertain edges reachable. Bound proof work and storage; on incomplete
analysis emit generic plan, and on corrupted claimed specialization reject
before any candidate effect. Resource exhaustion of *analysis* is not source
computation failure; classify before execution without fabrication or partial
fallback. Proof artifacts transient unless needed for independent review;
measure bytes, time, and retained metadata.

### Distinguish three ADD contracts

| Conceptual form | Required premise | What may be avoided | What must remain |
|---|---|---|---|
| ADD_EXACT | ordinary typed INTEGER | nothing beyond baseline | exact shared helpers |
| ADD_SMALL_INPUTS | both operands in S | per-op wide-operand test | exact signed overflow detection, promotion, normalization, source accounting, refusal order |
| ADD_SMALL_RESULT | both in S **and** mathematical sum throughout S | unnecessary promotion dispatch, only if established independently | identical result, evaluation order and logical obligations |
| ADD_MIXED_INPUTS | exactly one in S, other entirely outside S (known orientation) | recurring width classification, small conversion reuse if independently owned | exact fresh wide destination, normalization/demotion and magnitude ceiling |

Initial specialization candidate after A: ADD_SMALL_INPUTS and
ADD_SMALL_RESULT **separately**, no new result-storage optimization.
Mixed orientation can be proven from separate ranges; scratch still local
per invocation, fresh destination not an alias. Do not presume the mixed
case profitable at 65,536 bits. No arbitrary width cutoff. Other forms use
generic ADD. A proof of mathematical no-refusal is not permission to skip
resource charge, cancellation or publication checks.

### Worked conceptual cases (not executable implementation)

1. Local counter starts 0 with literal bound 512: header I=[0,512];
   true edge i<=511; i+1 in [1,512]; entry 0 and back state enclosed;
   false edge i>=512. ADD_SMALL_RESULT can be justified for that increment
   while the terminating guard is still charged. Unknown parameter b
   instead of 512: it can be wide, so the same proof is invalid.
2. A range [-10,10] after both branches is enough for an increment; if
   one branch admits +2^63 or assignment from unknown parameter, join TOP
   (or wide-spanning hull), so use general exact ADD. Do not choose first
   branch's summary as if mandatory.
3. If x starts at 2^1024 and i is provably 0..511 inside a bounded loop,
   header x in [2^1024,2^1024+bound] may require a relational invariant to
   prove monotonic growth bounded by count. A naive constant header bound
   fails closure on the back edge without coupling x with i. If no simple
   interval invariant proves it, keep generic operation. A *constant*
   wide literal plus bounded small local has a simpler proof and is a
   first mixed-width specimen, not the existing wide benchmark by fiat.
4. Small max +1 promotes, while negating min promotes. Wide + negative
   small can demote; wide+wides of opposite sign can cancel to zero.
   Shape changes between successive loop iterations cannot inherit stale
   eligibility or a previous invocation's fact.
5. Max permitted wide +1 refuses at the addition; subtracting 1 later
   would make final result small enough but never happens. Constant folding
   or reassociation that skips the required intermediate failure is invalid.

## 5. Structural-state and exact-result storage alternatives

These are separate experiments, not automatically integrated in A or D.

Width-adaptive verifier live masks: choose exact word count ceil(slots/64)
at admission. Contiguous per-PC state records store exact flags/depth/pending
mutation plus a row of that many words; zero slots needs zero words. No
fixed 512-bit row for small programs. Example at 5 live-slot capacity:
8 rather than 64 bytes per state for the bitmap, excluding other fields and
array/header overhead. At 4096 PCs and 512 slots, (4096+1)*8*8 = 262,208
bytes for bitmap payload; at 5 slots 32,776 bytes. These are bounds for
illustrative full rows, not measured memory. Check arithmetic for allocation
overflow before sizing, bound reachable/unreachable state representation;
compare exact row bits and validity rather than pointer identity. Clear unused
high bits and validate exact slot counts including 0,63,64,65,511,512,513.
State liveness joins/cycles remain exact (not intersection or union), separate
from abstract value range joins. Preserve ordering and complete diagnostics
on malformed input. Existing R.2d.2 candidate 82,148 comparison outcomes
provide a starting regression corpus; don't adopt if new representation
merely shifts allocations or weakens first rejection. Preallocate using
actual slots, not an arbitrary size class threshold.

Result storage: Go math/big allows receiver reuse, but SIC retained wide
values are immutable; a copied sicInteger descriptor can alias its wide
payload. The current scratch saves a small conversion only. The most
expensive owned wide-result limbs remain. A possible later experiment is
invocation-local, uniquely owned **unpublished temporaries**, with independent
ownership/liveness proof that a receiver is not an input, constant, live
slot, previously retained result, observable return or any alias to such
storage. Arithmetic evaluates into a private result; only after exact
ceiling validation and original uncharged mutation lifetime check can it
replace a binding. On abort previous committed value remains intact; after
commit scratch cannot mutate the transferred receiver. A safe first design
could reuse only temporaries proven consumed with no aliases, and still copy
or transfer to fresh independent ownership at publication; that copy may
negate benefit. Reference counting or arenas add metadata/lifetime costs,
and Go GC/escape behavior must be measured. No unsafe access, global pool,
cross-WORK cache, or reuse of caller-visible/committed receiver. Avoid
in-place replacement of a committed slot before the gate, even when it
appears dead later. Test aliased parameters, independently retained slots,
wide constants, shared prepared plans, returned values, cancellation before
commit and repeated/concurrent calls. This hypothesis is intentionally
deferred until representation and fact checker are individually reviewed.

## 6. Failure-mode matrix and likely pitfalls

| Counterexample | Required response |
|---|---|
| Same shape different ADD/SUB, wrong literal, wrong initialized slot | exact regenerated semantic equality and independent source match reject |
| Unknown opcode, flags, noncanonical unused fields, negative or wrapped index, wrong span ID, extra pool entry | reject before execution; no decode panic, no truncation |
| Forward jump to end / backward branch skips guard charge | source and structural checks reject; preserve exact destination, terminating false charge |
| Changed source bytes, same normalized structure but different Unicode locations | compare source identity, complete spans incl byte offsets/line/column, reject stale plan; equivalent structure separate from provenance |
| Specialization flag alters nothing on erasure but operand may promote | independently prove precondition, reject corrupted claim; ordinary source with unprovable fact keeps generic |
| Lowerer and verifier both use wrong interval arithmetic | independent implementation and mathematical oracles, mutation controls, counterexample generator, boundary tests |
| Claimed range excludes one predecessor or loop iteration | all incoming edges checked, inductive back-inclusion enforced; unsupported fact becomes TOP |
| Live old binding used before fresh loop initializer succeeds | exact liveness checks and trace test prior payload inaccessible |
| Cancel and step exhaustion occur together | cancellation C1-R018 first, then step refusal C1-R001 only if lifetime valid |
| Earlier intermediate exceeds ceiling, final expression would fit | same C1-R001 integer resource cause at intermediate span; no later commit/return |
| Historical check skipped or successful return captured after caller cancelled | keep both BESTOW historical publication checks, caller post-return lifetime checkpoint, restoration/no capture |
| Private scratch aliases a shared literal, input or retained value | refuse reuse/allocate fresh; exact readback on abort, concurrency/race controls |
| Unsupported protected/observed source or live value | canonical control or ineligible before effects, never silently weaken guarantees |
| Compact code leaks second old-plan copy; audit memory moved not removed | retained heap inventory and peak measurement fail representation objective |
| New variant passes only favorable session/ordering or benchmark labels | mandatory noise control and balanced repeated sessions; inconclusive => defer |

The semantics of failure include last committed binding state and ordered
authorized effects, not just final text/error. Cancellation is observed at
specified logical checkpoints; asynchronous cancellation can arrive between
them. Wall-clock cancellation timing itself will differ across performance
variants. Compare deterministic injected poll boundary and budget prefix;
do not promise arbitrary concurrent host cancellation yields an identical
wall-clock result. Preserve canonical commit boundary (cancellation after
successful gate may allow commit), not stronger transactional rollback.

## 7. Minimal separately testable candidate roadmap

This is a proposal for GPT independent review and Creator authorization.
No implementation or production dispatch in R.3a. Each subsequent candidate
is separately held until disposition; no automatic combination. Use existing
R.2b executor/verification and canonical ef70e8d as independent references.

| Proposed step | Single hypothesis | Control and outcome sought |
|---|---|---|
| R.3b.0 | Representation inventory and exact lossless codec/admission tests, no executor change | Compare decoded candidate to regenerated reference and independent matcher; reject malformed artifacts; measure construction/validation and projected/retained sizes |
| R.3b.1 | Numeric fixed-record execution with same PC and span table, **one retained representation** | Original vs numeric only, plus temporary generic construction included in fresh; exact trace equivalence; measure dispatch, memory, full/admission and prepared |
| R.3b.2 | Span/constant interning separately; optionally direct compact lowering only as later substep | Same numeric representation vs interned; exact source positions/constant identity, quantify transient and retained duplication; no proof specialization |
| R.3c.0 | Independent interval/value fact checker, no new execution op | Generated manuscripts, small finite oracle, deliberate incorrect claimed proof, branch and fixed point controls; report coverage and prep cost |
| R.3c.1 | One proven ADD form on simple bounded source | Baseline same compact format generic ADD vs specialization; independently verified at every PC, not merely observed width; full costs and varying inputs |
| Later, separate | Adaptive bitmap audit, alternate register form, owned ephemeral result experiment | Reuse existing respective R.2d evidence; full correctness + targeted cost comparison; no concurrent combination |

A0 -> A1 -> A2 controls distinguish numeric dispatch from provenance pooling
and construction cost. R.3b.0 should be non-executing only. If it cannot
represent every operation and source span without loss, stop before the
execution candidate. If R.3b.1 retains more memory or worsens fresh overall,
preserve and diagnose rather than adding another projection. Direct lowering
can be a separate candidate after lossless private exact admission is verified.
If R.3c.0 proves almost none of the representative additions or is too
expensive, defer specialization rather than expand scope or narrow test
inputs until it appears beneficial. Keep full arbitrary-source eligibility,
and explicitly classify cases with no proof. Production dispatch and
serialization remain outside scope. Future SSA/native/distillation transformations
require broader translation validation, not implied by a lossless codec.

See [qualification protocol](QUALIFICATION.md) for proposed acceptance
thresholds, independent oracles, performance lanes, staged boundary tests
and mandatory noise controls.

## 8. Prior art: compare mechanisms, not firstness

The following are primary sources inspected for design comparison.
They establish precedents for essentially all individual mechanisms.
Runic may differentiate through the exact combined SIC semantic contract,
but this report does not demonstrate firstness or language-wide superiority.

| Existing technique/source | Relevant lesson | SIC-specific limitation/decision |
|---|---|---|
| [Cousot & Cousot, POPL 1977](https://www.di.ens.fr/~cousot/COUSOTpapers/POPL77.shtml), [overview](https://www.di.ens.fr/~cousot/AI/) | sound abstract domains and conservative fixed-point approximation | use independent proof checking over exact mathematical interval and binding state, not sample-driven width assumptions |
| [Lua 5.0 implementation](https://lua.org/doc/sblp2005.pdf) | compact register-based instructions and constants | register representation is established prior art; compare independently rather than assume superior; retain logical obligations even if registers reduce stack traffic |
| [CPython PEP 659](https://peps.python.org/pep-0659/) | adaptive specialized opcode families and reversal when observed assumptions fail | Runic initial specialization static/proved, no adaptive plan mutation or partial execution fallback; width changes need proof or general exact op |
| [LLVM language reference](https://llvm.org/docs/LangRef.html#add-instruction) | fixed-width typed integer operations, overflow flags, IR and provenance | inappropriate to use overflow/poison/wrap semantics in place of SIC exact adaptive promotion/ceiling; absence of overflow must be justified independently |
| [WebAssembly validation algorithm](https://webassembly.github.io/spec/core/appendix/algorithm.html) | typed operand/control stack verification and branch handling | model for representation validation; Runic must additionally bind exact source operation, lifetime, last commit and source charges; validation alone doesn't establish source fidelity |
| [Wasmtime interruption](https://docs.wasmtime.dev/examples-interrupting-wasm.html) | deterministic fuel exhaustion contrasted with epoch/wall-time interruption | preserve source logical charge sequence across representations, not a target's raw opcode fuel count; physical speed may change |
| [CompCert manual §1](https://compcert.org/man/manual001.html) | machine-checked semantic preservation for observable behavior | gives rigorous reference standard; present Runic differential tests and exact-plan regeneration are not equivalent to a compiler theorem; time/space excluded from CompCert semantic equivalence |
| [Alive2, PLDI 2021](https://pldi21.sigplan.org/details/pldi-2021-papers/5/Alive2-Bounded-Translation-Validation-for-LLVM) | bounded translation validation checks optimization of IR | for later fusion/reordering/native lowering, define actual semantic equivalence including failure/charge/cancel boundaries; bounded validation has explicit limits |
| [CerCo project](https://homepages.inf.ed.ac.uk/stark/cerco.html), [technical paper](https://homepages.inf.ed.ac.uk/bcampbe2/cerco/fopara13-author-final.pdf) | compiled target physical-cost annotations linked to source | distinguish source logical charges from physical cycles; keep identical charges while reducing physical cost, no claim of cycle-level verification |
| [Go math/big implementation documentation](https://go.dev/src/math/big/doc.go) | independent destination vs permissible mutable receiver alias | Go permitting aliasing does not mean SIC may mutate an independently retained value; enforce SIC ownership, ceiling and commit gates |

Concrete future public-safe research demo, if later authorized: a loop with
an externally varied budget and width-change mutation, run canonical and
Runic with identical source, budget and deterministic poll schedule. Show
the exact same refusal code, cause, source span, logical steps, previous
committed state and restored invocation depth while time/allocations differ.
This is demonstrable and falsifiable, not a novelty or production claim.

## Recommendation to independent reviewer

Approve or revise the design and authorize **R.3b.0 only** if satisfied:
lossless numeric record candidate, private materialized representation,
independent decode/source/structural verification, all generic obligations
and exact regeneration retained, no evaluator change. Prefer the simplest
fixed record and then measure; later specialization requires a separately
reviewed fact checker and candidate. Do not collapse Runic into RuneCode or
choose production opcodes. Maintain R.2d.5 disposition and all prior records.

Status: feasibility supported as bounded hypotheses, performance unproven,
implementation HOLD, native Fold outstanding, canonical and main unchanged.
