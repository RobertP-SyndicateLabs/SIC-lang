# R.2d.4 — mixed-width exact INTEGER operand scratch

Pinned optimized canonical ef70e8da56827e913befd8228362f090f64dc88d;
Runic R.2b 1a4ed00170bd39e31318bbae315ce1b9cc082498;
R.2c matrix/oracles ee68a41bb007e922f5c8f948d5e27cdf640271e4.
R.2d.1 attribution 021edac22006a2a62bac2354ad6a9a1bc7360e9e;
R.2d.2 compact audit and R.2d.3 hot projection remain isolated at
25f93e8ce20e2093a13655fb0e1b077ef49a17e5 and
2ba0c875440dd7481e1dfc9f85291e7a298604cd. Deferred separate hypotheses:
width-adaptive contiguous verification state, numeric operation dispatch,
compact authoritative independently verifiable directly executable Runic
representation. No combination or production integration.

## Existing arithmetic and isolated hypothesis

SIC INTEGER already uses inline int64 when representable, promotes exactly
on overflow, and uses immutable *big.Int for values outside int64. The
65,536-bit magnitude ceiling applies to inputs and results. The existing
mixed-width add converts each small operand via a fresh local big.Int,
then allocates a fresh Add receiver and transfers ownership only after
the existing exact width/normalization checks. R.2d.1 sampled allocation
volume attributed 99.8% to wide addition, of which SetInt64 conversions
represented 3.95% cumulative bytes and 20.91% cumulative allocation objects.
This candidate targets that specific temporary; it does not claim all
addition allocation is removable.

The candidate changes only Runic's mixed wide/small addition path. A private
big.Int scratch holds the small signed operand for reuse across that
invocation. Every Add receiver is new and retains separate storage; no
borrowed operand, committed value, literal, prepared plan or retained result
ever becomes the receiver. Only the scratch is overwritten, never returned.
Same-width arithmetic, including small/small exact promotion, wide/wide,
subtraction, multiplication, comparisons and negation, uses the established
implementation. The same retainOwnedIntegerResult and integerResult checks
enforce numerical ceilings, normalization and source diagnostic behavior.
No shared mutable scratch, pool, cross-WORK cache or side effect before
existing mutation commitment. Untouched canonical and original evaluator
remain the reference; the candidate evaluator differs only by local scratch
declaration and Add call. Extra branch cost is included in every workload.

## Qualification

Direct independent mathematical oracle uses big.Int.Add on independently
constructed signed operands and verifies exact result/limit, same old
outcome, no change to borrowed operands, no result receiver alias, and
retains earlier results through later scratch mutations. Tests include
zero, signed int64 limits, promotion/demotion, positive/negative 64 through
65,536-bit operands, maximum magnitude plus one refusal, cancellation to
zero, and deterministic random mixed pairs. Execution tests compare full
old/new fingerprints (including cancellation polls, logical charges,
refusal spans, call restoration) and slot/ordered mutation traces.
Wide ceiling failure before mutation and caller capture tested; shared
wide input across concurrent repeated invocations remains unchanged.
The original R.2b canonical differential and race evidence remains pinned.
New trace-free scratch candidate comparison is not whole-language approval.

## Reproduction

Linux AMD64 Go 1.26.4, PGO off:

```sh
bash tools/benchmarks/runic/r2d4/reproduce.sh /tmp/r2d4-results auto
```

Archive exact canonical and pinned R.2b test adapter, original R.2c oracle
harness with extended input counts, minimal scratch invocation dispatch.
No canonical tracing hooks in timed overlay, same as R.2c; no timed trace
formatting. Run qualification before benchmarking. Two sequential CPU-pinned
sessions, GOMAXPROCS=1. Isolated sustained arithmetic kernel keeps scratch
local to the benchmark loop; initialization is accounted in fresh /
prepared WORK route timings. 12 arithmetic widths/sign/overflow cases,
50ms target, six blocks/session first discarded. Matrix preserves five
original lanes plus scratch prepared/fresh/fixed-source shadow. All fresh
lanes pay complete exact verification; candidate has no extra preparation
representation. Same numeric/charge/refusal oracle checked every invocation.
All seven established workloads at 0/512/10000; finer crossover counts for
counter and 1024-bit wide, nested 25/100; additional 128, 4096, 65536 and
negative 1024-bit loops at 100/512. 35ms matrix target, four blocks/session
first discarded; rotating and reversed lane order. Two-second independent
CPU and sampled allocation profiles across established workloads, old and
candidate. Sampled profile distributions overlap and are not latency
measurements; B/op and allocations are traffic, not peak memory.

No Android, production dispatch, native compilation, RuneCode, fusion,
compact verifier, compact operation, PGO, or main changes.

### Selected confirmation

After primary matrix, repeat apparent wide wins and small-workload losses:
counter 512/10000, conditional 10000, local 512, wide 512/10000,
65536-bit and negative wide 512. Only original/candidate prepared and
full fresh lanes, 80ms target, six blocks/session, first discarded.
Selected confirmation is separate; no pooling with primary. Final
shared prepared wide literal/retained-binding concurrency test and
confirmation function were added after primary measurement. Candidate and
primary lane bodies are unchanged. R2D4_RACE=1 enables focused Linux
race qualification of concurrent/aliasing tests after measurements.
