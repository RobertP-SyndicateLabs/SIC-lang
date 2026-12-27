# R.4d.0 — execution strategy feasibility

**Disposition: design and offline measurement analysis complete; automatic
selection NOT qualified.** Evidence supports investigating explicit
preparation reuse and an abstaining advisory cost model. It does not
support a runtime threshold, converting an invocation to a restricted
numerical domain or replacing the maintained executor. No new runtime,
grammar, CLI or admission change. No new timings.

## Evidence and method

Research and redacted public evidence pinned at
`2bd46ce577629d374f13c19bd644b5ffd533ee43`; maintained Integration I
`e8c118f2e8ffba2c1f664214bd94b00d08883cb2`. Original four-route
R.4c.4 checkpoint `5f8ac0350dc000e0e49c982abc4118a8469951d2`,
plus R.4c.4a owner-run physical Android ARM64 reproduction. No private
owner files, R.4c.5 or R.4c.6 candidate results, new physical run,
device attestation or Android race qualification were used.

A is the maintained numeric Runic preview, not canonical SIC. B is
conditional stack; C ordinary explicit-slot; D combined conditional
explicit-slot; A-noise and C-noise identical-code controls. Canonical
remains maintained default. R.4c.4 doesn't time canonical itself in the
same campaign; cannot determine canonical/Runic crossover.

`analyze.py` verifies pinned manifests, parses raw six-lane blocks,
checks actual eligibility flags, rotation/reversal, positive observations,
warmup exclusion, and pairs only the same phase, shape, size, session and
block. Independent calculations match published ratios, wins and
session summaries. Per host: 8,900 timings including guard (7,624 after
warmups); combined 17,800/15,248. Each host has 73 primary, 20 larger
focus and 12 actual reuse-batch cells, six retained pairs per session
and 12 pooled per cell. Memory records: 48 per host (caution below).
Output: `results/cell-evidence.csv`, `session-models.csv`,
`heldout-batch.csv`, `memory-economy.csv`, `analysis.txt`.
No confidence guarantee from two sessions, no noise division, and
ratios over 1 favor D.

## Costs, measured crossover and diagnostic model

The isolated inside-domain guard measured 4.912 ns (Linux) and
5.809 ns (Fold), zero allocations; it is not the preparation cost.
Prepared invocation timing already includes the actual guard. Don't
add it again. Preparation comprises CHECK, lowering, exact independent
regeneration/comparison, structural/flow validation, private ownership,
and where relevant proof supply/check/installation. Admission costs
must be paid for every fresh plan. N is **invocations of one admitted
plan**, n is a WORK's internal workload size. Forecasting N does not
establish reuse. Actual explicit reuse is measurable.

| Stage (median of paired cell medians) | Linux C/D | Linux C-noise/D | Fold C/D | Fold C-noise/D |
|---|---:|---:|---:|---:|
| Primary prepare | .731 | .684 | .734 | .730 |
| Primary prepared | 1.056 | 1.066 | 1.007 | 1.002 |
| Primary fresh | .891 | .886 | .887 | .892 |
| Longer prepare | .663 | .680 | .675 | .675 |
| Longer prepared | 1.128 | 1.146 | 1.064 | 1.063 |
| Longer fresh | .943 | .957 | .964 | .966 |

On both hosts all six focused eligible prepared counter/dense/nested
cells favor D over C in both sessions, but Linux dense10k session 2
C-noise/D .971 cautions against a universal prepared gain. On Fold
D beat C and C-noise in 72/72 of these prepared paired blocks and
was fastest among A/B/C/D. Eligible fresh10k Fold won 36/36 vs C,
35/36 vs C-noise; fresh512 lost all 36 vs both. Linux counter10k
fresh C/D session medians 1.034 and .970: size alone isn't sufficient.

### Actual batches, not projected amortization

One full new admission plus N actual invocations of that admitted plan,
n=512, fixed inputs 20,512 and checked exact answers. Ratios C/D:

