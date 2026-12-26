# R.3b.2d — Independent verification efficiency

**Disposition:** correctness-qualified research candidates, separately preserved; no combined implementation or broad full-route adoption. Typed equality is a particularly strong isolated component result. Adaptive state storage recovers the fixed-width byte regression. Neither changes semantics, evaluator, exact regeneration, independent source fidelity or admission obligations.

## Architecture and qualification

Pinned exact-size admission baseline 761897284351a283c6c1485c8c4d4e49dd0a3a50, tree bdd1484bbc6bfcb9c91b4f89896dcb06da772130. The generated scratch harness changes one component per route: typed exact comparison instead of reflect.DeepEqual, or width-adaptive structural audit instead of the original structural audit. The historical fixed 512-bit candidate is a separate control. No production files changed. Typed equality covers every plan field, every operation and source-position field, nil versus empty slices, and exact sequence length; compile-time shape conversions force review of schema changes. The adaptive verifier preserves ordered validation and diagnostics and replaces per-state live maps with contiguous predecessor masks of ceil(slots/64) words, a private scratch mask and exact equality on joins/cycles. Zero slots are valid; pre-existing slot/PC bounds remain mandatory. No alias of predecessor masks with scratch is retained.

Recorded passes:
- 188,480 typed equality comparisons against reflection (including malformed and changed fields).
- 42,848 admission outcome and first-diagnostic comparisons across three routes.
- 82,148 historical structural comparisons: 36,023 accepted, 46,125 refused; 28 distinct first-rejection texts. Original, fixed and adaptive agree.
- 27 true zero/word-boundary cases; 513 slots rejected.
- 140 exact replay comparisons, private ownership controls and 256 concurrent fresh-route checks.
- 4,096 concurrent verifier calls; focused Linux race pass.
- Each route separately repeats 22,720 bounded budget/cancellation comparisons on 60 fixtures and 260 wide promotion/demotion/ceiling prefixes: 45,960 comparison executions total, not unique new witnesses.

## Measurements

Go 1.26.4, Linux AMD64, PGO disabled. Two sequential sessions pinned to CPUs 4 and 5; 20ms Go benchmark targets. Rotating/reversed lane order; block zero excluded. 4,016 recorded timing rows (3,442 retained) and 80 memory rows. Ratios use medians of paired baseline/candidate times, then median across cells; individual absolute medians need not divide to the paired ratio. Raw identical-code noise lanes intentionally retained. These are in-process fresh WORK boundaries, including complete admission and execution, not CLI processes. No changes to prepared execution code.

| Isolated component | Median across cells | Paired wins | Both sessions favorable |
|---|---:|---:|---:|
| Typed exact comparison | 17.750x | 72/72 | 12/12 |
| Adaptive structural audit | 1.314x | 85/96 | 12/12 |
| Fixed structural control | 1.320x | 78/96 | 11/12 |
| Reflect identical-code control | 0.985x | 32/72 | 1/12 |
| Structural identical-code control | 1.016x | 47/96 | 4/12 |

Typed compares zero allocations versus two/224 B in the reference. Nested comparison 37.936 to 1.921 us individual medians (15.47x paired). Adaptive nested audit 394 to 28 allocations, 54,904 to 50,008 B, vs fixed 27/56,792 B. Counter 123 to 20 allocations, 12,792 to 11,416 B. At 512 slots adaptive audit 1.79x paired, 8,200 to 462 allocations. The fixed candidate is slightly faster in aggregate; adaptive improves byte traffic and avoids reserving 512 bits per state on small plans.

| Complete fresh lane vs unchanged exact-size route | Median across 29 cells | Paired wins | Both sessions favorable |
|---|---:|---:|---:|
| Typed | 1.0456x | 258/406 | 15/29 |
| Adaptive | 1.0265x | 231/406 | 16/29 |
| Fixed control | 1.0102x | 220/406 | 7/29 |
| Identical exact-size control | 1.0130x | 218/406 | 8/29 |

The modest fresh-route gains vary substantially and overlap noise. Typed nested0 1.065x paired, nested512 1.100x (session disagreement), nested10k 1.018x. Adaptive nested0 1.073x, nested512 1.112x, nested10k 1.003x. At nested 25 outer iterations, exact/typed/adaptive speedups over canonical were 1.139/1.252/1.242x; nested 10k 6.165/6.248/6.046x. Counter 100 adaptive 1.033x versus canonical in aggregate, not a guaranteed crossover. Do not infer fresh speedups from isolated comparison throughput. Preserve all negative and noisy cells.

Forced-GC live heap per admitted plan (median over 128-plan batches, warmup omitted): all three routes 6,333.94 B counter and 19,325.94 B nested, unchanged. Total preparation allocation traffic per plan: counter exact 72,913.25 B, typed 72,689.25 B, adaptive 71,545.25 B; nested exact 203,057.25 B, typed 202,833.25 B, adaptive 198,169.25 B. Neither metric measures peak execution memory.

## Evidence and next gates

See results/qualification.txt, race.txt and trace logs. Session and summary files are split byte-exact at line boundaries; SHA256SUMS records original hashes (concatenate parts in lexical order to recover them). summary.py consumes session parts directly. Reproduce with Go 1.26.4 and bash reproduce.sh /absolute/output (adjust available CPU pins explicitly if necessary). setup.sh authenticates reference and generates both routes in an isolated checkout. Retain the single-hypothesis candidates for independent review. Longer sessions, independent host/Fold replication and a distinct combined experiment only if authorized. No special arithmetic, native execution or main/runtime integration.
