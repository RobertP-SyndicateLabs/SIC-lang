# Checksum control: storage path and linker placement

The [packed-slot experiment](../2026-12-19-packed-slot-pairs/README.md)
showed a 7.32% checksum penalty on its confirmation build despite
preserving the measured WORK allocation footprint. This follow-up
tested whether the checksum actually traverses compact entries,
whether splitting the cold compact scan helps, and how sensitive the
measurement is to the linker's function placement.

On Linux AMD64 (EPYC 9V74, Go 1.26.4), a separate instrumented build
recorded **350,014 map-path lookups and zero compact-slot scans**
during the checksum. The 512-row positive control took the compact
scan path 65,925 times. Instrumentation was not present in any timing
or profiling binary. CPU samples remained concentrated in expression
evaluation; the short profiles do not isolate a single cause of the
extra elapsed time.

The timed lanes are original source, the previous packed overlay,
and the packed overlay with the rarely used compact scan split out of
the ordinary lookup function. Default linkage and two explicitly
shuffled linker layouts were tested in 15 paired blocks each.
Negative changes are faster relative to the clean build of that layout.

| Linker layout | Checksum packed | Checksum split | 512-row packed | 512-row split |
|---|---:|---:|---:|---:|
| Default | +3.71% | +7.22% | -8.66% | -6.90% |
| Seed 7 | +7.43% | +15.95% | -2.56% | -2.61% |
| Seed 23 | -1.74% | -2.33% | -6.99% | -7.17% |

The packed checksum intervals span zero in this run. The split lane
regresses on seed 7 (95% interval +5.81% to +21.77%); it is not a
reliable fix. Even the clean source produced checksum medians of
36.179, 37.459, and 39.845 ms across the three links. This shows
the comparison is sensitive to linkage; it does not establish
that function placement is the sole cause of the original gap.
Both overlay lanes retained the 1,024 allocation savings on the row
case in every layout. The split passed 200 cross-build behavior
vectors and focused race tests.

**Decision: do not adopt either overlay or choose a flattering
linker seed.** Target the clean runtime's row cost separately; use
this checksum as a regression guard and use multiple layouts when
making small performance claims from separate binaries.

## Reproduce

```sh
taskset -c 4 bash tools/benchmarks/dot/evidence/2026-12-19-checksum-isolation/reproduce.sh
```

Uses disposable checkouts and writes raw data and CPU profile summaries
locally. No maintained code changes, merge, or Android qualification.