| Host / shape | N=1 | N=4 | N=16 | N=64 |
|---|---:|---:|---:|---:|
| Linux counter | .943 | .978 | 1.014 | 1.119 |
| Linux dense | .922 | .937 | 1.149 | 1.109 |
| Linux nested | 1.065 | 1.099 | 1.137 | 1.177 |
| Fold counter | .884 | .962 | 1.035 | 1.044 |
| Fold dense | .856 | .971 | 1.059 | 1.077 |
| Fold nested | .919 | 1.039 | 1.066 | 1.071 |

These discrete sampled pooled medians are not predictions. On Fold
counter/dense sampled median crosses between 4 and 16 invocations,
nested between 1 and 4 (also favorable against C-noise pooled).
Linux nested already favorable at first sampled N. Session reversals:
Linux counter N=4 C/D .819 vs 1.035; dense N=64 session 2
C-noise/D .988. The three separately measured campaigns have different
benchmark duration targets; even nominally identical 512 fresh vs
N=1 batch timings differ. Do not infer a universal cutoff.

### Estimate separately, test opposite actual session

Naive cost T_r(N)=P_r+N E_r, P measured full preparation, E measured
prepared invocation incl guard. For each session and reference C or
C-noise, p=median of paired differences D_prepare-reference_prepare,
s=median of paired differences reference_prepared-D_prepared.
Estimated saving N*s-p. No fictitious pairing across phases or
campaigns. If s>0 first strictly positive integer estimate is
max(1,floor(p/s)+1); if s<=0, no established positive saving slope.
For C at n=512 (microseconds rounded):

| Host/shape | p s1/s2 | s s1/s2 | Illustrative N s1/s2 |
|---|---:|---:|---:|
| Linux counter | 44.2/35.4 | 19.1/14.2 | 3/3 |
| Linux dense | 150.1/193.6 | 38.7/24.9 | 4/8 |
| Linux nested | 215.9/297.7 | 123.6/255.0 | 2/2 |
| Fold counter | 22.7/22.9 | 3.78/3.72 | 7/7 |
| Fold dense | 95.8/95.4 | 17.4/17.4 | 6/6 |
| Fold nested | 134.6/135.9 | 69.8/54.5 | 2/3 |

Require the estimated saving positive against **both** C and C-noise.
Also investigate a more conservative *observed extrema envelope*:
p_upper=max observed preparation premium across the six preparation
pairs for both controls jointly; s_lower=min observed prepared saving
across six execution pairs for both controls jointly. N*s_lower-p_upper
>0 denotes observed headroom only. Neither method includes unmeasured
selector/cache overhead nor produces statistical or formal uncertainty
bounds. The extrema rule may abstain if any observed marginal saving
is negative.

Train the diagnostic on focus session 1, evaluate against session 2
of the separately measured actual batch, and reverse. 24 test cells
per host: 3 shapes, 4 actual reuse counts, 2 directions. Retrospective
session-separated evaluation, not prospective preregistered holdout.
No threshold/feature tuning on batch data. Observed target is that
both C/D and C-noise/D paired median >1; secondary stringent target
D faster than both in all six held-out pairs.

| Host | Diagnostic | Proposed /24 | Heldout both medians favorable | All six heldout pairs favorable |
|---|---|---:|---:|---:|
| Linux | median additive | 17 | 13/17 | 0/17 |
| Linux | observed extrema | 3 | 3/3 | 0/3 |
| Fold | median additive | 14 | 14/14 | 13/14 |
| Fold | observed extrema | 11 | 11/11 | 11/11 |

Each platform had 14/24 heldout median wins against both regardless of
prediction. All-pair success is stringent and low-power amid variance;
failure isn't proof of no meaningful gain. These counts describe the
retrospective diagnostic, not predictive deployment accuracy.

