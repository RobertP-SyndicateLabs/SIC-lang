# H.6a-I - Diagnostic source identity registry

Status: candidate inventory and drift enforcement, not final normative
diagnostic taxonomy. Production diagnostic behavior remains unchanged.

## Baseline

Q3.8-B candidate: 2508e52f98d65b5e335bb66904fe38c4fefb64a2
Tree: 84789faf8f5fa9e749f1d99caef378d5952ba495

Native Android ARM64 qualification: 86 metadata functions, 2150 repeated
metadata executions, 300 additional deterministic executions and
384 additional concurrent worker calls. Full regression, vet and build passed.

Independent Linux AMD64 / Go 1.26.4 qualification:
https://github.com/RobertP-SyndicateLabs/SIC-lang/actions/runs/50216674202

Launch commit: a57dac69c81bb5735cfb5b6e2937be4eb6379feb
Runner completed the exact-target full race regression, 430 repeated
metadata race executions and scheduling stress at GOMAXPROCS 1, 2, 4, 8.
All five negative controls detected and restored: memory failure,
thermal failure, historical precedence, scope validation, resource
continuation. Vet and build passed.

Evidence artifact: SIC-Q3-independent-evidence
Artifact ID: 17190484641
Artifact SHA256: eeae002817bc00ef5cd0e4491bf62f081cc2dea63e6feab1671143c5aef038f4

Historical publication enforcement remains mandatory. Ordinary
acquisition remains unchanged. Production continuation discharge is
not authorized. This bounded independent evidence is not a proof of
race freedom, physical timing equivalence or release readiness.

## Registry contract

H60_DIAGNOSTIC_REGISTRY.json records distinct existing exact C1 diagnostic
string literals in non-test Go source under canonical, compiler and cli.
Each record contains code, prefix family, physical source coordinate
and constant declaration name where directly available.

Go AST parsing excludes comments. Escaped and raw string literals
are decoded by Go's own string-literal rules. The registry is sorted
and reproducible without executing manuscript semantics.

L, P, S and R prefixes are indexed as lexical, structural, semantic
and runtime families. Other prefixes are marked unclassified pending
review. These labels do not establish complete semantic classifications.

Literal references are evidence, not proof of reachability or emission.
Computed identifiers, aliases, mapped diagnostic messages, unstructured
historical errors, host errors, source-span contracts and external
redaction policy require separate analysis. No diagnostic has been
renamed, merged, assigned a new identity or promoted to final language law.

To list current source identities:
    go run ./tools/diagnostic_registry -root .

To verify the committed inventory:
    go run ./tools/diagnostic_registry -root . -check

Permanent tests cover syntax-aware extraction, test/comment exclusion,
deterministic ordering, unknown prefixes, constant declarations and
source drift rejection. Production language execution does not depend
on the registry tool.

Next H.6a-II: reconcile each registered identity with its actual
producer, cause, phase, precedence and delivery/disclosure contract.
Preserve existing externally visible behavior; do not assign semantic
equivalence solely on code or message similarity.
