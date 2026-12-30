# SIC — Current Development State

Snapshot: Integration VII maintained baseline (December 30, 2026). This is the sole
living summary of maintained implementation status; the Git revision and
source remain authoritative. Update this document on each controlled
integration. Qualification is not general-availability release or a
whole-language guarantee.

## Maintained capabilities

| Route | Purpose and boundary |
|---|---|
| `sic run` | Default CLI; C1 canonical manuscripts select `GRAMMAR CANONICAL` explicitly, historical manuscripts retain legacy execution. No automatic fallback from a canonical failure. |
| `sic runic` | Explicit single named ordinary INTEGER WORK, independently admitted; not MAIN or a service. |
| `sic runic-nested` | Explicit bounded acyclic ordinary INTEGER WORK graph; exact signed quotient and remainder, transient compound Boolean guards, controlled resource accounting and cancellation. No recursion, non-INTEGER values, protected values or effectful WORKs. |
| `sic stream` | Explicit bounded JSONL file/stdin profile; checked ordinary Begin/Accumulate/Conclude WORKs, native immutable typed CODEX state, final TEXT after successful EOF. No general filesystem access or arbitrary effects. |
| `sic aic` | Explicit local capability discovery and structured static CHECK on exact source bytes, no execution, no language selection or external AI. |

The maintained canonical subset includes exact INTEGER and FRACTION
computation, explicit typed invocation, conditional control, loops and
local mutation, ordinary immutable COUNT/KEYS/MERGE collection expressions, qualified bounded coordination, governance and observation
mechanisms. Those capabilities retain their individual admission restrictions.
See [canonical grammar](../../canonical/grammar.ebnf) and [semantic
contract](../../canonical/SEMANTIC_CONTRACT.md), [Runic preview
guide](../RUNIC_PREVIEW.md), [stream profile](../STREAM_PROFILE.md), and
[example manuscripts](../../examples/README.md). Full language-wide
confidentiality, capability authorization, race freedom or native execution
are not established by bounded qualification.

## Integration ledger

