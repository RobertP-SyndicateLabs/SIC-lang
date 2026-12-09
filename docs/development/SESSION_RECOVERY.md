# SIC — Development Session Recovery

Purpose: reconstruct development context without
requiring access to the preceding conversation.

Repository:

    https://github.com/RobertP-SyndicateLabs/SIC-lang

Development branch:

    monday/phase-7d-expression-integrity

Workspace:

    ~/sic-workspace/SIC-lang-dev

## 1. Establish actual repository authority

Run:

    cd ~/sic-workspace/SIC-lang-dev
    git status --short
    git branch --show-current
    git rev-parse HEAD
    git log -10 --oneline
    git ls-remote --heads origin

Do not assume recorded historical HEAD values
are still the current revision.

Do not reset, discard or overwrite unqualified work.

## 2. Read durable project context

Read:

    ROADMAP.md
    docs/development/CURRENT_STATE.md
    docs/development/DECISIONS.md
    docs/language-design/CREATOR_GATES.md
    docs/language-design/DECISION_REGISTER.md
    docs/language-design/CONSTITUTION.md
    docs/language-design/checkpoint-II/CANONICAL_C1.md
    docs/language-design/checkpoint-II/CANONICAL_VOCABULARY.md
    docs/language-design/checkpoint-II/IMPLEMENTATION_PLAN.md
    canonical/SEMANTIC_CONTRACT.md
    canonical/grammar.ebnf

Consult existing architecture and research documents
as necessary for the immediate task.

Historical contracts can contain superseded or
provisional statements.

Reconcile contradictions explicitly.

## 3. Preserve Creator-established direction

SIC is one evolving programming language.

R4 is its accumulated implementation foundation.

Do not construct another independent engine merely
to recognize refined vocabulary.

LET is being eliminated.

CLAIM replaces canonical ENTANGLE terminology.

Preserve literary identity and computational precision.

Do not infer adoption from experimental qualification.

## 4. Verify evidence and implementation

Evidence:

    cd ~/sic-workspace/SIC-evidence
    sha256sum -c SHA256SUMS

Repository:

    cd ~/sic-workspace/SIC-lang-dev
    CGO_ENABLED=0 GOTOOLCHAIN=local go test -count=1 ./...
    CGO_ENABLED=0 GOTOOLCHAIN=local go vet ./canonical ./compiler

Verify historical checkpoint manifests before
modifying implementation sources.

Missing historical reports constitute an evidence
limitation, not automatic implementation failure.

## 5. Determine the next bounded milestone

Read CURRENT_STATE.md and ROADMAP.md.

Inspect exact relevant implementation and tests.

Distinguish established Creator decisions from
historical proposals, qualified experiments and
new recommendations.

Do not invent missing source interfaces.

## 6. Development procedure

1. Establish actual repository state.
2. Identify qualified implementation baseline.
3. Authenticate relevant evidence.
4. Inspect existing source and tests.
5. Reconcile intended semantics.
6. Prepare bounded implementation changes.
7. Format and run targeted qualification.
8. Run full regression and static analysis.
9. Run applicable concurrency qualification.
10. Verify unrelated file and executable preservation.
11. Review actual qualification evidence.
12. Commit approved changes.
13. Update current-state and roadmap documentation.
14. Record material decisions.
15. Synchronize designated branches when appropriate.

If qualification fails, preserve the actual failure
and source state for diagnosis.

Never silently downgrade a required test.

## 7. Evidence management

Generate reports directly under:

    ~/sic-workspace/SIC-evidence/reports/

Use stable gate-based filenames.

Never overwrite existing qualification evidence.

Record source hashes, implementation baseline,
environment, test outcomes and limitations.

Update the evidence manifest after qualifying and
preserving new reports.

Copy only the specific report required for upload
into Downloads.

Remove temporary transfer copies only after
verification of their preserved originals.

## 8. Portable continuation instruction

When starting a new ChatGPT conversation, provide
the current Git revision and continuity documents.

Suggested instruction:

    Continue development of Sacred Index Code from
    these repository continuity documents.

    Build upon SIC R4 as one evolving architecture.

    Preserve qualified capabilities, historical
    decisions and qualification evidence.

    Inspect exact relevant source before making changes.

    Continue the immediate unfinished milestone.

    Distinguish qualified behavior from proposals,
    unresolved decisions and adopted language law.

Attach relevant source and qualification reports
when direct repository access is unavailable.

Do not assume that a new conversation automatically
has access to previous conversations or local files.

## 9. Release restrictions

No canonical grammar adoption, external superiority
claim, release tag or broad distribution authorization
is inferred from development qualification.

Creator-controlled release determination remains
a separate responsibility.
