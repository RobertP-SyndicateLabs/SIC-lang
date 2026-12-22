# R.2a — ordinary INTEGER mutation (experimental)

Creator authorized staged R.2 research following independent R.1c acceptance.
This checkpoint adds ordinary INTEGER BECOMES only. Iteration and its backward
edges are deliberately still rejected until the next stage. Maintained runtime,
public execution API, RuneCode, production dispatch, main and PGO are unchanged.

References:
- optimized canonical reference: ef70e8da56827e913befd8228362f090f64dc88d
- accepted R.1c research: 681869ecb4fbe948888c56f166f8ef88019a1670
- prior R.0/R.1 evidence remains in its original directories.

## Mutation contract

Canonical validation (canonical/validate.go, Mutation) resolves an existing
binding, disallows contextual writes and enforces the existing value domain.
The ordinary subset admits only INTEGER parameters and local declarations, no
context, invisible/ephemeral bindings, observation-bearing or protected argument
vectors, nested calls, external effects or external state. Parameters are private
invocation bindings, not caller-owned destinations.

Canonical runtime (compiler/canonical_bridge.go, Mutation) resolves the nearest
existing binding before evaluating the right-hand side, checks exact replacement
domain and contextual write permission, then calls publishComputedMutation
(compiler/computed_mutation.go). The latter checks lifetime before assigning;
it is not transactional against a simultaneous cancellation after that check.

R.2a emits one instruction charge, a resolved mutation-begin record, the existing
root admission/lifetime observation and expression sequence, then a mutation-
commit record with the same slot and source span. No charge is added for the two
mutation-specific records. The commit observes the same uncharged lifetime check
and only then replaces the private slot. Eligibility and exact source
regeneration ensure the resolved destination is already initialized and ordinary;
all arithmetic retains canonical exact operations and their limits. Expression
failure and cancellation leave the previous slot unchanged.

The independent consuming matcher resolves targets using its own scoped name
list and verifies the exact begin/commit pair, their ordering, destination and
provenance. The supplemental forward-flow audit checks initialization and stack
shape; it is not a proof of source fidelity. General preparation still requires
fresh exact regeneration. Fixed-source shadow remains only R.1c research.

The scratch overlay records ordered before/gate/published/aborted events,
including actual stored values (on abort, the previously held binding is read
back). These hooks are for differential observation only; they do not alter
lifetime checks or charge rules. The ordinary runtime's internal slot arrays
are private per invocation, with no shared mutable execution state.

## Qualification

Run from an isolated checkout of this revision with Go 1.26.4, PGO off:

```sh
bash tools/benchmarks/runic/r2a/reproduce.sh
R1_RACE=1 bash tools/benchmarks/runic/r2a/reproduce.sh # Linux only
```

The reproducer archives the exact canonical baseline and applies research
adapters only to scratch. Tests include the previously accepted R.1 suites,
generated mutation shapes, independent integer oracles, budget/cancellation
prefixes, cancellation immediately at commit, overflow before commit, actual
abort-state snapshots, and concurrent prepared invocation isolation. No loop or
general performance claim is made in this checkpoint.

R.2b will add explicit backward edges and fresh logical binding lifetimes only
after establishing the correct guard-attempt charge and admission order. R.2c
will measure prepared and fresh preparation plus one invocation, including
zero/one/10/100/512/1000/10000 iterations. No batching or hoisting of live checks.

## Recorded Linux result

- 1,139 new exact mutation cancellation/budget prefix comparisons.
- 1,836 altered plans rejected by both fidelity matching and exact regeneration
  across 24 generated manuscript structures; 96 generated execution/oracle pairs.
- 256 concurrent mutation invocations with independent results.
- Prior 1,965 prefix comparisons and 542 fidelity corruptions retained and passed.
- Focused race suite, full scratch canonical/cli/compiler tests and vet passed.
  See the two logs under results/. Diagnostic inventories and maintained sources
  are unmodified; the scratch source instrumentation is not production code.
- Native Fold qualification and independent review are outstanding.
