# R.2c recorded measurement report

Linux AMD64 AMD EPYC 9V74, Go 1.26.4, PGO disabled. CPU 0 and 8 sequential sessions; 1,960 raw measurement rows, of which 1,470 retained (6 paired measured blocks per cell). All independent result, step, refusal and invocation-restoration assertions passed. No changed evaluator.

## Full fresh result: one WORK, including exact regeneration and both audits

| Workload | 512 canonical ms | 512 Runic ms | Paired speedup | Wins | 10000 canonical ms | 10000 Runic ms | Paired speedup | Wins |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| counter | 0.362 | 0.178 | 2.01x | 6/6 | 7.194 | 2.282 | 3.12x | 6/6 |
| accum | 0.588 | 0.277 | 2.10x | 5/6 | 10.631 | 3.283 | 3.25x | 6/6 |
| conditional | 0.974 | 0.384 | 2.67x | 5/6 | 18.158 | 4.543 | 4.00x | 6/6 |
| local | 1.147 | 0.416 | 2.86x | 6/6 | 22.317 | 6.414 | 3.40x | 6/6 |
| nested | 4.816 | 1.295 | 3.67x | 6/6 | 101.315 | 21.213 | 4.76x | 6/6 |
| wide | 0.800 | 0.410 | 2.04x | 6/6 | 15.895 | 6.603 | 2.47x | 6/6 |
| empty-refusal | 0.161 | 0.110 | 1.45x | 6/6 | 2.625 | 1.065 | 2.38x | 6/6 |

Both per-session medians favor Runic at 512 for all workloads (40/42 paired wins), and all 84 pairs at 1,000 and 10,000 favor Runic. At 0, 1 and 10 iterations fresh Runic is generally slower; one accumulation zero-iteration outlier favored it. At 100 the conditional and nested workloads won all six, local and wide won five, accumulation four (one session median unfavorable), counter three and empty refusal zero. No exact crossover is inferred between sampled sizes.

## Prepared execution and fixed-source shadow (10,000)

| Workload | Prepared canonical ms | Prepared Runic ms | Paired speedup | Prepared canonical B/op | Prepared Runic B/op | Canonical allocs/op | Runic allocs/op | Shadow fresh ms | Shadow vs canonical fresh |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| counter | 7.698 | 2.303 | 3.33x | 801,152 | 704 | 10,009 | 8 | 2.402 | 3.03x |
| accum | 10.457 | 3.231 | 3.17x | 1,601,232 | 720 | 20,010 | 8 | 3.219 | 3.34x |
| conditional | 18.003 | 4.775 | 4.03x | 3,841,232 | 720 | 60,010 | 8 | 4.711 | 3.86x |
| local | 23.616 | 5.686 | 4.18x | 8,961,232 | 752 | 80,010 | 8 | 6.059 | 3.67x |
| nested | 102.093 | 22.898 | 4.34x | 35,201,232 | 800 | 330,010 | 8 | 22.693 | 4.47x |
| wide | 15.296 | 6.160 | 2.47x | 5,921,229 | 4,320,718 | 80,009 | 60,007 | 6.427 | 2.48x |
| empty-refusal | 2.485 | 1.057 | 2.43x | 736 | 800 | 8 | 10 | 1.105 | 2.44x |

The 10,000-outer/30,000-inner nested workload performs 750,012 logical charges. Fresh Runic uses 211,386 allocated bytes versus 35,247,696 canonical, and 764 versus 330,153 allocations; prepared Runic uses only 800 allocated bytes and eight allocations versus 35,201,232 bytes and 330,010 allocations. These are allocation traffic, not peak memory. The 1025-bit seeded wide workload still allocates substantially in both lanes; exact arithmetic is not a fixed-width replacement.

## Evidence and limits

All raw rows (including discarded warmups) and full per-cell summary are provided in results/. Paired speedups are median ratios, not ratios of lane medians. Each cell summary reports paired min/max, MAD, counts and two session medians; short target duration and cloud host variability limit precision. The fresh nested 10,000 ratio ranged 4.29–5.17x. In two 512 cells (accumulation and conditional) one block lost; no results were suppressed. No Android reproduction, whole-language speedup, external language comparison or production adoption is claimed.

## R.2d evidence-directed priorities

1. Investigate fresh verification/preparation cost first for small WORKs; do not bypass regeneration. Compare independent audit, CHECK/parse, lowering and preparation in separately measured phases.
2. Profile the trace-free prepared counter, fresh-local, nested and wide cases before selecting evaluator optimizations. Small-integer prepared loop allocation traffic is already nearly constant; speed overhead remains in dispatch and canonical obligations, but the exact hot spots require profiling.
3. Treat wide exact arithmetic allocation as a separate investigation; preserve numerical limits and borrowed operand ownership. Do not infer an allocation reduction for the empty-refusal lane.
4. Keep the five lane boundaries, all exact conservation/cancellation tests, and this unchanged R.2b performance reference.
