# R.3b.1 — direct intrinsic numeric execution

Experimental research only on dot/optimizations. No production source
or prior research modifications. Pinned R.3b.0 bc077cdb9839a5d424e90dcef1e07fd6ae37162d
(tree 082174fb2b06217063833e2578f9c6115d2bbc93); canonical ef70e8d,
R.2b 1a4ed00, R.2c ee68a41. Main remains 391e294fb69601335d55c3451f3d49e74247a17c.
No span/constant pooling, fact analysis, specialized arithmetic, direct
compact lowering, verifier change, fusion, register or native target.

## Representation and execution

The R.3b.0 private stream and admission implementation are copied from the
exact reviewed checkpoint unchanged. Its independently enumerated numeric
decoder sees the actual private snapshot. Existing CHECK and exact
regeneration compare decoded actual meaning, then independent source
fidelity and structural/cycle audit inspect it. Temporary generic
representations are discarded after admission. No weakening, no new
admission route, no candidate effects before verification.

The new candidate body receives only *r3bPrivate, not r1Prepared.
It directly fetches the 16-byte record and the exact per-PC Span ID
and typed constant. Numeric case labels correspond to existing semantic
operations, two-stage switch for arithmetic preserved. No decoding,
string-backed generic plan, duplicate execution projection, runtime
eligibility specialization, or alternate arithmetic in the candidate
body. Header, scope range and backward/forward target conversions are
safe within independently checked admission bounds. Candidate still
reads ordinary parameters at the canonical invocation frame boundary,
allocates fresh slot and operand stacks, and uses unchanged exact integer
helpers, slot liveness, mutation gate, failure diagnostics, ordered
lifetime checks, historical and value publication, and return/capture
wrapper. Original numeric schema remains internal and nonserialized.

## Independent executable correspondence

The unchanged historic tests ran in a trace-only overlay. The original
test adapter attaches a separately admitted compact object at successful
preparation; on every original Runic research invocation it runs the
unchanged original, then numeric, and compares exact fingerprints and
ordered slot traces. Existing canonical/reference assertions and independent
math, mutation, liveness/capture oracles still execute. No canonical or
reference evaluator behavior changed; this test-only wrapper retains both
objects for differential comparison, not for candidate execution. The
timing overlay does not contain replay fields or trace instrumentation.

- Entire applicable historical `TestRunicR1` suite passed, including source
  and plan identity, original canonical-v-Runic assertions, all comparisons
  and arithmetic, cancellation/resource prefix comparisons, branch
  continuation, scope and mutation, loop guards including terminating false,
  empty refusal, early return, interrupted local establishment, wide
  intermediate refusal, caller capture and observation/raw/protected
  ineligibility. **9,836** historical numeric/reference invocations matched
  exact fingerprint and ordered slot traces.
- **22,720** additional direct canonical/reference/numeric comparisons
  over all 60 R.3b.0 checked shapes at bounded budget/cancellation
  prefixes. **260** more promotion/demotion, signed and maximum-width
  refusal prefix checks; independent big.Int intermediate/result oracle,
  shared input values unchanged. Both successful and aborted mutation
  traces retain last committed values. Detailed fingerprints include full
  diagnostic code/cause/type/source/span, steps, polls, call restoration,
  observed output, publication and mutation order.
- **256** concurrent numeric invocations, mutation of submitted compact
  arrays/position/wide constant after admission, independently retained
  wide literals and enclosing binding results passed. The existing
  historical concurrency tests also replay numeric execution.
- R.3b.0 admission requalified: 60 source fixtures, 23 operation kinds,
  30,852 format + 12,237 well-formed semantic controls rejected;
  independent fidelity rejected all 12,237 while structural-only allowed
  1,494, so exact regeneration and both audits remain essential.
  2,410 extra malformed controls, 62 stale/cross-source controls, original
  slot/PC and magnitude boundaries, source classification, private
  concurrent admission. Original source and R.3b.0 candidate files remain
  intact. These control counts aren't additional unique adversarial proofs.

The corpus directly tests numerical meaning, not merely encoder/decoder
round-trip. Every candidate value/diagnostic and trace is compared using
the source-defined canonical execution and reference, not a decoder-only
oracle. No claim of arbitrary full-language equivalence. A separate trace-only coverage replay executed 23/23 numeric kinds (mask 0x7fffff); it repeats the direct prefix suite, not 22,720 additional independent cases. Focused Linux race passed historical and numeric concurrent execution and private admission. Logs retained in results.
Clean maintained canonical, CLI, compiler and diagnostic registry suite plus vet passed at pinned ef70e8d. Native Fold not run.

