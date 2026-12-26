# R.4c.3 — Measured literal-transfer elision over verified explicit slots

**Disposition: correctness-qualified isolated research candidate; defer performance adoption.** Removing a specific duplicate physical transfer was possible within the already-verified 8-byte explicit-slot representation, but the complete measured execution advantage is mixed and the preparation verifier is additional work. R.4c.1 remains the preferred experimental explicit-slot reference; maintained Integration I and other research candidates remain unchanged.

## Authority and bounds

- Maintained base `e8c118f2e8ffba2c1f664214bd94b00d08883cb2`, tree `f78f1296a194f6fb205e61b4d47adcc7d8680825`.
- Explicit-slot research reference `e1a55ea3971de21eb96cf18fd06c97f2967ee2d3`, tree `7a1cc45d6743e63c6f64f0a6e2d0d85ca62e1404`; exact prior R.4c.1 overlay used unmodified.
- Private disposable Go overlay only. No permanent opcode assignments, source language extension, new arithmetic, block fusion, conditional specialization, direct lowering, production selection, or native generation. No changes to any maintained source or ref.

## Establish the cost before selecting a candidate

Before implementing the candidate, measured the actual reference execution PC paths via the prior trace witness extended with a streaming movement observer. On each visited PC it derives the actual explicit temporary read/write obligations from the admitted operands and tracks the birth PC of every live temporary, last use, outstanding live count and maximum observed lifetime in PC visits. These are semantic explicit storage accesses along executed paths, not measured hardware load/store instructions or full memory traffic; implicit Go copies and processor caching may alter physical behavior. Binding reads count explicit load and mutation validation; writes include establishment, commitment and scope invalidation. All instrumented tests are separate from timed executables.

| 10,000 iterations | Reference temporary reads / writes each | Right-literal candidates observed | Potential read+write reduction | Max live temps |
|---|---:|---:|---:|---:|
| Counter | 50,004 | 10,000 | 20.0% | 2 |
| Accumulation | 80,005 | 10,000 | 12.5% | 2 |
| Conditional | 100,005 | 10,000 | 10.0% | 2 |
| Fresh locals | 140,005 | 20,000 | 14.3% | 2 |
| Nested | 470,005 | 110,000 | 23.4% | 2 |
| Wide | 100,005 | 20,000 | 20.0% | 2 |

The ordinary benchmark shapes reach at most two live temporaries and maximal observed lifetime of three visited PCs. The preceding R.4c.1 static scratch assignment already reuses consumed locations; no evidence here supports a larger allocator overhaul. The previous R.4b.1 profiling indicated operand movement and governance as relevant costs, but not which exact CPU accesses could be eliminated. This campaign chooses the measured right-literal copy opportunity, not arbitrary register coalescing.

The standalone before-count logs precede candidate construction. One initial test-harness formatting error was corrected before obtaining the count (recorded FAIL; no candidate implementation or timing existed at that point). The dynamic estimate selects a prior literal defining the exact right temporary with only charge/poll records between it and consumption. It does not itself establish safe admission. A separate verifier, below, additionally proves no alternate entry into that interval. Post-implementation count independently verifies actual reduction in all 21 tested shape/size cases (0/512/10,000), including the unchanged empty refusal route. No altered logical PC counts, charges, polls, binding reads or writes.

## Minimal movement candidate

For a previously admitted R.4c.1 explicit-slot plan:

