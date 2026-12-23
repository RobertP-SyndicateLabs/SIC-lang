# R.2d measure-only findings

Independent R.2c acceptance followed by 144 phase records, 720 crossover
records, and four trace-free prepared CPU/allocation profiles of unchanged
R.2b. Two sequential CPU-pinned Linux AMD64 sessions, 80ms per benchmark,
three non-warmup blocks per session. All measured execution oracles and
logical step counts passed. Profiled invocations separately checked the
same oracles. No runtime/evaluator/verification optimization yet.

## 1. Preparation cost

Medians (microseconds); these are overlapping, separately timed boundaries.

| Phase | Counter us | Nested us |
|---|---:|---:|
| Parse | 14.31 | 34.11 |
| Semantic validation, fresh parsed tree | 1.03 | 3.03 |
| Complete CHECK | 15.12 | 37.89 |
| Lower checked tree | 3.07 | 9.87 |
| Fresh regeneration + compare | 27.75 | 75.88 |
| Independent fidelity | 1.54 | 4.67 |
| Structural/cycle-state audit | 12.31 | 41.17 |
| Private constant preparation | 0.22 | 0.47 |
| Full verified preparation | 61.93 | 193.57 |

The two CHECK/lowering passes are expensive; exact regeneration is a current
mandatory safeguard, not an optimization target to bypass. Parse dominates
CHECK relative to semantic validation. Full preparation is variable (counter
56.8–140.6us, nested 183.0–310.3us), and independently timed phases do not
sum exactly. Structural audit is the largest separable non-regeneration
cost; it allocates 12,792 B / 123 allocations for counter and 54,904 B /
394 allocations for nested. It records immutable cycle states by allocating
and copying bool slices per reachable instruction. First isolated hypothesis:
represent live slots compactly with fixed-size bounded bitsets or contiguous
state storage while preserving exact joins, source provenance and cycle
invariants. Do not remove any audit. Full fresh admission must improve,
not just the isolated phase. This hypothesis has not been implemented.

## 2. Longer crossover replication

| Iterations | Counter full fresh paired speedup (wins/6) | Nested full fresh paired speedup (wins/6) |
|---:|---:|---:|
| 0 | 0.24x (0) | 0.23x (0) |
| 10 | 0.41x (0) | 0.68x (0) |
| 25 | 0.53x (0) | 1.15x (6) |
| 50 | 0.66x (0) | 1.72x (5) |
| 75 | 0.82x (0) | 2.04x (6) |
| 100 | 0.99x (1) | 2.43x (6) |
| 200 | 1.32x (5) | 3.11x (6) |
| 300 | 1.69x (6) | 3.17x (6) |
| 512 | 1.97x (5) | 3.68x (6) |

Nested 25 outer / 75 inner first sampled full-admission win, 6/6;
counter 200 first sampled both-session favorable median, 5/6, and 300
first 6/6. No universal crossover or exact threshold; compare measured
points only. At 512 both session medians favorable in both workloads.
The prior 512 R.2c nested 3.67x is replicated at 3.68x; counter 2.01x
replicates at 1.97x, one noisy pair lost. Exact numerical oracles remain.

## 3. Prepared CPU and wide allocation attribution

Three-second Linux profiles of unmodified R.2b with 10,000-iteration
workloads. Total samples 2.94–2.98 seconds each. The execute loop itself
accounts for 76.17%, 79.73%, 70.75%, 47.30% flat samples for counter,
fresh-local, nested, wide respectively. Within that loop, source line 128
loads the operation and span by value; sampled flat time is 810, 620,
710, 310ms respectively (roughly 27%, 21%, 24%, 10% total). Next switch
line 129 accounts for 190, 170, 190, 80ms. Source attribution is sampled
and compiler line mappings may combine several machine operations; this
is evidence for investigating compact private decoded operation records
and avoiding unconditional whole-record/span copies, not proof of a
particular speedup. Numeric dispatch can be investigated separately.
Maintain verified source plan, precise provenance and every charged/lifetime
checkpoint. No fusion or native code.

Wide workload profiling: 440 verified invocations; sampled allocation
space approximately 1,836 MB across the profile (not per invocation or
retained memory). 99.80% cumulative bytes are attributed to sicInteger.add;
84.61% flat to math/big.nat.make, 15.20% flat to sicInteger.add. The
integerArithmeticOperand/SetInt64 path accounts for 3.95% cumulative bytes
and ~20.91% cumulative allocation objects, overlapping add. This supports
a separate small-operand scratch allocation or private arithmetic ownership
investigation, without mutating borrowed or previously committed operands.
No global pooling or ceiling changes proposed. Exact arithmetic, abort
preservation and fresh logical binding lifetimes stay mandatory.

## Evidence and next decision

Raw phase/crossover CSVs, per-cell summaries, host and profile tables with
source-line attribution are under results/. Profiles are reproducible using
the script (binary pprof files generated locally); no peak or retained
memory, Fold thermals, physical energy or new speed claim. All five lanes
unchanged. Recommend structural state-storage experiment first, then
separate dispatch/operand and wide allocation candidates after evidence-
based review. Reuse longer crossover and 512 checks for candidate
qualification. Main and earlier evidence remain unchanged.
