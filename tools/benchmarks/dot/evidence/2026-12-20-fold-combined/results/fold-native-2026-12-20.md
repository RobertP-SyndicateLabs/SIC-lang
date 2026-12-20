# Combined optimization stack: physical Fold report

The device owner pasted the native Termux qualification transcript for
2026-12-20 12:31 UTC. This is a transcription of the reported summary,
not an independently acquired raw CSV or a recalculation from raw samples.
The transcript records the exact pinned runner, source, and Gate H baseline:

- Runner: `60af4615f790f70dbc0850907eb8de994d186618`, tree `767c93c608adad3107daf13b72c75d0f15879006`.
- Research source: `865b08b08d39360c80a99bdea8baa302f7decc39`,
  tree `55e9f4c1bdd5dfa68c6df14cce820be9e3828f9a`.
- Gate H: `391e294fb69601335d55c3451f3d49e74247a17c`,
  tree `650ba5d48eb86e1d8ee86ca8fac9fbdd9213eae3`.
- Android ARM64 host and target, aarch64, CGO 1, Go 1.26.4,
  Python 3.13.13, 13 paired benchmark blocks.

## Reported median elapsed time (ms)

| Workload | Gate H | Maintained | Overlay off | Guard + reads | Full stack |
|---|---:|---:|---:|---:|---:|
| 512 rows, validate + execute | 6.259 | 4.171 | 4.210 | 3.994 | 3.414 |
| 512 rows, reused manuscript | 5.943 | 3.979 | 3.890 | 3.652 | 3.412 |
| Refusal after 17 rows | 0.865 | 0.355 | 0.388 | 0.351 | 0.354 |
| Checksum, 25,000 iterations | 28.685 | 21.378 | 21.544 | 21.625 | 18.455 |
| Governed execution, 12,000 iterations | 19.021 | 14.273 | 14.538 | 14.489 | 12.859 |

Paired median time changes (95% bootstrap interval, blocks won) from
the report. Negative means less time. These are not ratios of the
standalone medians in the table.

| Workload | Full stack vs Gate H | Full stack vs maintained |
|---|---|---|
| 512 rows, validate + execute | -43.77% [-45.61%, -43.09%], 13/13 | -15.20% [-22.79%, -7.73%], 13/13 |
| 512 rows, reused manuscript | -42.43% [-45.11%, -38.26%], 13/13 | -12.97% [-19.31%, -7.79%], 12/13 |
| Refusal after 17 rows | -60.00% [-60.77%, -55.21%], 13/13 | -3.06% [-8.01%, +9.39%], 7/13 |
| Checksum | -35.55% [-36.10%, -35.26%], 13/13 | -14.06% [-15.10%, -13.37%], 13/13 |
| Governed execution | -32.59% [-33.28%, -27.86%], 12/13 | -10.50% [-10.93%, -5.62%], 12/13 |

The same-binary route-off comparison also shows a gain against
guard+reads in both 512-row phases: validate + execute -14.95%
[-18.98%, -10.47%], 11/13; reused -3.69% [-9.89%, -1.16%], 11/13.
The validation-plus-execution measurement is not an OS launch. The
early-refusal gain versus maintained is inconclusive, and this run
does not compare against Python or Go.

## Qualification disposition

The transcript reports `DOT_COMBINED_ANDROID_ARM64_FULL_PASS`: maintained
full repository tests and inventory passed; scratch canonical/CLI/compiler
tests, vet, H71 differential, H7 interrupt/rebind, five audit negative
controls, 36 exact on/off cancellation/diagnostic/output fingerprints,
and 6 CLI fixtures x 5 lanes passed. H71's drift-detection line was
the intended negative control. The scratch inventory still flagged the
separately reported `C1-R021` mapping drift. Native results support the
research stack; they do not confer production approval or replace the
immutable plan and diagnostic inventory work in the separate review.
The raw timing CSV remains on the device.
