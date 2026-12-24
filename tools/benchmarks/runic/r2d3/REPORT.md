# R.2d.3 — compact hot operation experiment

The candidate is isolated on dot/optimizations. It uses the original R.2b/R.2c
verifier, not the deferred R.2d.2 compact state candidate. Width-adaptive
structural-state storage remains a later hypothesis. The reference evaluator,
canonical runtime, verification, and exact arithmetic are unmodified.

## Fidelity and layout

Original operation 48B + Span 48B; hot record 24B, same string-backed
operation identifier, two losslessly narrowed signed indices. Full private
cold plan retained: total 120B per PC across these records, not 24B total.
No unsafe casts or memory access. Source span accessed by unchanged PC only
where required. All 2,947 malformed derived representation controls rejected;
6,286 exact old/new execution fingerprints and slot traces matched.
Additional 1,260 comparison/unary/multiply/budget/cancellation fingerprints,
wide integer ceiling, checked 512-slot/high-index program, and 64 concurrent
prepared invocations passed. Submitted-plan mutation did not change private
prepared storage. Go vet passed. Native Fold and candidate race pending.

## Access and preparation

| Workload | Scan speedup (paired) | Derive+validate us | Extra B/op | Allocations |
|---|---:|---:|---:|---:|
| Counter | 1.20x | 0.75 | 992 | 2 |
| Accumulation | 1.34x | 1.05 | 1,376 | 2 |
| Conditional | 1.32x | 1.47 | 1,888 | 2 |
| Fresh locals | 1.35x | 1.40 | 1,888 | 2 |
| Nested | 1.29x | 2.46 | 3,168 | 2 |
| Wide | 1.30x | 1.05 | 1,376 | 2 |
| Empty refusal | 1.29x | 0.43 | 576 | 2 |

The scan proxy wins 40/42 pairs; both scans allocate zero. This does not
establish instruction latency or execution gain. Full preparation includes
the extra projection; timing varies, but allocations always increase. In
particular a seemingly faster full-preparation nested median cannot be
attributed to extra derivation work; host timing variability is evident.

## Primary end-to-end matrix

| Workload | 512 prepared ratio | 512 full fresh ratio | 10000 prepared ratio | 10000 full fresh ratio |
|---|---:|---:|---:|---:|
| Counter | 0.929x | 0.998x | 1.042x | 0.938x |
| Accumulation | 1.047x | 0.955x | 0.988x | 0.947x |
| Conditional | 1.018x | 1.008x | 0.994x | 0.995x |
| Fresh locals | 0.946x | 1.019x | 1.095x | 0.935x |
| Nested | 1.001x | 0.992x | 1.065x | 1.008x |
| Wide | 1.029x | 0.915x | 1.099x | 0.991x |
| Empty refusal | 1.182x | 1.063x | 1.030x | 1.051x |

Ratios compare original Runic to hot Runic, not canonical. Prepared
105/210 wins, median cell paired ratio 1.018x; full fresh 85/210 wins,
median cell ratio 0.975x; fixed-source shadow 91/210 wins, median cell
ratio 0.976x. Only 10/35 prepared and 4/35 full fresh cell medians favorable
in both sessions. The hot candidate does not qualify as a broad route
improvement; even 10,000-iteration apparent prepared gains in local,
nested and wide did not consistently transfer to full fresh. Counter and
nested full fresh remain much faster than canonical at large input
(3.24x/4.88x at 10,000) but that largely reflects the existing Runic
architecture. Crossover results: nested 25/75 inner entries wins 6/6 vs
canonical, counter 200 wins 6/6; no new causal crossover advantage is
established over the unchanged reference.

## CPU profiles

All seven workloads tested with two-second sampled old/hot prepared
runs, identical inputs and independent accounting oracles. Function
flat sample distribution remains dominated by the evaluator for
small-integer workloads; wide has substantial arithmetic/allocator
activity. For example, nested had 75.13% flat samples in old execute
vs 68.69% hot, but completed 90 vs 79 verified calls in the profile.
Flat share changes do not alone show throughput improvement. Counter
profile completed 863 vs 883 calls; wide 257 vs 280. These profiles are
descriptive probes, not paired speed measurements. See full profile
tables under results/.

Source-line sampling confirms the intended access change: original paired
fetch-line flat samples vs hot fetch line, in milliseconds across each
two-second probe: counter 400/240, accumulation 320/70, conditional
430/110, local 380/140, nested 610/150, wide 210/60, empty refusal 650/240.
Switch and lazy span operations occur on other lines and total invocation
counts differ. This supports reduced fetch cost but not an equal reduction
in overall CPU work. Full source-line annotations are retained.

## Targeted longer confirmation

384 extra raw rows; selected apparent large-workload prepared wins and
full-route regressions were repeated with 80ms target and 10 retained
pairs per comparison. These are independent selected cells, not pooled
with the original matrix.

| Cell | Prepared paired ratio (wins/10) | Full fresh paired ratio (wins/10) |
|---|---:|---:|
| Counter 512 | 1.020x (6) | 1.013x (6) |
| Counter 10000 | 0.983x (4) | 1.023x (5) |
| Accum 512 | 1.051x (8) | 1.048x (6) |
| Local 512 | 1.031x (8) | 0.893x (3) |
| Local 10000 | 0.976x (1) | 1.018x (6) |
| Nested 10000 | 1.028x (6) | 1.090x (10) |
| Wide 512 | 1.051x (6) | 1.006x (5) |
| Wide 10000 | 1.051x (7) | 1.012x (5) |

Accum 512 prepared and wide 10000 prepared have favorable second-run
session medians; nested 10000 fresh wins every confirmation pair but
primary fresh was near neutral. Local 512 fresh retains an adverse
confirmation result, and local 10000 prepared reverses its primary
apparent gain. Some original fresh 512 regressions (wide/accum)
disappear. This supports a measurable access-path improvement and some
workload-specific benefits, not reliable broad end-to-end improvement.

**Disposition: retain candidate as isolated evidence; adoption deferred.**
The additional hot storage and independent derive/validate work cost more
bytes and two allocations per prepared WORK. There is no guarantee of
earlier crossover or uniformly faster execution. A later, separate
hypothesis could avoid redundant retained hot records or test compact
numeric dispatch without changing Runic meaning, with full verification
and admission still included. R.2d.4 arithmetic efficiency remains a
separate future research stage. No combination with compact verifier,
no PGO, no RuneCode/native generation or main integration.

Total timed records: 280 access/preparation + 2,240 matrix + 384
confirmation = 2,904, including warmups. 14 CPU profiles, full source
annotations, all raw data and reproduction code included. No new race or
native Fold qualification or peak/retained memory claims.
