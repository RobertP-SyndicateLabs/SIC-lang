# Native Fold profile-guided build qualification

Evidence: user-supplied Termux transcript, December 20, 2026, 23:12 UTC.
Raw files remain on the device; figures below are transcribed paired
summaries, not an independent recalculation from the CSVs.

- Runner: `8dcab5bf665a67bebcf23780b95bf471f6ae4179`
- Runner tree: `b7a2eef76a4845566430777c05e5c2b0bb824cd0`
- Maintained SIC source: `ef70e8da56827e913befd8228362f090f64dc88d`
- Host and target: Android ARM64, Go 1.26.4, CGO enabled, Python 3.13.13.
- Training: four declared specimens, all passed; 9,510 ms sampled.
  Mixed profile built on device. CLI recorded `-pgo=mixed.pprof`.
- 588 measurements across three randomized sessions, Android-managed
  CPU placement and one Go worker per sample. Session 1 allowed CPUs
  0–5 before, 0–7 after; subsequent session boundaries showed 0–7.
  These are not fixed-core measurements.
- CLI size: 9,729,464 bytes without PGO; 9,822,992 bytes with it
  (+93,528 bytes; +0.96%).

## Held-out results

Paired change in elapsed time (negative is faster); intervals are
descriptive 95% session/block bootstrap intervals. Lane medians are
listed separately and are not the basis of the paired percentages.

| Workload | Baseline / PGO (ms) | Paired change | 95% interval | Favorable sessions |
|---|---:|---:|---:|---:|
| 512-row policy, prepared | 4.7275 / 3.8524 | -10.88% | [-12.09%, -4.19%] | 3/3 |
| 512-row policy, validate and execute | 5.0747 / 4.4891 | -10.60% | [-16.45%, -5.76%] | 3/3 |
| Validation only | 0.1409 / 0.1439 | -0.88% | [-3.09%, +3.97%] | 2/3 |
| Checksum | 27.3960 / 24.1962 | -12.61% | [-14.58%, -11.46%] | 3/3 |
| Governed execution | 19.2404 / 17.1519 | -9.51% | [-11.57%, -8.60%] | 3/3 |
| Exact arithmetic | 11.3591 / 10.8424 | -6.92% | [-13.52%, -4.95%] | 3/3 |
| 512-row policy, fresh process | 19.4283 / 20.5787 | -5.21% | [-8.24%, +12.79%] | 2/3 |
| Fresh launch and print | 14.2526 / 14.8020 | +6.29% | [-6.26%, +14.36%] | 1/3 |

## Behavior and adoption

Full Go tests and vet passed. 56 CLI comparisons matched exactly
(42 successes; 14 refusals, one after authorized prior output).
All 36 execution fingerprints matched. H71's eight differential
pairs and its intentional output-drift negative control behaved as
expected; H7 SIGINT/rebind passed. Native race was not run; the Linux
replication ran focused race. Android did not report Go build IDs;
that informational probe is not used as a qualification gate. The
checkout, build flags, binary sizes, and behavior comparisons were recorded.

Terminal qualification marker:
`DOT_PGO_REPLICATION_PASS fold 8dcab5bf665a67bebcf23780b95bf471f6ae4179`.

The warm 512-row policy, checksum, and exact arithmetic gains now
hold across both Linux experiments and this native Android run.
Fresh process and validation-only timing remain inconclusive on Android.
The first Android attempt stopped before measurements when CPU pinning
was rejected; it is not part of the comparison. This records evidence
only. It does not change any default build, runtime source, or main.
