# Physical Fold: same-binary syntax memo experiment

Operator-supplied report, 2026-12-19 15:31:29 UTC. Native Android
ARM64 / aarch64, Go 1.26.4, Python 3.13.13. Runner
`329be7b719b5449ee987fa4dc11988dfe58018ec`, source `ba99d630ebacd4cf1457d02bc7451bf6f1d7da56`
(tree `6c5244b19bb16b2c674bd2356681b7092a48416f`).
Parity and activation tests passed. Marker:
`DOT_SYNTAX_ANDROID_ARM64_PASS`. This is a reported summary, not a
recalculation from the raw on-device blocks.

## Paired time change relative to no cache

| Workload | Eager | After 1 | After 16 | After 16 wins |
| :--- | ---: | ---: | ---: | ---: |
| Trivial output | +0.87% | +0.57% | +1.07% | 3/11 |
| Eight-row capacity | -0.75% | +0.50% | +0.42% | 5/11 |
| 128-row capacity | -5.77% | -5.93% | -5.71% | 9/11 |
| 512-row capacity | -9.08% | -8.21% | -7.10% | 10/11 |
| 25,000-iteration checksum | -12.67% | -13.14% | -13.51% | 11/11 |
| 12,000-iteration governed loop | -8.92% | -7.64% | -9.14% | 10/11 |

Waiting 16 avoided new allocations in the trivial and eight-row
fixtures. Eager added 4,649 B/op and 11 allocations to the eight-row
fixture. On 512 rows all three memo lanes used about 4,646 more
B/op and 11 more allocations than plain. After 16 was 2.40% slower
than eager in the 512-row paired comparison (2/11 wins); on the
checksum and governed loop it was close to eager (-0.14% and +0.69%,
respectively). B/op is allocation traffic, not peak resident memory.

After 16 is the best current conservative candidate if the goal is
to avoid adding short-job allocation overhead while retaining most
of the long-loop benefit. This is not a universal threshold or an
approval to ship; work without a qualifying loop still follows the
plain path. Short-case latency differences are not conclusive.
This experiment does not change or requalify the production runtime.
