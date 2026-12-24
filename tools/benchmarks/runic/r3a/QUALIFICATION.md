# R.3 proposed independent qualification protocol

Status: design only. R.3a is authorized for investigation, not
implementation. This protocol is proposed for review, not a test pass.

## Acceptance scopes

1. Codec/representation feasibility (R.3b.0): no candidate executor.
   Prove lossless normalized mapping of every supported operation and
   complete source provenance, complete input and index consumption,
   private ownership and malformed-input rejection. Existing exact
   regeneration, independent source matching and structural/cycle
   verification still required. A successful codec is not a faster VM.
2. Execution representation (R.3b.1/A0): admitted immutable numeric
   representation, one original PC per operation, no specialization or
   audit optimization. Retain only one operation stream after admission.
   Compare old execution and new side by side, including measured reference
   vs itself. Run the full prior R.1/R.2 differential harness in its
   trace-enabled scratch overlay, including canonical-v-reference and
   canonical-v-candidate. Trace-free timing overlay only after pass.
3. Provenance/constant table (R.3b.2): one candidate at a time versus
   accepted numeric control. No loss of original positions, canonical
   numerical identity, exact source digest or independent admission.
4. Fact checker (R.3c.0): no new executor. Independently check specialization
   claims on represented CFG and source-matched operators; quantify
   coverage, unresolved facts, bound-exhaustion and cost. Test exact small
   finite domain exhaustive traces (e.g. all inputs -8..8 and finite
   budgets) as an additional oracle, not proof for unbounded/wide domain.
   Independent arbitrary-precision arithmetic and manually derived induction
   examples plus mutated certificates. No corrupted specialization admitted.
5. Specialized execution (R.3c.1): generic and specialized lanes with
   identical immutable representation. Unknown domains use exact generic.
   Verify each admitted special opcode precondition independently, compare
   full state, logical charge and ordered trace. No new entry width guards
   or dynamic deoptimization in initial experiment.
6. Future independent bitmap or storage candidates only after review.
   No combining deferred R.2d candidates by default. Fold qualification
   required before adoption recommendation across Linux/Android; native
   evidence does not itself authorize production merge.

## Correctness hard gates

- Source pinned to exact byte digest, WORK name/signature, semantic
  profile/version and canonical tree ownership. Require lossless generic
  normalized operation equality (including literal value, slot, branch
  target, scope range, order), plus independent full span equality. Decode
  must reject unknown kinds or flags, noncanonical unused operands,
  duplicate/extraneous table entries, out-of-range/malformed indices,
  dangling targets, stale/mismatched source and plans. No unsafe memory
  access. Decode must be bounded and never panic for malformed inputs.
- Negative controls: same-domain op substitute ADD/SUB, literal changed,
  initialized-slot substitution, adjusted branch skipping mandatory op,
  incorrect loop back edge, omitted scope exit, plan mutation after
  admission, malformed pointer/size indices, altered source spans or
  version; exact source integrity and structural cycle checks must remain
  meaningful. Opcode erasure alone cannot pass invalid specialized premise.
- At exact record/slot limits and edges (0/1, 63/64/65, 255/256, 511/512/513
  slots; 4095/4096/4097 operations): compare classification/rejection with
  pinned reference, not new arbitrary limits. Malformed arithmetic or table
  allocation overflow must fail closed before effects; valid unsupported
  sources must be classified before effects without relaxation or grammar
  changes. Verifier mutation diagnostics compare exact first failure when
  preserving an existing audit; new format-specific rejection distinct from
  source diagnostic, never forge C1 diagnostics.
- For every valid specimen compare exact typed result and raw/canonical
  boundary, diagnostic code/cause/source/full span, observation dependency
  where applicable, output, logical charges, deterministic injected
  cancellation poll count/order, mutation/slot trace and restoration of
  calls/lifetime/caller capture. Test cancellation vs exhausted budget
  precedence and last committed state at every prefix for bounded fixtures.
  Charge all guard attempts including terminating false and empty
  nonterminating loop refusal; no batching, speculation or omitted
  checkpoints. Untaken branch must not compute/refuse. Preserve actual
  previous binding after failed arithmetic or pre-commit cancellation;
  cancellation after successful commit checkpoint matches canonical.
