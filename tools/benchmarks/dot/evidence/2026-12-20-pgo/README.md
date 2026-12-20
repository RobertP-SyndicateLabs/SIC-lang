# Profile-guided build of unchanged SIC-Lang

The two builds use the same maintained source at
`ef70e8da56827e913befd8228362f090f64dc88d` (tree
`b212c327553c8b877734de411fd02b5c46175e29`), compiled with Go 1.26.4.
One uses `-pgo=off`; the other uses a mixed CPU profile. This trial
does not rewrite the interpreter or change the SIC language, checks,
or maintained build settings.

Training profiles are from four fixed specimens: short WORK decision
loop (decision-5000), exact fractions (fraction-12000), governed spill
(governed-spill) and structured decoding (json-8000). Each is sampled
with a two-second benchmark target on the same pinned CPU, then
merged. Go benchmark calibration and sampling mean the resulting
profile is not guaranteed exactly equal weight. The specific capacity
policy, checksum, governed-12000 and exact-12000 evaluation specimens
are absent from training. These are different programs, not disjoint
runtime primitives.

## Reproduce

Go 1.26.4, Python 3, Linux AMD64, three allowed logical CPUs:

```sh
bash reproduce.sh 2 4 6
```

The script tests both actual CLIs and two compiler-test binaries.
Each paired session shuffles the workload and build order and uses
one CPU and GOMAXPROCS=1; 21 blocks cover the primary prepared
512-row policy and 11 cover each secondary workload. Fresh process
timing includes launch and CPU pinning overhead. Fresh outputs are
checked explicitly on every sample. Prepared means a checked
manuscript with a fresh executor, not retained runtime authority.
Uncertainty ranges resample blocks and sessions and are descriptive,
not independent-host or multiple-comparison-adjusted evidence.

The recorded profile digest identifies this run, not an expected
digest for a new sample. Reproduction collects a fresh CPU profile.
The test harness does not change production files. Build output
records the active CLI PGO option, binary sizes and build IDs;
the evaluator symbols also show distinct compiled code in the test
binaries despite identical production source.

## Linux result

One AMD EPYC 9V74 host, 588 raw observations, three CPU sessions.
Paired change in elapsed time (negative is faster), with descriptive
95% intervals:

| Held-out workload | Paired PGO change | Favorable sessions |
|---|---:|---:|
| 512-row policy, prepared | -7.63% [-10.43, -5.17] | 3/3 |
| 512-row policy, validate and execute | -8.17% [-16.87, -4.27] | 3/3 |
| Validation only | -0.06% [-4.49, +7.14] | 2/3 |
| Checksum | -8.49% [-11.92, -2.42] | 3/3 |
| Governed execution | -5.53% [-21.60, +5.94] | 3/3 |
| Exact arithmetic | -7.00% [-9.33, -0.42] | 3/3 |
| 512-row policy, fresh process | +4.10% [-5.63, +10.35] | 1/3 |
| Fresh launch and print | +2.42% [-13.45, +14.39] | 1/3 |

The strongest evidence is for warm policy and checksum. Exact
arithmetic also favored PGO every session, but its interval is close
to flat. Fresh process results remain inconclusive. Displayed lane
medians and median paired deltas are different summaries; the
direction of the former must not override the latter. The CLI
was 144,729 bytes (1.38%) larger. These are not cross-language or
cross-host measurements.

Both builds matched the 36 cancellation/output/error fingerprints
and 56 historical CLI cases. Full PGO Go tests, focused PGO race
tests, vet, H71 differential and H7 signal/rebind passed.
H71's `OUTPUT_DRIFT_DETECTED` is its intentional negative control.
No change to maintained build flags or production source. Confirm on
another host with a freshly collected profile and on native Android
before considering adoption; fresh startup needs particular attention.

[Summary](results/summary.txt) · [Qualification](results/qualification.txt) ·
[Training](results/training.txt) · Raw [1](results/session-1.csv),
[2](results/session-2.csv), [3](results/session-3.csv).
