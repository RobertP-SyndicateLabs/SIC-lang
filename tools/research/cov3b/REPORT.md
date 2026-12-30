# COV.3b — Transient compound guards in nested Runic

## Candidate boundary

Base main: `f9963d434850457e7fa5917676a0bee28cb27471`
(base tree `061be9dad4c4bc05a8d6c5d84186b3197f8ff57e`).
Isolated local candidate tree: `76d50865dbd311edbca4be968dba0ed5f4cb6cba`.
This packet is an implementation candidate and not production activation,
not a new language grammar, and not a performance claim.

The existing explicitly selected `sic runic-nested` route gains ordinary
transient guard expressions combining BOOLEAN literals, INTEGER comparisons,
AND, OR and NOT. A comparison may consume admitted exact INTEGER arithmetic,
including signed quotient and remainder. AND short-circuits a false left
operand; OR short-circuits a true left operand. Both operands undergo static
CHECK, source matching and independent flow admission even when skipped
at runtime. The skipped operand incurs **no** expression execution or charge.
An evaluated operand retains ordinary source coordinates, numerical ceiling,
zero-divisor refusal, and cancellation/budget ordering.

No Boolean binding, argument, return, Boolean equality, FRACTION or TEXT
comparison; no protected/ephemeral values, observation/effects, recursion,
general collection support, or automatic fallback/dispatch. Canonical
execution and explicit single-WORK Runic are unchanged. All existing nested
call, depth, record and storage limits remain in force. The candidate is
independent of APP.3 collection operations (which may require a separate
H61 hash union when those changes are reconciled).

## Implementation

The private nested numeric representation advances v2 to v3. Only new
operations 36 (FALSE), 37 (TRUE), 38 (NOT), 39 (AND skip-on-false), 40 (OR
skip-on-true) are introduced. The existing integer stack remains unchanged:
a transient condition register carries the BOOLEAN result. The forward
logical edge retains a live BOOLEAN on its skip path and marks it consumed
on the evaluated-right path, requiring a new BOOLEAN at the join. The
structural checker independently verifies state agreement, stack depth,
no pending call/capture crossing and no intervening mutation/history.
The independently authored consuming source matcher verifies exact opcodes,
literal spelling, operand/provenance records and skip destination by
traversing the full checked right source expression. Record decoder is
separate from producer encoder. Existing source-bound charges and lifetime
poll records remain the only governed operations for this new conjunction
or disjunction; no synthetic charge or skipped-operand poll is introduced.

The actual maintained nested executor recognizes the five opcodes, while
the existing canonical invocation wrapper owns all nested frames, captures,
failure handling and final lifetime checks. H61 updates the actual evaluator
content fingerprint; H60 diagnostic callsite positions and H62 contracts
are unchanged. A documentation and runnable example are included in the
candidate patch.

## Qualification (Linux AMD64, Go 1.26.4)

- 1,190 oracle/real API cases (14 compound guard families crossed with a
  seven-value signed matrix and eight generated loop extents crossed with
  signed input matrices): 1,183 successful results and 7 exact zero-divisor
  refusals. Independent Go-native truth/loop formulas do not inspect SIC AST
  or records. Every candidate outcome also exactly equals canonical.
- 128 recursively composed seeded guards (127 distinct strings), nine
  input pairs each = 1,152 additional independent oracle and canonical
  matches. Reproduces exact arithmetic within bounded small inputs.
- 78,530 budget/cancellation observations across 59 concrete witnesses:
  full guard budget x poll cross-products, selected loop crossover and
  complete individual axes. 41,788 budget refusals, 1,816 initial host
  cancellations, 34,690 source cancellations, 228 successes, 8 required
  zero-divisor refusals. Complete outcome equality includes result,
  diagnostic code/cause, source/span, charge count, poll count, nested
  call count, output and returned flag. Empty diagnostic is not counted
  as successful execution.
- Ten +/-65,536-bit boundary witnesses with 250 budget/poll cutoff
  comparisons exercise both suppressed and reached intermediate
  ceiling failure plus ordinary sign comparison.
- 220 rejected malformed numeric records/old versions/direct flow controls,
  64 concurrent invocations of one prepared nested handle.
- 15 synchronized real-context cancellations in skip, evaluated-right and
  loop witnesses. No result on observed cancellation.
- In a **separate disposable instrumented tree** 2,891 ordered traces exactly
  match canonical across 109,011 recorded events including 1,392 captures
  with the captured decimal value; also call/enter/leave, owned-result,
  restore, refusal, all traced charges and lifetime/mutation polls.
  Instrumentation is not part of the candidate or runtime.
- 11 CLI witnesses pass: canonical default, explicit nested guard results,
  previously supported nested/single INTEGER arithmetic, single-preview
  compound refusal, short-circuit zero-divisor suppression, and reached
  zero-divisor refusal with exact source position and no stdout.
- Five deliberate evaluator defects detected by oracle and/or ordered trace:
  eager AND, eager OR, omitted NOT, wrong FALSE literal, omitted RHS charge.
  Original disposable evaluator restored and traces rerun.

A fresh reconstruction from the public-stage patch reproduced the exact
candidate tree, all focused cases, all 11 CLI observations, and all four
deterministic row streams byte-for-byte. The replay log is included.

Full H7/H68 qualification on the exact local candidate tree passed as
logged, including Go test, vet, build, diagnostic registry/semantic
contracts, process conformance and all-package Linux race qualification
(`race=1`). Human/independent review and merge decision remain pending.

Evidence is deterministic normalized JSONL with compressed streams and hashes
of decoded rows. All source manuscripts used by evidence are derivable from
the tests or supplied example. The Python recount checks exact actual/expected
outcome equality and independent oracle labels, and recomputes trace counts.
Neither archived comparisons nor this implementation constitute a formal
compiler-correctness proof. Full source semantics, protected confidentiality,
native compilation, arbitrary Boolean data, collection execution and new
performance qualification remain outside this campaign.

## Reproduction

On Go 1.26.4 with Git, Bash and Python 3, in a repository containing the base:

```sh
bash tools/research/cov3b/reproduce.sh "$PWD" /new/disposable/results
```

The full procedure reconstructs the exact candidate with no remote write,
runs all focused tests, H7/H68 and Linux race qualification (non-Linux race
explicitly not run), real CLI, instrumented trace replay, five semantic
fault controls/restoration, and exact deterministic hash/recount comparison.
The optional third argument `replay` skips full H7/H68 and negative fault
campaign, and has a distinct deterministic replay marker. Neither mode
publishes or changes the maintained repository.

No physical Android run and no benchmark were performed by this campaign.
Separate publication, Fold qualification, PR and merge authorization remain
required.