- Preserve exact numeric domain: 0, +/-1, int64 min/max, +/-2^63, 65,
  128, 1024, 4096, 65,536-bit permitted values, one-bit-over limit,
  mixed-width orientation, signs, promotion/demotion/negation, cancellation
  of opposite wide values, wide multiplication and oversized intermediate
  with innocuous final result. Use independent big.Int or rational/reference
  as appropriate; input must not be mutated by result. Vary arguments to
  same private plan, concurrent calls, nested loops, early BESTOW, fresh
  local reuse, raw/observation-bearing/protected ineligibility, shared
  constants, previously retained values, post-return cancellation/no capture.
- Proof negative controls: alter a bound to exclude a possible value,
  incorrect sign (negative min edge), wrong slot incarnation, omit join
  predecessor, use first-loop-iteration bound for later iterations, widened
  TOP wrongly marked small, assumed unreachable branch with witness,
  stale source or argument shape, corrupted proof opcode whose erasure
  matches. Test transfer under host integer overflow and analysis bound
  exhaustion; sound generic result where proof absent. Verify no proof
  step removes a dynamic obligation. Exhaustive small oracle supplements
  real integer boundaries and inductive edge reasoning; none alone is
  proof of arbitrary optimization.
- No mismatches in required differential and adversarial suites. Any
  unexplained mismatch, admitted stale/malformed plan, incorrect charge,
  altered mutation, alias, lost provenance or race blocks progression.
  Preserve original reproduction evidence, Go vet/full canonical suite and
  H.60/H.61 53-code inventory, focused race and repeated concurrent execution
  where applicable. Existing 36 fingerprints remain canonical regression
  sentinels, not proof of support for R.0's whole-language policy.
- For representation-only candidates validate exact operation count,
  canonical field values, full spans and branch destinations; source plan
  need not be allocated/retained after admission, but proof and actual
  executable stream must correspond. Test public/caller-owned mutation
  of submitted plan cannot change admitted plan. Inspect retained heap
  objects and prove no old-plan fields/pointers accidentally held by closure.
- Candidate verification and exact regeneration are independently mandatory;
  no trusting a proof annotation merely because it came from our lowerer.
  If implementation is not ready, record HOLD; don't quietly weaken tests
  or enlarge the subset.

## Performance standard (proposed, before candidate timing)

Mandatory same comparator and build configuration: ef70e8d canonical, pinned
R.2b/R.2c generic Runic (or independently accepted R.3 representation in
the next stage), candidate(s), PGO off. Keep control unchanged. Equivalent
logical obligations and oracle verified outside the trace-free timed
boundary; every timed invocation must check expected result, steps,
refusal/restoration in the existing R.2c manner. No hidden prequalification
of arbitrary source. Fixed-source shadow remains a labeled fifth type of
experiment, not general admission. Preserve raw source fingerprint, exact
revision/tree, toolchain, binary build ID/flags, environment and run order.

| Boundary | Metrics |
|---|---|
| Parse/CHECK, lowering, exact regeneration, structural/cycle and fidelity | independently timed; don't add overlapping measurements |
| Representation construction, independent validation and sealing | time, allocated bytes/count, peak and retained record/constant/span/proof arrays |
| Prepared invocation | wall time, alloc bytes/count, exact logical steps; profile operation fetch/dispatch/arith, verified completed calls |
| Complete fresh WORK | CHECK, lower, regeneration, candidate construction, all checks and execution; no shadow as default |
| Canonical fresh/prepared and fixed-source shadow | separate comparable baselines and labels |
| Fresh OS process (later) | startup distinct from in-process WORK; no CLI claim without measurement |
| Sustained and platform | repeated warm invocations, peak live memory separately from cumulative allocation traffic, physical Fold thermals/scheduler variation, p50/p95 if sufficiently sampled |

Prior matrix: seven workloads (counter, accumulation, conditional, fresh
local, nested, wide, empty refusal), sizes 0,1,10,25,100,200,300,512,1000,10000
where applicable, with outer and actual inner body counts. Add wide 128,
1024,4096,65536 positive/negative, promotion/demotion and mixed signs;
small repeated kernel, no-proof generic and proof-eligible fixtures (literal
bounded counter plus unknown-parameter variant, wide literal + bounded small
local, alternate branch join, both sides of signed int64 limits).
Compare variable inputs to same prepared plan. Measure prep separately,
fresh crossover on discrete sampled points, and workload with no proven
specialization to expose overhead. Report fraction of static and executed
ADD sites proven; never discard unproven or losing cases. No claims about
512-row JSON policy or external languages while unsupported by Runic.

