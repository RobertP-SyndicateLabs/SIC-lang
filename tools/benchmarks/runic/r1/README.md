# R.1a: first bounded Runic lowering and differential evaluator

Creator authorization: 2026-12-21 20:54 ET, following independent GPT R.0
recalculation (858 measurements, 55/55 source references, all 53 diagnostic
identities) and GO recommendation for experimental R.1. Production dispatch,
RuneCode serialization, target distillation and merge remain unauthorized.

Reference: ef70e8da56827e913befd8228362f090f64dc88d, tree
b212c327553c8b877734de411fd02b5c46175e29. R.0 remains pinned. PGO off.
Packed storage remains deferred.

## Scope and architecture

This is a real lowering of a fully checked SIC manuscript to a small typed
semantic operation sequence, with deterministic integer binding identities,
explicit forward control-flow targets, and an independent provenance array
plus full manuscript digest. It is not a RuneCode encoding, a final physical
VM design, or a new public execution API. The pilot evaluator uses temporary
operand storage; the normalized operations place no commitment on a future
register, stack, SSA, native-code or foreign-target realization.

* One named unsealed INTEGER-returning WORK, INTEGER parameters, immutable
  local INTEGER establishments, negation, addition/subtraction/multiplication,
  all six INTEGER comparisons, DISCERN/OTHERWISE, BESTOW. All source, including
  MAIN and text after BESTOW, is checked by the canonical frontend.
* The verifier regenerates the exact admitted plan from checked source and
  compares all structure, provenance and manuscript digest. Execution keeps
  independently regenerated storage; an input plan is not executable
  authority. This is a deliberately conservative research verifier, not a
  general-purpose validator for externally serialized IR.
* Explicit charge and lifetime records reproduce canonical ordering, including
  preflighting every nonempty branch guard before choosing one. The evaluation
  shares the exact INTEGER implementation, including intermediate ceilings,
  canonical refusal construction, and both BESTOW historical publication
  checkpoints (the second through checkValueObservationPublication).
* The scratch hook replaces only the selected WORK body, inside the real
  canonical invocation, parameter binding, return validation and owned
  lifetime restoration boundary. The caller's post-invocation lifetime check
  and captured SIGIL remain canonical. A single pinned MAIN wrapper fixture
  exercises that boundary; MAIN is not lowered. No fallback after candidate
  execution.
* Ordinary fresh test invocations only. Protected, observation-bearing, raw
  and invalid-domain arguments are ineligible before candidate charges.
  Protected/observation-aware execution, arbitrary external scope, mutation,
  nested invocation, loops, division/remainder, compound logical operators,
  external publication and serialization are outside the initial slice.
  Canonical boundary controls are not claims of candidate support.
  Scope-local slots need not be physically cleared on branch exit because
  no eligible operation can name them afterwards; all slots are fresh on
  each invocation and unobservable outside the selected body.

## Reproduce

From a checkout containing this directory with locally installed Go 1.26.4:

    bash tools/benchmarks/runic/r1/reproduce.sh
    R1_RACE=1 bash tools/benchmarks/runic/r1/reproduce.sh  # Linux
    R1_BENCH=1 bash tools/benchmarks/runic/r1/reproduce.sh

The runner archives the exact canonical reference into a temporary directory,
copies these research files as Go tests, and inserts a tightly anchored
test-only body callback in the scratch canonical executor. The maintained
runtime, default CLI, historical diagnostic registry and R.0 files are not
modified. The scratch callback changes source coordinates, so the maintained
static diagnostic registry is tested on the untouched archive separately;
this overlay is not a production candidate.

## Qualification boundaries

Differential fingerprints compare exact result or canonical error string,
complete source span, output, observation presence on errors, logical steps,
cancellation observations and invocation restoration. The ordinary tests
sweep budgets and deterministic cancellation checkpoints, including their
combined precedence. Additional tests exercise sibling binding identity,
continuation, wide ceilings, stale/altered plans, invalid versus unsupported
source, raw/typed distinction, protected result canonical refusal, and the
actual caller-capture boundary. Independent math/big oracle tests all six
comparisons with reused lowered plans across changing values.

These are bounded deterministic tests, not exhaustive semantic proof. No
native Fold, general governed Runic execution or full 512-row policy
comparison is claimed. R.0's 36 fingerprints remain the locked baseline
and are not newly claimed as Runic execution.

The benchmark separates source CHECK, combined check/lower, exact verification
(which deliberately repeats check/lower), preparation including independent
private generation, prepared canonical versus prepared Runic invocation, and
full check-to-invocation cost. Both invocation lanes use the same variable
inputs, oracle and canonical wrapper. The first workload is a small named
WORK, not the R.0 512-row workload. Timing is exploratory until replicated
and independently reviewed. No public performance claim is authorized.

## Initial Linux R.1a results (AMD EPYC 9V74, Go 1.26.4, PGO off)

All eight top-level test groups pass, including 1,965 budget/cancellation
prefix comparisons and 256 independent prepared calls across parallel host
test cases. Focused race check passes. The unmodified reference passes all
Go packages (including H.60/H.61 registry) and go vet. Raw results are under
results/. The race check is focused on R.1, not a new full-repository race
qualification.

### Prepared WORK paired pilot

`R1_PAIRED_CPUS=1,3 bash tools/benchmarks/runic/r1/reproduce.sh`

One binary; two CPU-pinned sessions; alternating canonical and Runic lane
order; first two blocks excluded in each session. Each block times changing
integer parameters against the same independent oracle, with the same
canonical invocation boundary. No loop lowering. The raw CSV retains all
60 rows, including the discarded warmups.

| Session | Canonical median | Runic median | Median paired time reduction | Wins |
| --- | ---: | ---: | ---: | ---: |
| CPU 1 | 3.005 us | 1.392 us | 53.54% | 13/13 |
| CPU 3 | 3.010 us | 1.382 us | 54.09% | 12/13 |

These are approximately 2.16x and 2.18x throughput ratios for this specific
prepared WORK. Allocated bytes fall from 1,800 to 696 and allocations
from 15 to 9 per invocation in the pilot. They are not the 512-row policy
or a cross-language benchmark.

### Preparation and full-cost exploratory probe

Five unpaired repetitions, GOMAXPROCS=2; not controlled paired evidence.
Separate phase medians (microseconds):

| Boundary | Median |
| --- | ---: |
| Canonical CHECK | 20.897 |
| CHECK + lower | 25.629 |
| Verification by regeneration | 36.606 |
| Preparation including private construction | 62.913 |
| Canonical full | 23.742 |
| Runic full | 102.724 |

The unamortized Runic path is substantially slower: it currently checks and
regenerates the plan multiple times to enforce the experimental trust boundary.
This is a priority for the next design iteration, not a reason to remove
validation. Prepared throughput and full cost must stay separate. The initial
benchmark file predates only additional regression tests; the evaluator and
benchmark source are identical. Independent architectural and evidence review
is still pending. No public adoption or native qualification is claimed.

An additional clean export of R.0 also passed all 36 locked source fingerprints,
the R.0 reference/row tests, H.71 differential pairs (including intentional
output-drift negative control), and H.7 interruption/rebind check. This is
reference regression evidence, not evidence that the Runic slice supports
every R.0 fixture.
