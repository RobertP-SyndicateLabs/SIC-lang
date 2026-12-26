# R.3b.2b results: exact-size compact preparation

**Decision:** retain the exact-size producer as the preferred direct research
candidate. The prior broad recommendation for R.3b.1a remains pending
independent reproduction of a meaningful complete-route benefit. This is
not an adoption decision, broad production qualification or language
superiority claim.

## Qualification

The actual privately built records pass the original decoder, exact generic
regeneration from independently rechecked source, independent source
fidelity and structural/cycle verification. Neither verifier, runtime,
public format nor evaluator changed. Source-only constructor owns all three
arrays; no external stream is admitted without original snapshot protection.

Trace qualification: 33,197 numeric/PC comparisons over all 23 kinds; within
that replay, 22,720 bounded fixture budget/cancellation prefixes and 260
wide-prefix comparisons use the exact-size producer. This is not a claim
that all 33,197 calls used it. The exact route's additional matrix tests
compare its stream with the preferred compact stream and require all three
array capacities equal their lengths. Changed kind, reserved field, span
index, source span, branch target, literal and slot width were rejected.
Count overflow/negative width refused; three unsupported-source errors
matched the growing direct route exactly. Independent private construction
and concurrent prepared calls passed, including focused race checks. Clean
maintained suite and vet, and stripped timing binary smoke, passed. Initial
unused-import build error is preserved.

## Timing and memory

5,040 timing observations and 144 retained-memory batches. Two sessions on
one AMD64 host, Go 1.26.4, CPUs 4 and 5 sequentially, PGO off, 15 ms intervals,
eight position-balanced blocks after one warmup. Ratios are paired base/test
medians; 95% bootstrap intervals are nominal, not multiplicity-adjusted.
Fresh timings include counting, fill, verification and actual invocation,
not process creation.

| Producer component | Preferred R.3b.1a / exact | Growing R.3b.2a / exact |
|---|---:|---:|
| Counter n=0 | 2.315x [1.907,2.912] | 2.105x [1.809,2.495] |
| Counter n=512 | 2.354x [2.256,2.675] | 2.346x [2.047,2.502] |
| Nested n=0 | 2.190x [2.004,2.531] | 1.446x [1.254,1.695] |
| Nested n=512 | 2.435x [2.150,2.597] | 1.622x [1.448,1.758] |

Count alone is ~55–64 ns (counter) and ~189–203 ns (nested), zero allocations.
Complete producer allocations preferred/growing/exact:
counter 12,992/10,832/3,488 bytes/op and 19/24/6 allocations;
nested 39,776/22,384/11,840 bytes/op and 28/33/12 allocations.
Verifier portion retains equivalent timings in most cells; no systematic
timing change established because verification is unchanged.

Full fresh versus preferred: median ratio 1.0398 across 29 cells,
19 favorable medians in both sessions, 6 nominal favorable and 1 adverse
interval (wide 10k, 0.968x). Versus growing: median 1.0199, 8 favorable
medians in both sessions, 4 favorable and no adverse interval.
Prepared medians 0.9959 and 0.9952 respectively, mixed nominal intervals,
unchanged evaluator and matching execution allocation counts. The identical
lane noise control yielded 1 adverse interval among 24 nominal comparisons;
preferred-vs-exact labeled control had all four intervals including unity.
No broad end-to-end superiority or systematic prepared regression established.

| Batch memory, bytes per prepared plan | Preferred | Growing direct | Exact |
|---|---:|---:|---:|
| Counter complete admission allocation traffic | 85,361 | 80,257 | 72,913 |
| Counter GC-live estimate | 6,334 | 8,638 | 6,334 |
| Nested complete admission allocation traffic | 241,233 | 213,601 | 203,057 |
| Nested GC-live estimate | 19,326 | 19,582 | 19,326 |

128 independent plans retained per sample. Allocation traffic and live
heap are different measurements, not total resident memory. Exact removes
the growing direct route's measured retained-heap penalty. In counter,
length 34, capacities preferred 34/34/34, growing 64/64/71, exact
34/34/34; nested length 120, growing 128/128/143, exact 120/120/120.
All measured capacities are in capacity.csv.

## Fresh crossover versus optimized canonical SIC

| Sample | Preferred | Growing | Exact |
|---|---:|---:|---:|
| Counter 25 | 0.482x | 0.496x | 0.513x |
| Counter 100 | 0.902x | 0.978x | 0.998x [0.963,1.200] |
| Counter 200 | 1.396x | 1.404x | 1.468x [1.368,1.526] |
| Counter 512 | 2.225x | 2.255x | 2.292x |
| Counter 10k | 3.831x | 3.624x | 3.885x |
| Nested 25 | 1.023x | 1.064x | 1.169x [1.010,1.220] |
| Nested 512 | 4.605x | 4.745x | 4.961x |
| Nested 10k | 6.750x | 6.537x | 6.480x |

No earlier reliable sampled counter crossover: all first establish a win
at 200, and exact is approximately parity at 100. Nested already establishes
a sampled 25-iteration win for the preferred route in this campaign. No
zero-iteration win. Exact is the better direct memory/producer candidate;
the full-route bottleneck remains verification/admission rather than the
producer by itself. Any further work must retain all independent checks
and verify the actual private stream. A second-host/Fold comparison is
needed before claiming a materially superior general fresh route.

Raw files split at line boundaries; concatenated hashes are in host.txt.
All timings, negative results and initial startup error are preserved.
