# R.2d.2 compact structural state — recorded candidate

The isolated candidate replaces only the structural verifier's per-PC
pointer and copied bool-slice state with a contiguous value-state array
and 512-bit live-slot representation. Exact regeneration, independent
source fidelity, structural checks, source/evaluator, canonical runtime and
all logical obligations remain unchanged. Prior R.2d.1 baseline retained.

## Qualification

82,148 exact old/new structural outcome comparisons matched, including
36,023 accepted comparisons and 46,125 rejected comparisons with 28
distinct first rejection messages. These are comparisons, not unique
corruptions: some variants deliberately preserve unused fields or are
structurally legal even though semantically wrong. Exact regeneration
still rejects the changed literal negative control. Checked slot-boundary
cases include 63/64/65, 127/128/129, 255/256/257, 511/512 and refusal at 513;
operation-count and malformed field/range cases are also exercised.
4,096 additional concurrent verifier calls on shared immutable inputs
matched their expected outcomes. All matrix/confirmation invocations
check independent result, charge, refusal and restored call depth.
No Android or new production qualification is claimed.

## Isolated structural audit

| Workload | Original us | Compact us | Median paired speedup | Wins | Allocation count old -> new | B/op old -> new |
|---|---:|---:|---:|---:|---:|---:|
| Counter | 12.17 | 9.78 | 1.29x | 9/10 | 123 -> 19 | 12,792 -> 13,432 |
| Accumulation | 17.52 | 14.08 | 1.27x | 10/10 | 170 -> 21 | 16,024 -> 17,240 |
| Conditional | 26.99 | 23.89 | 1.26x | 8/10 | 244 -> 23 | 27,608 -> 28,696 |
| Fresh locals | 25.92 | 19.41 | 1.34x | 10/10 | 229 -> 23 | 27,192 -> 28,312 |
| Nested | 46.93 | 40.40 | 1.17x | 8/10 | 394 -> 27 | 54,904 -> 56,792 |
| Wide | 21.65 | 16.60 | 1.30x | 10/10 | 184 -> 23 | 26,040 -> 26,968 |
| Empty refusal | 7.97 | 6.16 | 1.26x | 10/10 | 73 -> 14 | 6,000 -> 6,320 |

All seven paired medians favorable in both sessions, 65/70 wins.
Allocation count is much lower (nested 93.15% fewer), but allocated bytes
increase in each workload. The fixed eight-word state reserves storage
even for very small slot inventories. This is not an allocation-volume
reduction. Neither peak nor retained heap was measured.

## Whole fresh route — primary matrix

1960 matrix records across 35 cells, seven lanes and two sessions;
168 isolated audit rows. Warmups retained in raw files, excluded from
summaries. Original against compact full-fresh: 120/210 paired wins;
median of cell paired speedups 1.023x, only 12/35 cell medians favorable in
both sessions. Some small nested cells improved (0: 1.108x, 10: 1.129x),
but 512 accum/local/wide and nested 75/512 show adverse medians; 10000
empty refusal also adverse. At 512, compact vs original full-fresh ratios
counter 1.035, accum 0.861, conditional 1.038, local 0.794, nested 0.966,
wide 0.718, empty refusal 1.052. These include host variability; not safe to
claim universal improvement. Longer selected confirmation below is reported
separately rather than pooling selectively chosen data.

Candidate vs canonical fresh: counter first favorable 6/6 cell at 200
(original earlier R.2d1 first 6/6 at 300, but this is not a paired matched
causal comparison across campaigns). Nested 25 won only 4/6 (one session
median unfavorable); 50 won 6/6. No universal threshold or reliable
improved crossover is established. At 10000 counter 3.47x and nested
4.98x vs canonical in this matrix; these are within-subset measurements,
not a new evaluator or general language speed claim.

## Longer selected confirmation

264 additional rows (10 non-warmup pairs per cell, 100ms target).
Original vs compact full fresh; median paired ratios:

| Cell | Speedup | Wins/10 | Session 1 / 2 medians |
|---|---:|---:|---:|
| Wide 0 | 1.118x | 9 | 1.168 / 1.019 |
| Wide 512 | 1.006x | 6 | 1.006 / 1.038 |
| Accum 512 | 0.974x | 3 | 0.999 / 0.956 |
| Local 512 | 1.009x | 5 | 0.999 / 1.026 |
| Nested 0 | 1.046x | 6 | 1.068 / 1.024 |
| Nested 10 | 1.036x | 6 | 0.957 / 1.208 |
| Nested 75 | 0.984x | 4 | 0.931 / 1.108 |
| Nested 512 | 1.015x | 6 | 0.986 / 1.025 |
| Empty refusal 10000 | 1.009x | 6 | 1.011 / 0.918 |
| Counter 0 | 1.045x | 8 | 1.028 / 1.107 |
| Counter 100 | 1.067x | 7 | 1.056 / 1.088 |

The large apparent primary regressions in wide/local 512 did not reproduce.
Accum 512 retains a modest adverse median, but the sessions disagree in
magnitude. Nested 75 and empty refusal remain inconclusive across sessions.
Counter 0/100 and nested 0 have favorable session medians; wide 0 reverses
its adverse primary result. This is meaningful isolated audit progress,
not reliable broad whole-route improvement. The fixed 512-bit storage
increases byte traffic; another isolated hypothesis would use width-aware
contiguous states or an equivalent smaller inline layout, still checking
every bit and invariant. Retain this candidate and evidence for review,
but do not replace the R.2b/R.2c reference or claim adoption. No operation
representation or arithmetic changes, no production integration. Additional
native Fold/race qualification remains outstanding for this candidate.

Raw measurement totals: 168 isolated audit + 1,960 primary matrix + 264
confirmation = 2,392 records, including warmups. The primary summary is
split by workload for source review; all raw rows are intact. Historical
R.2d.1 864 records remain unchanged.