| Integration | Maintained revision | Delivered |
|---|---|---|
| Gate H | [`391e294`](https://github.com/RobertP-SyndicateLabs/SIC-lang/commit/391e294fb69601335d55c3451f3d49e74247a17c) | Canonical and historical execution coexist; bounded canonical governance and language qualification. |
| I | [`e8c118f`](https://github.com/RobertP-SyndicateLabs/SIC-lang/commit/e8c118f2e8ffba2c1f664214bd94b00d08883cb2) | Qualified canonical consolidation and named-WORK Runic preview. |
| II | [`3023022`](https://github.com/RobertP-SyndicateLabs/SIC-lang/commit/30230221b2756b8c6f06f5acd48bf062596802d5) | Automated qualification and Runic selection diagnostic consolidation. |
| III | [`5799f03`](https://github.com/RobertP-SyndicateLabs/SIC-lang/commit/5799f03faa4d7e4491b0a76b1af3b824d3070f25) | Exact FRACTION-to-TEXT; Runic signed INTEGER quotient/remainder. |
| IV | [`1594939`](https://github.com/RobertP-SyndicateLabs/SIC-lang/commit/1594939d8b8fe868a4fe55781838ab35fe4be98f) | Explicit acyclic nested WORK Runic preview. |
| V | [`291a061`](https://github.com/RobertP-SyndicateLabs/SIC-lang/commit/291a0617db8eaf19fe811c594c1e161c3fe4d34b) | Exact nested INTEGER quotient/remainder. |
| VI | [`f9963d4`](https://github.com/RobertP-SyndicateLabs/SIC-lang/commit/f9963d434850457e7fa5917676a0bee28cb27471) | Bounded native JSONL stream, eliminating external transport and state handoff from APP.2. |
| VII | [`5bf42de`](https://github.com/RobertP-SyndicateLabs/SIC-lang/commit/5bf42de6e7f3c4abba786f612f506f29f0a346b6) | Ordinary collection expressions, nested transient compound guards and local static capability/CHECK interface. |

Integration VI exact qualified tree:
`061be9dad4c4bc05a8d6c5d84186b3197f8ff57e`. Its [controlled PR](https://github.com/RobertP-SyndicateLabs/SIC-lang/pull/9)
records the qualification. The evidence auditor processed 32,276 records,
18,109,432 input bytes and 19,651,541 logical charges; physical Android
ARM64 correctness and Linux regression/race qualification are distinct.
No Android race or new performance result follows from this milestone.

Integration VII exact qualified tree:
`754e0a54c82943287dc7c3504373f48e0d8f220a`. [PR #10](https://github.com/RobertP-SyndicateLabs/SIC-lang/pull/10)
and [physical evidence](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/a6cd7396b83928ff5e8cea351ed1b8af910de042/tools/integration-vii/fold/REPORT.md)
record the exact 32-path qualification. Required Linux race and physical
Android correctness passed separately. Main now requires the GitHub Actions
`qualification` status check and pull requests without administrator bypass.

### Contextual-name compatibility

The narrow delimiter-aware correction restores formerly accepted bare
collection-name identifiers in these measured forms:
`FRACTION count OVER 2`, `FRACTION -count OVER 2`,
`FRACTION count OVER over`, `EXTRACT keys FROM record TO YIELD INTEGER`,
and `AWAIT count MILLISECONDS`. Explicit collection prefix expressions
with separately occurring delimiters retain their qualified readings.

Genuinely ambiguous forms still require explicit grouping to choose a
different reading: `FRACTION (count) OVER over - FRACTION 1 OVER 1`
requests the ordinary identifier reading. Existing successful Integration VII
parses are preserved; earlier literary prefix ambiguities are outside this
correction. This is not universal source compatibility.

## Work and qualifications not yet maintained

Consult the [implementation roadmap](../../ROADMAP.md) for next work and
outstanding commitments, and the [research evidence index](../RESEARCH_PROGRESS.md)
for historical experimental results. Research qualification is not adoption.
Native execution, automatic execution selection, complete verified
compilation, cross-language source generation, improved confidentiality
and freshness mechanisms, and live AI preference/skill distribution are not
maintained capabilities. Existing confidentiality and freshness limitations
remain explicit obligations, not resolved by a successful ordinary workload.

## Retained historical authority

Earlier full status reports include individual qualification counts, evidence
and local archive identifiers, baseline hashes, and deferred items from R4,
CLI1, A1, CEA, ownership, WEAVE, CHOIR, ALTAR, CORE OBSERVATORY and Gate H.
They are preserved byte-for-byte at the following pinned revision rather than
repeated here:

- [Complete prior state ledger](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/f9963d434850457e7fa5917676a0bee28cb27471/docs/development/CURRENT_STATE.md) (SHA-256: `2992d50436db3ccd7e1cee8d3f7f6912218d44e88775d70ca7eede00c7aa8cb7`)
- [Complete prior roadmap and milestone history](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/f9963d434850457e7fa5917676a0bee28cb27471/ROADMAP.md) (SHA-256: `b6ac46fc8380cd67042b943784c07f4658a2f3028ed664dca1c4d6cc313f6731`)
- [Complete prior recovery ledger](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/f9963d434850457e7fa5917676a0bee28cb27471/docs/development/SESSION_RECOVERY.md) (SHA-256: `6d94c7eca2018a6194bb7f051df3d327c517d84378220c9648902584b145dbfd`)
- [Complete prior development decision register](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/f9963d434850457e7fa5917676a0bee28cb27471/docs/development/DECISIONS.md) (SHA-256: `16844030a6acc4c71cdfdc96d401d697202adf01d67c087736a5acbe4fc1cacc`)

Those files preserve historical authority, not current-status assertions.
Consult them in addition to the [living decision register](DECISIONS.md),
[historical language-design authority](../language-design/README.md) and
[session recovery instructions](SESSION_RECOVERY.md) where earlier detail
is relevant. Do not modify, retag or erase qualified historical checkpoints.
