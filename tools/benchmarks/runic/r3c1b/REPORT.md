# R.3c.1b — Selective mathematical analysis

**Disposition: qualified as an optional proof-supply selection research candidate. Prefer this experiment to unconditional proof supply when investigating optional specialization; do not adopt the specialized executor broadly, alter main, combine with conditional-domain or block candidates, or change default execution.**

## Scope and authority

- Maintained baseline: `e8c118f2e8ffba2c1f664214bd94b00d08883cb2` (Integration I, tree `f78f1296a194f6fb205e61b4d47adcc7d8680825`).
- Fact checker and allocation-optimized supplier: pinned `1226de72ac4e476bb70347d746a0c4420374cc4b`.
- Unconditional proof-consuming research reference: pinned `3587268746a07ce6a481b511980490dcb7b20348` (tree `03f88fee00e11f2a4008400c08895fa9359a1514`).
- Candidate: a private test-only constructor, not executable from the maintained CLI, using the unchanged R.3c.1a arithmetic evaluator and verifier.

The experiment asks: can we cheaply decline proofs that are unlikely to find useful unconditional facts? `r3c1bSelect` walks the actual admitted 16-byte numeric operation records once, ignoring charge and poll records for expression proximity. It counts arithmetic operations and tracks finite-literal adjacency around comparisons and literal-only unary/binary arithmetic. This is deliberately a syntactic opportunity heuristic, **not proof of safety or proof of absence of useful facts**. It does not use actual invocation arguments, mutate admitted code, retain analysis metadata, track arbitrary constants through slots, or perform abstract interpretation. Both false positives and false negatives are allowed. It is bounded by the admitted PC limit.

Every source still traverses `PrepareRunicPreview` (CHECK, lowering, independent exact regeneration, fidelity, structural/cycle verification and private ownership) before any heuristic runs. When opportunity is absent, use the unchanged ordinary exact plan. When opportunity is present, run the unchanged unrestricted-domain proof supplier, independent mathematical checker and projection verifier; every actual specialized record independently checks original fields and finite operands/result. A failed proof declines to generic **before effects**. No change to source, integers, spans, charges/polls, binding lifetimes, commitment, refusal or diagnostics. No trust in the selector, arbitrary width cutoffs, external proof premises, public opcode or ABI change, specialization-dependent input rejection, or per-operation runtime eligibility checks.

The false-negative example `SIGIL x AS INTEGER BE 2; BESTOW x + 1` has one valid source-provable operation in the unconditional lane and none selected by this heuristic; it still returns 3 exactly. A selected literal expression computing MaxInt64 + 1 is a false positive; the independent checker never authorizes machine-width addition and exact execution returns 9223372036854775808. A forced true heuristic on unrestricted a + 1 also grants no authority; a forced false heuristic on source-bounded arithmetic leaves the verified generic stream unchanged. These explicitly distinguish an optional economic choice from a semantic or mathematical guarantee.

## Qualification

| Test | Result |
|---|---:|
| Historical selective canonical/generic/API fingerprint and prefix cases | 23,226 |
| Forced selector decisions, cancellation/resource prefixes | 605 |
| Signed, wide, ceiling, invalidation and refusal prefix cases | 4,484 |
| **Total selective fingerprint/API comparisons** | **28,315** |
| Original authority reference replay | 27,184 |
| Original independent proof/projection adversarial controls rejected in replay | 550 |
| Concrete independent mathematical PC observations | 230,997 |
| Shared candidate invocations | 128 |
| Independently prepared candidates in concurrent test (32 each selected/declined) | 64 |
| Invalid or unsupported source admission parity controls | 4 |

All applicable tests passed, including full scratch Go regression suite, vet and focused Linux race qualification. The predecessor's original evaluator and authority sources were reproduced unchanged; scratch-only diagnostic reconciliation preserves 53 original diagnostic identities and exact source references except the already-qualified additional C1-R018 location from R.3c.1a. No maintained diagnostic metadata changes. Historical fingerprint comparisons include cancellation and resource cutoffs, diagnostic source/cause, exact result and invocation restoration through the private actual API. The prior 550 malformed/stale/altered/incorrect proof and projection controls replay the same authority used by selected plans. Separately prepared projections and certificates were destroyed without altering admitted candidate ownership.

The 60 historical fixtures contain 419 static arithmetic sites. The unconditional supplier proved 18 sites across 18 fixtures; the selector chose exactly those 18 fixtures and skipped 42/60 (70%), retaining all 18 sites in this corpus. This is **empirical**, not a coverage guarantee. The additional constant-slot control loses one proven static site and three sampled dynamic visits on purpose.

