# R.4c.6 — Shared immutable conditional explicit-slot representation

**Disposition: correctness-qualified, retained-storage economy demonstrated;
preserve isolated R.4c.6 research candidate. General performance adoption
deferred.** No production, default route, public grammar, direct-producer
combination, or automatic strategy changes. The exact maintained baseline
remains Integration I `e8c118f2e8ffba2c1f664214bd94b00d08883cb2`.
Source history pinned to R.4c.4 `5f8ac0350dc000e0e49c982abc4118a8469951d2`
and R.4c.4a `2bd46ce577629d374f13c19bd644b5ffd533ee43`.

## Hypothesis and alternatives

R.4c.4 retained two separately allocated, independently checked 8-byte
explicit-slot streams and two private plan objects when specialization was
authorized. Their source tree, ownership root, exact unpooled provenance and
constant arrays were already shared; the conditional stream differs only
at independently proved machine-width arithmetic tags (24–27). Sharing
only spans/constants therefore cannot remove the principal duplicate
bytes. A sparse patch table or per-invocation copy would risk dynamic
lookup, reconstruction, or allocation and is not implemented here.

R.4c.6 (E) first performs unchanged full R.4c.4 (D) admission. The original
numeric source correspondence and structural/cycle checks, exact regeneration,
ordinary slot projection validation, independently checked finite mathematical
certificate and actual specialized record validation all remain mandatory.
The new private post-admission sharing step independently compares every
actual specialized record after exact normalization of tags 24/25/26/27
to ordinary 14/15/16/17 against the independently admitted ordinary stream;
other fields and original operation identity must match exactly. It checks
both plan shapes, temporary count, source/WORK identity, private immutable
metadata, span and constant array identity, no retained original numeric
code and guard arity. It rejects mismatches before publishing any change.
Only after these checks, the ordinary plan adopts the already-owned
specialized stream and the original guard points to the same private
plan. The now-redundant second plan and ordinary record allocation can
be collected. Original externally submitted records, domain/certificate
arrays, and ephemeral numeric/normalization streams remain unexposed and
unretained, as in D. No GC cycle leak is observed (Go tracing GC handles the
private self-reference). Unproved/unknown-domain preparations retain their
ordinary plan exactly as before.

The existing exact invocation guard alone selects the specialized evaluator.
When false and the guard's private plan is the current plan, a once-per-
invocation branch selects an independently exercised exact fallback. Its
ordinary arithmetic switch cases coalesce with the corresponding private tags
(14/24,15/25,16/26,17/27). Each uses ordinary exact arithmetic, numerical
ceiling and error semantics regardless of mathematical premises. There is
no per-operation eligibility check, patch lookup, tag rewrite or allocation,
no extra logical operation, and no new cancellation/resource checkpoint.
This preserves one PC per logical operation, exact operands, source
provenance, governance and last committed state. D's eligible evaluator
and C/D ordinary evaluator source bytes remain unchanged. All arms in
this same measurement binary share the extended invocation bridge; D is
the exact prior algorithm, not a byte-for-byte historical complete binary.
The new fallback evaluator exists only in this disposable research overlay.

A potentially more aggressive single-stream producer would avoid allocating
the ordinary fallback array before sharing; it is deliberately not attempted.
R.4c.5's direct-producer work is independent and not stacked.

## Qualification

Pinned Go 1.26.4 Linux AMD64, PGO off. Complete ordinary and focused race
qualification passed, including:
- 60 historical manuscript fixtures; 28,945 historical prefix/API cases
  plus 4,096 mathematical boundary/prefix/API cases (33,041) compared
  against canonical results and A/B/C/D/E routes; exact mathematical and
  source diagnostic fingerprints include budgets and cancellation cutoffs,
  signed extremes, promotion/demotion and 65,536-bit INTEGER ceiling.
- 57/60 fixtures permitted shared specialization; 3 retained ordinary
  unshared plans. Private shared self-reference and independent admission
  ownership confirmed. 97 additional deliberate private sharing
  corruptions rejected (all projected fields/opcode, stale or mismatched
  metadata, aliasing, lengths, private plan/guard shape), with rejected plans
  unchanged; 152 original adversarial proof/projection controls retained.
