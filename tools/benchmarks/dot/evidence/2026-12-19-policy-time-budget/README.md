# Where the 512-row SIC policy spends time

Diagnostic experiment on the checked-manuscript compound-guard overlay
from the prior benchmark, not a measured production change. This run used
an **Intel Xeon Platinum 8573C**, whereas the earlier Go/Python comparison
ran on AMD. Compare the shares and order of work, not cross-host deltas.

## Fresh process, median elapsed milliseconds

| Stage | Time |
|---|---:|
| Parent-observed launch to exit, untimed control binary | 13.726 |
| Parent-observed launch to exit, stage-clock binary | 14.917 |
| Outside the main-body clock (launch, Go init, result transport, exit, scheduling) | 3.598 |
| File read | 0.026 |
| Grammar selection | 0.005 |
| Parse and semantic validation, including plan preparation | 0.355 |
| Manuscript execution | 10.363 |
| Remaining time inside main (including host setup and cleanup) | 0.198 |

These are medians of individual non-overlapping buckets in 31 randomized
pairs; independent medians need not sum to the median total. Parent-side
time uses the same subprocess harness for both lanes. The outside-main
residual is **not** pure process-start latency. The stage binary's paired
wall median was +10.34%, with a 95% interval of [-5.86%, +26.84%].
Do not interpret the clocked execution time as an exact uninstrumented cost.

## Warm prepared execution, median elapsed milliseconds

| Region | Time |
|---|---:|
| Total without instruction clocks | 7.614 |
| Total with instruction clocks | 8.760 |
| JSON input instruction | 0.380 |
| Setup after JSON | 0.005 |
| Per-row allowance checks | 0.299 |
| Row/value extraction and binding | 1.711 |
| Compound per-row range guard | 1.751 |
| Requested-amount arithmetic instruction | 0.465 |
| Reserve/quota decision and committed-value update | 1.732 |
| Loop index increment | 0.309 |
| Final fraction and output | 0.007 |
| Rest, including loop dispatch and instrumentation overhead outside timed spans | 0.598 |

The instruction probe alternates modes in 31 paired blocks after warmup.
It checks the independent exact output, expected hit counts, and that
selected disjoint regions never add up to more than an individual run's
total. The enabled clocks add a paired median 10.59% wall time, so use
these as magnitudes and priorities rather than precise cost predictions.
The release-decision subtotal includes its nested conditional and mutation,
not merely arithmetic. Its nested statements are not summed again.

## CPU sampling without the instruction clocks

| Exclusive category (ordered attribution rules) | Profile 1 | Profile 2 |
|---|---:|---:|
| Bindings outside consequence/control checks | 31.1% | 26.4% |
| Bindings inside consequence/control checks | 13.6% | 19.1% |
| Other expression evaluation | 21.5% | 24.8% |
| Other consequence/control checks | 10.4% | 8.5% |
| JSON decoder | 5.4% | 7.0% |

Together, binding access and updates account for roughly 45% of samples
in both runs. Reader-lock atomic operations alone account for 21.3% and
21.5% of sampled CPU; this is overlapping, not extra. Classification is
heuristic and notes observed call stacks, not lock contention or a
guaranteed speedup. The remaining categories and precise attribution
order are in the summary and scripts. No instrumentation was enabled
for these two CPU profiles, beyond Go sampling itself.

**Recommendation:** prioritize private frame binding reads, updates and
their repeated use across a row. Keep ordinary shared, protected or
escaping runtime boundaries on the existing guarded path. Measure
whether a provably local lookup can do less work rather than removing
checks globally. Even eliminating *all* sampled binding CPU, which is not
realistic, would not close the observed warm gap by itself. File reads,
grammar selection and final printing are not where to look first for
large gains on this fixture.

Run with Go 1.26.4, Git, and Python 3 on a Linux machine:
`taskset -c 4 bash tools/benchmarks/dot/evidence/2026-12-19-policy-time-budget/reproduce.sh`.
If CPU 4 is unavailable, choose another permitted single CPU. The script
builds in a scratch directory. The branch contains only evidence and
benchmark templates; no Fold timing was performed.