## Timing and memory boundaries

Linux AMD64, AMD EPYC 9V74, Go 1.26.4, PGO off, GOMAXPROCS=1. Two sequential
allowed-CPU sessions. Trace-free prepared and full fresh in-process WORK
lanes include identical independent expected-value/step/refusal/restored-call
assertions. Fresh canonical CHECK+execution; original full CHECK/lower,
exact regeneration/fidelity/structural/private prep+execution; numeric
same R.3b.0 admission (including encode, private copy, independent decode)
plus direct execution. No hidden shadow-prequalified lane. Nothing is a
fresh OS process or CLI measurement. Allocation bytes/count not peak heap.

All three lanes per boundary receive every one of the six permutations
after a discarded warmup, in each of two sessions. Separate reference-v-
itself noise control: all three labels run original Runic; don't subtract
noise or use it as a universal correction. Matrix and longer preselected
focus separate. Paired ratios >1 favor alternative; intervals from paired
block bootstrap stratified within session, not proof of population effects.

## Primary route results

29 cells, seven workload shapes at 0/512/10,000 iterations plus
counter/nested at 25/100/200/300. Two boundaries, 2,436 raw rows;
12 retained pairs per cell/contrast. Ratios original Runic / numeric.

| Workload | Prepared 512 | Fresh 512 | Prepared 10k | Fresh 10k |
|---|---:|---:|---:|---:|
| counter | 1.064x | 0.995x | 1.024x | 1.039x |
| accum | 1.030x | 0.956x | 1.064x | 1.051x |
| conditional | 1.001x | 1.028x | 1.039x | 1.027x |
| local | 1.018x | 1.051x | 0.954x | 0.989x |
| nested | 1.092x | 0.993x | 1.065x | 1.052x |
| wide | 1.010x | 1.011x | 1.020x | 1.020x |
| empty-refusal | 0.965x | 0.999x | 1.000x | 1.047x |

Across all 29 cells numeric prepared won 204/348 pairs, median of cell
ratios 1.015x, and only 12/29 had favorable medians in both sessions.
Numeric fresh won 169/348, median cell ratio 0.993x, only 7/29 favorable
both sessions. Equal prepared allocation counts in every cell; 7 more
allocations on full fresh due to R.3b.0 preparation. Prepared local10k
ratio 0.954x (2/12, session medians 0.962 and 0.913), so smaller fetch
does not assure universal benefit. Fresh zero-iteration local/conditional
ratios 0.901/0.937, a meaningful preparation concern. No claim of broad
superiority or exact crossover threshold.

### Canonical crossover

Ratios canonical fresh / original and canonical fresh / numeric.
Both Runic variants include every preparation cost.

| Workload | Iterations | Original vs canonical | Numeric vs canonical | Numeric wins / 12 |
|---|---:|---:|---:|---:|
| counter | 0 | 0.270x | 0.271x | 0 |
| counter | 25 | 0.498x | 0.497x | 0 |
| counter | 100 | 0.931x | 0.891x | 1 |
| counter | 200 | 1.360x | 1.347x | 12 |
| counter | 300 | 1.649x | 1.693x | 12 |
| counter | 512 | 1.913x | 1.897x | 12 |
| counter | 10000 | 3.102x | 3.136x | 12 |
| nested | 0 | 0.221x | 0.207x | 0 |
| nested | 25 | 1.187x | 1.165x | 11 |
| nested | 100 | 2.457x | 2.416x | 12 |
| nested | 200 | 3.073x | 3.090x | 12 |
| nested | 300 | 3.440x | 3.292x | 12 |
| nested | 512 | 3.835x | 3.807x | 12 |
| nested | 10000 | 4.684x | 5.025x | 12 |

Both versions favor canonical for small counter workloads. At 200
counter iterations, both Runic variants won 12/12; at 25 nested outer
iterations both won 11/12. Numeric retains the already established
Runic advantage, including 5.025x at nested10k fresh in this matrix
(original 4.684x), and 4.755x in the longer focus (original 4.502x),
12/12 wins against canonical in both stages. This does not establish a reproducibly earlier
crossover attributable to the numeric representation. These are in-process
WORKs, not other programming languages, no extrapolation to the policy
workload or later RuneCode/native compilers.

### Noise and longer replication

