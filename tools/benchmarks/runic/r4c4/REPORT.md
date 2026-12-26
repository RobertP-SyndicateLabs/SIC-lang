# R.4c.4 — independently verified conditional explicit-slot arithmetic

**Research-only experiment.** Maintained authority Integration I
`e8c118f2e8ffba2c1f664214bd94b00d08883cb2`; research precondition
`e1a55ea3971de21eb96cf18fd06c97f2967ee2d3`. No source grammar,
maintained source, public route, native lowering, candidate automatic
selection or integration change. R.4c.2 and R.4c.3 are not used here.

## Authority and mechanics

The four independently measured routes use the same merged canonical
invocation and original full admission:

- A: unchanged generic numeric evaluator.
- B: exact R.3c.2 conditional stack candidate, checkpoint
  `3aea7c3b7302ee37345fd9366bcda3e24024c9f5`. The R.3c.1a and R.3c.0
  authority/checker/supplier are loaded from pinned historical commits.
- C: exact R.4c.1 explicit-slot candidate, same original generic exact
  arithmetic, 8-byte one-PC-per-operation retained stream.
- D: independently checked conditional explicit-slot candidate.

D first performs the full generic private source admission (CHECK, lowering,
independent regeneration and exact comparison, independent source fidelity,
structural/cycle validation, private ownership). It produces and independently
checks an ordinary explicit projection using frozen R.4c.0. This exact verified
projection is fallback for every invocation, not a source restriction.

The conditional premise is a private research hypothesis. The proposed
slot-specialization producer maps the arithmetic opcode substitutions from the
existing supplier onto the existing explicit operands. Install copies the
**actual submitted** record stream and guard premise before verifying them.
It independently normalizes the four special kinds, rechecks the normalized
actual slot records against every original source operand, destination,
branch and flow state. Next it lifts the actual opcode substitutions into
the exact original admitted numeric stream for the frozen independent
conditional mathematical checker (which checks source/WORK, exact fields,
every reachable control-flow edge, finite operands and finite signed-int64
result at each actual substituted PC). The producer's claims are never the
checker. The original exact source/provenance/constant metadata is shared
privately; generic/lift/normalization/proof are transient only. Both D streams
are independently owned 8-byte records. It retains an extra 8-byte record
stream only where at least one proof exists; otherwise C fallback alone.

The existing exact R.3c.2 guard runs once on actual typed immutable arguments
after normal source/invocation obligations and before body effects. Outside,
wide, unknown/invalid premise or zero eligible substitutions select C before
body effects. All originally valid SIC inputs remain accepted or refused by
the original governed semantics. No per-op proof checks or eligibility
branches. The new executor is an exact R.4c.1 evaluator copy with four private
machine-width arithmetic cases (24 negation, 25 addition, 26 subtraction,
27 multiplication). Helpers, source spans, charges, polls, mutation checkpoint,
return publication and generic exact operations remain. Actual slot fields are
used for each input and destination; only proof-verified normalized int64
values enter these forms. Same scratch ownership and logically expired
temporaries as C; no claim of immediate physical clearing of dead references.

Overlay scripts build A/B/C/D in one same-toolchain binary; only the private
dispatch wrapper is extended once before body selection. A-noise and C-noise
are identical-code routes; each preparation calls the same underlying function
for its route. No maintained-code modifications survive this disposable
overlay. The generic and existing candidate evaluator source files compare
byte-for-byte with pinned references after gofmt.

## Qualification

Full trace-free fingerprint/API compares canonical and all four actual routes
for 28,945 historical prefix cases (60 manuscript shapes, 3 argument pairs
including outside-domain), 4,096 boundary prefix cases, signed endpoints,
zero, promotion/demotion, ceiling, wide values, mutation and back edges,
authorization/refusal/cancellation order. Explicit trace-only build separately
compares 28,945 ordered logical-PC, bind/read-before/commit/clear/last-state
snapshots and all 6,157 pinned CLQ2b oracle rows incl last committed parameters
and fresh-local bind/expiry. All original 23 opcodes and all 4 specialized
opcodes execute in the trace; their semantic PC kinds normalize only in
comparison, with actual dispatch mask checked separately.

