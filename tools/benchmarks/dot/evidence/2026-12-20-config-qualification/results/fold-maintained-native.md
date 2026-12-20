# Fold qualification of the maintained H.8g runtime

Project-owner transcript, 2026-12-20 17:18:08 UTC. The repository does not contain the phone's raw CSV or full log. These are the values printed by the pinned runner, not a recalculation from raw data.

- Tested commit: `ef70e8da56827e913befd8228362f090f64dc88d`
- Tested tree: `b212c327553c8b877734de411fd02b5c46175e29`
- Mode: Fold; host and target: Android ARM64; Go 1.26.4; Python 3.13.13; CGO=1.
- `DOT_H8G_ANDROID_ARM64_MAINTAINED_PASS`; full Go suite and vet passed. No Android race result is claimed; the full Linux race suite passed on the same source tree.
- All 53 diagnostic identities retained. Exact CLI status/stdout/stderr matched for six oracle-backed fixtures across three lanes and 56 Gate H fixtures (42 successes and 14 refusals; one retained authorized prior output). All 36 source-execution fingerprints matched across three lanes. H.71 passed all eight pairs and detected deliberate output drift; H.7 interrupt and rebind passed.

## Paired timings

Milliseconds are per-lane medians. Changes are medians of paired percentage changes, with the runner's bootstrap intervals. Negative means lower time. Previous is the maintained pre-stack runtime; control is the hardened, enabled scratch overlay. Candidate is the normal runtime built from the tracked source with no experimental switches.

| Workload | Previous ms | Overlay ms | Candidate ms | Paired vs previous (95% interval; wins) | Paired vs overlay (95% interval; wins) |
|---|---:|---:|---:|---|---|
| Validate and execute, 512 rows | 6.145 | 5.335 | 5.439 | -12.38% [-15.07%, -10.34%]; 17/17 | +2.08% [-1.26%, +2.96%]; 5/17 |
| Reused checked tree, 512 rows | 5.994 | 5.179 | 5.190 | -14.12% [-15.94%, -12.91%]; 17/17 | -0.67% [-2.14%, +2.14%]; 9/17 |
| Validation alone, 512 rows | 0.145 | 0.144 | 0.143 | -0.66% [-1.63%, +0.41%]; 11/17 | +0.70% [-1.49%, +2.72%]; 7/17 |
| Checksum, 25,000 iterations | 36.520 | 31.399 | 31.632 | -13.53% [-14.50%, -12.98%]; 17/17 | +0.45% [-0.89%, +1.58%]; 8/17 |
| Governed execution, 12,000 iterations | 24.572 | 22.048 | 22.061 | -10.22% [-10.92%, -9.78%]; 17/17 | +0.18% [-0.66%, +1.66%]; 7/17 |

Four measured workloads improved vs the previous maintained runtime. Validation alone and all comparisons vs the hardened overlay were inconclusive. This is not an equivalence claim, an OS process-startup comparison, or a new Python/Go comparison.

This evidence commit does not change the qualified runtime or constitute merge authorization. No integration or release was performed.
