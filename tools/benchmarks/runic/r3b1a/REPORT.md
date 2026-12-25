# R.3b.1a — direct PC-indexed provenance access

Experimental only; preserve original R.2b/R.2c, R.3b.0, R.3b.1, all
deferred candidates and main. Pinned prior eb063eb4979d9ceffe436aae1c96a290987dae57,
tree 64982a353776e52122385111d40027fcacb6788b. No production changes.
Only new isolated test research files.

## One change, existing invariant

The candidate body is identical to the R.3b.1 numeric body except method
name and `p.stream.Spans[pc]` instead of `p.stream.Spans[op.Span]`.
The R.3b.0 encoding, 16-byte numeric record including Span field, original
width checks, immutable copy, exact regeneration, independent source
fidelity and independent structural/cycle audits are unchanged. Span ID
is still checked against the current PC by the independent decoder during
admission of the actual private stream. Direct access uses that existing
invariant, not a trusted unchecked hint or removal of runtime bounds
checks. Complete 48-byte spans, typed constants and all 23 operations
remain unpooled, exact and in the same order. No change to arithmetic,
lifetime/charge/poll/mutation/retention/diagnostic/refusal/capture,
fresh slot state or canonical invocation restoration.

No lazy fetch or source-span compression, no field removal/repurposing,
no direct compact lowering, facts, arithmetic specialization, fusion,
verifier changes or production dispatch. The timing build directly
executes the private compact representation; no generic plan retained
or reconstructed for execution.

## Qualification

R.3b.1's complete historical `TestRunicR1` replay and additional
direct canonical/reference/numeric tests repeated in the trace overlay.
Every invocation through the prior numeric trace wrapper independently
executes the PC candidate from the same immutable admitted plan and
compares exact fingerprint and ordered slot trace. This is in addition
to the unchanged canonical/reference and reference/numeric assertions,
including independent numerical/charge/mutation oracles. Test-only
coverage and comparison hooks absent in timing binary.

- **33,197** numeric-versus-PC execution comparisons matched, including
  **9,836** historical replay and **22,720** additional bounded three-way
  source/reference/numeric refusal/cancellation prefixes, **260** more
  promotion/demotion/ceiling prefixes and successful/concurrent executions.
  The candidate participated in every numeric comparison. Counts overlap
  historic corpora; do not describe as all new independent adversarial cases.
- All **23/23 actual executed kinds** observed (mask 0x7fffff).
  Exact diagnostic identity/cause/source/span, charge and cancellation
  precedence, ordered mutation/slot lifetime including aborted initializer,
  last committed state, prior output, caller capture and fresh invocation
  restoration retained. Raw/protected/observation-bearing ineligibility
  and numeric ceiling remain canonical.
- Repeated candidate concurrency and mutation of submitted wide payload
  (256 explicit private concurrent executions), historic parallel tests
  and unrelated admitted object ownership. R.3b.0 admission rerun:
  60 fixtures, 30,852 format and 12,237 semantic altered controls,
  2,410 supplemental malformed plus stale controls, actual slot/PC
  boundaries & maximum width. Independent source fidelity rejects all
  semantic controls; structural-only can still accept 1,494, so no
  verification removed. **240 additional explicit** in-bounds non-PC
  identity or altered full source-span controls rejected on nested
  120-PC fixture. Record layout 16 bytes, field offsets unchanged.
- Original clean and race evidence recorded separately. No native Fold
  execution, no public/whole-language claim.

## Measurement boundaries

Linux AMD64 EPYC 9V74, pinned Go 1.26.4, PGO off, GOMAXPROCS=1.
Separate trace-free build, identical execution oracle on every timed
invocation, two sequential CPU-pinned sessions, each six retained
permutations of three lanes following one warmup. Original reference,
dependent numeric, direct PC numeric. All noise labels use dependent
numeric (same code). Full fresh includes complete CHECK/lower,
regeneration, source fidelity, structural audit and private preparation.
Both numeric variants include temporary encode/copy/decode, unchanged.
Prepared starts with admitted plan. Work is in-process, not fresh CLI.
Longer focus chosen before primary results; separate data. Ratios >1
favor candidate; paired bootstrap within sessions is exploratory.
No general confidence guarantee from two hosts/sessions.

