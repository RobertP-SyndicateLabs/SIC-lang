# One local read per distinct name at control admission

Scratch-only experiment on the Fold-qualified `ef70e8d` source tree.
Linux x86-64, AMD EPYC 9V74, Go 1.26.4. This does not change the
maintained runtime or the Fold qualification.

The existing consequence guard describes only the prefix where a
short-circuit decision can depend on a preceding expression. Control
admission must cover the *whole* chain. The trial keeps the prefix plan
unchanged and marks a plan usable for control only if the final
comparison adds no uncovered reference. It also requires an executor
that owns its checked tree and an isolated, marker-free iteration
table that currently contains every name. Otherwise it takes the
original path. It stores no binding values or marker decisions, and
does not reuse a check across admission or execution boundaries.
Lifetime checks, expression evaluation, resource charges, effect and
diagnostic ordering, and the post-evaluation taint check stay in place.
The initial protected-conditional dispatch scan is unchanged.

In a **separately instrumented build**, the 512-row policy took the new
path 1,024 times (two admissions per row). The tested range guard
mentions six references to three names; the plan can test three live
local presences instead of walking six references at each admission.
This does not halve the work of the entire guard or policy. Zero-row
and early-refusal checks establish where the path was and was not used.
The timed binary has no activation counter.

## Result

Twenty-three randomized blocks on CPU 4, plus one discarded block.
"Off" and "on" are the same binary in separate processes. Both contain
the validation change; "baseline" is unmodified maintained source.
A negative paired change means lower elapsed time.

| Workload | Baseline median | Trial on median | On vs off, paired (95% interval) | On vs baseline, paired (95% interval) |
|---|---:|---:|---|---|
| Validate and execute 512 rows | 5.160 ms | 5.224 ms | -2.40% [-10.19%, +0.95%] | 0.00% [-2.51%, +3.60%] |
| Warm, checked manuscript | 5.060 ms | 4.961 ms | -1.21% [-5.32%, +1.81%] | -1.30% [-3.15%, +2.53%] |
| Checksum, 25,000 | 31.939 ms | 31.398 ms | -3.21% [-5.46%, +0.59%] | -3.10% [-5.88%, -0.93%] |
| Governed, 12,000 | 23.203 ms | 24.116 ms | +1.93% [-1.34%, +8.47%] | +3.59% [-2.43%, +10.44%] |

The [second independently shuffled run](results/confirm.txt) found a
small warm checked-manuscript advantage (**1.87%** less paired time,
95% interval **0.83–4.78%** less, 19/23 wins) versus the same binary
with the switch off. Versus the unmodified maintained build, however,
the warm difference remained inconclusive (**1.68%** less, interval
**4.19% less to 0.68% more**). The full-source comparison against
maintained improved 1.50% in the second run but was flat in the first.
The checksum difference did not separate from zero in either
same-binary comparison.

The shortcut reduces work, but the evidence does not justify carrying
a new planning path in production. The next experiment should target
the profiler's larger expression execution cost rather than spreading
similar lookup shortcuts to more boundaries.

## Qualification and reproduction

All 36 source behavior fingerprints match across the three lanes.
The 56 CLI outcomes match the baseline with the trial off and on.
The scope test covers the tail reference, uncached live marker
transition, unresolved local lookup to a protected parent, raw-empty
shadowing, and unowned/nonprivate paths. The disposable compiler's
diagnostic registry retained all 53 diagnostic identities and source
reference counts; only coordinates and necessary fingerprints changed.

From the repository root on a permitted core:

```bash
SIC_BENCH_CPU=4 bash tools/benchmarks/dot/evidence/2026-12-20-local-control-plan/reproduce.sh
```

The runner archives the exact source, exercises both modes, and writes
all data to disposable directories. Results are under [results](results/).
