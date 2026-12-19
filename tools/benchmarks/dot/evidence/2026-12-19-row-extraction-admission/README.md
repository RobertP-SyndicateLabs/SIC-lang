# Row evaluation: atomic index consequence preflight

The fixed 512-row capacity policy extracts four nested values per
admitted row. This trial leaves storage and data representation
unchanged. After the original lifetime, fractional-dependency, and
protected-extraction checks, a syntactically flat extraction with a
literal or reference index and a reference input cannot contain a
JSON expression, divisor, or short-circuit operation. Only for that
exact shape the probe avoids the three independent tree scans for
those constructs. A compound selector, compound source, unknown
shape, or non-extraction still goes through the original path.
There is no cache, no change to execution charges or polls, no
change to live binding checks, and no change to the extraction itself.

The unchanged clean comparator, overlay with probe disabled, and the
same overlay binary enabled are measured in 17 shuffled paired blocks
on Linux AMD64, EPYC 9V74, Go 1.26.4. The same-binary pair measures
the local change without changing code layout; the clean comparison
tests whether that improvement survives a normal build. Counters are
only compiled into a separate, non-timed build.

```sh
taskset -c 4 bash tools/benchmarks/dot/evidence/2026-12-19-row-extraction-admission/reproduce.sh
```

## Behavior and reach

The counter saw 1, 69, 513, 1,025, 2,045 and 2,049 applications at
allowances 0, 17, 128, 256, 511 and 512 respectively, as expected.
The bounded differential checks compared output, diagnostic, charged
steps, cancellation polls and observation state for 416 combinations.
The separate extraction tests checked a successful value, an invalid
index, a wrong member domain and shape fallback. Independent-oracle
row parity, the full compiler suite with the selector on, and the
focused race suite passed. These remain bounded tests on Linux.

The 17-block screen found 4.40% lower paired time against clean on
512 rows, but only 2.51% lower against the same binary with the
selector off (interval 25.49% faster to 3.34% slower). Allocation
bytes and counts were identical on 512 rows. The other four
workloads did not establish a net speed change against clean.

## Confirmation and decision

Another 25 shuffled blocks showed no repeatable advantage:

| Workload | Enabled vs same binary off | Enabled vs clean |
|---|---|---|
| 512 rows | +1.13% [-1.00%, +3.30%] | +1.47% [-1.03%, +2.73%] |
| Checksum | +2.04% [-1.77%, +7.63%] | +0.86% [-1.95%, +2.31%] |

Changes are paired medians with bootstrap 95% intervals; positive is
slower. The initial timing win did not replicate. Avoiding trivial
syntax traversal alone is not a useful speedup here despite 2,049
activations, and neither speed nor memory supports adoption. Keep
the original runtime and investigate the live operand resolution and
expression evaluator costs next, rather than removing further
absence-only checks. No main change or production adoption.