## Primary comparison

29 cells: seven workloads at 0,512,10,000; counter/nested additional
25,100,200,300. Equal work; 2,436 raw rows. Ratio prior numeric / PC.

| Workload | Prepared 512 | Full fresh 512 | Prepared 10k | Full fresh 10k |
|---|---:|---:|---:|---:|
| counter | 1.118x | 1.039x | 1.067x | 1.075x |
| accum | 1.079x | 1.076x | 1.117x | 1.094x |
| conditional | 1.105x | 0.985x | 1.097x | 1.027x |
| local | 1.146x | 1.046x | 1.169x | 1.146x |
| nested | 1.137x | 1.025x | 1.117x | 1.105x |
| wide | 1.070x | 1.094x | 1.128x | 1.067x |
| empty-refusal | 1.101x | 0.985x | 1.099x | 1.065x |

| Contrast | Prepared wins/348 | Median cell ratio | Both session medians favorable (of 29) | Fresh wins/348 | Median cell ratio | Both session medians favorable |
|---|---:|---:|---:|---:|---:|---:|
| 0/1 | 224 | 1.030x | 16 | 180 | 0.996x | 10 |
| 0/2 | 315 | 1.144x | 28 | 224 | 1.047x | 17 |
| 1/2 | 312 | 1.105x | 29 | 232 | 1.037x | 16 |

0=original, 1=dependent numeric, 2=direct PC. Direct PC vs prior numeric
prepared wins 312/348, all 29/29 cell medians favorable in both sessions
(min pooled 1.020x). Fresh 232/348, median cell 1.037x, still mixed as
unchanged admission dominates short WORKs. Four matrix fresh cell
session medians fall below the 5% slowdown screening ratio, including
zero-iteration accumulation 0.949x pooled; counter300 and nested25 have
one adverse session. No blanket claim for every fresh workload.

Against original R.2b/R.2c, PC prepared median of cell ratios 1.144x,
315/348 wins, and fresh 1.047x, 224/348 wins. These are aggregate
descriptive ratios over distinct cells, not a universal language speedup.

### Reference-versus-reference noise and longer replication

All three noise labels execute precisely the same prior dependent numeric
code. 336 raw records. Example prior-numeric vs PC-labeled identical
wide512 prepared 1.074x, 9/12 wins, a false apparent gain. Counter512
prepared 1.020x, 8/12 wins. Candidate gains require independent
replication and more than profile line redistribution. No noise subtraction.

Longer focus (50 ms target, 840 raw rows) selected before primary timings;
no pooling with primary. Prior numeric / PC:

| Workload | Iterations | Prepared ratio (wins/12) | Fresh ratio (wins/12) |
|---|---:|---:|---:|
| counter | 512 | 1.117x (12) | 1.074x (10) |
| counter | 10000 | 1.078x (12) | 1.082x (12) |
| nested | 512 | 1.120x (12) | 1.091x (10) |
| nested | 10000 | 1.117x (12) | 1.109x (12) |
| wide | 512 | 1.067x (9) | 1.041x (8) |
| wide | 10000 | 1.051x (7) | 1.094x (11) |
| local | 512 | 1.178x (10) | 1.124x (11) |
| local | 10000 | 1.149x (11) | 1.145x (11) |
| empty-refusal | 10000 | 1.106x (12) | 1.078x (10) |
| local | 0 | 1.101x (10) | 0.967x (4) |

