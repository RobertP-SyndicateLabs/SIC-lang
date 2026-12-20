# Grouped arithmetic dispatch (scratch only)

Pinned runtime: `ef70e8da56827e913befd8228362f090f64dc88d`, tree
`b212c327553c8b877734de411fd02b5c46175e29`. This is not Runic and
does not change maintained source.

The 512-row capacity policy evaluates `capacity * units - requested >=
reserve` once per accepted row. This trial groups the multiply, subtract
and ordered comparison. It bypasses two generic binary expression entries
and dispatches the three integer operations directly. Only this checked,
executor-owned tree shape matches; unowned trees and other shapes take
the original walker. Non-integer operations delegate with already-read
operands, without re-reading. The original exact integer operators,
source spans, diagnostic conversions, per-node charges and lifetime
polls, operand order, live reads, outer consequence admission, and
metadata accumulation stay in place. No arithmetic or checks are hoisted
to a different row or moved across an effect.

The two nested operator nodes are each a first child; their observation
parent is nil and merging into it on normal or abnormal return is an
identity. The outer comparison still uses its usual wrapper, including
unwinding to the enclosing observation accumulator. The instrumented
build counts activation but is not timed.

## Reproduce

From this evidence directory, using Linux AMD64 with Go 1.26.4,
Python 3, and three distinct permitted logical CPUs:

```sh
bash reproduce.sh 2 4 6
```

Three builds are timed: frozen maintained runtime, a control with only
the generic binary tail split into a helper, and that same split plus
the chunk. The measured candidate has no experiment switches. Each
session uses a fresh seeded order of interleaved lanes and workloads,
one pinned CPU and GOMAXPROCS=1. The primary workload is the prepared
512-row policy (21 paired blocks per session); full execution, validation
only, checksum and governed sentinels have nine each. Bootstrap
intervals resample sessions and blocks and are descriptive, not
independent-machine replication or multi-comparison-adjusted.

## Result: do not adopt this implementation

Linux AMD64, one AMD EPYC 9V74 host. Paired change in time (negative
is faster), with 95% session/block bootstrap intervals:

| Workload | Chunk vs maintained | Split alone vs maintained | Chunk vs split |
|---|---:|---:|---:|
| Prepared 512-row policy | +3.89% [+1.94, +6.23] | +3.67% [+1.58, +6.12] | -1.11% [-2.83, +2.40] |
| Check and execute policy | -0.83% [-2.31, +5.13] | +0.75% [-0.29, +5.47] | -1.12% [-4.88, +0.57] |
| Validate only | +1.76% [-6.34, +9.32] | -0.53% [-3.93, +2.80] | -0.57% [-3.49, +8.57] |
| Checksum | +11.65% [+7.34, +23.63] | +10.51% [+7.84, +15.21] | +0.63% [-3.53, +3.94] |
| Governed execution | -2.26% [-5.57, +1.22] | -0.22% [-8.14, +6.97] | -1.78% [-7.79, +0.58] |

The split-only build reproduced the slowdowns on the prepared policy and
checksum without ever taking a chunk. The grouped path is not an
established win even against that slower control. The separate builds
do not isolate the exact machine-level cause of the split's cost
(e.g. call overhead versus generated-code layout). An experiment that
keeps the common binary handler untouched is a cleaner next comparison.

The audit counted 512 hits in the 512-row run, bypassing 1,024 nested
generic operator entries; 0 hits with a zero-row allowance. Internal
paired probes covered ordinary, observed, protected, shadowed, wide,
overflow, missing and wrong-domain inputs at cancellation and logical
step boundaries (160 comparisons). The three builds matched all 36
source fingerprints; the trial and maintained CLI matched all 56
historical output/refusal fixtures. Full Go tests, vet, focused race,
H71/H7 and the 53-identity registry checks passed in the experimental
tree. H71's `OUTPUT_DRIFT_DETECTED` line is its deliberate negative
control. No Fold or cross-language claims. No maintained runtime changes.

See [timing summary](results/summary.txt), [activation audit](results/activation.txt),
[qualification](results/qualification.txt), and raw sessions
[1](results/session-1.csv), [2](results/session-2.csv), [3](results/session-3.csv).
