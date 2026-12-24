# R.2d.5 — research synthesis and disposition

Status: closeout, not a combined implementation. Creator and independent
reviewer requested R.3a design investigation only, on the existing Dot
research branch. No change to compiler, canonical executor, grammar,
Runic evaluator, or previous evidence. No release or merge.

## Immutable references

- Gate H main: `391e294fb69601335d55c3451f3d49e74247a17c`.
- Optimized canonical R.0: `ef70e8da56827e913befd8228362f090f64dc88d`,
  tree `b212c327553c8b877734de411fd02b5c46175e29`.
- R.2b executor and verification: `1a4ed00170bd39e31318bbae315ce1b9cc082498`,
  tree `bd518ff87f62232975a50a1593622884d09b4983`.
- R.2c full-admission benchmark: `ee68a41bb007e922f5c8f948d5e27cdf640271e4`.
- No PGO, packed-storage or deferred-candidate integration. Native Fold
  Runic qualification remains outstanding.

Counted the CSV data rows in all 98 raw timing files at the immutable
checkpoint `386102bbed4e18a9724d8a214ec0ee5281aef2a9`; summaries excluded.
These are measurements including designated warmups, not independent tests,
and not one homogeneous dataset. No new benchmark or executable rerun.

| Research | Immutable revision | Raw rows | Disposition |
|---|---|---:|---|
| [R.2d.1](../r2d1/REPORT.md) attribution | 021edac22006a2a62bac2354ad6a9a1bc7360e9e | 864 | Baseline |
| [R.2d.2](../r2d2/REPORT.md) contiguous verifier | 25f93e8ce20e2093a13655fb0e1b077ef49a17e5 | 2,392 | Preserve; defer |
| [R.2d.3](../r2d3/REPORT.md) hot operations | 2ba0c875440dd7481e1dfc9f85291e7a298604cd | 2,904 | Preserve; defer |
| [R.2d.4](../r2d4/REPORT.md) exact wide addition | 84ddcbd79328b132952226c24b5099883e17945c | 3,424 | Preserve; defer |
| [R.2d.4b](../r2d4b/REPORT.md) gated addition | 386102bbed4e18a9724d8a214ec0ee5281aef2a9 | 4,140 | Preserve; defer |
| **Total** | | **13,724** | |

## What survives scrutiny

- Preparation: original counter/nested full verification 61.93/193.57 us
  in R.2d.1. Two CHECK/lower passes remain necessary in the currently
  admitted procedure. Regeneration comparison and the independent audits
  address different failure classes. No check is removed.
- Contiguous verifier: 1.17–1.34x isolated audit speedups, nested 394 to 27
  allocation events, 82,148 matching audit outcomes. But nested bytes
  54,904 to 56,792 and full-fresh median of cell ratios 1.023x, mixed.
  Fixed 512-bit live inventory per PC overprovisions small WORKs.
- Hot operation projection: original operation plus span 96 B per PC on
  measured AMD64; additional compact operation 24 B makes total 120 B/PC.
  Fetch proxy 1.20–1.35x, but prepared wins 105/210, fresh 85/210.
  Preserve mechanism and source-provenance controls, not duplication.
- Wide temporary: allocation count 60,007 -> 40,009 at 10,000 prepared
  wide iterations, 4,320,717 -> 4,160,736 B/op. Exact 19,998 fewer events,
  only about 3.7% byte reduction. Potential result-storage traffic remains.
- Gating: actually removes wrapper call in equal-width case; isolated
  small kernel still 0.921x versus original, and gated prepared/fresh
  median cell ratios 1.003/1.012x. Negative wide prepared at 512 ratios
  1.070/1.064x across focus/matrix; maximum-width prepared 0.933/0.920x.
  No dependable universal latency improvement; no arbitrary width cutoff.
- Noise control: identical labels on same original binary yielded an
  apparent 1.063x paired median for wide prepared (11/12 wins). Therefore
  repeatability and confidence intervals alone are insufficient; require
  same-boundary self-comparison and independent sessions.

R.2c's original 512-iteration and 10,000-iteration large-workload speedups
and substantially reduced allocation traffic remain the established
bounded-subset evidence. The R.2d.4b independent four-lane fresh crossover
reproduces original counter 1.868x, nested 3.654x at 512; not a fresh OS
process and not an external-language comparison. Do not sum candidate
speedups or treat allocation traffic as peak memory.

## Frozen decision

None of the four candidate mechanisms is adopted or combined. No
retroactive alteration of evidence. The next proposed phase is
[R.3a intrinsic representation feasibility](../r3a/REPORT.md); only
architectural design and review authorized. Standard performance
qualification now includes reference-versus-itself controls, two or more
independently scheduled sessions, paired balanced ordering and full
fresh admission. Small real benefits remain worth retaining when proven.