1. A literal PC producing exactly the right temporary of a later binary arithmetic/comparison operation becomes a physically no-op literal PC **only** if the two are separated by zero or more original charge/poll records and no alternative transfer can enter after that literal.
2. The actual consumer retains its original opcode, destination, left operand, order, and exact PC. Its right operand field encodes the exact immutable literal PC (high bit + original PC, bounded by 4096). The local research tag 24 marks that original literal's physical no-op record. Both retain one record per original operation and original exact provenance. Actual constant is read from the original privately admitted constants at that PC. No duplicate constant is introduced.
3. Every unaffected record matches original. No charge, poll, mutation, scope or result publication moved, omitted or merged. The literal PC still visits physically and logically, preserving source order. No arithmetic specialization; normal adaptive exact INTEGER helpers and ceiling diagnostics retained. Right source is chosen before same arithmetic/compare. No change to parameter or binding storage.
4. Right temporary is logically single-use (prior R.4c.0 proof establishes its original birth/consumption, exact operand identities, source correspondence and control convergence). Not writing an unobservable consumed temporary and reading the immutable literal at its consumer changes no source-visible state. If a charge or poll refuses between them, no logical or committed binding difference occurs. This is not prompt release of dead wide payloads: backing storage may retain stale references, as prior slots may. No claim of peak heap reduction.
5. The new producer and independent submitted-record verifier are separate. Verifier rechecks every actual changed or unchanged field against the existing independently verified source-corresponding explicit records. For a consumer it directly decodes its submitted literal origin, matches original literal destination to exact right operand, checks left/right distinction and other fields, checks each intervening PC, proves original transfer targets cannot enter after literal and at/before consumer, checks exact constant position and one-to-one use. A final scan rejects an orphan skipped literal. Prior plan has already been independently admitted through full canonical CHECK, exact source regeneration, independent fidelity, structure/cycle and explicit-slot record + reachability verification. New verifier relies on this private admitted source; it is not an externally supplied arbitrary-plan API.
6. Install checks source digest, WORK identity, size; copies submitted records before verification. Candidate retains only verified transformed 8-byte stream alongside original exact spans/constants/metadata (original generic stream already discarded by R.4c.1). Retains no transformation table or duplicate executable record array. Provenance is the original actual PC and span, not a newly supplied constant. Preparation allocates transient clone/target/pair workspace; all fresh cost timed. A new private routing flag selects evaluator once after original invocation checks. No fallback after effects.

## Qualification

- 226 static substitutions in 53 of 60 historical fixtures; 125,659 altered-record controls rejected, 180 malformed/stale header controls rejected, 60 immutable snapshot checks, 53 detached alternate-entry negative controls that bypass ordinary source validation solely to exercise this independent check. Headers check exact source digest and WORK. Mutations alter actual records, field values and original vs projected single records. The verifier permits any *complete* independently demonstrated subset; neither partial restoration nor isolated changed record is sufficient.
- 23,226 historical execution prefix/fingerprint/API comparisons across canonical, R.4c.1 direct slots and R.4c.3; additional 283 signed/wide/API cases, 418 deep 32-temporary cases, **452** specifically selected literal wide/promote/demote/ceiling cases (all with an actual direct literal), total **24,379** full comparisons.
- 128 shared concurrent invocations, 32 independently prepared work plans; actual live cancellation sourced refusals 12/12 each baseline and candidate.
- Full scratch Go regression suite and vet passed; focused Linux race including projection, ownership and new direct-wide control passed. Diagnostic identities and source-specific refusal semantics unchanged; only disposable diagnostic inventory reconciled for copied evaluator locations (same 53 identities, two extra C1-R018 sites including prior R.4c.1).
- 23,226 actual ordered logical PC/slot-event trace comparisons, all 23 original logical kinds executed. The physical no-op tag is normalized to original literal tag **only** in the separate trace instrument. Comparison includes bind/read-before-commit/commit/invalidate/final committed-state snapshots (no physical scratch state claim); all 6,157 pinned archived CLQ.2b oracle cases match each explicit lane. Four deliberately broken runtime controls observed oracle mismatches (wrong direct value, missing mutation checkpoint, missing charge, inverted branch); source restored. These are not performance measurements.
- Actual successful nested10k: 2,000,027 PC visits, 750,012 charges, 1,120,021 polls unchanged; 470,005 → 360,005 temporary reads and same writes each. The measured physical transfer-count model reduction matches the pre-implementation prediction, and all 21 test rows independently verify exact predicted reductions. No integer value or source obligation changed.

## Timing and profiles

Pinned Go 1.26.4, Linux AMD64, PGO off. Same trace-free binary contains four lanes: original R.4c.1 direct slots (raw lane name "generic" inherited from prior harness; **not** generic stack Runic), R.4c.3 candidate ("slots"), identical-code R.4c.1 noise, optimized canonical SIC. Repeated balanced rotation and reversal across two CPU-pinned sessions, GOMAXPROCS=1, prior warmup block excluded. Primary 15ms benchmark target, 1,960 observations (1,568 retained); longer focus 60ms, 1,440 observations (1,280 retained). Full fresh includes full independent admission plus candidate verification; preparation-only separate. Exact independent mathematical outcome/refusal checked in every invocation. No trace/profiler in timing binary during paired timings. Hardware perf executable unavailable; CPU sampled profiles follow separately at fixed work and cannot identify processor-level cause. Same host, campaigns sequential.