Linux median-model counterexamples: counter N=4 train s2/test s1
predicts two positive savings but actual C/D .819 and C-noise/D .828;
counter N=16 train s2/test s1 1.019 and .988; dense N=4 train s1/test
s2 .957 and 1.104; dense N=64 train s2/test s1 1.004 and .988.
Even positive conservative observed headroom doesn't guarantee a
single Linux test cell wins every pair. Fold evidence is promising
but only eleven extrema-selected held-out observations on one
physical device and the same three synthetic shapes support that
strict check. **Model feasibility, not policy qualification.**

### Memory cost and provenance

The memory test holds 128 separately allocated admitted plans,
reads HeapAlloc before, disables Go GC during admissions, reads the
heap at the end of that batch, then re-enables/forces GC and reads
HeapAlloc with plans retained. Before/after differences divided
by 128 measure average observed noGC end-of-batch heap and forced-GC
retained heap per plan. The noGC measure includes temporary allocations
and is not peak RSS/live heap, nor necessarily exact cumulative
allocation traffic. Heap delta isn't a census of plan allocations.
Code/bounds capacities separately count record/bound payload, not
plan headers or allocator overhead. Observed D-minus-C retained bytes
560/1296/1296/720 for counter/dense/nested/wide, respectively.

All 48 `MEMORY,` lines are **exactly byte-identical** (including
individual trial decimals) in the Linux and Fold raw logs, while
PASS durations differ (2.08 s/0.90 s), and host records identify
different architectures. Both memory CSVs digest-identically match.
This could reflect deterministic allocations, equivalent 64-bit
layouts and Go 1.26.4 allocator size classes; the harness makes
fixed-count identical operations with no garbage reclamation through
admission and forces cleanup retaining the same immutable plan
shape. It does not establish independent numerical variation or an
object-level causal decomposition. No inference of fabrication is
warranted by this equality. Do not generalize cross-host memory results
from equal rows; recommend separately tagged fresh memory-only
reproduction after separate authorization. We preserve both originals,
do not perform new measurement and do not mix R.4c.6's separate storage
hypothesis into this analysis.

## Semantic authority is not economics

An optimization can be mathematically admissible yet economically
unprofitable. The converse is never an authority to execute it.

- **Default remains canonical.** Explicit opt-in Runic retains its
  existing named-WORK subset and refusal behavior. A strategy cannot
  broaden acceptance or silently rescue unsupported manuscripts via
  another public route. A is the existing numeric Runic, not an
  interchangeable name for canonical.
- Only complete required admission, CHECK, independently regenerated
  exact source correspondence, structural/cycle checking, immutable
  private ownership and actual record proof validation may confer plan
  authority. Economic hints and supplier assertions confer none.
  Unknown facts keep general exact operations.
- Specialized authority requires independently checked finite operand
  AND result ranges at every specialized reachable PC, including
  all predecessors/back edges. The proof is bound to actual source,
  WORK, records, premise and checker version.
- R.4c.4's exact guard checks actual immutable typed invocation values
  after mandatory source/argument/authorization obligations, before
  body effects. It tests arity, INTEGER kind, taint, observation,
  normalized width and bound inclusion using the copied independently
  verified premise. No input reclassification, clamping, width cutoff
  or user estimates alter that guard. False/unknown/invalid/wide/
  unsupported conditions use the already admitted general exact
  path under the existing candidate contract.
- The actual deliberate D guard omission produced wrong
  -9223372036854775797 rather than exact -27670116110564327413 even
  though step and poll counts matched. If an economic predictor
  recommends D on this case the independently false guard **still
  controls**; it can never authorize specialized arithmetic.
- Model cannot reject valid SIC inputs, reduce logical charges, omit
  cancellation polls, alter mutation commitment/refusal precedence,
  diagnostics, spans, ownership or result publication, nor replay
  effects or introduce post-effect fallback. Actual wall-clock
  cancellation may arrive at different logical points if code is
  faster; deterministic prefix and real live cancellation tests both
  remain required.

