# Integration III — physical Android ARM64 evidence review
2026-12-27. Owner-operated Galaxy Fold; Go 1.26.4, Android ARM64/CGO=1, Python 3.13.13. Correctness only; Android race detection and performance measurements not run. Linux race qualification is separately recorded in the pinned public candidate evidence.

## Identities

- Review publication: e165f68f2fe89254a14d288b2e36d7d5adfff041
- Common maintained baseline: 30230221b2756b8c6f06f5acd48bf062596802d5, tree 2f9f266fabee4aeafc204e3889376724c6423269
- FR.1 candidate: 2199bef463c7b21f089c88bcc5d5a9f19d2e0ff4, tree 1fa68decff73cd8cb98781de52943d3103348fb7; reproduced local commit cb62da32acb53b0b7049d46602c6c2fd25501900.
- COV.1 candidate: fc67dda857579bc58162da806d8c210db79357ed, tree 4553684569eef609f65f02329392fa81b768e3e7; reproduced local commit 11805bb868093ab29fdc70bd60ad5c81e9ae8493.

Exact tree identity matters; local reproduction commits differ because commit metadata differs. Each candidate has the same Integration II parent and was reproduced independently.

## Archive verification

| Archive | Bytes | Manifest entries | SHA256 |
|---|---:|---:|---|
| SIC-III-FR1-Fold-20261227T184505Z.zip | 38,348 | 11 | 8bf5b2526535df3f45b514cd17afeef91f00183da7d6da7a275295c59d853bd9 |
| SIC-III-COV1-Fold-20261227T184505Z.zip | 490,533 | 30 | fea619d9d77d793a19d6f026bc2e01a74a0f5ae276e4ecba4cfe1fec9420eccc |

Both ZIPs passed integrity checks, exact manifest membership and every entry hash. The COV.1 inner evidence manifest also passed. The two private originals remain retained; no incidental device identifiers or local paths are reproduced here.

## Independent evidence checks

- FR.1: 1,308 exact rational cases (1,117 inline/191 expanded, two 39,460-byte maxima); complete focused suite and H7/H6 ordinary qualification reported passed. 134 CLI comparisons, 132 unchanged, two intended TEXT(FRACTION) admissions. Exact raw CLI record and example bytes independently matched pinned Linux artifacts.
- COV.1: 4,818 full arithmetic/API comparisons, 1,979 prefixes (657 budget refusals, 1,263 cancellation, 28 success, 26 zero and five numerical-limit), 319 admission adversarial controls, 256 concurrent calls; 80 synchronous cancellation observations across repeated GOMAXPROCS sessions plus initial focused test. All 107 pre-existing process comparisons exactly equal. 6,157 archived CLQ witnesses reported matched, and all eight deliberate defects reported detected. Independent hash comparison of all three deterministic evidence streams below against the pinned public Linux originals passed.
- Independently checked every named generated seed subtest in each candidate across disjoint ranges 0–255 and 256–4351. Each: 4,352 distinct seeds, 60,928 complete comparisons, 193 expected ceiling refusals. These are replayed cohorts, not 121,856 independent cases.
- Both exact candidate binaries' checksums were verified on the device by owner commands; the binaries themselves are not included and were not rerun by this archive review.

| COV.1 actual evidence | Rows | SHA256 (identical to pinned decoded Linux evidence) |
|---|---:|---|
| oracle.jsonl | 4,818 | deb839e6f0298145c288f639b2b6ddfb6095836df0b1f1c5a4af6c2b5b13cb89 |
| prefix.jsonl | 1,979 | e1b8c25db19ca3cb3f16edc3ab429355eb1eb802afa9a27eafd53c21f06826eb |
| ordered-traces.jsonl | 1,979 | d0305b571012e824478ac186ee1b40a7688ba7a795ad0bc758097f0c03d67f03 |

Ordered traces include 116,652 events. Both local reproduction reports carry their exact platform-specific PASS markers and report ordinary full regression and historical qualification. The independently reviewed owner evidence supports **GO for a separately controlled integration candidate** on each narrow feature. It does not qualify combined source or authorize a merge. Before integrating both, reconcile shared diagnostic semantics and qualify the exact combined candidate on Linux and physical ARM64, keeping canonical default, explicit Runic, previous CI/diagnostic correction, protected semantics, limits, and rollback. No broad performance or production readiness assertion.
