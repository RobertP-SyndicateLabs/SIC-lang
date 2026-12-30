# Integration VII maintenance — repository audit reconciliation

## Scope and exact identity

This isolated maintenance candidate follows the independently qualified and
merged Integration VII. It is not a merge, new language feature or release.

- Maintained parent: `5bf42de6e7f3c4abba786f612f506f29f0a346b6`
- Parent tree: `754e0a54c82943287dc7c3504373f48e0d8f220a`
- Exact maintenance candidate tree: `239c3ea3b43518dc13607c7bc3fd7af492293042`
- Candidate patch SHA-256: `c32645ea8608b3eb14aa8f8794c9ca3169e3b799c318114c77bd022f5911af12`
- 28 paths, +822/-4,614 (the overwhelming majority of deletions are redundant
  status records, preserved at complete immutable Git references).

The candidate removes two verified empty accidental files, adds exact ignore
rules, retains the historical binary and tag record, and corrects living
documentation without rewriting published history. Four full prior historical
documents have exact original blob SHA-256 values and pinned complete paths
in CURRENT_STATE.md. An independently verified `.mailmap` normalizes known
already-public maintainer aliases for local accounting; old author bytes and
GitHub contribution credit are not changed.

A staged-tree opt-in local pre-commit hook checks the exact staged blobs in a
disposable directory: native build, CLI build, vet, and uncached full tests.
It does not qualify unstaged repairs, fetch dependencies, alter source, or
replace mandatory protected-main CI. Install in each intended checkout only:
`git config --local core.hooksPath .githooks` after inspecting any existing
hook path. Git hooks can be bypassed, so the protected main branch remains
the actual enforcement backstop.

Current exact Go deadcode v0.40.0 reachability on merged VII and the candidate:
49 to 39 unreachable from CLI, 12 to 2 unreachable from both CLI and tests.
Only ten demonstrably private, unreferenced helpers (189 source lines)
were removed; 37 test-reachable functions, exported NewToken, and the
registry-relevant private diagnostic helper are retained. No newly unreachable
functions. 37 actual CLI observations remained byte-identical; one R.1
admission research label was deliberately made readable without changing
status/stdout, canonical diagnostics or refusal behavior.
No language capability, automatic execution selection or other research is
activated. This maintenance does not fix the disclosed contextual identifier
compatibility ambiguity; that separate parser candidate requires separate
qualification and adoption review.

The EBNF was reconciled to actual parser syntax and four measured contextual
name collision examples and grouped workarounds are explicitly documented.
The AIC README explains the original synthetic, reproducible runtime-only
source binding (not a GitHub commit object), and distinguishes static CHECK
from runtime approval. It instructs clients to discover current executable
commitments rather than trust a historical value.

## AIC source authority rebinding

Changes to pinned CLI/compiler/grammar/stream/collection authority require a
new exact reviewed snapshot. The pre-rebind staged tree is
`d6be21974112275bc87ebf799d82916a0dc68797`; synthetic commit
`7eef02657ee0e365241c2276ac2c000e385c02e1` is not a GitHub commit and is
reproducible as follows from the exact maintenance candidate:
restore the four prior binding files (`internal/aic/aic.go`,
`internal/aic/capabilities.json`, `docs/aic/schemas/check-request.schema.json`,
`docs/aic/schemas/check-response.schema.json`) to maintained parent bytes in
an alternate disposable index, then write the prebind tree. Create its commit
with parent `5bf42de6e7f3c4abba786f612f506f29f0a346b6`, author and committer
`SIC Qualification <qualification@invalid>`, both dates
`2026-12-30T00:00:00Z` and the exact one-line message
`Integration VII maintenance authority snapshot (before AIC rebinding)`.

The manifest regeneration helper at the pinned AIC.1c research checkpoint
binds that snapshot, pinning all 112 reviewed authority files and 31 static
diagnostic identities. All 53 H61 identities and 30 source fingerprints
remain unchanged. New manifest SHA-256
`1b93707b08f95362c754b6d316c21db15d5d663b89024901167c49ca62f7ec07`.
No source semantic or execution authority is granted by CHECK.

165 exact process observations match prior VII after removing only the three
intentionally refreshed binding fields (109 canonical/CLI comparisons,
35 accepted, 74 static refusals, 56 malformed/stale/unsupported controls).
All 165 schemas plus six negative schema tests passed, four AIC defect
controls detected and restored, all nine coexistence checks and old route smoke
passed. Native stream file/stdin examples both produce 5. Local link check
verified 79 relative Markdown references and four exact immutable earlier blob
hashes.

The historical tag audit found real issues in earlier development revisions.
No retags, history rewriting, false GitHub attribution claims or general
release are proposed. Independent review and explicit Creator authorization
remain separate before any integration.

## Final Linux qualification

Full H7/H68 race=1 passed on exact local candidate tree, in all five
packages; H67 retained all and detected three negative controls, H68
21 named contracts and 21 decoys, H66 12 process cases, H71 differential and
H7 signal/rebind plus CPU=1/4 integrated tests. Ordinary compiler tests
110.138 seconds, race 242.611 seconds; AIC 6.851 seconds, race 44.344
seconds. Explicit vet and CLI build passed, clean source. A real Git commit
using the installed staged-tree hook on this exact candidate tree emitted
SIC_STAGED_QUALITY_PASS; all five packages passed uncached tests. Six
earlier deliberate staged-snapshot controls on the identical hook included
compile/test failures despite unstaged repairs and valid staged snapshots
despite unstaged errors. AIC rejected all three original VII bindings.
No physical Android run for this changed maintenance tree yet.