| Phase | Primary ref/candidate | Primary noise/candidate | Longer ref/candidate | Longer noise/candidate |
|---|---:|---:|---:|---:|
| Prepared | 1.009x | 0.994x | 1.000x | 1.005x |
| Fresh | 0.984x | 0.986x | 1.014x | 1.022x |
| Preparation | 1.027x | 0.976x | 1.014x | 0.973x |

Ratios are medians over paired cell median ratios (>1 favors candidate); absolute times per lane separately calculated. Longer prepared wins 73/144 reference and 67/144 noise, fresh 79/144 reference and 80/144 noise. Primary prepared wins 93/168 reference and 82/168 noise. These do not demonstrate broad superiority.

Examples at 10k (candidate ratios vs R.4c.1, noise where noted):

| Workload | Primary prepared | Longer prepared | Primary fresh | Longer fresh |
|---|---:|---:|---:|---:|
| Counter | 1.009x | 1.067x | 0.964x | 0.941x |
| Nested | 1.012x | 0.977x | 0.959x | 1.054x |
| Fresh locals | 1.202x | 1.051x | 0.999x | 1.004x |

The longer counter prepared ratio is 1.050x against noise; its fresh path regresses. Fresh nested 10k is 1.032x against noise longer, but primary reverses. Fresh nested still 6.74x versus optimized canonical SIC longer; that's not an improvement attributed solely to this candidate. Local prepared 1.202x primary shrinks to 1.051x longer (1.011x against noise). No broad speedup claim.

The separate fixed-work profile campaign comprises 12 profiles (two sessions, reference/candidate/noise, counter/nested). Counter fixed 400 invocations each, nested 120 invocations, each 10k iterations. Completion and results checked; sample total and evaluator flat CPU normalized per completed invocation, not isolated instruction cost. Nested sampled CPU (seconds) reference/candidate/noise: 2.51/2.39/2.26 in session 1, 2.25/2.11/2.32 in session 2. Counter: .85/.85/.88 and .83/.75/.85. Candidate flat evaluator samples counter .68/.58 vs reference .56/.57; nested 1.66/1.55 vs 1.62/1.56. No consistent causal reduction in evaluator flat CPU; profile noise and branch/lookup changes may offset explicit-transfer savings. All original pprof binaries and symbolized text retained in profiles.tar.gz (12 profiles, each .pprof, -raw and -top). No causal hardware counter claim.

## Representation, allocations and retained heap

One 8-byte actual record per original PC remains. Machine-code evaluator function body 4,453 → 4,560 B (+2.4%), objdump static instruction rows 850 → 877 (+3.2%); these are generated static code measurements, not runtime dynamic CPU instruction counts. No hardware timing/instruction counter available.

Prepared execution allocation counts unchanged across the original shapes (nested 10k 9 allocations each, wide 10k 60,025 each in primary). Ordinary preparation allocation count increases by 4–6 per new invocation; nested 771 → 777 with allocation bytes 254,238 → 256,758. Counter prep 296 → 302 with 89,284 → 90,172 bytes. Fresh includes same extra preparation. Component construction and validator cost not separately isolated beyond preparation-only; observer totals describe actual modeled movement not CPU cycles.

42 forced-GC retained-heap observations (128 separately admitted retained plans per batch) show equal per-plan storage in all seven shapes to within sub-byte GC noise: counter 6102.1875 B each, nested 18358.0625 → 18357.9375 B, local 10774.3125 B each. This is evidence of no material retained-plan penalty, not a measurement of peak heap or prompt dead-value reclamation. Allocation volume recorded separately. Peak admission/live execution heap and hardware memory traffic remain unmeasured.

## Reproduction / next hypothesis

Use pinned research checkout and `bash reproduce.sh /path/to/full/clone /path/to/empty/output`; with `SIC_R4C3_MEASURE=1` run sequential timed sessions/memory/profile. Scratch procedure begins with independent actual-PC counts on unmodified R.4c.1, then qualification of candidate. All record/source mutations occur only in disposable overlays. The immutable published artifact includes raw rows, exact paired summaries, profile samples and checksums. No physical ARM64 candidate proposed on these mixed gains. Future work may examine data movement on instruction-level hardware profiling (if available), admission-cost reduction and differently encoded direct source operand classes, but should not compound this uncertain optimizer into a production path. No production adoption authorized.