All reference-v-reference noise labels use exactly the original Runic path.
For the original-labeled vs numeric-labeled contrast, identical wide512
prepared gives 1.067x pooled (8/12 wins, session medians 1.011/1.086).
Counter512 fresh placebo 1.013x, counter10k prepared 0.996x. Small
apparent gains can occur even in a genuinely identical implementation.
No fixed noise subtraction; inspect session splits and longer replication.

Separate focus: preselected counter/nested/wide at 512 and 10,000,
target 50ms, 504 raw rows, 12 retained pairs per cell/boundary.
These are not pooled with the primary matrix.

| Workload | Iterations | Prepared ratio (wins/12) | Fresh ratio (wins/12) |
|---|---:|---:|---:|
| counter | 512 | 1.070x (8) | 1.108x (9) |
| counter | 10000 | 0.984x (6) | 0.997x (6) |
| nested | 512 | 1.074x (9) | 1.010x (7) |
| nested | 10000 | 1.044x (9) | 1.040x (11) |
| wide | 512 | 1.040x (10) | 1.004x (6) |
| wide | 10000 | 1.106x (10) | 1.042x (9) |

The best replicated full-route finding is nested10k: 1.052x matrix
(10/12, session medians 1.106/1.047), 1.040x focus (11/12,
1.078/1.020). Both intervals positive in these samples; 4.0–5.2%
throughput increase, not a claim of 5x further gain. Prepared counter512
1.064x matrix (12/12) and 1.070x focus (8/12), both session medians
favorable; focus interval crosses parity and no universal causal claim.
Nested512 prepared 1.092x/1.074x, both session medians favorable, but
intervals permit noise. Fresh counter512 focus 1.108x but primary
0.995x, so not replicated. Wide10k prepared focus 1.106x, session
medians 1.008 and 1.280 (large host variation) vs matrix 1.020x.
Neither those results nor the isolated matrix accumulation win justify
universal adoption. The no-regression screen is not satisfied at every
ordinary/full-fresh cell. A smaller record is not automatically a faster
whole route.

## CPU attribution and generated code

Separate 1.5-second trace-free prepared profiles at 10,000 iterations.
These are samples from different numbers of completed oracle-verified
calls, not paired time ratios. Sample flat milliseconds on source fetch/
switch lines (compiler line assignment can move work):

| Workload | Calls original / numeric | Original op+span fetch ms | Numeric op fetch ms | Numeric dependent span fetch ms | Outer switch old / new ms |
|---|---:|---:|---:|---:|---:|
| counter | 707/696 | 370 | 70 | 650 | 110/10 |
| accum | 432/464 | 340 | 30 | 490 | 90/50 |
| conditional | 320/350 | 350 | 60 | 480 | 120/40 |
| local | 275/257 | 330 | 70 | 510 | 100/10 |
| nested | 65/74 | 370 | 30 | 530 | 110/60 |
| wide | 205/225 | 230 | 10 | 330 | 50/30 |
| empty-refusal | 1408/1445 | 450 | 30 | 640 | 100/40 |

Numeric fetch and switch are cheaper at the sampled lines, but the
candidate's explicit span-ID lookup now takes substantial samples.
Total fetch-line samples do not improve uniformly. Neither source-line
profile attribution nor differing completed-call counts proves causal
latency. However there is a concrete follow-on hypothesis: R.3b.0 already
requires span ID == PC, so a separately reviewed direct PC-index span
access could remove a dependent load without eliminating provenance or
checks. Lazy exact span access and pooling are distinct hypotheses.
Never remove a span required on charge, cancellation, mutation or refusal.
Do not introduce these changes in R.3b.1.

Actual timing binary disassembly: original operation indexing scales PC
by 48 and copies three 16-byte chunks. The original string switch already
uses a jump table on string length plus comparisons, not a naive linear
chain. Numeric record indexing shifts by 4 (16 bytes), copies one
16-byte chunk, then obtains Span ID from the fetched record, checks
span bounds, scales by 48 and copies the unchanged three chunks.
Numeric outer switch loads uint16 kind, bounds-checks the case range
and uses an indexed indirect jump (e.g. JMP 0(R12)(R13*8)).
Shared exact arithmetic and governance helper calls remain. The extra
dependent span index is observable in the generated code; no speculation
about cache hit rates. perf executable unavailable in this environment,
and no reliable hardware cache-counter evidence was obtained.
See results/inspection for exact disassembly excerpts and capability note.

## Admission and memory replication

