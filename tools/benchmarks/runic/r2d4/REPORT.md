# R.2d.4 — recorded exact INTEGER scratch candidate

The isolated experiment returns to qualified R.2b/R.2c, not R.2d.2/3.
The only evaluator change is a private execution-local big.Int scratch
for mixed int64 / wide addition. A fresh result receiver is always
allocated, preserving ownership and the exact canonical numerical ceiling.
No changes to source, verification, canonical executor, operation storage,
other arithmetic, logical charging, polling, mutation commitment or
production dispatch.

## Numerical and ownership evidence

2,425 direct exact mathematical oracle pairs against both original and
candidate, including 68 ceiling refusals and 140 retained values checked
after subsequent scratch writes. 6,297 exact old/new execution fingerprints
and ordered slot/mutation traces matched, including budget exhaustion,
lifetime cancellation, overflow before commitment and caller capture.
256 concurrent/repeated invocation comparisons and 64 shared prepared
wide-literal/retained-binding invocations matched; borrowed wide input
and prepared constants unchanged. Go vet and focused Linux race tests for concurrent input and literal ownership passed. No Fold qualification.

## Isolated arithmetic (sustained scratch, 10 retained pairs per case)

| Case | Median paired speedup | Wins | Allocations old -> candidate | B/op old -> candidate |
|---|---:|---:|---:|---:|
| Small | 0.931x | 1/10 | 0 -> 0 | 0 -> 0 |
| Int64 promotion | 0.998x | 5/10 | 4 -> 4 | 96 -> 96 |
| Wide64 demotion | 1.138x | 8/10 | 3 -> 2 | 48 -> 40 |
| Wide65 mixed | 1.151x | 9/10 | 3 -> 2 | 88 -> 80 |
| Wide128 mixed | 1.166x | 9/10 | 3 -> 2 | 104 -> 96 |
| Wide1024 mixed | 1.125x | 9/10 | 3 -> 2 | 216 -> 208 |
| Wide1024 negative | 1.048x | 6/10 | 3 -> 2 | 216 -> 208 |
| Wide4096 mixed | 1.043x | 5/10 | 3 -> 2 | 616 -> 608 |
| Wide65536 mixed | 0.909x | 3/10 | 3 -> 2 | 9,512 -> 9,504 |
| Wide/wide | 0.970x | 4/10 | 2 -> 2 | 208 -> 208 |
| Wide cancellation | 0.971x | 3/10 | 2 -> 2 | 192 -> 192 |
| Wide overflow refusal | 1.049x | 8/10 | 3 -> 2 | 9,512 -> 9,504 |

The candidate eliminates one allocation and eight bytes per mixed-width
operation in the sustained kernel. The smaller and medium positive widths
benefit reliably; small INTEGER loses by paired median in both sessions,
and the largest magnitude mixed case also loses. This is not equivalent
to eliminating 99.8% of addition traffic: the original profiling
attributed almost all wide allocation traffic to addition, but only a
small portion to small-operand conversion. This limited experiment leaves
result receiver and backing words independently allocated.

## Prepared and fresh full route (primary matrix)

| Workload | 512 prepared ratio | 512 fresh ratio | 10000 prepared ratio | 10000 fresh ratio |
|---|---:|---:|---:|---:|
| Counter | 1.056x | 0.945x | 1.025x | 0.928x |
| Accumulation | 0.974x | 0.935x | 0.958x | 0.939x |
| Conditional | 1.080x | 0.927x | 0.917x | 0.951x |
| Fresh locals | 0.985x | 0.919x | 1.030x | 0.964x |
| Nested | 1.124x | 1.171x | 1.009x | 1.005x |
| Wide1024 | 1.196x | 1.071x | 1.082x | 0.970x |
| Empty refusal | 0.890x | 1.022x | 0.975x | 0.969x |

Ratios are original Runic / scratch Runic, not vs canonical. At
10,000 iterations wide1024 prepared: 60,007 -> 40,009 allocations,
4,320,716.5 -> 4,160,736 B/op (~3.7% fewer allocated bytes);
fresh 60,395 -> 40,397 allocations. At 512 all additional wide widths
remove 1,022 allocations per invocation (3,079 -> 2,057 prepared),
2 scratch setup allocations absorbed; actual result traffic remains.