- 230,952 concrete mathematical PC observations; 14,631 arithmetic and
  9,933 specialized observations, unchanged proof coverage.
- E: 128 mixed concurrent invocations and 32 independent preparations;
  12/12 live sourced cancellations both inside and outside eligibility;
  D separately passed the same concurrency/cancellation gates.
- 28,945 ordered PC/bind/read-before/commit/clear/snapshot trace comparisons
  in separate instrumented copy (original and specialized tags normalized
  only for logical trace comparison); all four mathematical private tags
  exercised. All 6,157 CLQ oracle rows matched across five routes (30,785
  route comparisons) including last committed state.
- Full Go regression suite, vet and focused Linux race passed. All 53
  diagnostic identities/families unchanged; only four scratch evaluator
  C1-R018 source reference additions (including prior research) reconciled.

Initial single-proc scheduler run recorded zero sourced async cancellations
on both original D and E. Both completed computations without timing a
cancellation; this is a live-witness gate failure, not proof of incorrect
cancellation behavior. Original failure output preserved in
`initial-singleproc-live-failure.txt`. The unchanged tests rerun with
GOMAXPROCS=2 passed 12/12 in each eligibility class for both D and E
(including race). Timing uses GOMAXPROCS=1 independently of live tests.

Two executable negative witnesses were required and caught:
- Deliberately remove guard specifically for E: expected exact
  -27670116110564327413; observed wrapped -9223372036854775797.
- Deliberately change fallback exact addition to subtraction: observed
  -27670116110564327415 versus the same exact expected value.
These are expected failing controls. Original guarded source and fallback
restored before compiling the measurement executable. No instrumentation
in timed binary; independent ELF symbol extraction, checksum recorded.

## Retained bytes and the 272-byte observation

Fresh measurement on this Linux AMD64 host: 128 privately admitted plans per
lane per shape, 3 forced-GC trials, 48 rows. End-of-batch no-GC holding is
also measured; it is not process RSS or peak live heap. The explicit layout
probe reports private plan object 200 bytes, conditional variant 32, bound
record 16, generic operation record 16, explicit slot record 8.

| Shape | A retained B | C retained B | D retained B | E retained B | D-E saved B | D-E reduction |
|---|---:|---:|---:|---:|---:|---:|
| Counter | 6405.938 | 6117.938 | 6677.938 | 6181.938 | 496 | 7.43% |
| Dense | 18725.938 | 17701.938 | 18997.938 | 17765.938 | 1232 | 6.48% |
| Nested | 19397.938 | 18373.938 | 19669.938 | 18437.938 | 1232 | 6.26% |
| Wide | 8997.938 | 8549.938 | 9269.938 | 8613.938 | 656 | 7.08% |

E only retains 64 additional bytes versus C in every measured shape:
32 guard object + 2 x 16 byte domain bounds. E is 3.50/5.13/4.95/4.27%
smaller than A respectively. E discards one code array (half unique D code
capacity) plus one private plan object. An already-shared span/constant
or source payload does not create an additional saving.

The Go 1.26.4 allocator classes explain the constant D–A reported on the
Fold and observed in this new Linux measurement, not merely the capacity
difference used in earlier tables:

| Shape | A requested array B | Rounded class B | D total slot arrays B | Rounded total B |
|---|---:|---:|---:|---:|
| Counter | 544 | 576 | 576 | 576 |
| Dense | 1808 | 2048 | 2048 | 2048 |
| Nested | 1920 | 2048 | 2048 | 2048 |
| Wide | 848 | 896 | 896 | 896 |

A's nonscanned numeric backing array rounds to exactly the two D slot
backing arrays. Shared source metadata cancels. The duplicate private plan
(200 requested, class 208) + guard object class 32 + two bounds class 32
therefore predict D−A = 272 for these four sizes. The new layout/size-class
model predicts D−E and E−C *exactly* for every measured shape, not a universal
identity for other code capacities, variable arity or allocator/toolchain.

Evidence caveat: the 48 original R.4c.4 Linux MEMORY observation lines and
the 48 archived owner-reported Fold lines are numerically identical
(including no-GC holding measurements). The reported Fold evidence is
preserved, but those rows are not counted as independently varying
retained-memory replication. The new separately executed Linux measurement
reproduces allocator-accounting medians with an independently added E lane
and small trial variation; no new physical ARM64 experiment was performed.
A separate host-tagged fresh physical memory-only reproduction would be
needed to strengthen that cross-platform causal claim. See
`results/memory-model.txt` and `memory-model.py`.

