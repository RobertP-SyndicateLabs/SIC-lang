# Integration Qualification I — final disposition (2026-12-26)

**Creator authorization: GO for controlled main integration of I-A and I-B only.**
This decision supersedes pending statuses in the historical [review report](REPORT.md)
and [reproduction packet](README.md). Those source qualification records are retained
unchanged. This disposition is not a broad release, a default Runic selection, or
authorization of additional research candidates.

## Exact scope and preservation

| Reference | Commit | Tree |
|---|---|---|
| Pre-integration main / rollback | `258b2ece72dbdc6ca756b3f6dc3ae6adbf56ab9e` | `76f83d1434b0755f1ed0cfccfd9c76f417cb41ed` |
| I-A canonical consolidation | `dfb99ecd3c046931f5083b6b81a838176f290dc0` | `042c67b335d4dc34191307c89abf3ef74e55f604` |
| I-B opt-in Runic | `87d5f3552e0fe3b43e60c30fdefe9b42a0d1eecd` | `a961b886dc2d92a2423ec2953eeb43634daeb371` |
| Preserved research head | `1226de72ac4e476bb70347d746a0c4420374cc4b` | `04f00613e0e55758fc5f5ee1ec7ccc205585cbc7` |

The reviewed evidence checkpoint is [5f07ffd](https://github.com/RobertP-SyndicateLabs/SIC-lang/tree/5f07ffd463e188da2ca10f84b1d43c9939539ba4).
The two individually qualified source commits are consecutive descendants of the
pre-integration main. Subsequent changes are documentation and qualification
artifacts only. Before merging, verify the final runtime diff against I-B,
rerun regression and CLI qualification, and stop on unexpected changes or failures.
The [source inventory](SOURCE_INVENTORY.txt) and [source map](SOURCE_MAP.md)
record the original selected source changes.

Canonical and historical execution remain default; the bounded direct-PC
numeric Runic preview requires explicit `sic runic` selection.
There is no automatic dispatch/fallback, grammar change, additional optimization,
proof-consuming specialization, native execution, RuneCode serialization, PGO
activation, or release/tag publication in this authorization.

## Qualification and review

- Linux AMD64 on Go 1.26.4: full test, vet and race qualification for the pinned
  runtime, 56 exact CLI fingerprints, six policy limits, H.71/H.7 and actual
  preview refusal and cancellation. The Runic qualification recorded 23,384
  execution-prefix comparisons and 45,561 malformed/meaning-altering/stale controls.
- Physical Android ARM64 (Galaxy Fold, Termux, Go 1.26.4) on the exact
  I-A/I-B trees: owner-reported native correctness passes, regression
  and CLI parity, live cancellation and budget refusal. Android race
  detection was **not run**. See [native outcome](evidence/FOLD_NATIVE.md)
  and [I-A](evidence/fold-a-noninferiority.csv) /
  [default-path](evidence/fold-default-noninferiority.csv) aggregate CSVs.
  Original physical timing rows remain on the owner's device.
- Canonical Fold timing: 18/18 primary cells noninferior under the prespecified
  5% margin; all ten substantive CLI workloads improved (10.0–54.2% reduction
  in paired elapsed time). Adding the preview: 17/18 primary cells
  noninferior, including every substantive cell. The sole inconclusive
  process-startup cell had paired ratio 0.9785, interval 0.8984–1.1402;
  no guaranteed startup improvement or noninferiority.
- Linux noninferiority retains unresolved cells: canonical 13/18 after
  primary and distinct focus screens; default-path integration 9/18.
  No confirmed material regression was established, but uncertainty is not
  a pass. Earlier raw trials and focus results remain archived.
- For the measured 10,000-iteration fresh nested named WORK (complete
  admission), Runic achieved 5.094x paired speedup on the Fold and 6.2557x
  on Linux against the optimized canonical executor. Prepared nested
  execution on the Fold was 5.181x; allocations fell 330,012 to 9 and
  cumulative allocated bytes 35,201,408 to 956. These are workload-specific
  measurements, not peak memory or whole-language rankings. Tiny fresh
  invocations favored canonical. External-language comparison remains a
  bounded separate research contract.

Independent GPT review on 2026-12-26 inspected the pinned GitHub candidates,
selected source entry points, scripts and evidence, verified the Fold
aggregate classifications and recalculated the Linux Runic timing results.
It recommended both I-A and I-B GO with the caveats above, without independently
rerunning the full Go suite or obtaining the original Fold timing rows.
The Creator subsequently explicitly authorized the controlled merge after
reviewing its exact scope.

## Rollback and next work

Preserve the pre-integration commit and all branch history. If integration
must be undone, review a revert of the merge commit against its first parent,
rather than rewriting public history; preserve the research and integration
branches. See the [historical rollback procedure](REPORT.md#disposition-and-rollback).
The merged tree must match the final reviewed integration head, with I-B
runtime unchanged. Future experiment adoption, automatic dispatch and
release publication require separate review and Creator authorization.