| Wide seed width/sign | 100 prepared | 100 fresh | 512 prepared | 512 fresh |
|---|---:|---:|---:|---:|
| 128 bit | 1.028x | 1.049x | 1.078x | 1.003x |
| 1024 bit | 1.065x | 1.002x | 1.196x | 1.071x |
| 4096 bit | 1.036x | 1.191x | 1.053x | 1.005x |
| 65536 bit | 1.043x | 0.843x | 0.980x | 1.148x |
| Negative 1024 bit | 1.029x | 0.927x | 1.082x | 1.046x |

Across 43 cells, prepared 149/258 wins, median of cell paired ratios
1.029x; fresh 121/258 wins, median 0.969x; fixed-source shadow
131/258 wins, median 0.993x. Prepared 17/43 and full fresh 10/43 cell
medians favorable in both sessions. Fresh counter/nested/wide crossover
against canonical first all-six favorable sampled sizes 200, 25, 200,
respectively; no attributable improved crossover vs original is shown.
Complete raw per-cell comparisons and all five original lanes plus
three scratch lanes are retained.

## CPU and allocation probes

14 separate CPU/allocation profiles (both prepared lanes of seven established
workloads). On wide1024 the original profile completed 273 invocations,
candidate 259, so total sampled allocations cannot directly compare
per-invocation traffic. Original SetInt64 conversion attributed 4.12% of
sampled allocation bytes and 22.83% of objects cumulatively; candidate
profile no longer lists it among the top nodes. Fresh independent big.Int
result allocations dominate remaining traffic. Profiled Add cumulative CPU
36.04% original vs 31.96% candidate; shares and throughput are not direct
latency comparisons. All sampled profiles and independently checked invocation
counts retained.

## Selected longer confirmation

384 additional records, 10 paired non-warmup comparisons per cell. Not
pooled with primary because these cases were selected after seeing it.

| Cell | Prepared ratio (wins/10) | Full fresh ratio (wins/10) |
|---|---:|---:|
| Counter 512 | 0.830x (3) | 1.026x (6) |
| Counter 10000 | 0.974x (2) | 1.011x (8) |
| Conditional 10000 | 1.025x (6) | 0.978x (3) |
| Local 512 | 1.004x (5) | 1.082x (6) |
| Wide1024 512 | 0.979x (4) | 1.082x (7) |
| Wide1024 10000 | 1.017x (7) | 0.990x (4) |
| Wide65536 512 | 1.052x (7) | 0.979x (4) |
| Wide-negative 512 | 1.055x (7) | 1.055x (8) |

Wide allocation reduction remains exact; the two-session wide1024 512
fresh benefit replicates directionally, as does negative wide at 512.
Prepared wide1024 10000 has favorable confirmation medians in both
sessions, but small counter prepared has adverse confirmation medians.
Wide1024 10000 fresh remains neutral/adverse. The primary local 512
fresh regression did not reproduce. No broad and dependable whole-route
speedup. The isolated small-add benchmark has a consistent loss.
Inspection of Go 1.26.4 binary reveals the candidate evaluator calls
r2d4Scratch.add and its fallback calls sicInteger.add (non-inlined extra
call on unchanged same-width arithmetic). That is a concrete cost to
investigate in a separate hypothesis, not proof of the measured magnitude.

**Disposition: preserve as experimental candidate; adoption deferred.**
The one-allocation reduction per mixed wide add is meaningful and proves
the scratch approach does not require mutable retained values. More
substantial allocation reductions would need careful independent result
ownership research. A future narrowly gated candidate could keep the
original same-width call direct while dispatching mixed-width only to
scratch; measure it separately, not as combined unqualified changes.
No compact verifier or operation projection combined. No production
integration authorized.

Total recorded measurements: 288 arithmetic + 2,752 primary matrix + 384
selected confirmation = 3,424 raw rows, including warmups; 14 profiles.
All old references preserved. No peak/retained memory, energy or native
Fold claims.
