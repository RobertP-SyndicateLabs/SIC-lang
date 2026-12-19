# Prepared, typed, and parallel ledger execution probe

**Benchmark-only.** No production runtime, syntax, Runic, or authorization
change. Baseline compiler revision: `be76e61d6d6a47b3a435c3de5620e41b8a009da3`.
The experiment starts from the exact 3,072-bit integer workload and gives
64 independent jobs different opening balances, alternating signs.

The borrowed ideas are small, bounded specialization from
[CPython's adaptive interpreter](https://peps.python.org/pep-0659/)
and mutable receiver storage from [Go's math/big](https://pkg.go.dev/math/big).
Neither idea is novel here. The SIC-specific question is how much ordinary
dispatch can be removed while retaining the checked program's budget and
lifetime semantics.

## Lanes

- **Tree:** production ExecuteCanonical on each source, including validation.
- **Prepared:** the same tree walker and fresh executor, reusing only the
  immutable checked manuscript/WORK index. The batch carries a separately
  prepared manuscript per job; no mutable execution state is shared.
- **Typed:** an internal Go test lowers one known public ledger loop to
  private mutable integer slots and precomputed source-positioned
  checkpoint tapes. It uses the original entry/exit instructions and
  publication code. Every logical expression/instruction charge and
  cancellation poll in the loop is replayed. This replaces neither
  arbitrary AST evaluation nor protected or effectful branches; it is
  not exposed as an execution path. No data-dependent choice on private
  values exists in the probe.
- **Go/Python:** idiomatic bare ledger implementations on the same values
  with independently checked exact outcomes, not implementations of SIC
  diagnostics, resource policy or governance.

Timing excludes prepared-lane source checking/plan creation, Python
worker pool startup, and all host output verification. Timed evaluations
include preparing their mutable state and forming result strings. Batches
use either one worker or four workers; Go and SIC use goroutines, Python
uses a warmed process pool. All modes run on the same four logical CPUs.
Results are stored by job index and verified in that order. This is
independent ledger parallelism, not speedup of a single dependency chain
and not yet asynchronous plan generation.

## Correctness scope

A 17-iteration typed loop is compared against the prepared tree walker
for all step-budget cutoffs, every deterministic cancellation poll, exact
diagnostic text and source coordinates, and already published output.
Both signs are tested. The 64-job test compares serial/original ordering
with one- and four-worker typed output. It separately forces two jobs to
refuse before publication and checks both unrelated neighbors finish.
All three tests passed under the Linux race detector. This is evidence
about the fixed public template, not a proof for arbitrary programs,
protected workloads, real host timing, or a production commit boundary.

## Reproduce

Use Linux, Git, Go 1.26.4, and CPython 3.12.16. From a scratch copy of
this evidence folder, set SOURCE to a disposable checkout of the pinned
baseline and save WORK as the absolute evidence folder:

```sh
WORK="$(pwd)"
cp dot_tandem_probe_test.go.txt "$SOURCE/compiler/dot_tandem_probe_test.go"
(cd "$SOURCE" && go test -c -buildvcs=false -o "$WORK/probe" ./compiler)
(cd "$SOURCE" && go test -race -count=1 ./compiler -run '^TestDotTandem(LedgerCheckpointParity|BatchIndependence|OrderedBatchRefusal)$')
GOMAXPROCS=4 taskset -c 4-7 python3 run_tandem.py --blocks 4
rm "$SOURCE/compiler/dot_tandem_probe_test.go"
```

Choose four valid CPUs on the target machine. The script writes raw timing
samples. No device run or production adoption is implied.

## What this can guide

A full production specialization would need an eligibility proof over
arbitrary checked AST, an escape/alias rule for mutable slots, a generic
fallback before effects, and explicit treatment of observations and
protected data. This experiment intentionally does not add those
capabilities. Start with small pure or public regions that can be tested
through their full boundary trace, rather than whole-manuscript JIT or
speculating across effect boundaries. Simply reusing a validated tree
and parallelizing independent requests answer different questions from
reducing per-instruction dispatch.

## Measured result

Linux x86-64, AMD EPYC 9V74, Go 1.26.4, CPython 3.12.16, GOMAXPROCS=4
with affinity to logical CPUs 4–7 (distinct core IDs). Four randomized
blocks, two timed samples per lane per block, and one warmup sample
per host. All sampled executions matched the independent cycle oracle.
Numbers are medians in milliseconds for the complete job or batch.

| Tasks/workers | Tree | Prepared | Typed probe | Go reference | Python reference |
|---|---:|---:|---:|---:|---:|
| 1 / 1 | 27.496 | 26.335 | 2.738 | 0.473 | 1.976 |
| 64 / 1 | 1,762.890 | 1,807.675 | 190.191 | 32.392 | 138.124 |
| 64 / 4 | 815.793 | 834.842 | 52.969 | 14.055 | 49.414 |

The typed work was about 10x faster for a single ledger and about 15x
faster than the ordinary walker on the four-worker batch. Typed was
faster than tree in all four paired blocks of each configuration. Both
Go and Python remain ahead; the typed four-worker batch is only about
7% slower than Python's four-process reference in this run, which is not
a confirmed cross-runtime win. Using four workers improved the typed
batch from 190.2 ms to 53.0 ms (about 3.6x). Preparation alone had no
reliable benefit in four paired blocks (two wins in each configuration).
This is short, same-environment benchmark evidence, not a confidence
interval or a comparison of fully equivalent enforcement policies.