152 altered slot/identity/size/domain/certificate/flow controls, unsupported
typed guard inputs, public invalid/cancel API comparison, ownership and
unknown-premise fallback. 128 mixed concurrent calls, 32 independent
preparations. 24 independent arbitrary-precision concrete witnesses:
230,952 visited PCs, 14,631 dynamic arithmetic occurrences of which 9,933
specialized. Six standard workload shapes at 512 have the same static and
weighted proof coverage as R.3c.2. Proof coverage is conditional on that
specific finite premise and not a general prediction. Tested hypothesis
a ∈ [-10,10000], b ∈ [0,10000], plus exact signed endpoint alternatives.
Full regression/vet/focused race, exact sourced live cancellation inside
and outside 12/12. One initial scratch diagnostic registry mismatch was
preserved, corrected only in disposable metadata; production source and
semantic contract unchanged. D-only guard omission is a deliberate runtime
negative, with B still properly guarded.

The D-only guard removal actually failed at route 3, signed-boundary input:
correct canonical result -27670116110564327413, unguarded result
-9223372036854775797, with identical step/poll counts. The exact numerical
error, not a compile/refusal artifact, was detected, and the guarded source
was restored before building the benchmark binary. Actual metrics include
all 27 opcodes in the trace dispatch mask and exact checked site parity
with B. The 60 shapes contained 419 arithmetic sites, 394 verified
conditional sites across 57 plans. No unknown/invalid premise gives
specialized authority.

## Measurement protocol

AMD EPYC 9V74 Linux AMD64, Go 1.26.4, PGO off, GOMAXPROCS=1. Each session
pinned to CPU 0 or 1 and conducted alone (all other candidate profiling and
timing completed or suspended). Six routes: A/B/C/D/A-noise/C-noise.
Position rotated over six slots, reverse order in session 2; first block
per cell/CPU excluded. Six retained pairs per session, 12 total.
Primary 73 cells at target 12 ms; longer confirmation 20 cells at target
45 ms; repeat batches 12 cells at target 18 ms. Prepared, complete fresh,
admission-only and actual batches all check independent mathematical
answers/refusals (full fingerprints outside timing, correct API results
inside); no instrumentation in timed evaluator. No trace, proof oracle,
or external source processing beyond real required admission in timing.
Both inside-domain and outside-domain controls must remain equivalent;
prepared measurements include the actual once-only eligibility guard.

- Primary 6,132 observations, 5,256 retained (73 cells).
- Longer focus 1,680 observations, 1,440 retained (20 cells).
- Actual batch 1,008 observations, 864 retained (12 cells).
- Guard-only 80 observations, 64 retained.
- **Total 8,900 timed observations, 7,624 retained**, plus 48 memory trials.
- Raw oversized text sessions split into exact line-boundary chunks (concatenate
  in lexical order for original byte sequence). All warmups retained as raw.

Proof-weighted coverage: standard six shapes at 512 collectively
7,168/11,264 arithmetic visits independently proven conditionally
(63.64%); all eight shapes, 24 concrete witnesses, 9,933/14,631 (67.89%).
Wide-out and counter-out timing shapes deliberately fail the guard and
run C, not specialized operations.

## Results

All tables are paired median time ratios (numerator slower / denominator
faster when above 1). Across cells, aggregate is median of each cell's
paired median rather than ratio of aggregated absolute medians.
Ratios compare D against A/B/C and identical-code controls; the interaction
metric B*C/(A*D) compares measured D with the independent multiplicative
prediction B*C/A on the same paired observation. It is descriptive, not
causal allocation of time or a performance guarantee.

| Campaign / phase | A/D | B/D | C/D | A-noise/D | C-noise/D | Interaction |
|---|---:|---:|---:|---:|---:|---:|
| Primary prepared | 1.047 | 1.036 | 1.056 | 1.072 | 1.066 | 1.014 |
| Primary fresh | 0.880 | 1.000 | 0.891 | 0.861 | 0.886 | 1.036 |
| Primary prepare | 0.665 | 0.936 | 0.731 | 0.678 | 0.684 | 0.967 |
| Focus prepared | 1.148 | 1.075 | 1.129 | 1.143 | 1.146 | 1.042 |
| Focus fresh | 0.972 | 1.018 | 0.943 | 0.939 | 0.957 | 1.061 |
| Focus prepare | 0.640 | 0.949 | 0.664 | 0.682 | 0.680 | 1.000 |
| Actual repeat batch | 1.064 | 1.083 | 1.082 | 1.076 | 1.113 | 1.094 |