Wide-out/counter-out eligibility is false in actual raw logs. Linux
focus fresh wide-out10k C/D 1.045 and C-noise/D 1.021 despite exact
fallback; Fold focus prepared wide-out512 1.008/1.007. Positive
ratios alone cannot prove specialized arithmetic executed, much
less causal gains; observed code/layout, runtime variation and
preparation shape may contribute.

## Proposed advisory strategy architecture (design only)

A future isolated experiment should separate an independently
validated admissibility/eligibility lane from an **untrusted**
economic recommendation lane. Recommendations merely seek to avoid
unnecessary optional preparation or suggest an already qualified
explicit route; they are not execution authority. No runtime policy
or hard cutoff here. Necessary model inputs:

- Exact source/WORK, semantic/checker/representation/runtime identity;
  established admissibility and verified premise distinguished from
  a guessed cost-relevant classification.
- Whether an immutable admitted object actually exists and is
  reusable; whether optional specialization is already admitted
  (sunk cost) or must be produced, verified and installed.
- Structural size, supported region/proven opportunities, intended
  reuse horizon with known/unknown status, estimated actual path
  lengths, early termination, eligible fraction and mixed input
  distributions. These are fallible costs, never semantic facts.
- Host-specific calibrated observations bound to binary/version,
  toolchain/PGO, architecture, workload classes and host conditions.
  Unknown environment or changed code = abstain.
- Real planner/lookup/eviction costs, memory constraints, retained
  payload and transient admission resources. Bound all optional host
  overhead while not changing language-defined charges or failure
  precedence.

For mixed eligibility a diagnostic marginal estimate may be
q*s_inside+(1-q)*s_outside (q forecast eligible fraction, outside
saving may be negative). A future economic screen would require
independently calibrated uncertainty envelopes for N, q, p and s,
measured model/overhead and predeclared material benefit beyond
noise. Neither the retrospective estimate nor observed extrema in
this report is such a bound. If unknown, choose no extra optional
optimization; do not silently change the explicitly requested
route. For already admitted D, earlier proof preparation is sunk;
price marginal execution and guard, not fresh cost again. For
fresh requests include all preparation, even failed optimization
attempts. An upgrade from admitted C to D needs its own measured
cost; full D-C differential is not automatically upgrade cost.
Selection or upgrades only before body effects of a new invocation;
invalid source, unauthorized admission or refusal cannot be masked.

### Preparation reuse and authority

Prioritize existing explicit preparation reuse (already benchmarked)
rather than a hidden global auto-cache. Any subsequent cache of
immutable verified plans, metadata or proofs would need independent
qualification:

1. Full exact source bytes, source name/span and WORK identity,
   semantic/checker/representation/runtime version, actual record
   contents and premise. Hashes can index/look up, not replace exact
   correspondence or proof. Do not silently reuse after source,
   premise, version or authority changes.
2. Cache only successfully admitted privately owned immutable
   snapshots retaining source fidelity and proof authority. Copy
   untrusted submissions before checking, reject corruption/aliasing/
   staleness; don't publish partial plans. Bound retention/eviction
   and guard concurrent lifetime and ownership.
3. Each invocation still parses/validates its own arguments,
   checks normal invocation authority, creates its own mutable
   frame/locals, budget and cancellation state, checks exact domain
   guard, runs and publishes through all existing boundaries.
   No result/effect, caller observation, cancellation, mutable state
   or budget reuse.
4. Any proposed planner failure/timeout/cancellation must not invent
   a new SIC refusal or reorder existing obligations. Distinguish
   host cost management from SIC logical charges. No partial
   concurrent install, in-flight plan replacement, invalid eviction,
   post-effect retry or diagnostic from economic guesses.
5. R.4c.5 and R.4c.6 changes to representation/preparation need
   their own measurements and proofs, not inherited model authority.

## Negative witnesses and prospective validation

Before proposing any adaptive mechanism, preserve and add tests for:

- Recommending D despite false guard (signed endpoint counterexample,
  wide/tainted/observation input), stale or invalid proof, omitted
  predecessor, source/WORK mismatch, wrong result bounds, damaged
  or aliased storage. All must fail admission or execute correct
  already admitted exact fallback, with exact fingerprints.
