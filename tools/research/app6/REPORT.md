# APP.6 — bounded native row ordering, grouping and aggregation

## Disposition and identity

Isolated capability research on protected Integration IX main `614f54126fe32f0f36cdc6933395a2702ff63637` (tree `0ba90bf28df4f0129e211b371dc56841a6611012`). Research base publication `9fbd0453533132c0cb571f693afcd9cb342ce82a`. No maintained branch, remote ref, production adoption or broader release changed.

Prebind `ec6c28531e6a4224f027e03b13416abb65f0a74a`, tree `ad2a9071d8752fd35d290b7ee22464bc1f865e63`; final candidate `6d5bbf136a2272242f32fc5738ef60c1a004baf7`, tree `52198845304f380c4dd5f0e646c909524eb12d7c`. Exactly 14 changed paths, +627/-37. Exact two-stage reconstruction in a separate fresh checkout and both CLI builds passed. Full patch SHA-256 `569226decdd724215e6e19a1f7fda09922d7efd7191c6689dd85f87bf9a11b21`. No physical Android run performed yet.

## Capability

SIC now executes three provisional contextual row operations in this isolated candidate — no external Python or host callbacks in the application route:

| Prototype only | Native result |
|---|---|
| ORDERROWS(rows, field) | Stable ascending LITANY of CODEX rows by homogeneous exact INTEGER or ordinal UTF-8 TEXT key |
| GROUPROWS(rows, field) | New CODEX mapping exact TEXT key to encounter-order LITANY of rows |
| TOTALROWS(rows, field) | Exact signed INTEGER sum in encounter order, checking each intermediate ceiling |

All field selectors must be TEXT, every row a CODEX, and requested fields must exist with the required domains. Empty input returns the empty ordered list, empty group map or exact INTEGER zero. These operations validate all row fields before sorting, grouping or summation. No mixed-domain ordering, coercion, locale collation, Unicode normalization, fractional JSON values, saturation, generic comparators, arbitrary callbacks or mutable collection aliases.

Additional limits are 512 immediate rows and 4096 UTF-8 bytes per selector or TEXT order/group key. Established 64-depth, 65,536-node and 4 MiB structured bounds and 65,536-bit INTEGER ceiling still apply; group-root and repeated key overhead count toward the result. A total that would overflow an intermediate is refused even if a later input could cancel it. New owning slices preserve immutable source members. Protected dependencies use inherited native-data pre-evaluation consequence admission, with runtime defense; observation metadata and stale continuation marks survive. Canonical structural expression charges remain three for an operation with two reference operands, with explicit lifetime polls scanning rows, comparing keys, copying results and adding totals. Logical charges are not a physical cost or timing noninterference claim.

The prototype calls execute in ordinary canonical run only on this candidate, and in the existing explicit stream-data-preview where otherwise admitted. Existing non-data stream and Runic/renewal routes retain conservative boundaries; there is no new I/O/effect grant. Read [separate proposed grammar](GRAMMAR_PROPOSAL.md). Creator wording approval and independent compatibility qualification are required before integration.

## Actual historical data workload

The packet reuses the exact public U.S. Geological Survey ComCat catalog snapshot retained in APP.3 (178 events Jan 1–8, 2024 UTC, magnitude >=4.5). See [provenance](provenance.txt). Raw CSV SHA-256 `b2f4aa6b94e292fc048bd698dd54fd4a805ad5f1560f679457ee05ee24d13108`; projected JSONL SHA-256 `0193d9d426455cd93010dc92048a48c368eb42b42862caae7f6be7a7d4f8806c`. Independent Python Fraction scaling from the raw CSV authenticated every input row.

[The actual manuscript](seismic_rank_research.sic) owns validation, duplicate IDs, exact magnitude/depth units, magnitude-band classification, typed row construction, stable ordering, exact group counts and depth sums, and selection of the five shallowest/deepest entries. The host only reads records and emits the final result under existing explicit stream restrictions. The data profile is limited to 200 events; no predictions, live alerts, safety advice or network effects.

