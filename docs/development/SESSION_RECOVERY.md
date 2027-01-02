# SIC — Development Session Recovery

This document is the continuation procedure, not a duplicate status ledger.
Read [current state](CURRENT_STATE.md), [roadmap](../../ROADMAP.md) and
[development decisions](DECISIONS.md) for the current scope.

## Establish actual repository authority

From the intended repository checkout:

```sh
git status --short
git branch --show-current
git rev-parse HEAD
git log -10 --oneline
git ls-remote --heads origin
```

Do not assume historical HEAD values are current. Never reset, discard or
overwrite unqualified work. Authenticate relevant source/checkpoint manifests.
Missing historical reports constitute evidence limitations, not automatic
implementation failure.

## Pick up development

1. Read the [Creator gates](../language-design/CREATOR_GATES.md),
   [historical decisions](../language-design/DECISION_REGISTER.md),
   [constitution](../language-design/CONSTITUTION.md),
   [Checkpoint II canonical design](../language-design/checkpoint-II/CANONICAL_C1.md),
   [vocabulary](../language-design/checkpoint-II/CANONICAL_VOCABULARY.md),
   [implementation plan](../language-design/checkpoint-II/IMPLEMENTATION_PLAN.md),
   [canonical semantic contract](../../canonical/SEMANTIC_CONTRACT.md)
   and [grammar](../../canonical/grammar.ebnf) as applicable.
2. Inspect actual source and tests. Preserve Creator-established direction,
   distinguish historical proposals from adopted law, reconcile contradictory
   contracts explicitly, do not invent missing source interfaces.
3. Prepare a bounded isolated change from an authenticated baseline. Format,
   test, reproduce deterministic evidence, run full regression, vet, build and
   applicable concurrency/physical validation. Preserve actual failures for
   diagnosis; never silently downgrade a required qualification.
4. Review evidence, establish precise changed-path inventory and verify
   unrelated file preservation before committing approved changes.
   Synchronize designated branches only with appropriate authorization.
   Never infer a release, merge or canonical adoption from a research PASS.
5. Update the single source-of-truth status ledger, roadmap only as needed,
   and decision register for material decisions.

Use the pinned Go toolchain of the selected qualification. The maintained
[H7 qualification instructions](../language-design/H73_READINESS.md) govern
applicable maintained regression; supported-platform race checks are
separate from Android correctness. Keep original reports, source hashes,
environments, outcomes, limitations and manifests immutable. Do not overwrite
existing reports; keep contribution/reference manifests separate from
qualification evidence. Share only relevant authorized evidence; remove
temporary transfer copies only after verifying preserved originals.

## Reconciliation after Integration IX

Authenticate the baseline from current main and the [current state ledger](CURRENT_STATE.md).
Preserve the rollback checkpoint `dot/pre-integration-ix`, prior
research manifests, and both original and corrected IX qualification
records. Use the corrected Fold and Linux qualification for IX, not the
initial review tree. Hash-bound profile documents retain their historical
candidate headings; reconcile living status separately without rewriting
authority fingerprints. Retain canonical default and independent route
admission. Research pass, candidate publication, controlled merge and
broad release require separate decisions.

## Historical recovery records

Earlier full recovery instructions, workspaces, archive identities and
continuation checkpoints are preserved exactly at the pinned revision:
[historical recovery ledger](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/f9963d434850457e7fa5917676a0bee28cb27471/docs/development/SESSION_RECOVERY.md) (SHA-256: `6d94c7eca2018a6194bb7f051df3d327c517d84378220c9648902584b145dbfd`).
The historical Termux paths in that ledger describe those sessions, not
the present environment. The [current state ledger](CURRENT_STATE.md)
contains links to the other full historical records.
