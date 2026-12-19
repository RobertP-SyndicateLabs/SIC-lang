# Physical Fold qualification result

Operator-reported Termux run, 2026-12-19 14:29:56 UTC. This records
the reported summary, not an independent analysis of the raw on-device CSV.

- Runner: `c7cadb4d9dc3b0b9cad15d2116d684b6110a39d7`.
- Gate H: `391e294fb69601335d55c3451f3d49e74247a17c`,
  tree `650ba5d48eb86e1d8ee86ca8fac9fbdd9213eae3`.
- Candidate: `3b9f461fb686b4bba3503cda0613a3c9285e70c9`,
  tree `dd64cc70fc7cc3076283b76d47a51b1db859154c`.
- Native Android ARM64 host and target, aarch64 machine, Go 1.26.4,
  CGO enabled, Python 3.13.13.
- **H8D_ANDROID_ARM64_FULL_PASS**: byte-exact exit status/stdout/stderr
  parity in 56 cases, including 42 successes and 14 refusals, one with
  authorized prior output. Candidate Go tests and vet passed. All eight
  H71 pairs passed and the drift control was detected. H7 SIGINT and
  rebind passed. No Android race run was performed.

Medians below are fresh-process milliseconds. Paired changes and
intervals are reproduced from the reported eleven paired blocks;
negative changes are faster. There was no affinity requirement.

| Case | Gate H | Candidate | Paired change | Reported 95% interval | Wins |
|---|---:|---:|---:|---:|---:|
| Launch and print | 12.549 | 6.482 | -52.58% | -58.70% to +117.08% | 7/11 |
| Checksum | 63.685 | 52.453 | -17.32% | -24.70% to -13.49% | 9/11 |
| Branch and WORK invocation | 109.007 | 88.482 | -19.70% | -22.14% to -12.96% | 10/11 |
| Exact arithmetic | 50.047 | 33.691 | -27.08% | -39.46% to -20.24% | 9/11 |
| Governed execution | 47.084 | 42.722 | -5.63% | -23.28% to +0.35% | 8/11 |
| Governed storage spill | 38.303 | 31.403 | -12.53% | -23.82% to -4.60% | 9/11 |
| JSON | 70.143 | 67.017 | -5.59% | -8.83% to +7.67% | 7/11 |
| Wide integer, 128-bit | 66.637 | 44.563 | -29.43% | -34.43% to -24.88% | 11/11 |
| Wide integer, 1,024-bit | 68.719 | 46.530 | -32.66% | -43.24% to -22.89% | 11/11 |
| Wide integer, 4,096-bit | 81.851 | 57.632 | -35.32% | -39.72% to -26.25% | 11/11 |

Launch-only, governed execution and JSON timings remain inconclusive
on this device. This passes the physical Fold run for the pinned
candidate; the additional H.8c JSON boundary review and final decision
about integration are separate. This commit changes evidence only.
