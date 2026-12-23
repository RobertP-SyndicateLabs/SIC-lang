# Runic R.2c — iterative performance baseline (experimental)

Measure the unmodified R.2b evaluator at
1a4ed00170bd39e31318bbae315ce1b9cc082498 against the optimized canonical
reference ef70e8da56827e913befd8228362f090f64dc88d. No maintained source,
previous research, production dispatch, public API, PGO or main modifications.

## Boundaries

| Lane | Included |
|---|---|
| canonical-prepared | Private checked manuscript retained; one invocation |
| runic-prepared | Fully verified private plan retained; one invocation |
| canonical-fresh | Fresh canonical CHECK, one invocation |
| runic-fresh | CHECK + lower, fresh CHECK + exact regeneration comparison, independent fidelity and cycle/structural audits, private constant preparation, one invocation |
| shadow | CHECK + lower, independent fidelity + exact comparison to privately pre-regenerated fixed-source reference, structural audit, private preparation, one invocation |

The full Runic lane explicitly includes both independent audits in addition
to exact regeneration. It makes no assumption of a cached reference. The
shadow lane is not evidence for arbitrary fresh source admission. Neither
fresh lane includes OS process launch, compiling SIC, network, CLI parsing,
or allocating external input; these are in-process invocations.

All comparisons use identical integer arguments, invocation boundary,
logical resource limit, and a live but uncancelled context. The ordinary
INTEGER subset excludes protected/observed execution and external effects.
Each invocation checks the independently derived expected value, exact
logical step count, restored invocation depth, or expected refusal identity,
cause and source span. The oracle uses closed-form independently computed
integer results, not the canonical lane as an oracle. Expectations and input
arguments are constructed outside the measured boundary.

## Trace-free benchmark overlay

The pinned canonical source is extracted into scratch. The only canonical
source modifications are the existing adapter dispatch at the invocation
body boundary and storage for dormant trace callbacks, which are nil in
all timed lanes. No charge, lifetime, mutation or slot tracing is constructed.
No intermediate INTEGER-to-string conversions occur for tracing. The
canonical executor's usual runtime accounting and admission remain active.
The R.2b test adapter evaluator/lowerer/verifiers are copied byte-for-byte
from the pinned commit.

The trace-enabled R.2b qualification remains a separate reproducer and
retained evidence; the trace-free overlay deliberately runs only the R.2c
matrix. No performance effects from normal trace construction are counted.
Benchmark harness code verifies results during timing, equally in all lanes.
The ordinary input eligibility check is performed in each Runic invocation.

## Workloads and counts

Each of the seven workloads is exercised at 0, 1, 10, 100, 512, 1000 and 10000.

- Counter: increment a loop counter.
- Accumulation: summation over loop index.
- Conditional: add indices in first half, subtract remaining indices.
- Fresh local: establishment, local mutation, enclosing accumulation and
  scope invalidation each iteration.
- Nested: outer n, inner 3n executions, branch-local reestablishment and
  nested scope invalidation.
- Wide: start at 2^1024 and add index+1, preserving exact wide arithmetic.
- Empty refusal: always true INTEGER comparison, empty body, logical
  budget 2+4n permits exactly n completed guard/body attempts before refusal.
  This is an exhaustion benchmark, not a finite successful WORK.
  All other workloads use canonicalMaxSteps (1,000,000).

For the nested workload the outer and inner counts are both recorded; total
body entries = outer + inner. For empty refusal the "n" field denotes full
guard attempts under the specified allowance, not a claimed terminating loop.

## Reproduction and statistical limits

Linux AMD64, Go 1.26.4, no PGO:

```sh
bash tools/benchmarks/runic/r2c/reproduce.sh /tmp/r2c-results auto 4 30ms
```

The runner selects two distinct allowed CPUs, runs sequential pinned sessions
with GOMAXPROCS=1, shuffles workload/count order deterministically per session,
rotates lane order by block and reverses it in the second session.
Each cell has four blocks/session, the first dropped, three retained.
The Go harness uses standard testing.Benchmark with a 30ms target duration.
All five lanes in a block are separately calibrated; each operation is one
WORK invocation. Longer, noisier cells may exceed the target.
Reported speedups are medians of individual paired time ratios after warmup;
paired minimum, maximum, MAD, wins and per-session medians are provided.
These are descriptive research measurements, not statistically independent
samples or universal guarantees. Allocation B/op and allocs/op report total
allocation traffic per invocation, not peak or retained heap memory.
