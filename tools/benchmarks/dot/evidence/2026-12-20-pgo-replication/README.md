# Profile-guided build replication and Fold runner

Follow-up to [the initial Linux study](../2026-12-20-pgo). The same
maintained runtime at `ef70e8da56827e913befd8228362f090f64dc88d`
is built twice with Go 1.26.4: explicitly without PGO, and with a
fresh profile from the same four training programs (reversed order).
The same held-out suite is timed in a different seeded order. No runtime
or maintained build changes. The fresh profile is collected locally
in each run and is not transferred from Linux to Android.

The Fold runner verifies the pinned checkout commit and tree, requires
a clean checkout and native Android ARM64, and uses the highest
numbered CPU available to the Termux process for all three sessions.
It runs full PGO tests, vet, H71/H7 checks, 56 CLI comparisons, and
36 cancellation/output/error fingerprints before reporting performance.
The race suite is not run on Android. On Linux it runs the focused
race suite. A clean passing tail gives the report and three raw CSVs.

From a clean pinned checkout, use
`bash tools/benchmarks/dot/evidence/2026-12-20-pgo-replication/run-native.sh "$(git rev-parse HEAD)" "$(git rev-parse 'HEAD^{tree}')" fold`.
Use `linux 1 3 7` for the Linux rehearsal with those permitted CPU IDs.
Use the full reviewed revision and tree when handing off native
qualification. No download other than the clone is needed for a
Termux installation with matching Go, Python, git, and taskset.

## Linux replication

AMD EPYC 9V74, a fresh collection and three different pinned
logical CPUs (1, 3, 7), not an independent hardware architecture.
588 raw rows. Paired percent change in time (negative is faster):

| Workload | Initial Linux | Fresh-profile Linux replication (95% interval) |
|---|---:|---:|
| 512-row policy, prepared | -7.63% | -6.20% [-7.45, -3.76] |
| 512-row policy, validate and execute | -8.17% | -5.62% [-8.18, -3.82] |
| Checksum | -8.49% | -10.46% [-14.10, -8.66] |
| Governed execution | -5.53% (inconclusive) | -9.99% [-12.80, -6.86] |
| Exact arithmetic | -7.00% | -9.55% [-13.21, -6.46] |
| Fresh 512-row policy | +4.10% (inconclusive) | -8.15% [-14.75, -1.54] |
| Fresh launch and print | +2.42% (inconclusive) | -8.35% [-18.15, +9.49] |

The warm policy, checksum and exact arithmetic gains held up with
a new profile. The fresh policy result was favorable only in the
second experiment; do not treat it as an established cold-start
gain. The full Linux rehearsal passed, including the focused race,
56 CLI cases and 36 parity fingerprints. The report's rehearsal
revision pins the same runner and benchmark sources before these
evidence files were added. Native results are pending. No default
build change or integration is implied.

[Linux report](results/linux-report.txt) · raw sessions
[1](results/session-1.csv), [2](results/session-2.csv), [3](results/session-3.csv).
