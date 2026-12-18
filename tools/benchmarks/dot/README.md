# Dot pre-Runic optimization review

Base: Gate H merge 391e294fb69601335d55c3451f3d49e74247a17c.
This branch is an optimization candidate for independent review, not
mainline adoption, a public release, or Runic work.

## Review by commit

1. Allocate lexical binding maps on first insertion. Ordinary reads capture
   the binding and visibility-marker presence under the original lock, not
   the full restoration snapshot. Existing authoritative storage, typing,
   and publication rules still apply.
2. Add/subtract small exact fractions with an equal denominator without
   constructing arbitrary-precision rationals. Overflow, heterogeneous
   denominators, larger operands and other operations use the existing path.
3. Carry one fresh predecessor inline for protected effect plans. Spill on a
   second distinct destination and retain first-seen order. Revalidate every
   predecessor before the first publication. Do not reuse a plan between
   executions or cache its authority, budget, or binding state.

## Measurements

Linux AMD64, AMD EPYC 9V74, Go 1.26.4, one pinned CPU, GOMAXPROCS=1.
CLI medians use 31 randomized within-case pairs after two warmup rounds;
both binaries must match exact outputs, status, and diagnostics. Percentages
below are differences within each pair, not ratios of separate medians.
These microbenchmarks do not establish memory use on a real workload,
Fold performance, language-wide superiority, or cross-architecture parity.

- The binding patch had previously used about 14% less time on the integer
  checksum, 8% less on a protected loop, and 10% less on one exact fraction
  loop. It did not show a clear JSON improvement. The call-heavy timing was
  noisy and remains a large gap versus established language baselines.
- The fraction patch cut the 12,000-iteration fraction loop by about 22%
  relative to the binding patch, with about 56% fewer allocations in that
  case. The unequal-denominator case showed no clear wall-time change.
- The effect-plan patch cut the 12,000-iteration protected one-destination
  loop by about 15% (29/31 paired wins) and two-destination loop by about
  9% (26/31), relative to the two earlier patches. Smaller/other cases were
  not a broad speed claim. Importantly, the unchanged integer checksum
  control had paired medians 3.2% slower initially and 3.4% / 2.7% slower
  on two separate CPU-pinned repeats (middle halves crossed zero). The
  cause is unresolved; retain this as a possible regression and require
  independent retesting before adoption.

The next priorities are ordinary WORK/local binding throughput and a
realistic JSON corpus. Keep raw-language comparisons, but also add matched
implementations of the same assurance contract. Compare latency/throughput,
allocations and peak memory separately from denial parity and readability.
These are pre-Runic measurements; no branch step changes source grammar.

## Reproduce the third commit

Build the second commit and this branch using separate worktrees and the
same Go toolchain. From the repository root on Linux:

```sh
go build -buildvcs=false -o /tmp/sic-dot-candidate ./cli
# Build the second commit as /tmp/sic-dot-previous from its own worktree.
GOMAXPROCS=1 taskset -c 4 python3 tools/benchmarks/dot/plan_bench.py \
  /tmp/sic-dot-previous /tmp/sic-dot-candidate
go test -count=1 ./...
go vet ./...
go test -race -count=1 ./...
python3 tools/h71_differential.py /tmp/sic-dot-candidate
python3 tools/h7_signal.py /tmp/sic-dot-candidate
```

Choose a valid CPU for the host. The script writes dot-plan-raw.json to
the working directory. Native Fold checks should precede adoption.