The R.3b.0 preparation code and 16-byte private layout are unchanged.
Separate measurement in the actual current trace-free timing build
replicates original/compact full admission, encode/decode/snapshot,
regenerate, fidelity and structural checks, with reference-v-reference
controls. 25ms phase targets, two sessions and all six full-prep orders.
64-plan post-GC retained heap and separate no-auto-GC unreclaimed
preparation high-water proxy (not true peak live memory, normal-GC peak
or RSS). No execution added to those probes.

| Workload | Original full prep us | Compact full prep us | Encode us | Decode us | Snapshot us | Regenerate us | Fidelity us | Structural us | Full admit us |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| counter | 66.97 | 67.58 | 0.71 | 1.08 | 0.51 | 28.20 | 1.55 | 14.45 | 48.46 |
| accum | 94.35 | 104.07 | 1.23 | 1.70 | 0.82 | 40.97 | 1.94 | 19.35 | 69.25 |
| conditional | 134.77 | 146.38 | 1.60 | 2.45 | 1.00 | 55.74 | 2.90 | 29.01 | 104.00 |
| local | 118.96 | 129.08 | 1.48 | 2.07 | 0.89 | 52.11 | 2.66 | 25.05 | 86.74 |
| nested | 208.64 | 222.73 | 2.57 | 3.79 | 1.50 | 83.37 | 4.41 | 45.69 | 143.83 |
| wide | 98.24 | 109.27 | 1.14 | 1.78 | 0.88 | 43.28 | 2.24 | 22.40 | 65.96 |
| empty | 46.41 | 48.25 | 0.50 | 0.66 | 0.34 | 22.44 | 0.74 | 7.24 | 32.01 |

Individual phases overlap and should not be added or subtracted. Full
admission includes all costs; retained heap reduction remains exact across
the same measured shapes as R.3b.0, because admitted layout and creation
are unchanged. Repeat with physically separate preparation batches:

| Workload | Original retained B | Numeric retained B | Reduction | Original no-GC prep B | Numeric no-GC prep B |
|---|---:|---:|---:|---:|---:|
| counter | 8,828 | 6,332 | 28.3% | 76,466 | 85,362 |
| accum | 12,252 | 8,668 | 29.3% | 123,506 | 136,946 |
| conditional | 17,211 | 11,579 | 32.7% | 152,626 | 170,674 |
| local | 16,924 | 11,292 | 33.3% | 152,306 | 169,586 |
| nested | 25,468 | 19,324 | 24.1% | 210,514 | 241,234 |
| wide | 12,508 | 8,924 | 28.7% | 134,162 | 147,602 |
| empty | 5,657 | 3,673 | 35.1% | 58,920 | 63,976 |

Measured backing-array payload/actual capacities and per-PC type sizes
also reproduce R.3b.0: original record 48 B, numeric 16 B; both
48 B spans and 16 B constant descriptors unpooled. Equal-length total
payload 112 -> 80 B/PC. Actual retained heap reduced 24–35%;
unreclaimed preparation heap increases about 9–15%. Prepared invocation
allocation counts unchanged in primary matrix; no changes to wide
arithmetic allocation. Smaller retained plans do not make temporary
verification free.

## Candidate disposition

**Direct-execution experimental feasibility: PASS; preserve candidate,
adoption deferred.** The full semantic differential tests, independent
admission and new dispatch evidence support feasibility. The original
Runic reference remains authoritative. Nested 10k fresh improvements
reproduce in the two independent measurement stages, and the retained
plan is substantially smaller. Nevertheless fresh preparation overhead,
mixed matrix, partial common-path regression and the explicit dependent
span access prevent dependable broad adoption. Do not combine deferred
arithmetic/verifier/operation-projection candidates or claim a universal
speed improvement.

The next separately authorized experiment should specifically determine
whether provenance access can avoid the dependent span-ID lookup (PC
identity already independently checked), then evaluate exact span and
constant pooling independently. Do not skip span/lifetime/charge checks
or rewrite admission prematurely. Retain all prior results; no automatic
progression or production integration. External language comparative
qualification remains a distinct future research campaign; none of
these timings establish Python, Go, C, Rust or other language standings.

Evidence inventory: 336 noise + 2,436 matrix + 504 focus = 3,276 execution
measurement rows; 980 preparation timing + 112 memory + 14 layout = 1,106
additional admission/memory records; total **4,382** raw records including
warmups. 14 source-level CPU profile reports, actual machine-code excerpts,
qualification and reproduction instructions. Profile sampling runs and
qualification checks are not counted as timing records.