Focus prepared D won 69/96 against A, 65/96 against B, 71/96 against C,
74/96 against A-noise and 77/96 against C-noise. The primary prepared wins
against C and C-noise were 245/372 and 256/372. Focus fresh wins against
C and C-noise were 47/96 and 46/96; prepare 2/48 and 3/48. Identical-code
A/A-noise and C/C-noise focal prepared medians were 0.985x and 0.959x,
showing nontrivial variance. Do not infer small universal improvements.

### Sustained prepared execution and interaction

| Workload | Primary C/D | Focus C/D | Focus C-noise/D | Focus C/D s1 / s2 | Focus C wins | Focus interaction |
|---|---:|---:|---:|---:|---:|---:|
| Counter 512 | 1.111 | 1.183 | 1.078 | 1.205 / 1.164 | 11/12 | 1.233 |
| Counter 10k | 1.143 | 1.147 | 1.236 | 1.208 / 1.145 | 11/12 | 1.032 |
| Dense 512 | 1.098 | 1.128 | 1.199 | 1.176 / 1.097 | 10/12 | 1.052 |
| Dense 10k | 1.160 | 1.115 | 1.182 | 1.073 / 1.246 | 9/12 | 1.017 |
| Nested 512 | 1.186 | 1.217 | 1.130 | 1.150 / 1.329 | 12/12 | 1.163 |
| Nested 10k | 1.156 | 1.129 | 1.162 | 1.126 / 1.136 | 10/12 | 1.170 |
| Wide-out 512 | 1.014 | 0.915 | 1.002 | 0.894 / 0.915 | 3/12 | 0.791 |
| Wide-out 10k | 0.983 | 0.953 | 1.072 | 0.953 / 1.044 | 5/12 | 1.017 |

All six in-domain counter/dense/nested cells favored D vs C in both
sessions and both campaigns. C-noise also favored D in both primary
sessions and eleven of twelve session medians in focus (dense10k
session 2 = 0.971x). No stable wide-out improvement: D falls back to C
and its guard/metadata cost. That is a useful control, not a specialization
win. In focus, nested512 D is 1.227x faster than B and 1.189x faster
than A; prepared nested10k 1.091x vs B and 1.090x vs A. Interaction
is larger for measured nested prepared cells (1.163x/1.170x focus),
but noise and changing absolute path/assembly means no general claim
of algorithmic synergy. Scope: reproducible prepared performance on
the three eligible shapes, not language-wide speed.

### Complete fresh and actual reuse batches

| Workload | Primary fresh C/D | Focus fresh C/D | Focus fresh C-noise/D | Focus fresh A/D |
|---|---:|---:|---:|---:|
| Counter 512 | 0.864 | 0.837 | 0.835 | 0.879 |
| Counter 10k | 1.155 | 1.012 | 1.128 | 1.052 |
| Dense 512 | 0.832 | 0.866 | 0.893 | 0.875 |
| Dense 10k | 1.200 | 1.058 | 1.192 | 1.198 |
| Nested 512 | 0.915 | 0.875 | 0.873 | 0.909 |
| Nested 10k | 1.164 | 1.127 | 1.137 | 1.148 |
| Wide-out 512 | 0.873 | 0.812 | 0.889 | 0.797 |
| Wide-out 10k | 0.926 | 1.045 | 1.021 | 1.035 |

Nested10k fresh is especially promising: primary C/D 11/12 wins, C-noise/D
10/12; focus C/D 10/12, C-noise/D 9/12; both session medians favored D
in both campaigns. Dense10k similarly favorable vs C in both session
medians; results at small 512 bodies generally lose admission costs.
Counter10k session reversals and wide-out reversals caution against
universal automatic candidate selection. Compare actual batches of one
new admission plus N independent API invocations at workload size 512:

| shape | C/D N=1 | N=4 | N=16 | N=64 | C-noise/D N=64 |
|---|---:|---:|---:|---:|---:|
| Counter | 0.943 | 0.978 | 1.014 | 1.119 | 1.100 |
| Dense | 0.922 | 0.937 | 1.149 | 1.109 | 1.126 |
| Nested | 1.065 | 1.099 | 1.137 | 1.177 | 1.203 |

Actual batch behavior is noisy/non-monotonic; do not assert a universal
crossover threshold. At nested64, D wins 12/12 versus C and 9/12 versus
C-noise with both session medians favorable. Dense16 both favorable;
dense64 C-noise session one is 0.988x. Counter64 both session medians
favorable against both C and C-noise.

### Preparation, guard, footprint

Focal preparation medians (µs and D allocation traffic; exact paired
ratios in CSV, not ratios of these medians):

| Shape | A µs | B µs | C µs | D µs | C allocs | D allocs | C bytes | D bytes |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| Counter | 112.08 | 154.11 | 132.80 | 159.56 | 296 | 547 | 89,316 | 114,133 |
| Dense | 264.56 | 451.27 | 295.17 | 472.56 | 715 | 1,417 | 229,403 | 318,809 |
| Nested | 313.65 | 516.30 | 284.91 | 553.90 | 771 | 1,600 | 254,269 | 369,747 |
| Wide-out | 142.93 | 211.26 | 154.27 | 205.32 | 402 | 768 | 153,463 | 194,489 |

Focal 512 prepared A/B/C/D allocation counts and bytes are equal:
counter 9/851, dense 9/920, nested 9/947; wide-out 3,093/224,107
(all four routes). Guard-only 4.912 ns inside (identical-code 4.777 ns),
3.471 ns outside, 3.465 ns wide; zero allocations for every measured guard
lane. Machine evaluator body bytes: A 5,061, B 5,904, C 4,453, D 5,125;
D expands C by 672 B and remains smaller than B by 779 B. No claim of
reduced executable footprint for all combined routes (same test binary).

Forced-GC observed retained heap per independent private plan, 128 plans
per batch, three trials per shape/route. D falls below B, but adds a
second compact stream and guard compared with C.

| Shape | A retained B | B retained B | C retained B | D retained B | D no-GC batch-end B | D record B |
|---|---:|---:|---:|---:|---:|---:|
| Counter | 6,406 | 7,254 | 6,118 | 6,678 | 114,129 | 576 |
| Dense | 18,726 | 21,046 | 17,702 | 18,998 | 318,793 | 2,048 |
| Nested | 19,398 | 21,718 | 18,374 | 19,670 | 369,729 | 2,048 |
| Wide | 8,998 | 10,166 | 8,550 | 9,270 | 194,481 | 896 |

Note 7.9–9.7% lower retained heap than B, 7.0–9.2% higher than C. The
no-GC value is batch-end HeapAlloc delta per admitted plan with GC disabled,
an upper held allocation-traffic observation, **not actual peak memory**:
it includes transient garbage accumulated across all 128 admissions and
cannot describe peak live per-plan memory or process RSS. Hardware peak
RSS/physical memory counters were not collected for this isolated in-process
experiment. Exact record capacity and domain bytes are separately recorded;
domain 32 B for both proof variants. Transient footprint and prep remain
important weaknesses, despite the sustained execution improvement.

## Disposition

**Preserve as correctness-qualified promising conditional explicit-slot
research candidate** for repeated or long admitted finite-domain workloads.
There is meaningful Linux replication for prepared eligible counter,
dense and nested shapes and fresh nested10k, not a general fresh performance
win. No automatic path selection, combination with latest direct producer
or movement candidate, adoption, production integration, new op families
or main change. Meaningful scoped improvement warrants physical Fold
qualification of this exact candidate before any adoption deliberation.
An owner-runnable pinned-source native Android ARM64 procedure is provided
in fold.sh; it was not run on a physical device here. Android race
unavailable in this procedure, Linux focused race passed. Independent GPT
review and creator authorization remain necessary for further integration.
