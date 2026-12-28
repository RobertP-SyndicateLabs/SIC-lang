# Capability reference

Baseline commit 5799f03faa4d7e4491b0a76b1af3b824d3070f25; tree
a8d0c3141fdcef23e1568e30e0c44c27472c588a. The repository's
canonical/grammar.ebnf, canonical/SEMANTIC_CONTRACT.md,
docs/language-design/SEMANTIC_CONTRACT.md and docs/RUNIC_PREVIEW.md are
pinned authorities, not a claim that all historical examples are canonical.
Use the exact tree and a trusted build. Go 1.26.4 was used in qualification.

Maintained canonical route supports ordinary typed WORK declarations,
local bindings, named calls, conditionals and exact mathematical domains
within implementation bounds. INTEGER magnitude has a 65536-bit ceiling.
Explicit TEXT(FRACTION) produces normalized signed numerator/positive
denominator text, including /1; not implicit conversion, typed JSON
FRACTION or decimal rounding.

Maintained opt-in named Runic developer preview supports ordinary
unsealed, non-contextual INTEGER parameter/return WORKs, INTEGER locals
and arithmetic (+, -, *, unary negation, /, %), comparisons, conditional
branches, REPEAT WHILE and BESTOW. Signed quotient truncates toward zero;
remainder follows the dividend. Division by zero is refused. Limits:
512 slots, 4096 operation records, existing per-invocation limits and
65536-bit INTEGER ceiling. No nested invocation, protected/ephemeral
bindings, non-INTEGER values, FRACTION, compound logical expressions,
effects, parallelism, observation or external interaction within a
selected Runic WORK. Entire manuscript must CHECK; selecting a WORK
does not execute MAIN or reproduce its authority. No silent fallback.
Nested Runic calls, native lowering, shared conditional specialization,
mechanized correspondence and AI interface work are separate research
and not integrated maintained functions. No arbitrary compiler proof.

Optional AIC.1b capabilities JSON is an authenticated local research
artifact at a1adec02c86fb7fe3d9723e441f98ab58bb7fcd7, under
tools/research/aic1b. The exact manifest is bundled at
[manifest](../assets/capabilities.json) for offline inspection.
Confirm live capability bytes and pinned identities before use.
AIC.2a matched static adapters are experimental, not a maintained CLI
service or a performance/preference result.
