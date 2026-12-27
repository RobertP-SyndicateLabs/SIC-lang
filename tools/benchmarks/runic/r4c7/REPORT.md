# R.4c.7 — Unified direct shared production

## Scope and architecture

Isolated research; maintained Integration I `e8c118f2e8ffba2c1f664214bd94b00d08883cb2` untouched. References: R.4c.4 `5f8ac0350dc000e0e49c982abc4118a8469951d2`, R.4c.5 `a9d299cd33fa050d9916a9ea5e04ec93299c4175`, R.4c.6 `50216e56a589b23ef85a651471781a3d512737cf`; research start `53ad8c6da465849d6908f65bc61ec2f9c1a097a0`. No automatic route choice, production integration, public grammar change, native lowering or unrelated candidate.

R.4c.5 directly produces and independently admits an exact-length 8-byte ordinary explicit-slot stream, then retains two independently verified execution arrays when specialization succeeds. R.4c.6 coalesces the admitted ordinary and tagged streams only after both full admissions. R.4c.7 directly produces the final shared representation, eliminating redundant executable arrays during preparation, not just afterward.

- CHECK source and use byte-identical R.4c.2 direct producer. Fresh producer output is entirely private to new preparation: its single executable backing transfers into private admission. Independent externally submitted test input still snapshots first. Spans are independently copied, constants privately deep-copied with canonical size/width checks.
- A mechanical transform of R.4c.5 direct admission (rename private helper and remove duplicate internal slot copy only) builds the transient numeric lift solely from actual submitted records, then independently decodes, CHECKs/regenerates exact source, verifies source fidelity, structural/cycle checks, explicit operands and flow. Numeric lift does not survive.
- Claim tags using the frozen R.3c.1 source fact supplier criteria and write only private tag kinds in the same sole array. Independent actual record/flow verifiers normalize one local record at each read, not a second full array. They preserve every original field, original operation identity/order, explicit operand, liveness, control-flow and source obligation. The independently adapted R.3c.2 proof checker consumes actual tag values with source-verified original fields, checks exact certificate identity, fcVerify successor obligations and finite operand/result mathematics for each substitution. No claimed numeric/tag array, no normalized backing array, no specialized numeric lift.
- After successful actual-record/proof checking, the exact copied finite premise and self-reference guard are installed; original numeric lift and proof/certificate discarded. No proved sites/unknown premise keep exact ordinary operations. Rejected claim restores only kinds from independently admitted numeric lift and rechecks actual ordinary record/flow before generic publication; altered operands fail closed. No post-effect fallback.
- Existing R.4c.6 invocation guard chooses byte-identical R.4c.4 specialized or R.4c.6 exact fallback executor once per invocation. No new per-op selection, table, pointer or tag rewrite. Both original evaluators and direct producer verified byte-for-byte against frozen artifacts. Generated independent actual verification sources archived for inspection.

## Qualification and measurement design

G candidate; D unchanged R.4c.4 dual-stream; E R.4c.5 direct dual-stream; F R.4c.6 shared; F-noise identical F. Maintained A and D/E/F/G compare exact canonical fingerprints/API, ordered traces and pinned CLQ; earlier conditional stack independently compared for proof-tag coverage. New direct submission and actual installed tagged negative controls test source/proof/ownership, all logical obligations. Two pinned CPU sessions, rotating balanced position order and reversed session order; block zero warmup excluded. Five retained blocks/session for full prepare/fresh/prepared and actual reuse; longer focus independently repeats four shapes at 512/10,000 iterations. Actual N=1/4/16/64 batches include complete admission plus repeated invocation. The additional three-lane E/G/E-noise direct-stage measurement excludes only the first shared canonical CHECK: both E/G use identical direct lower and include all independent admission, regeneration, proof work. It is not producer-only or full fresh timing. Retained heap is after forced GC; no-GC increase per 128 held plans is not peak-live/RSS. Code capacity counts shared backing once. Same-code noise mandatory.

## Correctness

All findings below come from the reconstructed, completed qualification.
An earlier complete regular qualification and regression were observed, but
the cloud host disconnected during race and replaced the *entire* scratch
volume. Those lost logs are not attributed to the archived campaign. The
source was reconstructed from exact pinned prior artifacts; the reconstructed
source/scripts (including a new explicit valid-partial-tag and corrupted
partial-tag test) and every completed gate/measurement session were
independently checkpointed to private storage before proceeding.

