# Integration VII contextual identifier correction

This isolated correctness candidate follows maintained maintenance PR #11.
No new execution route, runtime feature, broad grammar redesign, automatic
dispatch or AI trial is introduced.

- Maintained parent: `f1321effb8fd609a1c7b2fdcbe0820b81ac57270`, tree
  `239c3ea3b43518dc13607c7bc3fd7af492293042`.
- Candidate tree: `90cb3393cb15289052637a03b17c47db6ff28e4f`.
- Local qualification commit: `86c910cc8c1d8441c2703bb270bce8b8c1728c28`.
- Eleven changed paths, +323/-74. Exact candidate patch SHA-256:
  `ce4c7447880ec573d7aed057a186eeabf487f4b77eea451d4f7ab2c60c93e10c`.

## Compatibility contract

The delimiter-aware parser restores five measured previously accepted
ordinary contextual-name forms while retaining explicitly intended
collection prefix expressions. This is not unconditional reservation or a
type-directed fallback. Scope is the surrounding FRACTION, EXTRACT and AWAIT
delimiters and collection prefix names COUNT, KEYS and MERGE.

| Previously accepted source form | Restored result |
|---|---|
| FRACTION count OVER 2 | 7/2 |
| FRACTION -count OVER 2 | -7/2 |
| FRACTION count OVER over | 7/2 |
| EXTRACT keys FROM record TO YIELD INTEGER | 5 |
| AWAIT count MILLISECONDS | completed |

Explicit prefix shapes such as FRACTION COUNT over OVER 2, EXTRACT COUNT from
FROM row TO YIELD INTEGER, and AWAIT COUNT seconds SECONDS retain their
qualified meanings. Existing VII success FRACTION count OVER over -1 remains
-2/1 in the tested fixture. A genuinely ambiguous prior-valid expression
FRACTION count OVER over - FRACTION 1 OVER 1 retains VII's C1-S005 refusal;
FRACTION (count) OVER over - FRACTION 1 OVER 1 returns 3/1 with grouping.
This avoids changing established successful VII parses. Older literary
prefixes (TRIM, LENGTH, etc.) remain outside this correction.

The original isolated source patch was verified byte-for-byte before applying
to maintained maintenance. EBNF and the current-state ledger now explain
both the repaired cases and remaining grouping requirement. H61 only updates
the two actual parser source fingerprints. H60 and runtime evaluator are not
changed.

## AIC binding

The deterministic pre-rebind snapshot has tree
`7764c290dd7549560ea43c551bfdd8dddc3954a5`, commit
`f0ae98cb37c676e9984279bace9435aaf9961f7c`. Restore the four AIC binding paths
(internal/aic/aic.go, internal/aic/capabilities.json,
docs/aic/schemas/check-request.schema.json and
docs/aic/schemas/check-response.schema.json) to the maintained parent bytes
in an alternate index from the exact candidate; write the resulting tree.
Create its commit with parent f1321effb8fd609a1c7b2fdcbe0820b81ac57270,
author and committer SIC Qualification <qualification@invalid>, both dates
2026-12-30T00:00:00Z, exact message
Integration VII contextual compatibility authority snapshot (before AIC rebinding).
The identity is synthetic and reproducible, not an accessible public Git ref.
The capability manifest's research_revision accurately identifies contextual
compatibility requalification, and its SHA-256 is
`26553aa16daf940c5c15b863a32e8c86185dfc3950a72ad381d60b857057d4af`.
All 112 authorities and 31 static identities revalidate.

## Exact local evaluation

Five focused named Go tests cover 99 contextual bare/delimiter parser cases,
10 explicit collection prefix cases, five malformed refusals and two priority
AST witnesses; 27 generated compatibility execution fixtures plus one
combined fixture; 36 canonical/nested Runic guard comparisons.

22 previous maintained/repaired CLI results replayed byte-for-byte, plus
six explicit-route witnesses where ordinary count, keys and merge bindings
remain valid and all routes yield 13. Additional eleven contextual AIC
observations match the previous independently checked process outcomes
except the three deliberately refreshed binding identities. All three
stale maintenance bindings refuse. The full maintained 165-row AIC corpus
matches exactly after removing only the three refreshed binding fields.
All 165 schema rows and six deliberately invalid schema controls passed.
New exact process hash:
`b99788245d54fd0be22854680ef32a6c836e51cecb20bfd568502292233c3719`.

Go deadcode v0.40.0 reported unchanged reachability inventories: 39
production CLI-unreachable and two also test-unreachable. No new dead
functions. No performance claims. Physical Android correctness,
independent review of the rebound implementation, and controlled PR/merge
authorization remain separate.

## Final full Linux qualification

Go 1.26.4 Linux AMD64, exact candidate tree. The H7/H68 integrated
qualification completed with race=1, all five ordinary and race packages,
H67 retention and three adversarial inventory controls, H68 21 named
contracts/21 decoys, H66 12 process cases, H71 differential and H7 signal/rebind
and CPU=1/4 integration. Compiler ordinary 71.810 seconds, race 189.576
seconds; AIC ordinary 4.097 and race 30.703 seconds. Explicit vet and CLI
build passed. The separately named five focused contextual tests all ran
and passed (compat-contextual-focused.log). Rebound AIC SHA and process
comparison revalidated after full qualification. No production activation.
