# R.4b — verified direct stack micro-block research

**Experimental candidate, never a default path.** Integration I baseline
`e8c118f2e8ffba2c1f664214bd94b00d08883cb2` (tree
`f78f1296a194f6fb205e61b4d47adcc7d8680825`), prior research
`3587268746a07ce6a481b511980490dcb7b20348`, R.4a design
`693979888207af54635741f94a1405ca23384c01`. All additions are isolated
research overlays and evidence. No maintained source or public encoding,
automatic dispatch, arithmetic specialization, register/native lowering,
fact analysis, or production adoption. This is the deliberately small
stack-block experiment, not a general typed basic-block or native compiler.

## Representation, authority and execution

The original immutable admitted 16-byte records, spans/constants indexed
by PC, checked source, exact regeneration, independent source fidelity
and structural/cycle audit remain intact. The research-only projection
adds a private one-byte tag per original PC: 0 marks an interior member,
1..23 directly name one original operation, 24..34 name eleven fixed
two/three-member ordered sequences. Every original operand, span, constant
and transfer target stays in the original admitted record at the original
PC, not in an unverified duplicate. The tag map does not grant authority.

The producer marks all possible control transfer targets and following
positions, greedily forms bounded straight-line groups only where there
is no interior entry, and never groups a control transfer or mutation
commit. The independent checker does **not** reuse producer patterns or
the producer algorithm: it independently expands each actual copied tag,
checks its ordered exact membership against every original admitted
opcode, rejects overlaps/missing/unknown/truncated heads, checks source
digest and WORK identity and validates every original target/fallthrough
boundary. Exact original source/operand/provenance verification and
stack/slot/cycle invariants are thus composed with full partition
correspondence. Noncanonical but exactly equivalent partitions (e.g.
singletons) are permitted and tested. A malformed numeric stream still
must fail original admission, even if its block map otherwise looks
valid. No source or plan verification is removed or replaced with a
trusted builder assertion.

The adapter uses a single invocation selection after normal authority,
frame and argument setup. A micro-block case directly performs the
original distinct logical operations in order: each call to charge,
lifetime check and historical publication uses its own original span.
Literal reads and slot accesses use their own original PC; no native
INTEGER narrowing or changed exact arithmetic. Control transfers,
mutation commit (including its original precommit cancellation gate),
arithmetic, scope invalidation and return retain original implementations.
No result is published from an aborted invocation, and no fallback after
effects. Runtime bounds checks remain. Fewer physical dispatches can
also reduce record/span access for grouped members whose original
operation does not use a span; this is an incidental consequence of
direct grouping, not an independent lazy-provenance policy or a claim
that every measured benefit is solely switch dispatch. One-copy map
installation is independently checked and selection is internal to the
scratch overlay; the privately admitted numeric plan is shared immutably.
Plan preparation is not cached across WORKs.

## Qualification (before timing)

- 23,226 complete canonical vs generic vs block fingerprints over all 60
  maintained historical fixtures, including paired public-style preview
  API parity, every bounded resource/cancellation prefix and competing
  cutoffs. Scope is the named INTEGER WORK subset. Additional 283 wide
  arithmetic/API comparisons and 70 nested literal prefix comparisons;
  invalid arguments, unsupported WORK/source, initially canceled context,
  signed promotion/demotion and 65,536-bit ceiling retained.
- 75,444 independent malformed map/stale identity/bounds controls rejected
  and 2,346 branch targets deliberately redirected into block interiors
  rejected by both the block checker and original source admission.
  Caller mutation of the submitted map after installation cannot change
  the admitted dispatch map. Original numeric format/semantic adversaries
  and other historical regression tests run in the complete scratch suite.
- Separate trace-only build matches 23,226 ordered live-slot observations
  (bind, mutation-before, commit, clear and actual exit snapshots,
  including aborted initialization/mutation) against generic executor.
  Independently replayed all 6,157 archived CLQ.2b witness outcome rows
  against each of the generic and block lanes, preserving exact projected
  steps, polls, refusal/cause/span, call-depth restoration, last committed
  parameter values, local birth and expiry. This uses the immutable
  historical dictionary-coded oracle, not new self-produced outcomes.
- Deliberate runtime negatives detected with the archived oracle: omit
  precommit lifetime check (ledger row 480, poll mismatch) and omit grouped
  charge (ledger row 30, poll and refusal location mismatch). No defective
  evaluator used for timing; original trace restored.
- All 23 original kinds observed dynamically, and all 11 distinct group
  tags exercised. Exact all-singleton alternative also matched generic
  ordered trace.
- 128 concurrent invocations (32 separately prepared), focused Linux
  race qualification passed. Real asynchronous contexts produced 12/12
  sourced cancellation refusals per lane, without returning results.
  This is a real in-process context cancellation test, not OS signal or
  Android reproduction. The trace build is not the timed binary.