- Historical corpus: 60 fixtures, 28,945 execution-prefix/API comparisons
  with A/D/E/F/G, 419 static arithmetic sites, 394 proved instances, 57
  variants. Boundary corpus: 4,096 comparisons, 12 eligible and 25 generic
  cases, exact signed endpoints, promotion/demotion, and 65,536-bit ceiling.
  24 concrete mathematical witness executions: 230,952 visited PCs,
  14,631 arithmetic visits, 9,933 specialized visits.
- Direct admission and exact fallback: 23,226 historical prefix comparisons,
  283 wide/invalid API, 418 deep-expression cases (32 temps); 36,984 actual
  submitted record/header/span/constant/binding/source corruptions refused.
  Direct submitted-array and wide constant ownership, stale source, PC
  4095/4096/4097 and binding 512/513 widths, prior exact refusal parity.
- Historical specialized proof/projection adversarial checks: 152.
  New actual unified tagged-stream checks: 148 corrupt record/operand/tag/
  proof/domain controls refused; sole fresh producer backing identity and
  in-place tag claim verified; valid partial tag subset independently accepted,
  corrupted partial claim rejected and restored to exact ordinary stream;
  malformed operand after restoration refused. The reported comparison
  counts overlap prior corpora, not distinct independent manuscripts.
- Shared and direct concurrent coverage each 128 mixed shared invocations
  with 32 independent preparations; exact sourced live cancellation preserved
  in both domain lanes. Domain ownership and wide/negative-wide exact
  fallback independently checked.
- Full regular qualification PASS (9.861s), full suite PASS (compiler
  60.101s), vet PASS; scratch diagnostics 53 unchanged identities/families,
  four additional C1-R018 research source references without meaning/recovery
  changes. Full focused Linux race suite PASS using authenticated instrumented
  test executable (SHA-256
  ea65f1953cb412cac2823e44a2d5d61a3baa734f394a35cb3ffa1202e3aea7ed).
- Two deliberate defects in separate disposable source copies were detected:
  guard omission for wide arg 9223372036854775808 gave 8 instead of exact
  -27670116110564327416; faulty shared fallback for small outside-domain arg
  10001 gave -29997 instead of -29995. Original guarded source not modified.
- Separate ordered trace: 28,945 actual PC/bind/read-before/commit/clear/
  snapshot comparisons across the five routes, dispatched mask ffffffe
  (all 27 tags). Pinned CLQ: 6,157 witnesses matched per route, 30,785
  comparisons, PASS.
- Actual uninstrumented benchmark SHA-256
  0780ff94a3a7bd9ba307e9408d3d0d69b0d27a58825dd72b6220d3f24b2c47e3,
  authenticated for every measurement. All timings completed on the same
  recorded Linux AMD64 EPYC 9V74 host with Go 1.26.4, CPUs 0/1, PGO off.
  No physical Android qualification of this candidate.

## Results

6,594 timing observations, 5,502 retained after designated block-zero
warmups: direct-after-CHECK 294/252, primary 4,380/3,650, focus 1,200/1,000,
actual batches 720/600. Memory 48 observations (3 trials per shape/route).
The summary script verifies exact row counts, lane order, paired blocks
and session counts. All raw rows, favorable or unfavorable, are retained.

### Isolated direct admission after shared CHECK

| Shape | E/G paired ratio | E-noise/G | E allocated B | G allocated B | E allocs | G allocs |
|---|---:|---:|---:|---:|---:|---:|
| Accumulation | 1.096 | 1.014 | 127,950 | 124,030 | 627 | 618 |
| Conditional | 1.041 | 1.158 | 171,377 | 166,305 | 873 | 864 |
| Counter | 1.034 | 1.007 | 82,940 | 80,172 | 475 | 466 |
| Dense | 0.989 | 1.027 | 244,005 | 235,348 | 1,264 | 1,255 |
| Fresh locals | 1.058 | 0.994 | 172,745 | 167,673 | 876 | 867 |
| Nested | 1.039 | 1.097 | 293,232 | 284,575 | 1,438 | 1,429 |
| Wide | 1.100 | 1.052 | 141,031 | 136,983 | 675 | 666 |

Cell median 1.041x vs E, 1.027x vs identical E-noise, 1.027x E/E-noise.
53/84 wins against each; three of seven cells (accumulation, nested, wide)
have favorable session medians both sessions against both controls.
Allocation traffic improves consistently: 2.87–3.55% bytes, nine fewer
allocation events in every cell. The latency magnitude is small relative
to some noise/cell variability; not a broad elapsed-time adoption claim.

