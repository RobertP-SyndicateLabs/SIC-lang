# R.0 independent architecture review brief

**Review pending. This is a request for independent judgment, not an
approval, a proposed production opcode assignment, or a request to
implement lowering.** No Runic execution exists in this change.

## Pinned inputs

- Read [Runic Architecture](../../../../docs/language-design/RUNIC_ARCHITECTURE.md)
  (original design checkpoint `d074c14`), [Distillation Fidelity](../../../../docs/language-design/checkpoint-II/DISTILLATION_FIDELITY.md)
  (checkpoint II `eda5321`), and the preliminary
  [Semantic Contract](../../../../docs/language-design/SEMANTIC_CONTRACT.md).
  The first two expressly describe proposed/not yet qualified research.
- Use canonical runtime `ef70e8da56827e913befd8228362f090f64dc88d`,
  tree `b212c327553c8b877734de411fd02b5c46175e29`, its conformance
  files, `SEMANTICS.md`, and the maintained H.60/H.61 diagnostic artifacts
  to distinguish behavior from proposal. Do not treat historical vocabulary
  suggestions as current grammar or the illustrative six-byte stream as
  assigned opcodes.
- The pre-Runic campaign is closed; packed storage remains deferred.
  `main` is not modified. Baseline PGO is explicitly off. The qualified
  opt-in PGO work remains a separate comparison.

## Questions for the reviewer

1. What is the smallest useful **internal typed IR** slice for R.1?
   Should the first experiment restrict itself to a small exact-integer
   WORK with binding and branching, express a clear unsupported result
   for other nodes, and defer serialization/RuneCode and external targets?
   State what is in and out, rather than assuming the whole timing suite
   is immediately eligible.
2. Which events are observable and ordered? Specify exact values and
   domains, source spans and diagnostic identity, precedence of refusals,
   authorized output already published before failure, cancellation
   observations, logical charges, and effects. Distinguish timing and
   physical representation from semantic identity.
3. What can the checked tree establish at lowering time, and what must
   re-check live authority, lifetime, binding protection, or observation
   provenance? Review source ownership and what counts as trusted
   metadata. No portability claim should silently demote a required check.
4. What happens for unsupported, stale, or invalid plans? If a later
   experiment selects the canonical path, require the selection before
   any candidate runtime effect; make it explicit and count it
   separately. No fallback after partial execution, and no canonical
   fallback timings counted as Runic wins.
5. Is the R.0 boundary adequate for the proposed slice? Name missing
   differential cases rather than relabeling current evidence as full
   equivalence. Include at least one test that should refuse even though
   it could compute an ordinary value, a cancellation/resource cutoff,
   and a source-position or effect-order comparison.
6. Confirm the R.1 go/no-go. List blocking specification ambiguities
   with file/section, recommended resolution, and required evidence.
   Return a narrow candidate scope and test matrix if ready. Keep format,
   execution dispatch, and future target selection open where evidence
   is not yet available.

The test harness records exit/output and fixed cancellation evidence;
the expanded effect trace, charge/cutoff contract for the first slice,
and verification of lowering equivalence are still future work.