D and E end-of-batch no-GC holding medians are identical (counter 114129.25,
dense 318793.25, nested 369729.25, wide 194481.25 B/plan). E does not reduce
transient construction/verification cost: complete original admission is
retained, followed by one bounded linear normalized equality pass. Timing
allocation counts are also identical in focus, with minor measured byte
noise. No claim of reduced peak memory.

## Performance

A maintained generic, C ordinary explicit slots, D prior conditional slots,
E shared conditional slots, D-noise identical D, E-noise identical E.
Balanced six-position blocks, reversed rotation in second session, core
affinities 0/1, block 0 warmup; ratio D/E >1 favors E. Same-host paired cell
medians (not aggregate absolute latency ratios). 8,900 raw timing/guard
records, 7,624 retained after warmup, 48 memory observations. The one-run
scheduler correctness failure and original qualified results are recorded
separately. Exact host and benchmark checksum in results.

| Stage | Phase | Median D/E | D-noise/E | D/D-noise | D/E wins |
|---|---|---:|---:|---:|---:|
| Primary | Prepare (11) | 1.0203 | 0.9993 | 1.0196 | 68/132 |
| Primary | Prepared (31) | 1.0102 | 1.0010 | 1.0154 | 198/372 |
| Primary | Fresh (31) | 1.0072 | 1.0035 | 1.0015 | 201/372 |
| Focus | Prepare (4) | 1.0040 | 0.9879 | 1.0166 | 24/48 |
| Focus | Prepared (8) | 1.0052 | 1.0050 | 1.0131 | 54/96 |
| Focus | Fresh (8) | 1.0130 | 1.0122 | 1.0034 | 57/96 |
| Actual reuse | Batch (12) | 0.9745 | 0.9824 | 0.9951 | 68/144 |

Eligible six focused prepared cells median 0.9939 D/E and 0.9939
D-noise/E (36/72 wins): the eligible evaluator is unchanged and gains
none of the possible fallback-dispatch advantages. Outside-domain wide
prepared 512 and 10000 D/E 1.0368 and 1.0491 (18/24), but comparative
D-noise variability (wide 512 same-code D/D-noise 0.9213) and inconclusive
focused wide 10000 placebo session one (D-noise/E 0.9783) preclude declaring
a robust gain. Focus fresh eligible six 1.0099 and 1.0045 respectively.
Short/fresh and broad preparation remain mixed; no fewer preparation
allocations. Guard-only inside 4.5095 ns, placebo 4.393 ns, outside
3.1405 ns, wide 3.153 ns, zero allocations.

Actual batch reuse at 512 iterations includes complete preparation and
1, 4, 16 or 64 invocations. Nested64 D/E 0.9343 (both D sessions adverse),
D-noise/E 0.9474 (session medians 0.8815 and 0.9853), 2/12 wins; nested16
0.9448 D/E and 0.9508 vs placebo (placebo first session ~1.0024). These
unfavorable cells are preserved. No automatic selection, no broad latency
adoption and no universal performance neutrality claim.

Compiled evaluator bodies via actual ELF symbols (bytes): A 5061,
conditional stack 5904, ordinary explicit slots 4453, D/E eligible
5125, new E exact fallback 4696. A/C/D eligible bodies match prior Linux
sizes, the E fallback body is 243 B larger than C (+5.46%); new body
is additional in the research binary containing all controls. This is
not a whole-binary/cache-size measurement. No hardware counters or
processor-level causality asserted.

## Recommendation

A single immutable proof-tagged slot spine with independent exact
fallback semantics materially reduces retained plan storage on the four
tested shapes without introducing per-operation dispatch indirection.
Correctness and memory objectives succeeded. Retain as independent
research option, investigate reuse adverse cells before adoption and
keep original R.4c.4 as execution reference. The extra fallback body,
once-per-invocation selection branch, additional admission equality pass
and non-improvement in transient bytes remain explicit tradeoffs. Do not
combine with R.4c.5 or any production change without review. Physical
ARM64 requalification of E remains outstanding.
