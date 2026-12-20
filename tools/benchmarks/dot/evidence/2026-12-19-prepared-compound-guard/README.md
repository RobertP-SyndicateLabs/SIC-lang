# Prepare compound-guard shape once during validation

Benchmark-only overlay on the exact earlier compound-guard evidence commit.
Maintained compiler and language sources remain untouched. This is pre-Runic
research, not an adoption or cross-language performance claim.

## Lanes

- **clean**: repository compiler with benchmark harness, no overlays.
- **off**: same executable as the experimental lanes, with neither the old walk
  nor the new plan activated. The extra AST field is still present.
- **walk**: previous prototype, which inspects shape on every preflight.
- **plan**: the existing semantic-validation visit recognizes eligible root
  guards and prepares a deduplicated list of prefix names in first-visit
  order. Runtime still looks up live nearest bindings and their protection
  markers. The original logical check handles any protected match or absent
  plan.
- **fused**: the same plan also eliminates the extraction, JSON and divisor
  syntax scans for guards whose complete shape contains none of them.
  The original lifetime poll and fractional-consequence gate still run in
  their original order; budget charges, expression evaluation, output
  publication and diagnostics are unchanged by design.

The only eligible shapes are bounded left-associated homogeneous AND or
OR chains of three through sixteen logical nodes, with comparison leaves
between integer literals and/or references. The left prefix determines the
logical preflight; the final right comparison has no nested logical check.
Work uses the runtime's single mutating owner, with no writes or callbacks in
preflight. Names are deduplicated per visit, not retained binding values or
cross-run authority. The checked trees in this experiment are not mutated.
The canonical AST is publicly mutable today; the benchmark annotation is
not a trusted certificate and is not suitable for arbitrary mutable trees.

The policy fixture has one prepared expression with three unique prefix
names: capacity, numerator, denominator. That plan performs at most three
name lookups per ordinary row inside this logical scan versus the old
repeated prefix passes. This is a structural bound, not a measured billing
or throughput number.

## Qualification and reproduction

The separate rational oracle confirms policy status and bytes for six
row allowances. Against the disabled runtime the execution tests compare
error text, output and cancellation poll counts on those fixtures at six
poll cutoffs. An additional 72 preflight cases per planned lane and layout
compare raw/missing, shadowed, live protected and fraction bindings with
cancellation or normal entry. The full canonical and compiler suites and
focused race tests run with the fused lane selected.

Run `bash tools/benchmarks/dot/evidence/2026-12-19-prepared-compound-guard/reproduce.sh`
with Go 1.26.4, Python 3 and Git. Set `SIC_BENCH_CPU` for Linux affinity if
desired. The fresh measurement checks and executes source inside an existing
benchmark process; it does not include OS process launch. The prepared lane
reuses a checked immutable tree while creating fresh execution state. The
check-only case isolates parse and validation time, including plan creation.
Two linker layouts are still one machine; no Android benchmark was run.
Results use 11 randomized paired blocks per case/layout, with bootstrap
intervals of paired medians. Negative percentages mean less time.

## Setup costs

Parse/validation medians allocated 116,848 bytes in clean, 118,224 bytes
with the extended AST and planning off, and 118,296 bytes with planning on
in both layouts. The plan itself accounts for 72 bytes and two allocations
on this fixture; the optional AST field accounts for 1,376 bytes before any
plan is built. No change in median allocation count for the reused policy.
The check-only timings did not isolate a repeatable timing penalty.

## Performance decision

The initial five-lane screening was noisy. The default linker layout put
the plan 8.92% ahead of clean in a full run, but seed 7 did not establish a
win. The fused experiment did not establish an improvement over plan-only.
Neither checksum nor governed sentinel established a slowdown; intervals
were wide, so absence of a slowdown is not established.

An independent timing pass on the same binaries/host used different block
ordering, 15 paired blocks, 80 ms per invocation, and just the two policy
phases and three lanes. Qualification was no longer running concurrently.

| Policy phase / layout | Plan vs clean (95% interval) | Plan vs same binary off (95% interval) |
|---|---:|---:|
| Fresh / default | -7.08% [-9.36%, -3.52%] | -7.45% [-12.00%, -4.44%] |
| Fresh / seed 7 | -4.28% [-5.40%, +0.18%] | -4.75% [-5.68%, -2.05%] |
| Reused / default | -6.47% [-7.26%, -2.15%] | -4.79% [-10.02%, -0.59%] |
| Reused / seed 7 | -0.93% [-15.15%, +0.32%] | -3.51% [-7.10%, -1.14%] |

The plan beats its disabled control on both layouts, with fresh and
reused trees. Against the maintained binary the default-layout benefit
repeats, while seed 7 remains inconclusive. Retain plan-only research.
Do not adopt the AST-wide size increase or the fused lane based on these
results. A compact private sidecar that does not enlarge unrelated AST
nodes, followed by sentinel confirmation and second-host or Fold
measurement, is the next candidate to evaluate.
