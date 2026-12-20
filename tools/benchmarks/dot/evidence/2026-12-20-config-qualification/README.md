# H.8g: qualify both overlay modes and prepare maintained source

The previous Fold and independent review covered a generated overlay, not a
shippable source tree. This candidate keeps the prototype's guard planning,
private iteration reads and consequence routing in tracked Go files. The
rejected guard-walk, fused and row-write variants remain research history.
The maintained runtime does not read the experiment switches or export an
API for executing a caller-owned AST. Main is not modified by this work.

## Checks

- [Owner's Fold evidence](results/fold-hardened.md) records the exact H.8f
  overlay and the test-precondition issue. Its native timing is not attributed
  to this maintained runtime.
- `bash run.sh` regenerates H.8f from the pinned historical tree, checks all
  20 source fingerprints, and applies only the fixture fix before separately
  testing the all-unset and enabled modes. The enabled ownership test no
  longer assumes an unset runtime has a plan. The unset test explicitly checks
  that an owned checked tree still uses all conservative admission routes.
- `bash qualify-maintained.sh` qualifies real CLI binaries with six policy
  specimens against the separate rational oracle and 56 baseline fixtures.
  The candidate runs with the switches unset. This runner also assembles the
  prior hardened overlay from exact source for an additional control.
- `go test -count=1 ./...`, `go vet ./...`, and
  `go test -race -count=1 ./...` run directly on the maintained candidate
  on Linux. H.71 and H.7 run against its ordinary CLI binary.
- `bash time-maintained.sh WORK` uses the scratch WORK from the CLI runner,
  on an otherwise idle host, optionally pinned to one allowed CPU. It compares
  36 public source fingerprints and times three lanes with test-only probes.
  The prepared workload is not a public API and neither resident timing
  includes OS process startup.

All 53 diagnostic codes, families and per-source reference counts were retained.
Only source locations and necessary source fingerprints changed.
No integration, release, or language-wide superiority claim is made.
Independent review and native qualification of this exact maintained runtime
are separate next steps.

## Linux timing screen

See [paired summaries](results/linux-timing.txt) and
[255 raw samples](results/maintained-timing.csv). Against the previous
maintained runtime, the candidate reduced validate-and-execute time by 20.92%
and reused-tree time by 20.33% in the 512-row case. Checksum and governed
execution improved 11.03% and 15.29% respectively. The validation-only
difference was inconclusive. All five comparisons against the enabled
hardened overlay had intervals crossing zero; this neither declares equal
speed nor settles the possible warm cost. No cross-language timing was run.

## Maintained review follow-up and native entry point

The review follow-up changes no runtime behavior. It documents the
single-owner exception to the storage lock, tests the synchronous body
allow-list (including nested branches), and covers live marker transitions,
nearest-binding shadowing, stale caller-owned guard metadata, and the guard
preparation limit for both logical operators.

Run `bash fold-maintained.sh FULL_COMMIT TREE` from an isolated detached
checkout of the reviewed revision (pass the script's repository path when
invoking from the root). The runner rejects dirty or mismatched source and
requires Android ARM64 for a Fold pass. Both build and timing stages use
archives of tracked candidate source only. The report records the full
revision, tree, environment, native tests, exact fixture/fingerprint
comparisons, and paired timings. It does not run Android race detection.
`linux-rehearsal` as a third argument exercises the same runner on Linux
without producing a Fold qualification marker.