- Full scratch Go regression and vet passed. One existing C1-R018 source
  reference occurs in the copied experimental evaluator; scratch-only
  diagnostic metadata reconciliation authenticated unchanged 53
  identities/families and semantic/recovery rules. Initial failed
  scratch generation recorded (an exact source-match assertion was
  narrowed to distinguish nested switch); no evaluator comparison was
  claimed before the corrected build passed.

The historical 33,197 R.3b.1a replay is not repeated verbatim in this
stage; the maintained subset's complete bounded prefix corpus, actual
slot trace and original independent CLQ witness rows above are the
explicit scope. No new Fold or second-host qualification.

## Actual dispatch measurements (instrumented, never timed)

| Success workload 10,000 | Original PC dispatches | Block dispatches | Reduction |
|---|---:|---:|---:|
| counter | 220,022 | 140,013 | 36.36% |
| accumulation | 320,027 | 200,016 | 37.50% |
| conditional | 440,027 | 270,016 | 38.64% |
| fresh-local | 510,027 | 310,016 | 39.22% |
| nested | 2,000,027 | 1,230,016 | 38.50% |
| wide | 360,027 | 220,016 | 38.89% |

The nested computation still charges 750,012 logical steps and polls
1,120,021 times. These are actual dispatch visit counts, not estimated
speedups or measurements of CPU cycles. Each logical operation remains
observable at its original checkpoint, even inside a block. Counts are
for completed success calls only.

## Timing protocol and decision criteria

Predeclared per R.4a: correctness exact; at least 10% favorable median in
two sustained ordinary workloads in each of two sessions, exceeding
identical-code placebo; no more than 5% fresh regression in sentinel
cases; no automatic selection. Linux AMD64, Go 1.26.4, GOMAXPROCS=1,
PGO off, sequential CPU 0/1 sessions; 4-lane rotated/reversed ordering
with original generic, trace-free blocks, identical-code generic noise,
canonical independently CHECKed comparator. Primary 49 cells (seven
shapes at 0,512,10k, prepared and fresh; an admission-only cell each).
Warmup block excluded, four retained rotations per cell/session.
Longer preselected focus (counter/nested, local at 512/10k, wide512),
two full retained rotations per session; no post-hoc selection. Timing
checks closed-form independently computed successful results and exact
canonical refusal at configured logical ceiling; empty workload n labels
1/512/10k step allowances, not finite iterations. Full fresh includes
canonical CHECK, lower, regeneration, private copy/decoding, independent
source/structural audit, block build/copy/check, actual invocation and
host result capture. Prepared excludes admission. Admission-only does
not execute. Canonical control is not a cross-language comparison.

All values are paired within-session ratios; intervals are exploratory
stratified bootstrap, not a confidence guarantee across hosts. Generic
main's private plan struct contains a dormant research slice in both
timing controls, and a common once-per-invocation route branch. Plan
payload overhead separately measured via actual byte capacity; forced-GC
retained estimates separate from allocation traffic and not peak memory.

## Performance results: dispatch reduction did not pay

All 3,400 raw observations (1,960 primary; 1,440 longer confirmation)
passed timing result/refusal oracle; 2,848 retained after prescribed
warmups. 42 separate forced-GC retention observations. Higher ratio
favors blocks (generic elapsed / block elapsed); values below 1 are
regressions. All numbers refer to this same merged-reference research
overlay, not historic cross-campaign ratios.

| Matrix | Phase | Cells | Median cell ratio | Identical generic/reference noise | Generic/block pair wins | Noise/block pair wins | Both session medians favor blocks |
|---|---|---:|---:|---:|---:|---:|---:|
| primary | prepared | 21 | 0.834x | 0.978x | 35/168 | 45/168 | 1/21 |
| primary | fresh | 21 | 0.902x | 0.981x | 48/168 | 52/168 | 2/21 |
| primary | prepare only | 7 | 0.964x | 0.940x | 24/56 | 30/56 | 2/7 |
| longer focus | prepared | 9 | 0.816x | 1.011x | 12/144 | 23/144 | 0/9 |
| longer focus | fresh | 9 | 0.876x | 0.985x | 29/144 | 26/144 | 1/9 |
| longer focus | prepare only | 2 | 0.942x | 1.002x | 13/32 | 9/32 | 0/2 |

| Primary workload | Prep. 512 | Fresh 512 | Prep. 10k | Fresh 10k |
|---|---:|---:|---:|---:|
| counter | 0.808x | 0.896x | 0.795x | 0.842x |
| accumulation | 0.882x | 1.023x | 0.912x | 0.944x |
| conditional | 0.702x | 0.856x | 0.676x | 0.836x |
| fresh-local | 0.775x | 0.776x | 0.717x | 0.744x |
| nested | 0.739x | 0.719x | 0.657x | 0.772x |
| wide | 0.898x | 0.823x | 0.840x | 0.902x |
| empty-refusal | 0.995x | 0.990x | 1.061x | 0.914x |

