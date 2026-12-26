# Integration I — Physical Fold qualification, 2026-12-26

Owner-supplied Termux transcript, not an independently acquired raw dataset.
The owner executed the exact review packet `7fa7119c07d8e8af220b7c5e5a340fbb3229c155` in a disposable checkout.
No source or runtime changes are made by this evidence note.

- I-A: `dfb99ecd3c046931f5083b6b81a838176f290dc0`, tree `042c67b335d4dc34191307c89abf3ef74e55f604`.
- I-B: `87d5f3552e0fe3b43e60c30fdefe9b42a0d1eecd`, tree `a961b886dc2d92a2423ec2953eeb43634daeb371`.
- Physical Galaxy Fold, Android ARM64 host and target, aarch64 Android kernel 6.12.58, Go 1.26.4, Python 3.13.13, CGO=1, PGO off.
- Runner began 2026-12-26 15:20:57 UTC; CPU-pinned sessions on 0 and 1. The transcript reached the final measurement marker.

## Correctness and observed boundaries

```text
I_A_fold_CORRECTNESS_PASS
RUNIC_CLI_LIVE_BUDGET_REFUSAL_PASS
RUNIC_CLI_LIVE_CANCEL_PASS 130 ...preview-cancel.sic:8:1: C1-R018: context canceled
EXTRA 2410 malformed rejections, 2 cross-source stale controls, 6 unsupported/invalid classifications
SIC_INTEGRATION_I_ANDROID_ARM64_CORRECTNESS_PASS dfb99ecd3c046931f5083b6b81a838176f290dc0 87d5f3552e0fe3b43e60c30fdefe9b42a0d1eecd (race not run)
SIC_INTEGRATION_I_fold_MEASUREMENTS_COMPLETE (review noninferiority separately)
```

All Go packages passed for the baseline, I-A and I-B. Vet, both H.71 matrices (eight pairs and deliberate drift detected), both H.7 live interrupt/rebind checks, the two 56-case exact CLI parity screens (42 success, 14 refusal, one prior authorized output), six independent policy limits per route, and I-B's actual named WORK, refusal, and supplemental admission checks completed. Numeric record layout size 16 bytes, alignment 4, field offsets 0/2/4/8/12. Live Runic SIGINT observed C1-R018 and exit 130 without result output. Android race detection was not run; prior exact-source Linux race results remain separate.

## Performance screens

The native runner verified all measured binary hashes before each campaign.
The complete canonical I-A vs pinned main screen records 720 rows and no adverse primary focus cells.

| Screen | Noninferior main cells | Inconclusive | Confirmed regressions | Noise controls |
|---|---:|---:|---:|---:|
| I-A vs main | 18/18 | 0 | 0 | 2/2 noninferior |
| I-B vs I-A, ordinary default execution | 17/18 | 1 | 0 | 2/2 noninferior |

The I-B default-path campaign also records 720 rows, with no adverse primary focus cells. The owner subsequently supplied the two complete per-cell CSV summaries, preserved as [I-A native noninferiority](fold-a-noninferiority.csv) and [I-B default-path native noninferiority](fold-default-noninferiority.csv). These are printed aggregate measurements, not raw paired samples. The one unresolved cell is `launch+print`: I-B/I-A paired median 0.978524 (2.15% less elapsed time), exploratory interval [0.898416, 1.140195], session medians 0.978524/0.972316. Startup noise precludes noninferiority, despite both session medians favoring I-B. All 17 substantive default cells clear the 5% criterion; paired point estimates range from 0.993390 to 1.013868 and all seven Go benchmark allocation counts are unchanged. No universal zero-overhead assertion follows.

I-A's native paired elapsed-time reductions include branch/WORK 32.56%, checksum 31.23%, exact fractions 53.08%, governed spill 20.43%, governed 12k 27.34%, JSON 10.04%, policy512 25.35%, wide128 51.69%, wide1024 54.18%, and wide4096 53.24%. Launch/print is effectively unchanged (+0.23%). These are matched workload results, not whole-language performance claims. All eighteen I-A main cells and both noise controls satisfy the specified 5% screen. The later supplied CSVs resolve the identity and bounds of the sole inconclusive cell without removing or reclassifying it.

## Integrated named-WORK timings

Actual public preview API against separately checked canonical named-WORK invocation, including the same input and host capture boundaries. Prepared and full fresh lanes are distinct. The fresh Runic lane includes all admission safeguards. 576 raw rows, 432 retained, two sessions, three retained pairs per cell and an identical canonical control. Values below are the paired median speedups printed by the native runner (higher is better).

| Workload | Prepared 0 | Prepared 512 | Prepared 10k | Fresh 0 | Fresh 512 | Fresh 10k |
|---|---:|---:|---:|---:|---:|---:|
| counter | 1.570x | 3.430x | 3.463x | 0.273x | 2.241x | 3.381x |
| nested | 1.741x | 5.120x | 5.181x | 0.224x | 4.304x | 5.094x |
| conditional | 1.823x | 4.566x | 4.736x | 0.238x | 2.978x | 4.629x |
| wide INTEGER | 1.140x | 2.497x | 2.527x | 0.298x | 1.993x | 2.489x |

All 72/72 prepared pairs favor Runic. All 48/48 sustained fresh pairs (512 and 10k) favor Runic. All 24/24 zero-iteration fresh pairs favor canonical. The observed paired identical-code controls span 0.967x–1.027x for these named-WORK cells. These are four bounded workload shapes, not a language-wide performance or external-language result.

### Nested 10,000 outer iterations

| Boundary | Canonical median ns | Runic median ns | Paired speedup | Per-invocation allocated bytes, canonical / Runic | Allocations, canonical / Runic |
|---|---:|---:|---:|---:|---:|
| Prepared | 104581146 | 20055442.5 | 5.181x | 35201408 / 956 | 330012 / 9 |
| Full fresh | 105339427.5 | 20670625 | 5.094x | 35247872 / 242376 | 330155 / 775 |

Fresh paired session medians 5.069x and 5.119x; prepared 5.212x and 5.150x, 6/6 wins in each case. Allocation traffic is not peak or retained memory. These native observations confirm the practical fresh-workload benefit on the physical device, not startup superiority or all-domain performance.

## Disposition

Physical correctness qualification completed on both exact source trees. The recorded native screening supports canonical noninferiority across all tested main cells and strong sustained preview gains, with one default-path cell still inconclusive. The two raw 720-row timing datasets, 576 preview records and original full log remain on the device; the two per-cell noninferiority summaries are now preserved alongside this report. The reported native medians and intervals have not been independently recomputed from raw samples. The remaining startup cell is inconclusive, not a detected regression; no further focused cell was selected under the predeclared rule. Recommend proceeding to independent exact-diff review of the two pinned source candidates, with the startup uncertainty explicitly retained.

Main remains unchanged and no merge, release, default Runic dispatch, broader language support, specialized execution, or production adoption is authorized by this report. Independent exact-diff review and Creator authorization remain required.