| shape | select proof? | static unconditional/selective | sampled arithmetic visits, n=512 | specialized visits, both lanes |
|---|---|---:|---:|---:|
| counter | no | 0/0 | 512 | 0 |
| accumulation | no | 0/0 | 1,024 | 0 |
| conditional | no | 0/0 | 1,024 | 0 |
| fresh local | no | 0/0 | 2,048 | 0 |
| nested | yes | 1/1 | 5,120 | 1,536 |
| wide | no | 0/0 | 1,536 | 0 |
| bounded | yes | 5/5 | 5 | 5 |
| dense | yes | 5/5 | 3,072 | 2,560 |
| empty refusal | no | 0/0 | refusal-only | 0 |

Concrete checker traversed all reachable PCs for terminating samples at n=0,10,512, comparing independent arbitrary-precision oracle results and observed arithmetic widths. Total 14,634 dynamic arithmetic visits; 4,194 unconditional vs 4,191 selective (the 3 deliberate constant-slot misses). The original eight terminating shapes preserve identical useful dynamic coverage, 4,191/14,631. These are test-coverage-weighted observations, not estimated production frequencies.

## Measurement design

AMD EPYC Linux AMD64, Go 1.26.4, PGO off, CPU-pinned two separate sessions, GOMAXPROCS=1; exact host log archived. All timing and heap campaigns executed sequentially without the other authorized research campaigns running. Four lanes in the same test binary: original generic, R.3c.1a unconditional specialized preparation, selective preparation, identical generic code control. Prepared and fresh lanes use the exact same API, independent mathematical outcomes, refusal budget and argument ownership. Balanced four-position rotation/reversal, first block per session discarded. Primary 15ms per measured benchmark (8 retained paired samples/cell); focus 40ms (16 retained pairs/cell). Separate full preparation-only, selector-only, retained-heap and measured repeat-batch lanes. No trace building or proof oracle inside timed execution; checked exact returned values/refusals. Archived raw rows include all benchmark iteration counts, NS/op, allocation bytes/count and position. Arithmetic correctness is measured separately.

- Primary 59 cells: 2,360 observations, 1,888 retained.
- Focus 16 cells: 1,152 observations, 1,024 retained.
- Actual reuse/amortization 15 cells: 600 observations, 480 retained.
- Selector-only 90 observations, 72 retained.
- Retained heap: 32 batches of 128 independently admitted plans.
- Total **4,202 timing observations, 3,464 retained**, plus 32 heap batches.

Paired speed ratio is numerator time / denominator time; >1 favors denominator. Absolute timings are lane medians, not ratios of medians. The archived summaries validate complete lane/position matrices and independently recalculate medians and session wins. The selector-only lane separately measures the opportunity scan; full preparation cost includes every admission obligation plus any proof supply/check/projection. A proof-stage-only decomposition inside selected preparation was not measured; do not interpret full-route difference as isolated supplier latency.

## Preparation and allocation

Selector alone was 31.9–209.6 ns/op across nine shapes, **zero allocated bytes and zero allocations** in every retained row. Primary full preparation selected no proofs on six shapes; skip lane recovered generic allocation counts exactly in every shape and essentially identical allocated bytes (sub-byte-to-one-byte median differences reflect amortized runtime allocation accounting). Full-prep speed versus unconditional lane was favorable in 42/48 pairs and every one of six cell medians in both sessions:

| shape (n=0) | generic allocs | unconditional allocs | selective allocs | unconditional bytes | selective bytes | paired unconditional/selective speed |
|---|---:|---:|---:|---:|---:|---:|
| counter | 288 | 501 | 288 | 104,629 | 85,388 | 1.282x |
| accumulation | 369 | 670 | 369 | 167,544.5 | 136,975 | 1.173x |
| conditional | 499 | 935 | 499 | 215,180 | 170,705 | 1.591x |
| local | 474 | 890 | 474 | 216,123 | 169,617 | 1.296x |
| wide | 394 | 722 | 394 | 180,698 | 147,631.5 | 1.502x |
| empty | 202 | 324 | 202 | 73,624 | 64,000 | 1.262x |

These restore 37.7–46.7% of unconditional allocation counts and 13.1–21.5% of unconditional allocated bytes; paired median of six improvement ratios was 1.289x. Longer counter confirmation: generic 91.14 µs, unconditional 117.96 µs, selective 93.99 µs, paired unconditional/selective 1.271x (13/16 wins); selective versus generic 0.953x and versus identical noise 0.928x. A pure optional-cost avoidance result, not speedup over generic.

Selected proof-bearing preparations still cost much more than ordinary admission and retain the same proof machinery. Focus:

| shape | generic µs | unconditional µs | selective µs | generic / selective paired | unconditional / selective paired |
|---|---:|---:|---:|---:|---:|
| bounded | 206.91 | 247.42 | 261.78 | 0.778x | 1.082x |
| dense | 325.39 | 526.92 | 550.58 | 0.624x | 1.084x |
| nested | 286.87 | 506.70 | 507.48 | 0.565x | 0.998x |

