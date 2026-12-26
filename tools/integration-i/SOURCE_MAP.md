# Source boundaries and independent review notes

I-A is a 44-file selection from the maintained optimized canonical
reference, not a merge of the 120-commit research history. The full source
inventory and source-touching provenance are in evidence/canonical.
The prior exact donor Fold transcription is independently preserved at
[fold-maintained-native.md](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/1226de72ac4e476bb70347d746a0c4420374cc4b/tools/benchmarks/dot/evidence/2026-12-20-config-qualification/results/fold-maintained-native.md):
Go 1.26.4, exact ef70e8d/b212c327 source, 56 CLI fingerprints,
36 source-execution fingerprints, full suite/vet, H.71/H.7 and 17 timing
blocks. This supports donor eligibility; it is not an Android test of
the new main-based tree.

I-B changes 17 files relative to I-A. It adds six compiler implementation
files, three compiler test files, a separate CLI command and CLI test,
documentation, and diagnostic registry updates. The only existing compiler
source change is the private named-WORK executor selection in
canonical_bridge.go. Its default is nil, preserving the existing passage.
The existing cli/main.go adds only an explicit command case. No public
grammar, canonical arithmetic implementation, general effect path,
default selection, dependency, toolchain or PGO change.

Pinned exact research provenance (3fab5584f4cf554949fe0a6bb6cc66700261d123):

| Integrated source | Research origin and minimal change |
|---|---|
| runic_preview_lowering.go | r2b/lowering.go.txt; preserve lowering and exact reflection comparison; diagnostic filename argument; omit unused research comparison wrappers |
| runic_preview_fidelity.go | r2b/fidelity.go.txt; independent source traversal; omit fixed-source shadow research |
| runic_preview_structural.go | r2b/structural.go.txt; unchanged supplemental structural and cycle verification |
| runic_preview_codec.go | r3b0/codec.go.txt; private copied stream, independent decoder, actual decoded source comparison; diagnostic filename argument; omit unused research helpers |
| runic_preview_evaluator.go | r3b1a/evaluate.go.txt + r2b/evaluate.go.txt private slot lifetime helpers; direct PC; remove research-only trace callbacks/formatting, keep every semantic operation/check |
| runic_preview.go | New explicit private named-WORK API; typed decimal input, shared invocation, bounded steps, lifetime/capture result; no fallback |
| canonical_bridge.go | Shared existing invocation wrapper selects PC execution only for exactly the admitted private WORK |
| cli/runic_preview.go | New signal-aware explicit CLI selection, output only on successful host capture |

Diagnostic registry regeneration reviewed all 53 identities, families,
symbol declarations and unchanged meanings. Exactly one new reference,
C1-R018 at the direct-PC mutation-commit lifetime checkpoint, follows the
pinned method and existing canonical cancellation precedence; the existing
code identity, cause, and source span are retained. Updated physical source
coordinates and source hashes reflect the exact source. Full H60/H61 tests
and registry -check pass.

New maintained test harness uses the pinned 60-fixture malformed,
semantic-alteration and ownership qualification (exact comparison and
both independent audits), and separately checked canonical direct
invocation against the integrated numeric route and actual preview API
at resource and cancellation prefixes. It deliberately does not enter
the original research trace-only adapter; no tracing hooks are added to
maintained runtime. Prior ordered mutation/slot trace replay therefore
remains predecessor evidence, not a claim of fresh production trace
instrumentation. Public selected WORK has no externally visible mutation
or observation surfaces. API concurrent calls and actual CLI checks cover
new host boundary behavior.

I-B excludes later alternate candidate preparation/verification, lazy
provenance, fact consumption, native specialization, packed storage,
serialization, and production defaults. The main and research refs stay
unchanged. Neither source checkpoint is a release decision; exact native
Fold reproduction and independent review remain required.
