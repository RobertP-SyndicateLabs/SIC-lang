# Integration VII contextual compatibility: physical Android qualification

## Scope and source identity

The Creator ran the published, pinned correctness procedure on a physical
Galaxy Fold (Android ARM64) on 2026-12-30. This redacted record is derived from
the Creator-supplied terminal transcript; it is not an independently acquired
raw device archive. Private device paths are omitted. No Android race-detector
or performance result is claimed.

- Maintained base: `f1321effb8fd609a1c7b2fdcbe0820b81ac57270`
- PR #12 candidate: `222fb5a9bdf992ec7135eb6ed6b3114245182bdb`
- Candidate tree: `90cb3393cb15289052637a03b17c47db6ff28e4f`
- Research publication: `0ea58816947261036cbd232d1c2f2aea4431d7ab`
- Platform: Android ARM64, Go 1.26.4, CGO_ENABLED=1, Python 3.13.13.

The transcript confirms clean exact candidate and base checkouts, verification
of all 38 research manifest entries, H7/H68 correctness qualification (race=0),
five-package regression, vet, build, and all five focused contextual parser and
execution tests. It records 28 CLI and 11 contextual AIC replay comparisons;
both replay files compared byte-for-byte with the published expected matrices.
The maintained AIC qualification reproduced 109 exact CLI comparisons (35 pass,
74 canonical refusals), 56 malformed/stale/unsupported controls, 31 static
identities and 30 registry source hashes.

## Deterministic evidence

| Evidence | SHA-256 |
| --- | --- |
| AIC process rows | `b99788245d54fd0be22854680ef32a6c836e51cecb20bfd568502292233c3719` |
| Base device executable | `1dc63958f76cbabea2d8700b0cd023b7f33be47e78a40348a8bc755a2dc4cafa` |
| Repaired device executable | `70cebdfce59b69a77cc678014f0faa1529966776810d47fce5bbbfdfe1e63aa3` |

Reported completion marker: `SIC_CONTEXT_FOLD_CORRECTNESS_PASS`.

## Independent Linux qualification and review

GitHub Actions run 52801051875, job 163438348660, tested merge commit
`99601a62e2c0e9b635818e1140b251d687e892a2`, with the exact candidate tree
above. Actual CI logs report H68_QUALIFICATION_PASS and H7_AUTOMATED_PASS
with race=1. Automated qualification does not substitute for independent review.

Both independent reviewers (GPT and Claude) reported GO within the declared
compatibility scope. GPT inspected the published evidence, source and actual
CI logs. Claude reported independently passing build, vet, formatting, full
tests and race tests (Go 1.24.7), and differential parser testing across
approximately nine million snippets. Claude reported no observed change to
programs accepted by current main, and no older fully type-checked program
silently changing meaning in that tested sample. The reported remaining
refusals involving genuinely ambiguous delimiter usage are not a guarantee
of universal compatibility; explicit grouping is documented. Older literary
prefix words remain a separate issue.

This publication authorizes no change to the qualified candidate tree,
automatic dispatch, live AI experiments or new runtime capability.
