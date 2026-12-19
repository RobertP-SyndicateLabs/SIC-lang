# Where the 512-row capacity policy spends its time

Pre-Runic experiment on maintained runtime at `d561ef7`. It uses
the exact capacity workload and the explicit row allowance from the
[matched contract run](../2026-12-19-policy-contract/README.md).
Keep the full 512-row JSON payload and the policy body fixed; vary only
the numeric allowance. A zero allowance still parses and interprets
the full JSON and returns a policy refusal, so it is a useful
startup-plus-decoding control, not a pure decoder benchmark. The
512-row lane succeeds and publishes, so the 511/512 endpoint also
changes completion behavior; interior refusal-to-refusal comparisons
are the cleaner per-row estimate.

Three measurements: the normal public path, a checked-manuscript
control with a brand-new executor and live host context on every run,
and source checking by itself. The prepared lane is strictly a
measurement control, not a new API. Both execution lanes include
benchmark status/output validation in the measured loop. Independent
oracle outcomes and six deterministic lifetime cutoffs per allowance
are checked separately; full and prepared must agree on exact
diagnostics, output, and number of observed polls.

## Reproduce

Go 1.26.4, Python 3.12 and Linux AMD64. The recorded run used an
AMD EPYC 9V74 host, CPU 4 affinity, and `GOMAXPROCS=1`.

```sh
taskset -c 4 bash tools/benchmarks/dot/evidence/2026-12-19-policy-row-profile/reproduce.sh
```

Eleven shuffled blocks and a minimum 75 ms sample per phase/allowance,
all from one binary. Profiles run separately at 0 and 512 in the
prepared lane. CPU percentages are sampled, can overlap when cumulative,
and are not additive. Allocation-space profiles are sampled traffic
over the profile run, not peak memory or normalized totals per operation.

## Result

| Allowed rows | Public path | Prepared | Prepared allocation traffic |
|---|---:|---:|---:|
| 0 | 0.516 ms | 0.336 ms | 428 kB, 2,082 allocations |
| 17 | 0.719 ms | 0.534 ms | 456 kB, 2,348 allocations |
| 128 | 2.038 ms | 1.745 ms | 640 kB, 4,065 allocations |
| 256 | 3.307 ms | 3.132 ms | 839 kB, 5,837 allocations |
| 511 | 6.056 ms | 5.809 ms | 1,245 kB, 9,443 allocations |
| 512 | 5.895 ms | 5.748 ms | 1,247 kB, 9,456 allocations |

Medians are per lane; do not subtract independently reported medians
to infer paired differences. Source checking by itself took 0.153 ms
for the full-success manuscript. The three interior, refusal-to-refusal
estimates were **10.45–10.92 µs per added row**, calculated as medians
of within-block deltas divided by the row difference. At the extremes,
a substantial fixed cost remains even at zero rows: the prepared
zero-row CPU profile attributes **94.53% cumulative** to JSON
interpretation. That is a short-request opportunity, not an
explanation for the 512-row gap.

With all 512 rows admitted, expression evaluation via
`evaluateOutcome` accounted for **69.01% cumulative CPU** (including
the expression and consequence checks underneath it). Binding reads
accounted for **13.80% cumulative CPU**. Publishing typed bindings
accounted for **53.21% of sampled allocation traffic**, including
32.71% at the storage write function. JSON array reading accounted
for 34.64% cumulative allocation traffic. These shares distinguish
the strongest CPU target from the strongest allocation target.
See [timings](results/timing.txt), [raw paired blocks](results/row-raw.csv),
[CPU profile](results/top-cpu-cumulative-512.txt), [allocation profile](results/top-alloc-512.txt),
and [parity](results/parity.txt).

**Next experiment:** specialize a narrow, common per-row expression
path for exact scalar operands and keep the generic evaluator as the
fallback and reference. Demonstrate that the specialized path yields
the same values, charged steps, cancellation polls, provenance,
diagnostic positions, and publication order before timing it.
Separately profile cheaper fresh-scope binding storage if peak memory
or GC pressure warrants it. The earlier reused-binding manuscript
cut allocations without establishing a time gain, so memory savings
alone do not justify prioritizing it as a speed fix. No maintained
runtime, Runic architecture, or main-branch changes here.
