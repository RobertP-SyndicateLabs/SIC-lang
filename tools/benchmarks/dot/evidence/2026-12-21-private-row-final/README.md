# Pre-Runic storage decision: pack private rows without taxing WORK

One final scratch experiment, not a production patch. Builds are pinned
to `018be5e83d9bc65ecfede0f614d6f9506dbc7582`, tree
`92a707fd6972f2eb124a7014efff2a24b97ecdea`, whose maintained runtime
matches H.8g.

- **base** is the maintained runtime.
- **layout** is the earlier narrow guarded trial (56-byte common
  environment, but trades a bigger two-slot capture object for five-slot
  private rows). It is not a shipping baseline.
- **private** is the packed trial. A common compact object has a two-slot
  prefix plus a pointer to a tail kept only for eligible private rows.
  Slot flags share space with the retained entry fields. The existing
  storage map remains the spill path. No values, markers, refusals, or
  admission decisions are cached across rows. No unsafe runtime code.

On Linux amd64, common storage is 56 bytes in all three builds.
Two-slot capture storage measured 168 bytes (base), 192 (layout), and
160 (packed); individual slots were 56, 56, and 48 bytes respectively,
before size-class rounding. Test-only size measurement uses
`unsafe.Sizeof`.

The 512-row warm policy, 128-row refusal, checksum, and governed holdout
use 13 interleaved blocks on each of three CPUs per group. There are two
groups on the same machine, not two independent hosts. Go 1.26.4,
native Linux AMD64, PGO off, GOMAXPROCS=1. The separate WORK capture
holdout verifies 12,000 typed invocations and exact output in each
sample. Confidence intervals resample blocks within fixed sessions.

## Reproduce

Use six allowed CPU numbers for the two policy groups, then one for the
capture check:

```sh
bash tools/benchmarks/dot/evidence/2026-12-21-private-row-final/reproduce.sh 1 3 7 0 2 8 6
```

Only scratch copies are edited. No install, default build change,
checkout mutation, push or merge is performed by the script.

## WORK capture result

The packed trial removed the earlier capture allocation penalty. For
12,000 captures, the allocation count remained 96,015 in every build.
Allocated bytes were 8,833,500 maintained, 9,217,496 previous, and
8,449,496 packed (4.35% below maintained). The paired timing estimate
was 3.29% faster with interval [-10.05%, +15.36%], so capture time
is inconclusive. Smaller allocation volume is a result, not a timing
claim.

## Qualification and decision

The packed overlay matched all 36 execution fingerprints across
three lanes, all 56 exact CLI comparisons, and passed H.71 and the
live H.7 SIGINT/rebind check. H.71's drift-detection line is its planned
negative control. Canonical, CLI, and compiler package tests, vet,
and focused race checks passed. The overlay's static diagnostic
fingerprints were not regenerated or qualified; no Fold run was made.

The packed policy reduced allocations from 9,456 to 8,432 and
bytes from about 1.247 MB to 1.140 MB per execution (~8.5%).
The paired 512-row time change (negative means faster) was
-0.95% [-8.02%, +3.99%] in the primary group and
-2.89% [-8.44%, -0.10%] in the repeat group.
This does not meet the predeclared repeatable end-to-end timing bar.
Freeze the maintained optimized canonical reference for Runic benchmarking
rather than adopt or further tune this overlay. See [the reference handoff](PRE-RUNIC-REFERENCE.md).
