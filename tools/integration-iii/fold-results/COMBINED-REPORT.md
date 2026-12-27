# Integration III — combined physical ARM64 qualification
2026-12-27. Owner-operated physical Galaxy Fold, native Android ARM64/CGO=1, Go 1.26.4, Python 3.13.13. Correctness only; no Android race or performance measurements. Linux race is separately qualified.

## Exact identities
- Procedure publication: bb6e4fdc11b0abb1c700208544fb4efa44720302
- Maintained baseline: 30230221b2756b8c6f06f5acd48bf062596802d5, tree 2f9f266fabee4aeafc204e3889376724c6423269
- Public combined candidate: 411b7881d34fc1018ba9ab0302d7ff925550d156, tree a8d0c3141fdcef23e1568e30e0c44c27472c588a
- Reconstructed device commit: c06f14ccdd944f7d59e924325aca6bb00fb87775, exact same tree and common parent.
- Exact 19-path union of separately qualified FR.1 (7 paths) and COV.1 (13 paths); one common H61 metadata file reconciled with all 53 existing diagnostic identities retained.

## Private evidence authentication
Original archive SIC-III-Combined-Fold-20261227T212231Z.zip, 501,178 bytes, SHA256 58200a5e6e66040d77ef475c1ba5902c0c5fd6d3d9a2d36682d1415b3a7c2cd2. ZIP integrity, all 38 outer manifest entries, exact manifest membership, and all 36 inner evidence entries verified. Private original retained; paths and incidental device data not included in this report. Device binaries were checked by the owner procedure; not supplied or independently executed here.

## Observed and independently reconciled evidence
| Gate | Result |
|---|---|
| Initial separately qualified trees, exact union and H61 hash/identity checks | PASS |
| FR.1 independent exact fraction oracle | 1,308 cases, including two 39,460-byte outputs |
| Combined FR.1 CLI | 134 exact pairs; 129 unchanged, 2 intended TEXT(FRACTION) admissions, 3 intended opt-in COV.1 changes |
| COV.1 arithmetic full comparisons | 4,818, including 404 expected zero refusals |
| COV.1 cutoff/prefix comparisons | 1,979 |
| Malformed/semantic admission controls | 319; 55 independent fidelity controls and 36 structural refusals reported |
| Ordered traces | 1,979, 116,652 events |
| CLQ historical witnesses | 6,157 |
| Generated replay | Independently verified all 4,352 distinct named seeds / 60,928 comparisons; 193 expected ceiling refusals |
| Preexisting CLI outcomes | 107/107 exact pairs unchanged; labels/statuses independently matched Linux |
| Historical CLI and policy parity | 56 pairs and 6 policy budgets; live budget refusal and SIGINT |
| Repeated synchronized real cancellation | 80 observations across processor settings 1 and 2, plus focused run |
| Deliberate COV.1 defect controls | 8 detected, restored |
| Full ordinary H7/H6, historical protections, regular tests, vet/build, rollback/restore | PASS markers preserved |
| Separate same-manuscript coexistence | 5/5 exact process witnesses; canonical -3/4 then -5; selected Runic Compute -5; Runic MAIN refused |
| Android race and performance | Not run |

Independent raw evidence checks against the pinned Linux publication: FR.1 combined CLI records (including frozen expected file), fraction example and coexistence output are exact Git blob matches. Every COV.1 deterministic result independently matches the frozen cross-platform evidence:

| File | Rows | SHA256 |
|---|---:|---|
| oracle.jsonl | 4,818 | deb839e6f0298145c288f639b2b6ddfb6095836df0b1f1c5a4af6c2b5b13cb89 |
| prefix.jsonl | 1,979 | e1b8c25db19ca3cb3f16edc3ab429355eb1eb802afa9a27eafd53c21f06826eb |
| ordered-traces.jsonl | 1,979 | d0305b571012e824478ac186ee1b40a7688ba7a795ad0bc758097f0c03d67f03 |

Both physical PASS markers in the owner transcript and the archived report/coexistence witnesses support the overall wrapper completion. The exact candidate passed ordinary physical qualification after prior full Linux qualification. No source divergence or qualification failure identified. The main branch and research reference were independently checked unchanged at review.

## Proposed controlled integration disposition
GO for controlled Integration III PR review: only explicit normalized TEXT(FRACTION) and ordinary opt-in Runic exact INTEGER division/remainder, together with their already qualified tests and metadata. Preserve existing canonical default, distinct opt-in selection, all protection/governance obligations, no native FRACTION JSON, no protected Runic values, no nested calls, no automatic dispatch, no AIC.1 or other research source in main. Preserve original main rollback ref, require clean PR CI/race, verify final runtime tree unchanged from exact candidate and rerun post-merge regression and CLI witnesses. No release tag or broad performance/production declaration. Merge requires Creator authorization.