The empty-refusal prepared 10k median was favorable (1.061x; 1.061x
and 1.059x per session; identical-code control vs blocks 1.071x),
but insufficient for R.4a advancement. Fresh empty 10k was 0.914x.
No sustained ordinary workload met the positive paired threshold in
both sessions. The longer confirmation reproduces the regression,
including against the identical-code generic lane.

| Longer focus | Prepared ratio | Full fresh ratio | Prepared noise / blocks | Fresh noise / blocks |
|---|---:|---:|---:|---:|
| counter 512 | 0.873x | 0.897x | 0.917x | 0.920x |
| counter 10k | 0.848x | 0.880x | 0.812x | 0.814x |
| fresh-local 512 | 0.779x | 0.798x | 0.749x | 0.863x |
| fresh-local 10k | 0.739x | 0.781x | 0.729x | 0.748x |
| nested 512 | 0.702x | 0.799x | 0.684x | 0.832x |
| nested 10k | 0.678x | 0.732x | 0.685x | 0.701x |
| wide 512 | 0.816x | 0.876x | 0.880x | 0.874x |

Nested 10k fresh remains 4.537x faster than optimized canonical SIC
in the longer same-campaign measurement; generic remains preferable.
The longer nested prepared individual lane medians were 18.027 ms
generic and 27.307 ms blocks; fresh 20.535 ms and 27.249 ms. Paired
ratios are calculated per retained block and need not equal ratios of
individual lane medians. The prepared nested 10k ratio of 0.678x
represents about 47.5% additional elapsed time on paired medians, not
a 32.2% elapsed-time increase. Both sessions show the unfavorable
effect, and matched identical-code noise does not explain it.

No original member operation is omitted;
physical dispatch count alone is insufficient to predict throughput.
Static machine inspection of the actual trace-free benchmark binary
shows that both evaluators compile to indexed jump-table dispatch. The
generic evaluator body is 5,061 bytes; the block evaluator is 9,618
bytes (1.90x). Its duplicated check-call sites, extra map lookup and
larger body may increase instruction/data-cache and branch overhead.
These are plausible hypotheses, **not** causal measured CPU attribution.
No hardware counters or execution CPU profile are available for this
experiment, and code size is not a dynamic instruction count.

## Allocation and retained memory

Prepared invocation allocation counts are unchanged (e.g. nested 10k
9 allocations in each lane, measured primary and longer focus); slightly
variable allocated bytes reflect sampling/allocator effects. Full fresh
admission usually pays five extra allocations in this implementation
(four for the empty-refusal shape), including map builder/snapshot and
private plan wrappers. Longer admission-only:

| Workload | Generic median | Block median | Allocations generic → blocks | Allocated bytes generic → blocks |
|---|---:|---:|---:|---:|
| counter | 101.104 us | 115.194 us | 288 → 293 | 85,404 → 85,748 |
| nested | 279.892 us | 290.825 us | 763 → 768 | 241,284 → 241,868 |

Forced-GC retained heap: median delta per admitted plan across three
sequential trials of 128 fully retained independent plans per lane.
Original private plan structure in both lanes has the dormant research
slice; therefore these estimates measure the candidate increment over
the instrumented-layout generic control, not exact main-versus-block
absolute heap size. It is consistent with one retained map allocation
rounded to allocator capacity. Retained heap estimates and allocation
traffic are distinct; neither is peak memory.

| Shape | Generic B/plan | Blocks B/plan | Measured additional retained B (rounded) | Map backing capacity |
|---|---:|---:|---:|---:|
| counter | 6,374 | 6,422 | 48 | 48 B |
| accumulation | 8,710 | 8,774 | 64 | 64 B |
| conditional | 11,622 | 11,702 | 80 | 80 B |
| fresh-local | 11,334 | 11,414 | 80 | 80 B |
| nested | 19,366 | 19,494 | 128 | 128 B |
| wide | 8,966 | 9,030 | 64 | 64 B |
| empty | 3,717 | 3,741 | 24 | 24 B |

The block map does not replace the original numeric record storage.
No prepared scratch ownership or reference value representation was
altered. Full admission transient allocation traffic increased slightly;
peak transient or execution memory was not measured.

## Disposition

**Correctness-qualified within the tested scope; reject performance
adoption.** Preserve this negative candidate and all measurements.
The expected benefit from batching did not materialize: recurring
physical dispatches declined by 36–39% on the sustained matrix, but
latency worsened robustly across most workloads. The predeclared
R.4a advancement criteria failed. Do not combine this candidate with
arithmetic proofs, conditional specialization or alternative verification.
This is evidence against *this* micro-block implementation, not proof
that all block execution or explicit operand/register architecture is
inferior. Future separately authorized research could investigate actual
machine instruction/cache costs and whether a single authoritative
block encoding (no duplicate tag fetch) or explicit operand locations
avoids this observed tradeoff. Do not infer a future speedup.

Merged Integration I remains the maintained reference; no production
source or grammar changes. Native Fold qualification, broader governed
live application scope, external reproduction, and native emission
remain separate future research.