Prepared 107/120, median cell ratio 1.111x, both sessions favorable in
all ten focus cells. Fresh 99/120, median 1.086x, 9/10 both sessions
favorable; local0 0.967x (4/12), near preparation/noise boundary. Strongest
replicated prepared improvements include counter512 1.118/1.117x
primary/focus; nested10k 1.117/1.117x; local10k 1.169/1.149x.
Same full fresh nested10k 1.105/1.109x (10/12 and 12/12 wins, all four
session medians favorable) and local10k 1.146/1.145x (12/12 and 11/12).
Fresh counter10k 1.075/1.082x; both intervals above parity in the
two measured blocks. Wide prepared benefits smaller and overlap
wide noise; distinguish from robust nested/local/counter results.

Against original Runic, nested10k fresh 1.194x matrix, 1.181x focus,
12/12 wins each. All underlying admission overhead is still included.
No direct compact lowering or pooling contributed to these measured wins.

## CPU attribution and observed generated code

Separate 1.2-second prepared profiles at 10,000 iterations, same
independent result and exact charge checks. Flat sampled milliseconds on
fetch/switch lines, not isolated cost. Completed calls differ.

| Workload | Completed calls original / numeric / PC | Dependent numeric span ms | Direct PC span ms | Dependent op fetch ms | PC op fetch ms |
|---|---:|---:|---:|---:|---:|
| counter | 578/549/673 | 470 | 200 | 50 | 100 |
| accum | 331/363/408 | 450 | 140 | 10 | 90 |
| conditional | 260/271/328 | 450 | 170 | 40 | 110 |
| local | 197/185/248 | 380 | 100 | 70 | 130 |
| nested | 55/54/66 | 430 | 110 | 30 | 150 |
| wide | 174/156/154 | 200 | 50 | 50 | 50 |
| empty-refusal | 1108/1129/1194 | 490 | 140 | 20 | 170 |

Source-line span-fetch samples fall in every shape (e.g. nested
430->110ms; fresh local 380->100ms), while work shifts to op fetch and
dispatch lines. These percentages are not speedups and different
invocation counts/host scheduling mean CPU profiles alone cannot prove
causation. The balanced paired measurement and longer replication
independently establish the latency improvement for tested shapes.
No hardware cache counters validated; no claim of cache hit rate.

The next separate hypothesis is lazy exact provenance retrieval at
operations whose computation has no need for a Span until a required
diagnostic/effect/check. Design it independently: never delay or remove
required charged lifetime checks, alter source positions, conflate
historical/value publication, or omit mutation refusal provenance.
Preserve current validated identity and one PC per original operation.
Pooling is another separate hypothesis, as is direct compact lowering.
No such change is in this candidate.

Actual generated code in primary timing executable: both numeric versions
copy a 16-byte record and retain Go slice bounds checks. Dependent numeric
span site loads uint32 field from the just-fetched record (MOVL from
0xbc(SP) in the inspected build) then checks index and scales by 48.
Direct PC site obtains PC, not the record field, checks it against span
length, and computes the same 48-byte address. The record copy still
includes all 16 bytes; Span ID field remains intact and independently
validated at admission. Both copy the same three 16-byte span chunks;
numeric jump-table dispatch and shared governance/exact helpers remain.
No unsafe pointer arithmetic, no omitted bounds check. See inspection
excerpts for actual instructions. This confirms the specific dependent
load was removed, independent of source-line sample attribution.

## Fresh crossover against optimized canonical

Separate four-lane experiment, canonical lane 3; 14 cells, 1,008 raw
rows, 16 paired retained samples per contrast/cell, balanced positions.
Every fresh Runic pays full semantic admission cost.