**Noise protocol** before candidate measures: run unchanged reference under
different labels of the exact same binary for the same boundary/workload
scale, or separate identical binary builds if testing generated code layout.
Record raw samples and normalized ratios; do not subtract noise as a magic
correction. R.2d.4b 1.063x false advantage illustrates the risk. Preselect
critical ordinary, wide, small fresh and heavy specimens; use rotating orders
with all six permutations for three lanes where practical, balanced positions
for four+, a separate warmup before retained blocks, deterministic cell-order
variation, sessions sequential not concurrent, controlled affinity/GOMAXPROCS
and thermal/storage state. If Android only provides managed scheduling, log
allowed CPUs before/after and don't pretend pinned. Use >= 2 independent
sessions, preferably >= 3 for modest effects, on distinct allowed CPUs or
separated times; paired bootstrap stratified by session, session medians,
order splits, quantiles, all wins and worst pairs. Diagnostics of noise and
candidate variability must support inference, not simply pooled medians.
Replicate targeted cells with longer durations and unchanged preregistered
order in independent sessions; retain exploratory results separately.
No benchmark workload selection after seeing outcomes to claim broad parity.

**Proposed disposition screens (not universal statistical guarantees):**
- Any correctness, independent rejection, ownership, accounting, diagnostic,
  or resource-order mismatch => HOLD/REJECT immediately. Invalid specialized
  artifact rejected before execution; inability to infer proof on a valid
  source is *generic*, not correctness failure.
- Representation candidate must demonstrate lossless admission and actual
  absence of retained old plan or duplicate operation projections. Measure
  reduced record/provenance/constant storage (and total retained memory
  separately) and construction cost; reject architectural claim if regained
  via hidden duplicate tables. If isolated size shrinks but total full route
  worsens beyond tolerated variation, defer candidate, as R.2d.3.
- For performance adoption, require preselected relevant workload group(s)
  show credible positive paired latency and/or resource benefit exceeding
  reference-v-reference drift, with repeated favorable direction across
  independently scheduled sessions and the actual full-route boundary.
  Require a concrete benefit not only proxy fetch/dispatch. Alloc count/bytes
  stable reductions can motivate narrow adoption if latency noninferiority
  is established. Even 1.9% counts when replicated and clearly beyond
  noise; don't demand arbitrary huge wins. If noise overwhelms effect,
  extend independent measurement; if still ambiguous, defer.
- Ordinary and unsupported-specialization cases must meet proposed 5% maximum
  material slowdown screen on both prepared and full fresh: candidate/base
  time <=1.05 in each session median and paired uncertainty must not leave
  a material penalty unresolved on critical specimens. A session below
  threshold and interval overlapping material loss is not proven parity.
  No single pooled win offsets reproducible regression; repeated >5% common
  slowdown or fresh admission penalty with no justified scope => reject/
  redesign. A stable lesser penalty is disclosed and requires explicit
  independent review of scope/tradeoff, never concealed.
- Specialized form must actually eliminate the relevant repeated decision
  (inspect generated code and proof coverage), preserve exact mathematical
  and observable behavior, and prove benefit in representative proven
  cases with generic/no-proof cases unaffected. If proof cost worsens fresh
  crossover, report clearly and defer unless a narrowly scoped prepared
  research disposition is explicitly approved. Do not introduce an
  empirical width cutoff.
- Width-adaptive bitmap candidate must lower allocated memory/allocator
  overhead for smaller states while exact audit outcomes and full-route
  timings remain acceptable, not replace proof checking. Ownership
  candidate must measurably reduce wide-owned-result allocation traffic
  with all aliasing/cancel controls and no small-path harm.
- All results remain experimental pending independent source/evidence
  review and physical Fold testing. Main and production dispatch remain
  unchanged. No automatically scheduled follow-on implementation.

These are proposed criteria for deliberation, not preexisting authorizations,
do not imply universal dominance, and are stricter than comparing the
average of unpaired timings. Statistical uncertainty, physical host
variability and correctness proof obligations are distinct.
