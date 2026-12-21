# Five inline slots for private row-local bindings

Two scratch experiments, not a production integration. They target the
allocation-heavy typed binding path isolated in the previous profile.
Both use the exact baseline `9b13c3fc6822949f77142f77c744bab72fea1db9`,
tree `27769db74b30810a971b4d5fc7eedf1d8f7d4c0a` (runtime unchanged
since H.8g); native Linux amd64, AMD EPYC 9V74, Go 1.26.4, PGO disabled.

- **Base:** maintained execution and storage.
- **Layout control:** changes the compact storage reference to a slice
  so it can represent differing capacities. Existing compact lanes still
  have two slots. This control exposes the effect of changing the shared
  layout independently of choosing five slots.
- **Broad trial:** five slots inline in each freshly constructed,
  allow-listed private frame. Spill uses the existing locked map
  transition. This isn't frame reuse; no row's contents carry forward.
- **Guarded trial:** same as broad, but select five slots only when an
  already-eligible synchronous body has 3 to 5 direct bindings. Size
  selection happens once before the loop. No locals, tiny frames,
  and ineligible or externally supplied trees keep the ordinary path.
  A protection marker is still live; no runtime binding outcome or
  admission decision is cached.

Each experiment interleaves three lanes in 13 blocks on each of three
CPUs after discarding a warmup block. Full 512 rows and the 128-row
refusal use the same prechecked policy with verified result/refusal and
output. Checksum and governed execution are holdouts. Pairing uses
within-block ratios then the median of the three session medians, with
resampling within sessions. Comparisons between experiments are not
paired. Run from the repo with six allowed CPU IDs (three per experiment):

```sh
bash tools/benchmarks/dot/evidence/2026-12-21-private-compact-rows/reproduce.sh 1 3 7 0 2 8
```

Overlay source exists only in scratch checkouts. These are Linux-only
research measurements; they do not qualify a native Android build or
authorize a merge. The test for a private frame explicitly verifies
that updating and then spilling a marker preserves payloads and does
not leak values to the parent or the next frame.

## Broad trial

The 512-row policy used 1,024 fewer allocations (9,456 to 8,432)
and about 82 kB fewer allocated bytes (6.6%). The paired timing
estimate was 5.25% faster, but the interval ran from 6.99% faster to
2.37% slower. The governed holdout has a private frame but no local
bindings, so it paid for empty slots. It allocated 8.30 MB versus
4.65 MB and took 6.89% longer [1.98%, 14.40%]. That is a concrete
regression, not an acceptable exchange for lower policy allocations.
The broad trial passed compiler, canonical, and CLI tests and vet,
plus focused compiler race checks. Both variants matched 36 execution
fingerprints and 56 exact CLI cases, and passed the H.71 differential
and H.7 interrupt/rebind checks; the output-drift marker is the H.71
negative control. The scratch diagnostic registry was not regenerated
or qualified.

## Guarded trial and decision

Same verified saving of 1,024 allocations and ~82 kB on the 512-row
policy. The guarded build was 4.38% faster than maintained
[0.76%, 11.67% faster], with all three session medians favorable,
and 6.39% faster than the layout-only control [0.82%, 13.05% faster].
This is one favorable trial of the guarded build on one host, not a
second independent replication of that exact variant. Timing for
the 128-row refusal, checksum, and governed holdout remains inconclusive.

The limiter removed the measured broad timing regression, but the
governed holdout still allocated ~384 kB more per execution (~8.3%);
the layout-only control incurred essentially the same extra bytes.
The guarded build is not adopted. Keep the 1,024-allocation saving as
a concrete target and test a representation that does not widen the
shared storage header. Repeat the timed comparison before qualifying
anything on the Fold.