- Forecast long loop but predicate exits or budget/cancellation
  triggers before any iteration, competing resource/cancellation,
  numerical ceiling refusal and last mutation. Every bounded prefix,
  logical charges/polls and live cancellation independently matched.
- Forecast N=64 but actually one call; actual mixed eligibility,
  dynamic promotion/demotion; uncharacterized workload or host,
  equal-code labels, apparently faster exact fallback (wide-out).
  Wrong economic recommendation may waste physical work but must
  never alter mathematical result, obligations or diagnostics.
- Already admitted plan later evicted or requires new proof; stale
  identity, concurrent installation/eviction, mutated manuscripts
  or caller arguments. No hidden admission bypass or cached results.
- Invalid/contradictory/malicious cost profiles, unknown or changed
  toolchain, huge reuse guesses or threshold arithmetic overflow,
  heat/noise. Bound optional host work and abstain, never grant
  capability or violate exactness.

Future separately authorized sequence:

1. Freeze legal routes and checkpoints; independently qualify
   all representations on same supported SIC semantics. No model.
2. Offline **preregister** features, train/validation split, host,
   candidate versions, paired measurement protocol, objective and
   rejection criteria before new measurements. Train on subset of
   shapes/sessions; hold out unseen manuscripts, branch-heavy,
   wide/refusal, differing sizes and mixed eligible populations,
   independent sessions and host. No final holdout tuning.
3. Research-only **shadow recommendations** first, with no effect
   on actual route. Record prediction, abstention and true costs
   on separately executed equivalent witnesses. Qualify actual
   model overhead, including noise and instrumentation separately.
4. Separate review before explicit opt-in experimental controller.
   Compare exact maintained reference, independent candidates and
   identical-code controls. Include prepared, fresh, actual batches,
   startup, short/uneligible/mixed, memory, concurrency, cancellation,
   refusal and actual overhead of every additional optimization or
   declined proof. Replicate on real Fold and Linux; preserve
   unfavorable outcomes; no production adoption.
5. Future automatic production selection requires explicit Creator
   authorization, full qualification and independently repeated
   real gain beyond same-code noise, with preregistered false-choice/
   regret budget, material noninferiority allowance and bounded
   host resource use. No numeric deployment thresholds established
   now. Reject on any obligation mismatch, unverified proof,
   missing exact fallback, material fresh regression, inadequate
   held-out support, unbounded model costs, or failed replication.

Measure absolute total latency, paired ratios, per-session behavior,
candidate-only, complete-route performance, predictive errors and
abstention coverage, realized regret vs actual alternative,
model/preparation overhead, retained/transient memory and resource
use. Existing explicit maintained semantics take precedence.

## Established technique comparison and limits

Feedback-directed optimization and runtime compilation tradeoffs are
well-established, e.g. Arnold/Fink/Grove/Hind/Sweeney
[Adaptive optimization in the Jalapeño JVM](https://research.ibm.com/publications/adaptive-optimization-in-the-jalapeno-jvm--2)
describes statistical sampling and adaptive multi-level optimization.
Independent per-translation validation rather than one universal
compiler correctness proof is also established, e.g.
Pnueli/Siegel/Shtrichman
[Translation Validation for Synchronous Languages](https://cs.nyu.edu/home/people/in_memoriam/pnueli/transval-icalp98.html).
These inform separating an economic decision from semantic authority;
not a claim of implementation equivalence or novelty. No native
generation, runtime recompilation or deoptimization implemented.

Evidence remains synthetic bounded INTEGER subset, fixed repeated
arguments, two sessions on Linux and owner-reported Fold (same
Go1.26.4 PGO-off candidate). Mixed applications, energy, physical
memory RSS, future controller overhead, universal language
performance and generalized crossovers are not established.
Keep explicit route selection, existing default, verified exact
fallback and independent proof. R.4d.0 provides a testable strategy
direction and actual counterexamples to naive amortization.