### Complete preparation, prepared/fresh execution and actual reuse

Cell medians of paired ratios (larger favors G for ratios to G):

| Campaign | Phase | F/G | F-noise/G | F/F-noise | D/G | E/G | Wins vs F |
|---|---|---:|---:|---:|---:|---:|---:|
| Primary | Prepare | 1.036 | 1.024 | 1.024 | 1.051 | 1.034 | 62/110 |
| Primary | Prepared | 0.989 | 1.001 | 0.998 | 1.014 | 1.027 | 149/310 |
| Primary | Fresh | 1.039 | 1.029 | 1.018 | 1.026 | 1.015 | 188/310 |
| Focus | Prepare | 1.023 | 1.056 | 0.991 | 1.076 | 1.021 | 24/40 |
| Focus | Prepared | 0.988 | 1.007 | 0.986 | 1.006 | 0.995 | 35/80 |
| Focus | Fresh | 0.989 | 0.996 | 1.018 | 1.011 | 0.994 | 39/80 |
| Actual reuse | Batch | 1.027 | 1.028 | 1.002 | 1.032 | 1.011 | 71/120 |

All complete preparation cells reduce traffic: primary -9.57–12.15%
allocated bytes vs D/F, -2.19–3.00% vs E; focus -9.57–12.15% vs D/F,
-2.25–3.00% vs E. Exactly nine fewer allocations than E in every full
prepare cell. Example counter complete admission F 114,134 B/547 events
to G 101,213 B/522; dense F 318,810 B/1,417 to G 280,087.5 B/1,387;
nested F 369,749.5 B/1,600 to G 331,035.5 B/1,572. This is a physical
allocation saving with independent proof obligations still present.

Elapsed gains are mixed, not established broadly. Only 2/11 primary
preparation cells and 1/4 focus preparation cell favor G against both F
and F-noise in both sessions. Focus counter512 preparation favorable
(1.132 F/G, 1.119 F-noise/G), but fresh aggregate in longer confirmation
does not replicate primary advantage. No focus fresh cell favors G
against both controls in both sessions. Nested10k fresh is unfavorable
(0.946 F/G, 0.914 F-noise/G), retained. Prepared execution is expected
broadly neutral because actual evaluators unchanged; focus median
0.988 F/G and 1.007 F-noise/G, allocation counts unchanged. Actual reuse
median 1.027 F/G, 1.028 F-noise/G; 4/12 cells both controls/sessions,
not universal crossover. The two architectures already use the same
shared runtime instructions, so runtime timing variability is not proof
of a faster evaluator. No cumulative multiplication of historical ratios.

### Memory

| Shape | D/E retained B | F/G retained B | F no-GC B | G no-GC B | F code capacity B | G code capacity B |
|---|---:|---:|---:|---:|---:|---:|
| Counter | 6,677.938 | 6,181.938 | 114,129.25 | 101,209.25 | 288 | 272 |
| Dense | 18,997.938 | 17,765.938 | 318,793.25 | 280,073.25 | 1,024 | 904 |
| Nested | 19,669.938 | 18,437.938 | 369,729.25 | 331,017.25 | 1,024 | 960 |
| Wide | 9,269.938 | 8,613.938 | 194,481.25 | 175,865.25 | 448 | 424 |

Retained heap matches F exactly (same one-stream plan and allocation
size class footprint), saves 496–1,232 bytes vs D/E. Actual code backing
capacity is smaller than F's clone-rounded capacity because G transfers
the exact-length producer backing. Guard metadata 32 bytes in all four
shapes. No-GC holding increase drops 9.57–12.15% vs F, consistent with
the measured allocation traffic, not a claim about peak living heap/RSS.

## Disposition

**Correctness-qualified, allocation-efficient unified direct shared research
producer.** Preferred unified preparation/representation candidate on
consistent component/full-route allocation and retained storage evidence.
No demonstrated broad end-to-end elapsed-time advantage or universal
execution selection threshold; preserve D, E, F unchanged as separate
references. Explicit mathematical guard and exact shared fallback remain
mandatory. No production adoption or main changes. No physical Fold
reproduction or native code generation. Artifact and source checkpoints
remain private; published evidence contains raw project measurements only.