Note the noise and reversal between sessions/measurement phases. A selected plan performs the same proof work as the unconditional implementation. The heuristic does not claim to make that work cheaper; selectivity is the improvement.

## Complete fresh and prepared execution

For six skipped shapes, primary prepared median of cell ratios generic/selective 1.008x, identical noise/selective 0.981x; fresh 0.996x and 0.992x. The same generic executor runs, and small differences are noise. Relative to unconditional proof preparations, skipped shapes' primary fresh cell ratio median is 1.106x. Selected shapes' primary fresh generic/selective median of cell ratios is 0.844x. Aggregate broad gains against generic are **not established**.

Longer focus, selected shape results (paired ratios favor selective above 1):

| workload | generic/selective prepared | generic/selective fresh | identical noise/selective prepared | identical noise/selective fresh |
|---|---:|---:|---:|---:|
| bounded 0 | 0.983x | 0.786x | 0.948x | 0.772x |
| dense 512 | 0.975x | 0.753x | 0.954x | 0.870x |
| dense 10k | 1.033x | 1.046x | 1.024x | 0.920x |
| nested 512 | 0.999x | 0.919x | 1.011x | 0.885x |
| nested 10k | 1.012x | 1.078x | 0.963x | 1.116x |

Nested 10k fresh is interesting (11/16 generic wins, 13/16 noise wins, both session medians favorable); primary nested10k fresh was 1.006x versus generic and noise, only 4/8 versus generic. Unconditional and selective are executing identical specialized records when selected, and the apparent 1.144x longer-focus selective advantage over unconditional fresh nested10k does not follow from execution changes in this candidate. Preserve favorable and unfavorable measurements instead of attributing these gains to the heuristic.

## Observed amortization

One benchmark operation is **one complete new admission followed by exactly N invocations of the immutable admitted WORK**, with n=512 iterations per invocation. This is actual batch timing, distinct from the illustrative cost-difference crossover in the CSV. Rows below show generic/selective and identical noise/selective paired ratios:

| repeats | counter generic / noise | dense generic / noise | nested generic / noise |
|---:|---:|---:|---:|
| 1 | 1.129 / 1.005 | 0.953 / 0.847 | 0.858 / 0.838 |
| 4 | 1.435 / 1.076 | 0.845 / 0.938 | 1.047 / 1.045 |
| 8 | 1.012 / 1.331 | 1.010 / 1.006 | 0.890 / 0.918 |
| 16 | 1.162 / 1.087 | 1.195 / 0.984 | 0.992 / 0.965 |
| 32 | 1.082 / 0.999 | 1.285 / 1.087 | 1.115 / 1.142 |

The no-proof counter's generic-control variability (e.g. 1.343x generic/noise at 4 repeats) shows this batch campaign is noisy. Dense and nested 32 repeats are promising for proof-bearing reuse, but smaller batches are not monotonic and independent identical-code comparisons and previous campaigns remain mixed. Dense 32 wins 8/8 generic and 6/8 noise; nested 32 wins 5/8 generic and 8/8 noise; both noise-relative session medians favorable for these two 32-repeat cells. No robust general crossover established; preserve actual evidence and schedule follow-up confirmation rather than proclaiming a general threshold.

## Retained heap

32 forced-GC batches, each 128 independent admitted plans. Session-wise estimated HeapAlloc delta per retained plan:

| shape | generic | unconditional | selective |
|---|---:|---:|---:|
| counter | 6,360 B | 6,361.5 B | 6,360 B |
| bounded | 11,160 B | 11,160 B | 11,160 B |
| dense | 18,680 B | 18,680 B | 18,680 B |
| nested | 19,352 B | 19,352 B | 19,352 B |

Both sessions produced these estimates. Counter unconditional difference is approximately one/two runtime objects across 128 plans, not candidate-retained metadata. No meaningful increase or reduction in retained heap. The selector keeps no heap metadata; the R.3c.1a proof certificate is not retained, and selected executable representation remains identical. This is retained heap estimate, **not peak admission or execution memory**; allocation-traffic savings measured separately.

## Limits and next decisions

- No claims about unobserved manuscripts, universal proof coverage, external languages, whole-language execution or new production behavior.
- Research-only Linux AMD64 qualification; no physical Android/Fold reproduction and no new OS live CLI route. Exact prefix/refusal and cancellation semantics tested through scratch API; historical maintained live tests unchanged.
- The heuristic intentionally trades optional proof coverage for cheap admission, and cannot predict dynamic visit frequency. It must never become independent proof authority.
- Preserve as preferred **selective proof-supply research policy**, not a production adoption or specialized runtime performance qualification. Further selection of regions, economical proof supply, and actual invocation-conditional specialization remain separate research questions.
- Reproduction pins exact historical sources, builds a disposable overlay only and runs sequential timing sessions. All raw measurements and adverse cells retained. No main change or integration.

