# R.2d.4b — gated exact INTEGER specialization

**Experimental disposition: preserve, adoption deferred.** The gate does
remove the unconditional extra call, and the exact allocation reduction
survives. That is not enough to demonstrate uniformly improved execution,
or the required absence of material ordinary-path overhead.

## Scope and correctness

Pinned optimized canonical source: `ef70e8da56827e913befd8228362f090f64dc88d`.
Pinned evaluator and verification: `1a4ed00170bd39e31318bbae315ce1b9cc082498`.
Prior wrapper: `84ddcbd79328b132952226c24b5099883e17945c`. Main remains
`391e294fb69601335d55c3451f3d49e74247a17c`. Production source is unmodified.

The candidate differs from R.2d.4's evaluator only in ADD dispatch and the
function name. Exactly one wide operand admits execution-local scratch; both
small and both wide use the unchanged exact implementation directly. No width
threshold. No retained result is used as scratch. No other operation, resource
charge, lifetime poll, binding commitment, source span or verification changes.

Qualification in the unchanged research overlay:
* 2,425 input pairs, independent `big.Int.Add` mathematical oracle and
  original/wrapper/gated result comparison. All 68 limit refusals and 140
  retained candidate results matched; borrowed inputs untouched.
* 6,297 original-v-gated exact execution fingerprints including ordered slot
  traces, cancellation/budget prefixes, maximum-width mutation refusal and
  caller capture.
* 472 additional all-three-lane fingerprints for alternating widths and signs,
  promotion, demotion, interrupted mutation and budget/cancellation precedence.
* 256 concurrent/repeated invocations and 64 shared prepared literal/retained
  binding invocations passed; shared input and constants unchanged.
* Go vet passed; focused Linux race qualification passed (see results/race.txt).
* No native Android or whole-language qualification.

The actual primary timing binary's disassembly is retained in
[results/call-path.txt](results/call-path.txt). The original calls
`sicInteger.add` directly, R.2d.4 calls `r2d4Scratch.add`, and R.2d.4b
tests two width flags before the conditional call. The equal-width branch
targets the direct `sicInteger.add` call. The predicate itself is not free
(two tests, set flags, compare and jump in this particular AMD64 build).
The assembly establishes call structure, not causation of timing differences.

## Timing

Linux AMD64 EPYC 9V74, Go 1.26.4, PGO disabled, GOMAXPROCS=1. Two sequential
pinned sessions on CPUs 0 and 8. All six orders of three lanes occur once
per retained session/cell; block zero discarded. All comparisons are paired;
ratios above 1 favor the candidate. Confidence intervals are exploratory
stratified paired bootstrap within only two sessions. No selective pooling
of focus, primary matrix or crossover.

The reference-versus-itself experiment is especially revealing. Even though
all three labels executed exactly the same code, a wide512 prepared comparison
reported 1.063x (11/12 wins, both session medians favorable; interval 1.016–1.198).
Counter prepared reference-v-reference ratios ranged from 0.979 to 1.005
across label contrasts. Thus modest apparently repeatable speedups can arise
from host/order noise. Neither favorable medians nor this bootstrap alone
certify small improvements.

### Isolated arithmetic

60 ms repeated kernel, 504 raw rows, 12 paired observations per contrast/cell.

| Operand pattern | Original / wrapper | Original / gated | Gated wins vs original |
|---|---:|---:|---:|
| small | 0.842 | 0.921 | 3/12 |
| promotion | 1.051 | 0.995 | 6/12 |
| wide64-demote | 1.176 | 1.154 | 12/12 |
| wide65-mixed | 1.139 | 1.189 | 10/12 |
| wide128-mixed | 1.052 | 1.057 | 9/12 |
| wide1024-mixed | 1.102 | 1.032 | 8/12 |
| wide1024-negative | 1.079 | 0.970 | 5/12 |
| wide4096-mixed | 1.058 | 1.026 | 8/12 |
| wide65536-mixed | 1.015 | 1.038 | 6/12 |
| wide-wide | 0.962 | 1.054 | 7/12 |
| wide-cancel | 0.978 | 0.980 | 5/12 |
| wide-overflow | 1.019 | 0.954 | 5/12 |

Small direct addition remains an issue: the gate is 1.091x faster than the
old wrapper (9/12 wins, both session medians favorable) but only 0.921x
relative to the unchanged direct kernel (3/12 wins, approximately 8.6% more
time per op). Session medians 0.955 and 0.810. The gate therefore improved
the wrapper path but did not demonstrate parity with the reference. Small
kernel medians 6.04 ns original, 7.22 ns wrapper, 6.66 ns gated. Different
compiled loop layout can contribute; the gate's cost cannot be isolated
from these measurements. Both same-width paths have unchanged allocation
counts, while mixed-width cases retain one fewer allocation per addition.
There is no evidential basis for a width cutoff: maximum-width kernel timing
is noisy (1.038x, only 6/12 wins) and actual full invocation behavior differs.

### Focus replication and full route

Focus 60ms, 504 raw rows; matrix 35ms, 2,100 raw rows; two separate experiments.
Each tests execution-only and complete fresh in-process admission, separately.

