# Syntax memo: activation-edge and repeated WORK holdouts

Research only. These files build a temporary overlay on
`d22c08c0d81789ad4c478951791a01299467ecc5`. Its maintained runtime is unchanged
from the independently reviewed `b95b738`; none of the syntax-cache
experiments is in production. The comparison is plain, eager,
repeat-after-one and repeat-after-16, within one binary for timings.

## What the counters show

| Workload | Repeat-16 memo active | Repeat-16 hits / lookups | Eager hits / lookups |
|---|---:|---:|---:|
| One loop, 15 bodies | No | 0 / 0 | 29 / 33 |
| One loop, 16 bodies | Yes | 0 / 2 | 31 / 35 |
| One loop, 17 bodies | Yes | 1 / 4 | 33 / 37 |
| 16 bodies, output 16, then divide by zero | Yes | 0 / 4 | 31 / 37 |
| One short WORK call, eight bodies | No | 0 / 0 | 15 / 19 |
| 128 calls to that same short WORK | No | 0 / 0 | 2,428 / 2,432 |

Counters are top-level cache lookups, captured during untimed execution of
the validated fixtures, not recursive classifier lookups. At the threshold,
the condition can be false; the final condition and publication can be new
to the cache. In the short WORK batch, no one invocation completes 16 bodies,
but all invocations execute the same syntax inside a single executor.
Neither observation is a semantic failure.

Six holdouts matched cache-off on output, exact returned diagnostics and
cancellation poll count at eight designated host checkpoints per fixture,
across all four modes. The refusal control independently checks for output
`16\n`, code C1-R010, and absence of the subsequent output. Existing delayed
activation and capacity parity tests passed in the uninstrumented build.

## Reproduce

Use Go 1.26.4 (Linux AMD64) and Python 3.12. For this run, the launcher was
pinned to CPU 4 on an AMD EPYC 9V74 cloud host (`GOMAXPROCS=1`). If your system
has CPU 4 available, reproduce from the branch with:

```sh
taskset -c 4 bash tools/benchmarks/dot/evidence/2026-12-19-syntax-holdout/reproduce.sh
```

The runner does not modify the repository checkout: it clones the pinned
source twice in a scratch directory, once for normal timing and once for
counters. Eleven seeded, randomized paired blocks each measure all
case/mode combinations, with a minimum 75 ms Go benchmark duration per
sample. The timing binary has no counter instrumentation. It measures
parse, semantic checking and execution together, not a prevalidated
executor by itself. The WORK batch repeats calls in a longer manuscript,
so comparing it directly to the single-call manuscript also changes parse
and validation cost. Compare lanes within each fixture. Memory figures
are allocation traffic per execution, not peak memory.

## Result and decision

| Workload | Repeat-16 paired time change vs. plain | Extra allocations per execution |
|---|---:|---:|
| 15 bodies | -7.82% | 0 |
| 16 bodies | -5.47% | 2 |
| 17 bodies | +7.90% | 2 |
| Late refusal at 16 | +6.76% | 2 |
| One short WORK call | -10.76% | 0 |
| 128 short WORK calls | -1.04% | 0 |
| 512-row policy | -7.90% | 11 |
| 25k checksum | -13.91% | 5 |
| 12k governed | -6.70% | 5 |

Taken across 11 blocks, the threshold gives up useful opportunities in
principle, but hit counts alone do not establish a workload speedup.
Eager was 10.38% faster in the paired median of 128 short calls (8/11
wins); its descriptive 95% paired bootstrap interval was -17.53% to
+1.02%. The 16-body zero-hit runs paid 192 B and two allocations per
execution; at 17 bodies, the paired timing was 7.90% slower (only 2/11
wins, interval +0.32% to +38.01%). The 25k checksum still won all 11
blocks at repeat-16 (interval -18.83% to -10.85%). These exploratory
intervals resample the 11 paired percentage changes with replacement,
calculate the median in 20,000 draws, then take order statistics 500 and
19,500 (zero-indexed; Python random seed 30917 per comparison). They are
not adjusted for multiple comparisons. See the [raw blocks](results/holdout-raw.csv)
and [full summary](results/summary.txt) for the remaining lanes.

Keep repeat-16 as the long-loop research comparator, not a runtime
default. The next experiment worth its own comparison is small, bounded
admission based on actual syntax-site reuse, without caching observations,
bindings, policy decisions, or runtime values. It must keep the short-path
allocation behavior and hold onto the Linux/Fold long-loop gains before
another device run is warranted.
