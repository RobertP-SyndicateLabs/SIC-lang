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

## WORK parameter storage checkpoint

Ordinary calls keep up to four evaluated arguments in a small local buffer;
append supplies the larger-arity fallback. The callee still takes each
parameter as its own retained copy, with the same source-order type,
duplicate and protection handling. No lifetime, accounting, seal, or
effect-publication policy changed. The diagnostic-source fingerprint was
updated; the registry and manuscript source locations are unchanged.

At 10,000 calls, allocation counts fell by 10,000/20,000/30,000/30,000
for the 1/2/4/6-argument cases respectively. The zero-argument case was
unchanged. These are counts, not peak memory claims. A prototype that
also grouped retained parameter values into one allocation was not included:
one long-lived parameter could keep unrelated neighboring values alive.
The ownership test changes the caller's argument buffer while the callee
is running and confirms neither retained parameter is changed.

In 25 randomized Linux CLI pairs per case, the six-argument median
was 3.7% lower (20/25 wins); four arguments had a 10.0% lower median but
a wide range, and the other call shapes were inconclusive. The zero-argument
median was 4.4% higher with a wide range crossing zero; rerun this control
before adoption. Do not infer a general wall-time improvement from these
measurements. All seven timed manuscripts matched their expected output.

Run `GOMAXPROCS=1 taskset -c 3 python3 tools/benchmarks/dot/call_bench.py
/path/to/previous-sic /path/to/candidate-sic` from a disposable directory
(use the script's absolute path if not at repository root). It writes the
generated call cases and work-call-raw.json in the working directory.

## Follow-up on the isolated checksum concern

Reran the previous effect-plan commit, not the WORK checkpoint, versus
its parent. Matched toolchains, one pinned CPU, 19 randomized pairs per
workload and linker layout, plus two discarded warm-up rounds. The default
layout and four fixed Go linker randomization seeds were separate strata.

| Linker layout | Checksum paired change | Protected branch paired change |
|---|---:|---:|
| Default | -0.25% | -13.73% |
| 17 | -5.93% | -15.74% |
| 71 | -1.25% | -16.97% |
| 1049 | +0.89% | -16.85% |
| 4099 | -2.33% | -13.95% |

The initial 3% checksum slowdown did not reproduce consistently; exact
cause remains unproven. The protected-branch gain remained across all five
layouts. This is not a claim that every binary layout or machine is neutral.
For the same rerun, build the parent of the effect-plan commit and the
effect-plan commit as before-plan-sic/current-sic with ordinary link flags.
Then build the two commits with `-ldflags="-randlayout N"` for the four
seeds as layout/before-N and layout/after-N in the working directory.
Run check_layout.py from that directory, pinned to one CPU with
GOMAXPROCS=1. It writes layout-raw.json.

## Short-decimal checkpoint

Parsing 1–18 digit unsigned ASCII spellings now validates and accumulates
in one pass. An 18-digit magnitude fits int64; signed or longer spellings
keep the old arbitrary-precision fallback. Invalid bytes still fail as
syntax. The oracle covers 4,000 deterministic decimal samples plus signed
and overflow boundaries, and all single-byte non-digit suffixes. No grammar
or authority effect or execution accounting moved.

Against 29a2f730, the dedicated 50,000-integer JSON-array workload used
6.25% less wall time by median paired difference (24/31 wins, middle half
0.42%–10.30% less); both binaries produced the same exact final integer.
This is one large integer-heavy fixture, not a general JSON throughput
claim. Ordinary checksum/call cases were effectively flat. The isolated
short-decimal parser was faster; signed and arbitrary-precision fallback
timings were noisy. No peak-memory, native Fold, or release claim.

To reproduce, build the parent and candidate with the same Go toolchain.
From a disposable directory, use the full path to the script:

```sh
GOMAXPROCS=1 taskset -c 4 python3 /path/to/json_decimal_trial.py \
  /path/to/old/sic /path/to/new/sic
```

The script writes the generated SIC manuscript and paired JSON timings to
the working directory. Choose a valid CPU for the host.

Two unrelated frame trials were not included: lazy temporary ledgers saved
about 1 MB of allocations in the call workload but did not reliably save
CLI time; borrowing instructions instead of copying them slowed the
checksum by about 5%. The current WORK storage model is unchanged here.

## Compact invocation bindings

Admitted ordinary, unsealed canonical calls with no broad/selected context
may store at most two R4 keys inline. A protected parameter uses two keys
(payload and its marker), so the frame selection uses metadata to avoid a
known spill at parameter binding. Third-key writes and operations needing
the original backing (including live traversal and visible-generation
publication) materialize a normal map. The environment pointer remains
the storage identity. A spill holds the existing write lock and clears
the temporary slots; immutable snapshots remain independent. This is not
a change to parameter, lexical, authority, budget, or lifetime policy.

The differential storage tests compare normal map and compact storage for
exact marker/payload retention, empty entries, full/visible snapshots,
merge, restore, delete and traversal. A race test checks concurrent visible
snapshots while the owner mutates an initially inline protected value.
The compact_boundary.py CLI comparison adds fallback due to a third
binding, due to a protected argument, and due to CHAMBER snapshotting.
The expected integer results are specified before timing.

Run the previous/current binaries through both call_bench.py and
compact_boundary.py, pinned to one CPU with GOMAXPROCS=1. The scripts write
per-run wall times in the working directory; CPU pinning and native Fold
checks remain platform-specific.

Against c09fa09 on Linux AMD64 with Go 1.26.4, 25 randomized CLI pairs
showed 4.75% less time for 10,000 ordinary two-argument calls (21/25 wins;
middle half 0.66%–9.88% less). The in-process run measured about 3.52 MB
less allocation traffic and 20,000 fewer allocations for that workload
(140,123 to 120,123). This is not an RSS or native-device claim.
The larger decision-loop control was noisy. The third-binding case
showed a possible 1.75% slowdown (middle half -1.12% to +5.30%).
The protected-argument and chamber cases were inconclusive on time.
The first trial's known protected spill had shown a slowdown, so the
review candidate preserves the normal map for that case.

## Same-session Gate H versus full optimization branch

See [cumulative Linux benchmark and Fold rehearsal](evidence/2026-12-18-cumulative/README.md)
for exact revisions, raw timings, reproducer, and the native qualification
helper. New benchmark evidence belongs in this branch.

## Bounded numeric JSON arrays

See the [integer-array evidence and reproducer](evidence/2026-12-18-integer-json/README.md)
for the narrow standard-validated path, exact decoder agreement, and a
same-contract end-to-end policy benchmark.

## Domain scorecard

See the [domain-by-domain scorecard](DOMAIN-SCORECARD.md) for the
current evidence on speed, exactness, governance, memory, portability,
tooling and interoperability. It also identifies unmeasured domains.

## Prepared and tandem ledger probe

See the [benchmark-only prepared/typed/parallel experiment](evidence/2026-12-18-tandem-ledger/README.md)
for a single ledger and 64 independent ledgers, including Go/Python
references, step/cancellation parity and ordered results.

## Exact budget batching probe

See the [uncancellable typed-ledger experiment](evidence/2026-12-18-batched-ledger/README.md)
for guarded batch accounting, strict fallback, and separate measurements
for live cancellable execution. Production behavior is unchanged.

## Live ledger budget precheck

See the [live cancellation experiment](evidence/2026-12-18-live-ledger/README.md).
It retains the original Err polls and logical step counts. The
channel-only timing control is not a qualifying replacement.