| Band | Events | Depth sum (m) |
|---|---:|---:|
| 4.5–<5.0 | 145 | 8,901,804 |
| 5.0–<6.0 | 31 | 1,266,083 |
| >=6.0 | 2 | 20,000 |
| Total | 178 | 10,187,887 |

Deepest reported 606,211 m (eq:us6000m1kd), shallowest 4,785 m (eq:us6000m33u). Equal-depth ties are stable in the ascending ordered result; deepest selection walks it in reverse. File and stdin routes gave byte-identical output, SHA-256 `f19507a71a1a8f75e0b16d15c0ab81a1986998713c87db6726851baf9084617b`. This demonstrates more than aggregate counters: SIC ranks records, partitions them and computes group statistics natively.

## Qualification (Linux AMD64, Go 1.26.4, CGO enabled)

- Independent CLI oracle: 131 datasets, 2,140 rows, 655 exact output comparisons including original unchanged sources, INTEGER and UTF-8 TEXT ordering, stable ties, group encounter order and exact sum. 15 invalid row controls refused without output. 54 old contextual base/candidate CLI comparisons byte-identical. 53 stream datasets /1,110 records including real snapshot permutations and synthetic tied depths; six malformed/duplicate/late/empty or unterminated refusal controls. No partial final output.
- Focused: 18 historical identifier/mutation cases, 18 malformed/type refusals; exact/excess row and key bounds, group output node/byte/depth bounds, ordered intermediate INTEGER ceiling, 96 concurrent immutable evaluations, both protected and stale operands, 12 checked-tree protected valid/malformed and sibling-failure controls. Three exact logical cutoff refusals per binary operation and frozen 16+17+16 lifetime cutoff checks. 463 cumulative stream budget cutoffs with zero prefix publication before success, five direct stream bad cases and legacy pre-input refusal.
- Explicit route checks: 15 Runic and renewal/convergence exclusions, three canonical ordinary controls. Renewal refusals report zero steps/slots and no journal directory.
- All nine compiled mutation overlays caught: reverse sort, stability, lost group members, noncanonical group order, wrong sum, omitted row cap, skipped group resource refusal, omitted scan poll, removed pre-payload protected route.
- AIC: 132 source authorities, 31 static diagnostic identities and 35 registry fingerprints; H60 unchanged; H61 refreshed. 180 exact historical process rows after identity normalization, 19 new process comparisons, 199 JSON Schema validations and one stale identity negative. Prior row SHA-256 `4b48c7894bfe2ff9bd0f21a866c43ed7e3696d7859fd22e48c9637697280d11b`; new row SHA-256 `7fa7eb2a95b9c0bdf336fed717c5db325b6abf89ba19c848b749a3093341e410`. No AIC execution capability.

Full exact-candidate Linux H7/H68 ordinary and race qualification PASS (race=1). All five packages passed; compiler ordinary 67.626 s and race 191.181 s. Focused ordinary and race both PASS (race-focused 2.992 s); vet and CLI build pass. Both immutable candidate commit objects and resulting tree were independently reconstructed in a fresh checkout. The combined portable wrapper is supplied; qualification components were executed directly on the exact candidate (full wrapper has not yet been run end-to-end).

## Reproduction

From a repository containing the exact maintained base, run:
`bash reproduce.sh <git-repo-containing-base> <new-results-directory>`.
It verifies packet manifest and reconstructs both commit objects and the candidate tree, builds base/candidate, runs exact diagnostics/manifest checks, vet, ordinary and supported Linux race H7/H68, focused tests, Linux mutations, independent CLI and AIC oracles and matches deterministic output artifacts. Android: use `bash fold.sh <git-repo-containing-base> <new-results-directory>` with Go1.26.4 android/arm64. Android correctness only; Linux race and mutation tests are not rerun, schema validation is optional if package unavailable. No Android performance or broad comparative-superiority claim.

The full Linux qualification is separate from physical Fold evidence. Future integration needs approved literary grammar, independent scrutiny and separate Creator authorization.