| WORK | Iterations | Original / canonical speedup | Numeric / canonical speedup | Direct PC / canonical speedup | PC wins / 16 |
|---|---:|---:|---:|---:|---:|
| counter | 0 | 0.273x | 0.274x | 0.256x | 0 |
| counter | 25 | 0.483x | 0.435x | 0.435x | 0 |
| counter | 100 | 0.940x | 0.927x | 0.943x | 4 |
| counter | 200 | 1.277x | 1.284x | 1.426x | 16 |
| counter | 300 | 1.572x | 1.611x | 1.717x | 16 |
| counter | 512 | 1.817x | 1.816x | 1.975x | 16 |
| counter | 10000 | 3.003x | 3.053x | 3.297x | 16 |
| nested | 0 | 0.218x | 0.211x | 0.225x | 0 |
| nested | 25 | 1.167x | 1.151x | 1.164x | 15 |
| nested | 100 | 2.571x | 2.565x | 2.619x | 16 |
| nested | 200 | 2.974x | 2.990x | 3.331x | 16 |
| nested | 300 | 3.529x | 3.487x | 3.907x | 16 |
| nested | 512 | 3.841x | 4.019x | 4.510x | 16 |
| nested | 10000 | 4.888x | 5.311x | 5.881x | 16 |

Direct PC nested10k achieves **5.881x** paired fresh speedup vs
optimized canonical, 16/16 wins, original 4.888x and dependent numeric
5.311x in this same four-lane experiment. Earlier independent primary/
focus PC vs original nested10k 1.194/1.181x. Counter 200 first sampled
16/16 win for direct PC compared to 13/16 original and 14/16 dependent
numeric; all three favor canonical at 100 and shorter counter sizes.
Nested25 15/16 original and PC, 14/16 numeric. This is a sampled
crossover, not proof of a universal threshold or all-language superiority.

## Memory and admission

294 raw batch probes, three labels in six permutations after warmup,
64 retained plans per batch, forced-GC retained heap delta and separate
no-auto-GC unreclaimed preparation high-water proxy. Both numeric labels
use the *same* private type/admission implementation; neither retains an
extra projection or new object. Preparation memory is not true peak
live memory/RSS. Exact result medians for both numeric labels identical:

| WORK | Original retained B | Numeric and PC retained B | Original no-GC prep B | Numeric and PC no-GC prep B |
|---|---:|---:|---:|---:|
| counter | 8,828 | 6,332 | 76,466 | 85,362 |
| accum | 12,252 | 8,668 | 123,506 | 136,946 |
| conditional | 17,211 | 11,579 | 152,626 | 170,674 |
| local | 16,924 | 11,292 | 152,306 | 169,586 |
| nested | 25,468 | 19,324 | 210,514 | 241,234 |
| wide | 12,508 | 8,924 | 134,162 | 147,602 |
| empty | 5,657 | 3,673 | 58,920 | 63,976 |

The previously measured 24–35% retained heap reduction remains;
preparation volume remains 9–15% above original. Prepared allocation
counts unchanged for all three execution lanes; PC and dependent numeric
full fresh allocation counts and bytes agree subject to measured host
rounding/traffic. No new admission costs, and no preparation optimization
claimed. This is the desired recurring physical-cost improvement without
new retained storage. The earlier R.3b.0/R.3b.1 phase and allocation
measurements remain valid historical separate records, not repooled.

## Disposition

**Experimental candidate qualified, prepared improvement strongly
supported; recommend direct PC as preferred numeric research baseline
subject to independent review, not a production adoption.** All
29 primary and ten longer focus prepared cells have favorable medians in
both sessions vs dependent numeric, independent span identity and numeric
semantic controls intact, and replicated longer fresh nested/local gains.
Observed dependent load removed without eliminating the actual source
span or its admission validation. The fresh full matrix is not uniformly
favorable, especially small admission-dominated cells; retain original
reference and previous numeric candidate. No claim of universal
noninferiority or cross-language superiority. Do not merge or broaden
scope. Recommend independent review of this positive candidate, then
separate lazy provenance/constant or span pooling research if authorized.
The CLQ comparison campaign is separate and must measure external
languages under clearly labeled obligations.

Raw evidence: 336 noise + 2,436 matrix + 840 focus = 3,612 execution
records; 1,008 crossover and 294 memory records, total **4,914 raw**
records including warmups. 21 descriptive CPU profiles and actual
timing binary assembly excerpts. Qualification and source reproduction
instructions preserved. No native Fold qualification or public release.