| Workload | Focus prepared | Matrix prepared | Focus fresh | Matrix fresh |
|---|---:|---:|---:|---:|
| Counter 512 | 0.997 | 0.983 | 0.993 | 1.004 |
| Counter 10,000 | 1.000 | 0.957 | 1.003 | 1.040 |
| Wide 512 | 1.061 | 1.007 | 0.996 | 1.110 |
| Wide 10,000 | 1.040 | 1.032 | 1.089 | 1.006 |
| Negative wide 512 | 1.070 | 1.064 | 1.037 | 1.068 |
| Maximum-width 512 | 0.933 | 0.920 | 0.999 | 1.073 |

The negative wide prepared cell has favorable medians in both sessions of
both experiments (focus 10/12 wins, matrix 9/12). Positive wide 512 full
fresh wins 10/12 in the matrix, but only 6/12 in focus. Wide 10,000 fresh
is favorable in both experiments pooled but 9/12 then 6/12, and fresh
positive 512 is not consistently favorable. At the largest width prepared
medians are adverse in both experiments pooled. No broad reliable latency
claim. Focus ordinary counters are near neutral; the larger matrix exposes
some session medians below the 0.95 screening ratio (and the
isolated small path fails the screen). Do not adopt.

The matrix comprises 25 cells with 12 retained pairs each per boundary.

| Contrast | Prepared wins / 300 | Median of cell medians | Fresh wins / 300 | Median of cell medians |
|---|---:|---:|---:|---:|
| Original / wrapper | 138 | 0.991 | 166 | 1.013 |
| Original / gated | 159 | 1.003 | 177 | 1.012 |
| Wrapper / gated | 164 | 1.013 | 158 | 1.006 |

The gated candidate is favorable in both session medians for only 6/25
prepared and 13/25 fresh cells vs original. These aggregate summaries are
not a language-wide speedup. Read individual paired results in the CSV files.

### Exact allocation evidence

At 10,000 wide iterations original prepared 60,007 allocations, wrapper and
gated 40,009. Exact 19,998 fewer (33.33%). Fresh original 60,395 to 40,397.
At 512, prepared 3,079 to 2,057; fresh 3,465 to 2,443. Two setup allocations
remain in the reusable scratch path; no extra allocations in ordinary counter
(8 prepared, 288 fresh). Allocation volume reduction is much smaller than
allocation event reduction; physical memory footprint and energy unmeasured.

- Wide 512, prepared: 221,896 to 213,720 B/op.
- Wide 512, fresh: 356,074 to 347,897 B/op.
- Wide 10000, prepared: 4,320,717 to 4,160,736 B/op.
- Wide 10000, fresh: 4,455,028 to 4,295,044 B/op.

## Fresh in-process crossover against canonical

A separate four-lane timing build includes canonical CHECK and execution as
lane 3. 864 raw rows, 16 retained pairs/cell/contrast, balanced positions
over eight measured blocks in each session. The remaining three lanes pay
full admission costs. These are fresh WORKs, not operating-system processes.

| Workload | Iterations | Original Runic | Wrapper | Gated | Gated wins / 16 |
|---|---:|---:|---:|---:|---:|
| counter | 0 | 0.268 | 0.271 | 0.272 | 0 |
| counter | 25 | 0.462 | 0.501 | 0.484 | 1 |
| counter | 100 | 0.907 | 0.928 | 0.935 | 4 |
| counter | 200 | 1.272 | 1.216 | 1.184 | 13 |
| counter | 300 | 1.569 | 1.665 | 1.683 | 16 |
| counter | 512 | 1.868 | 2.048 | 1.841 | 15 |
| nested | 0 | 0.226 | 0.226 | 0.231 | 0 |
| nested | 25 | 1.142 | 1.147 | 1.194 | 16 |
| nested | 100 | 2.449 | 2.414 | 2.470 | 16 |
| nested | 200 | 3.298 | 3.004 | 3.041 | 16 |
| nested | 300 | 3.469 | 3.500 | 3.448 | 16 |
| nested | 512 | 3.654 | 3.571 | 3.804 | 16 |

Both original and gated counter are favorable at 200, all 16 pairs win at
300. Both nested paths are favorable at 25 (gated 16/16, original 13/16).
This reproduces the prior sampled crossover region, not a reliable earlier
crossover attributable to the gate. The original remains a strong baseline.
0-iteration costs are dominated by complete fresh admission.

**Raw data:** noise 168 + focus 504 + arithmetic kernel 504 + main matrix
2,100 + crossover 864 = **4,140 measurement records** including warmup.
Records are validated for key uniqueness, completeness, and balanced
positions. See the [results](results/) subdirectory and reproducer. Separate
stages are not pooled.

## Disposition

The specialization is semantically qualified within the experimental subset,
and eliminates the previously identified common-path extra function call.
Yet it still executes an eligibility branch for every addition. It preserves
a substantial mixed-width allocation reduction, but the ordinary kernel and
maximum-width prepared results do not meet the performance bar. Keep all
three research candidates separate and preserve the unchanged R.2b/R.2c
reference. No arbitrary width cutoff, combined candidate, or production
dispatch. The next design decision should consider how to make efficiency
intrinsic to the verified representation, or independently reduce owned
result storage traffic rather than introduce another broad run-time check.
