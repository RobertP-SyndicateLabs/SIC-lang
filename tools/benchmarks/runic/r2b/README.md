# Runic R.2b — bounded-subset iterative computation (experimental)

Creator authorized staged R.2; independent review accepted R.2a and recommended
R.2b. This research adapter supports ordinary INTEGER parameters, local
establishment/mutation, exact arithmetic and comparisons, conditionals,
BESTOW, and REPEAT WHILE with an admitted integer comparison. "Bounded subset"
describes supported constructs, not a proof that a loop terminates.

References retained unchanged:
- canonical optimized baseline ef70e8da56827e913befd8228362f090f64dc88d
- R.1c 681869ecb4fbe948888c56f166f8ef88019a1670
- R.2a 405235a37f675a1682095a6b94a51ae45aef10d4

No production execution dispatch, RuneCode format, PGO, packed storage,
governed/observed execution or external effects are admitted. Main and all prior
research files remain unchanged.

## Iteration representation

The entry charge is emitted once by normal instruction lowering. The repeat
target is the *next* charge, at the start of a guard attempt. Every attempt
performs this charge, control lifetime poll at the instruction span, expression
admission poll at the guard expression span, exact expression charges and
comparison. False exits directly after the back edge. A true guard enters the
body, then the scope-exit record invalidates its static slot range before the
back edge. An empty body still performs the same guard attempts. BESTOW returns
through the existing canonical invocation boundary, abandoning private slots.

The canonical control/observation code is a no-op for dependency metadata in
the admitted ordinary, non-observation-bearing subset; it is not qualified for
general observation or protected control. The canonical accounting/lifetime
helpers remain in use; no hoisting, batching, inferred termination or changed
cancellation precedence. Mutation retains the R.2a uncharged commitment check.

## Fresh logical incarnations

Slots now store both a value and explicit liveness. Bind requires an inactive
slot and establishes a new incarnation only after initializer evaluation.
Read and mutation require a live slot. Invalidation resets both the liveness
bit and the stored value (including any wide-integer payload reference).
The value zero is not a liveness sentinel. Conditional scope exits also clear
their own declared range, so branch-local incarnations cannot escape even
within a loop. An outer loop's exit range includes nested declarations, which
may already have been invalidated. Re-clearing an inactive slot is harmless.
Enclosing slots are not cleared. On return or abort, private invocation
storage is no longer reachable by execution.

Scratch-only slot observation reports actual bind/clear and final slot states;
it does not charge, evaluate, publish, or change program semantics. The tests
verify fresh values in repeated incarnations, no stale value when the next
initializer fails/cancels, and refusal of direct expired-slot read/mutation or
duplicate live bind in the adapter's private storage invariant. These are
internal invariant panics, not new SIC diagnostics or public APIs.

## Verification

The independently implemented consuming matcher records the guard position
from its own cursor and checks the exact back edge, false exit, ordered
obligations, and [start,end) slot ranges derived from its independent
declaration inventory. It never follows submitted control-flow targets.
General admission still requires fresh exact regeneration and privately owned
plan/source. Fixed-source shadow continues to compare to a pre-regenerated
reference; it is not an arbitrary-source admission change.

The supplemental audit has been extended beyond the old forward-only
algorithm. Forward predecessors must agree exactly at joins, including live
slots, stack depth, comparison state, pending mutation and historical
publication. Each dedicated backward edge must reproduce the already
established guard-entry state exactly; it cannot weaken initialization facts.
This is a restricted cycle-state invariant check, not general CFG equivalence
or termination verification. The independent source matcher is necessary to
reject semantically incorrect yet structurally well-formed targets and ranges.
A corrupted scope range deliberately retains a live local; the cycle-state
audit must reject it before execution.

## Qualification

```sh
bash tools/benchmarks/runic/r2b/reproduce.sh
R1_RACE=1 bash tools/benchmarks/runic/r2b/reproduce.sh # Linux only
```

Go 1.26.4, PGO disabled. Scratch-only overlays of the pinned canonical reference.
The prior R.2a tests remain, except the deferred-iteration classification is
now replaced by positive and negative iteration tests. Division stays deferred.
Tests exercise zero/one/many iterations, exact terminating guard charge,
nested conditional/iteration, early BESTOW, empty nonterminating guard under
budget or cancellation, wide exact arithmetic and overflow, interrupted
initializer and previous-value restoration, generated nested structures and
tampered targets/ranges/charges, concurrent prepared invocations and liveness.

R.2c should measure 0, 1, 10, 100, 512, 1000 and 10000 iterations with distinct
counter, accumulation, conditional, fresh-local, nested, wide arithmetic and
empty-body refusal workloads. Compare prepared, full fresh admission with
exact regeneration, and separately fixed-source shadow. No performance claim
is made by R.2b. Native Fold qualification and independent review remain next.

## Recorded Linux results

- 5,166 new loop cancellation/resource prefix comparisons (in addition to
  the prior 3,104); all matched exact canonical fingerprints.
- 496 altered loop plans rejected by both independent fidelity and exact
  regeneration across 16 generated nested structures, with 48 generated
  execution/oracle pairs. Prior 2,378 corruption controls passed again.
- Five cancellation points specifically inside a second initializer after
  first-incarnation invalidation, with actual slot contents inspected.
- 65 empty-body budget cutoffs and 96 cancellation checkpoints matched.
- 64 parallel loop invocations passed; prior 256 mutation invocations and
  other R.1 regressions passed.
- Explicit cycle-invariant negative control rejected a well-formed range
  leaving a loop-local live. Overflow-before-commit, initializer failure,
  final guard charge and early return passed.
- Focused Linux race tests and full scratch canonical/cli/compiler suite plus
  vet passed. See results/. Scratch instrumented source is not production.
