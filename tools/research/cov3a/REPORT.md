# COV.3a — nested exact INTEGER division and remainder composition

Disposition: isolated research candidate only. No maintained source activation or
automatic dispatch is authorized. Base:
`4d7748b59a3b36973155a69b9e769979c104ae1c`, tree
`081c3091acdfac0df599c51605bf41e133902e7b` (Integration IV documentation merge).
Candidate tree: `af6974531132ebf69d360a2ae5f1893f6043f4da` (seven paths).
Use the pinned Go 1.26.4 toolchain. No new grammar.

## Implementation

The already qualified single-WORK Runic INTEGER quotient truncates toward zero;
remainder follows the dividend sign. Nested Runic now supports those same
operations in its explicitly admitted finite acyclic ordinary INTEGER closure
in the disposable candidate. The source producer and independent consuming
matcher admit both operators only in INTEGER expression positions. Numeric
kind 28 is quotient; 29 is remainder. They match existing single-WORK kind
assignments but the independently implemented nested decoder and flow checks
validate actual submitted records. The internal nested record envelope advances
from version 1 to version 2; obsolete versions are rejected, existing numeric
kind assignments and record layout are unchanged. Historical serialized bundle
hashes are therefore not asserted byte-identical.

The structural verifier requires exact zero unused operands, correct spans,
valid stack depth, and explicit argument/return/capture phases. The executor
uses the maintained canonical INTEGER quotient and remainder helpers, propagates
arithmetic failure through the unchanged canonical integerResult and invocation
wrapper, and adds no charge or observation transition. Only the evaluator's
existing reviewed-source digest changes in H61; diagnostic identity, source
inventory and semantic classifications are unchanged. Source CHECK, lifetime
ordering, exact numerical ceiling, frame ownership, independently verified
record admission, default canonical execution and maintained single-WORK
Runic are preserved. No protected/contextual/ephemeral, effectful, non-INTEGER
or recursive routes are admitted. The parser still accepts only literals and
explicit SIGIL references as WORK invocation arguments; arithmetic is evaluated
in a local before staging, not by introducing arbitrary argument-expression
syntax. All unchanged Integration IV bounds remain applicable.

Existing descriptor-only COV.2a scope and exclusion tests remain unchanged.
COV.2b's obsolete two division/remainder source refusals become positive
admission witnesses without weakening its cyclic rejection. The COV.2d
disjointness test becomes a positive cross-route result test for both operators.
No previously existing nonresearch behavior is changed.

## Actual Linux evidence (AMD64, Go 1.26.4)

* Four distinct layouts x two operators: leaf call/capture; parent compute before
  call followed by two-level return; loop with capture and mutation; conditional
  branches of distinct depth. Each uses 197 deterministic operand entries (121
  small/signed-boundary combinations, 12 near-ceiling signed combinations, 64
  seeded wide entries). 1,576 actual canonical-vs-nested complete fingerprints
  and public API observations matched the independent signed mathematical
  oracle: 1,464 success, 112 division-by-zero refusals with C1-R010, no output
  or value. The oracle uses positive Euclidean division, signs quotient and
  derives remainder from a - q*b instead of calling SIC's numerical helpers.
  Operand fixtures include zero, negative divisors, signed 64-bit boundaries,
  and positive/negative 65,536-bit magnitudes. Layouts are hand-designed;
  random operands are not additional independent source graphs.
* 32,276 full budget x deterministic cancellation cross-prefix observations
  over three signed/zero-divisor input choices for all eight layouts matched
  canonical value/error identity, complete span, message, source, output,
  return state, completed steps, poll count and final call depth.
* 204 additional cross-prefix observations for intermediate multiplication
  overflow before division preserve the C1-R001 failure, not the
  mathematically reduced result. Division/remainder themselves do not increase
  magnitude beyond admitted operands. This does not imply unbounded arithmetic.
* All 64 malformed admission controls rejected: wrong operator, multiply or
  unknown-op substitution, unused operands, provenance, reserved bits and stale
  version. Existing COV.2a/b/c/d regression and adversarial suite remains active.
  64 concurrent independent invocations of one admitted handle matched oracle.
* 40 synchronized real context cancellations across all eight layouts and five
  checkpoints per layout matched deterministic canonical refusal fingerprints;
  no time-based scheduler assumption.
* Separate source instrumentation records actual ordered events and captures:
  1,568 complete trace pairs, 46,006 events, 528 captured values on the four
  layouts, two operators, four inputs and 49 budget/cancellation coordinates.
  All matched. Coverage is bounded to these workloads and trace event classes,
  not a proof of arbitrary program execution or physical memory erasure.
* Four deliberately altered instrumented evaluators (swapped quotient operands,
  swapped remainder operands, omitted post-call lifetime checkpoint, wrong
  published capture value) were detected by actual failing tests. The original
  instrumented executor was restored and all value traces passed again.
* A second fresh exact-tree patch reconstruction reproduced all three deterministic
  evidence streams byte-for-byte: oracle, prefix and trace. Compressed evidence
  files contain synthetic data and deterministic hashes, no local path identifiers.
  No benchmark timing, general speed advantage or Android/ARM64 result is
  established. No native backend, automatic dispatch or general formal
  verification claim is made.

## Reproduction

With the base commit available locally, run:

```bash
bash reproduce.sh /path/to/SIC-lang /new/output/directory
```

The script verifies artifact manifest, base and candidate trees, reconstructs in
an isolated directory, runs full regression, vet, focused Linux race detection
(omitted on other hosts), CLI cases and instrumented traces, compares decoded
hashes, and exercises four isolated negative controls. It does not write to the
supplied repository. Verify the independently frozen evidence rows under
`evidence/` by decompressing and checking `decoded-rows.sha256`. Source
instrumentation is not part of the candidate patch. Broad production activation,
documentation reconciliation, physical ARM64 qualification and formal proof of
composition are distinct subsequent gates.

Final local release gates: full ordinary Go regression, vet, focused race
(`TestCOV3A|TestCOV2`), CLI build and ten actual CLI observations all passed.
The mixed quotient/remainder fixture compared canonical and explicit nested
routes and all four sign combinations, verified zero-divisor refusal with empty
stdout, single-WORK arithmetic success, and the old single-WORK route's
rejection of nested INVOKE. The physical Fold and independent external
review are not yet performed.
