# Trigger syntax memoization on repeated WORK entry

Pre-Runic scratch experiment; no production changes. The previous
[holdout](../2026-12-19-syntax-holdout/README.md) showed repeat-16
does not activate on repeated calls where every invocation runs fewer than
16 loop bodies. A single eager cache saw 2,428 hits in 128 short calls but
did not establish a timing win. This trial tests a narrowly targeted
alternative, not a universal site-based caching scheme.

`work16` preserves repeat-16 and additionally activates at the seventeenth
consecutive entry to the same WORK (16 observed repeats). One pointer to
validated syntax and a small bounded run counter are kept per executor.
A different WORK resets that run. Alternating direct calls and many nested
call patterns therefore will not qualify. The hook runs after existing seal
and contextual-admission checks and does not store their decisions. It does
not cache argument values, bindings, authority, provenance, or outcomes.
All existing lifetime, budget, and publication checks still run. Cache
shape entries are still bounded by the existing overlay's limit.

## Reproduce

Use Go 1.26.4, Python 3.12 and Linux AMD64. For the timed run,
`GOMAXPROCS=1` and CPU 4 affinity were used:

```sh
taskset -c 4 bash tools/benchmarks/dot/evidence/2026-12-19-work-cache/reproduce.sh
```

The runner verifies and clones source/evidence revision
`03d519d70cce3077ae5d13262d5dd2de57c69fe1` into disposable checkouts.
The timed binary shares one code layout across all modes and has no
instrumented cache counters. Expected output for each timed fixture is
checked. Tests cover exact output, diagnostics and cancellation poll
counts across modes; instrumented tests separately check hit counts and
activation, including the sixteenth/seventeenth call edge and alternating
calls. Timings include parsing, semantic checking and execution. Compare
modes on the same source, not a longer and shorter manuscript. Allocation
traffic is not peak memory. The paired bootstrap intervals are exploratory
and unadjusted for the number of comparisons.

## Result

- For 128 direct short calls, the new mode recorded 2,124 cache hits and
  cut paired time **12.25% vs. loop-only repeat-16** (10/11 wins,
  interval -15.94% to -2.13%). Against cache-off, the improvement was
  only **1.53%** (7/11, interval -17.82% to +1.03%). Do not treat recovery
  of overhead in the loop-only mode as an established net speedup.
- The one-call and 16-call cases allocated nothing extra versus plain;
  the 17-call fixture activated and added two allocations. Alternating
  A/B calls never activated, but took **6.15% more time than cache-off**
  (interval +2.29% to +8.88%). That comparison measures the whole
  combined mode, not the marginal cost of the WORK hook in isolation:
  the difference from repeat-16 on alternating calls was inconclusive.
- Checksum still improved 11.22% versus plain and governed execution
  improved 9.20%. None of the 512-row, checksum, and governed
  comparisons established a clear difference between the two delayed modes.

No change to the maintained runtime and no Fold rerun. The selective
trigger demonstrates reuse, but does not earn default adoption. A next
comparison could isolate the cost of the dormant hook and investigate
a lower-cost gate; only pursue deployment if the candidate improves
over cache-off on repeated calls without a meaningful mixed-call
regression. See the [352 raw samples](results/work-cache-raw.csv),
[paired intervals](results/paired-intervals.txt),
[cache counts](results/counts.txt), and [parity results](results/parity.txt).
