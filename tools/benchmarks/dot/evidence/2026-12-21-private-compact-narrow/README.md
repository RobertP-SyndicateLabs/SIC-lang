# Compact private rows without widening ordinary storage

A scratch follow-up to the five-slot row optimization at `40a07df`.
No maintained source or build default changed. The runtime source used
by the baseline still matches the native-qualified H.8g runtime.

The preceding guarded layout embedded a three-word slice header in every
storage environment. The new trial keeps a single pointer in that field
and puts the slice header inside each compact storage object, next to its
slots. Ordinary map-backed frames do not allocate or carry that header.
The preexisting two-slot compact objects also use the pointer, so they
need retesting; this experiment does not assume their performance is
unchanged. There is no unsafe implementation code. A test-only
`unsafe.Sizeof` measurement checks the shared object width.

- **base:** maintained two-slot representation and ordinary row maps.
- **layout** in the timing output: the previous *guarded five-slot*
  candidate with the widened shared header, not the older slice-only
  control.
- **private** in the timing output: same guarded row-selection logic,
  with the one-pointer shared field. Only selected private row frames
  use five slots. Logical scope, spill, active protection, and refusal
  order remain governed by the existing operations.

Both timing groups use native Linux AMD64, Go 1.26.4, no PGO, three
different cores per group (same host) and 13 paired blocks per core.
GOMAXPROCS=1. Confidence intervals resample blocks within a group
conditioned on those sessions. This is not a cross-language comparison.

From the repo, with six permitted logical CPUs for the two policy groups, plus one for the capture control:

```sh
bash tools/benchmarks/dot/evidence/2026-12-21-private-compact-narrow/reproduce.sh 1 3 7 0 2 8 6
```

The harness makes a clean clone, builds the exact maintained and two
scratch lanes and checks observable behavior before timing. It does not
install a binary or update a Git reference.

## Structural and behavioral evidence

Shared environment widths were 56 bytes maintained, 72 bytes wide,
and 56 bytes narrow. The narrow lane matched all 36 source-execution
fingerprints and 56 CLI cases, passed the H.71 differential and H.7
interrupt/rebind checks, and passed canonical/CLI/compiler package
tests, vet and focused compiler race. H.71 reports its deliberate
output-drift negative control as detected. Scratch diagnostic
fingerprints were not regenerated or qualified. No Fold run.

## Two-slot capture holdout

A prepared manuscript executes 12,000 typed WORK result captures and
each sample checks the exact output. This exercise was measured in 13
paired blocks on CPU 6. The narrower candidate took 1.91% longer at
the paired median but the interval crosses zero (-4.55%, +6.89%).
Allocation counts held at 96,015; allocated bytes went from 8.83 MB
to 9.22 MB (+4.35%). The previous widened variant had effectively
the same increase in bytes. Moving the header off ordinary frames
does not restore the old compact object's footprint.

## Policy and holdout findings

The 512-row policy saved 1,024 allocations per execution (9,456 to
8,432) and about 74 kB in both groups. Five of six session medians favored
the narrow candidate. Primary paired time was 8.28% shorter
(interval -20.12% to +2.30%); repeat was 8.23% shorter
(interval -10.87% to +1.32%). Neither interval excludes zero. No timing gain was established over the
previous widened guarded variant. Unlike that prior candidate,
the narrow candidate restored baseline allocation volume on the
governed holdout (4.65 MB instead of 5.04 MB). Its governed timing
remains inconclusive, not a speed improvement claim.

Keep this as a research candidate. The remaining two-slot capture
allocation increase is reason to keep the old representation on
that path if possible, then repeat the comparison before a native
qualification run. No change to the maintained runtime is proposed.
