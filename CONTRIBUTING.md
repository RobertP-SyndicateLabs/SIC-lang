# Contributing to SIC

SIC is a language of intention, discipline, and responsibility.

Contributions are welcome — but they are expected to respect the design,
philosophy, and long-term integrity of the system.

This document explains how to participate constructively.


## Guiding Principles

SIC is not an experiment in cleverness.
It is an experiment in **clarity**.

When contributing, prioritize:

- Explicit behavior over convenience
- Deterministic semantics over flexibility
- Readability over brevity
- Stability over novelty

If a change makes SIC harder to reason about, it is not a good change —
even if it is powerful.


## Ways to Contribute

You may contribute by:

- Reporting bugs with clear reproduction steps
- Improving documentation or examples
- Proposing language features via issues (not PRs)
- Submitting focused pull requests
- Reviewing issues and design discussions
- Improving tooling around SIC

Large or conceptual changes **must begin as an issue**.


## Issues First

Before writing code:

1. Open an issue describing:
   - The problem
   - Why it matters
   - How it fits SIC’s philosophy
2. Wait for design discussion or approval
3. Only then begin implementation

Pull requests that introduce new semantics without prior discussion
may be closed without review.


## Pull Request Guidelines

All pull requests must:

- Be small, focused, and intentional
- Include tests or example scrolls when applicable
- Avoid unrelated refactors
- Preserve backward compatibility unless explicitly approved
- Follow existing naming and structural conventions

One idea per pull request.


## Language Changes

Changes to the SIC language itself are held to a higher standard.

Language changes must:
- Preserve determinism
- Avoid implicit behavior
- Avoid hidden state
- Be explainable in one paragraph of plain English
- Be representable cleanly in the SIC_D canonical model

If a feature cannot be explained simply, it does not belong in SIC.


## Runtime & Compiler Changes

When modifying the compiler or runtime:

- Do not introduce side effects without explicit control flow
- Do not weaken scoping, ownership, or EPHEMERAL guarantees
- Prefer explicit errors over silent behavior
- Keep execution order obvious

Tests and example scrolls are strongly encouraged.


## Style & Tone

SIC has a distinct voice.

- Use clear, declarative language
- Avoid sarcasm, hostility, or dismissiveness
- Treat disagreements as design discussions, not debates
- Assume good faith

This project follows the Contributor Covenant Code of Conduct.


## Sponsorship

SIC is free and open.

Sponsorship is not required to contribute,
but it directly supports the time and focus required
to evolve SIC responsibly.

See: `SIC Sponsorship Philosophy`


## Final Note

SIC is designed to endure.

Every contribution becomes part of a language
intended to outlive trends, frameworks, and fashions.

If you contribute — do so with care.

Thank you for helping make SIC real.

## Phase 7D Developer Preview

The current development line includes the verified R4 runtime.

Feedback and participation remain subject to maintainer
approval and the contribution boundaries described in the
project README.

For runtime changes, use local verification:

    go test -count=1 ./...
    go vet ./...
    CGO_ENABLED=0 go build -o sic ./cli
    git diff --check

Include the actual verification scope and any skipped,
expected-failure or unresolved cases.

See [Developer Guide](docs/DEVELOPER_GUIDE.md) and
[Research and Validation](docs/RESEARCH_VALIDATION.md).

## Staged commit quality gate

After staging an intended commit, require a successful build, vet, and full,
uncached test suite on that exact staged tree. Do not count a repaired working
tree or a previous test run as evidence for a different staged commit.

Enable the repository-local Git hook (Bash, Python 3, and a locally installed
native Go toolchain are required; use the CI-pinned Go version):

    git config --local --get core.hooksPath
    git config --local core.hooksPath .githooks

If the first command reports a different hook path, inspect and reconcile that
configuration before changing it; do not silently overwrite your own hooks.
No output means no repository-local override. Also check inherited configuration
with `git config --show-origin --get core.hooksPath`.

The hook materializes only staged Git blobs in a disposable directory and
runs `go build ./...`, a CLI build, `go vet ./...`, and
`go test -count=1 -timeout=20m ./...`. It does not fetch dependencies or
toolchains, change tracked source, rewrite history, publish commits, or
run race detection (which is unavailable on some native targets, including
Android). Fix and stage any failing change, then retry the commit. A successful
run emits `SIC_STAGED_QUALITY_PASS` and its exact Git tree ID.

Local hooks are explicitly enabled per clone and can be bypassed by Git;
they are a development guard, not a security boundary. The existing H7/H68
GitHub Actions qualification, including Linux race testing and independent
review before integration, remains the authority for maintained changes.

Before the first commit in a new clone, inspect your effective author email:

    git config --show-origin --get user.email

If necessary, set `git config --local user.email` to an email verified by
your GitHub account (or its GitHub-provided no-reply address). This affects
future commits; it does not change historical commit IDs or contributor
attribution retroactively.
