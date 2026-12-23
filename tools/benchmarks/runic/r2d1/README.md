# R.2d.1/.2 — measurement-only attribution (experimental)

Independent review accepted R.2c. This directory adds preparation phase timing,
fine crossover replication and prepared execution profiling only. No evaluator,
lowerer, verifier, canonical maintained source, production dispatch, RuneCode,
native target, PGO or prior research is modified. One isolated research
hypothesis may be selected after review; no optimization gain is claimed here.

Pinned references: ef70e8da56827e913befd8228362f090f64dc88d canonical;
1a4ed00170bd39e31318bbae315ce1b9cc082498 Runic R.2b;
ee68a41bb007e922f5c8f948d5e27cdf640271e4 R.2c.

## Reproduce

Linux AMD64, Go 1.26.4, PGO off. Execute from a checkout containing the pinned
commits:

```sh
bash tools/benchmarks/runic/r2d1/reproduce.sh /tmp/r2d-results auto
```

Scratch overlay copies the pinned R.2b implementation and R.2c matrix. Original
canonical CHECK is unchanged; a separate helper duplicates its existing
validation body for attribution on a newly parsed tree. The R.2c matrix's
iteration count list and workload selection alone are extended in scratch.
No trace hooks are enabled, and all five R.2c execution lanes and independent
result/step/refusal checks remain unchanged. Benchmarking and profiling run
sequentially, not concurrently.

## Phases

Counter and nested WORK use identical source irrespective of input iteration
count, so source-only phase timing is not repeated for each runtime count.
Parse, semantic validation on a freshly parsed tree, CHECK, lower on checked
tree, exact regeneration and compare, independent fidelity, structural/cycle
audit, private constant preparation, and total full preparation are timed
separately. Parse/validation and CHECK are overlapping boundaries;
regeneration includes CHECK, lowering and comparison. Do not sum phase
medians or subtract noisy independent medians as if they were exact
component times. Fresh validation parses batches of up to 64 outside timer
and measures validation only. The other phases use testing.Benchmark B.Loop.
All phase operations validate error success; the end-to-end matrix validates
independent arithmetic and accounted obligations.

## Crossover

The original R.2c oracle is extended to counts 0, 10, 25, 50, 75, 100, 200,
300 and 512, for counter and nested. Four blocks per session, first excluded,
two sequential pinned CPU sessions, GOMAXPROCS=1, 80ms target duration
(vs 30ms R.2c). The five lane boundaries are preserved, with full exact
regeneration and both independent audits; shadow remains fixed-source only.
All raw allocation volume/count and individual paired times retained.
Ratios are descriptive paired medians, not universal thresholds.

## CPU and allocation profiles

Prepared Runic counter, fresh-local, nested and wide 10,000-iteration WORKs,
each sampled for three seconds in separate process on first selected CPU.
The same independent result and logical charge assertions run for every
invocation. Probe timings are not performance measurements: CPU profiling and
Go allocation sampling add overhead. Allocation profiles are sampled by
the Go default rate and include setup/harness; small-integer workloads may
have too little allocation traffic for useful attribution. Wide allocation
profiles are the useful separate investigation. Cumulative CPU/alloc
percentages overlap; do not sum call-stack percentages. Neither heap
retention/peak memory nor Android energy is measured.
