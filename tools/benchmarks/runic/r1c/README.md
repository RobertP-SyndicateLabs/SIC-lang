# R.1c: independent source-to-Runic correspondence

Experimental work under the previous R.1 Creator authorization and GPT's
R.1b research acceptance. Preserves R.1a, R.1b, R.0, and the exact Fold-qualified
canonical reference ef70e8da56827e913befd8228362f090f64dc88d (tree
b212c327553c8b877734de411fd02b5c46175e29). PGO off; packed storage deferred.
No production dispatch, format assignment, loops or external target work.

## Independent consuming verifier

The candidate walks the already source-checked privately owned manuscript
and consumes the submitted operation sequence one record at a time. It does
not invoke the lowerer or generate an executable counterpart. It matches:

- source digest, WORK identity, signature, supported domain and slot count;
- exact signed integer literal identity (independent math/big normalization);
- lexical binding identity using a scope-truncated binding list and monotonic
  declaration identities, not lowerer's copied name maps;
- left-before-right operand order, exact operation and operand fields, every
  complete source span, every charge and uncharged lifetime checkpoint;
- all guard preflight checkpoints and the selected-arm execution boundaries;
  forward branch records are consumed but their targets are not trusted:
  independently traversing the source branch determines the exact destination
  where control must resume. The matcher validates every target against that
  point, including the common conditional exit;
- historical publication before BESTOW expression and the BESTOW operation
  whose canonical value-publication helper performs the second historical
  check. Entry, return validation, caller capture and lifetime restoration
  continue in the same canonical invocation boundary.

This is verification of correspondence for the existing bounded slice,
not a proof of general optimizer equivalence, independent parser correctness,
or protected/observation-bearing execution. It assumes a fresh checked tree
owned by the research harness; source digest alone cannot certify a mutable
external AST. An independent source check and exact regeneration remain
mandatory for the existing admission route. The partial R.1b structural
audit remains a separate comparator.

## Three distinct preparation lanes

R.1a reconstructs the original three CHECK/lower passes. R.1b retains the
private regenerated plan and thus uses two passes. R.1c single-CHECK is a
**fixed-source shadow experiment only**, not a replacement admission path:
the test fixture's exact regenerated reference is constructed and verified
before timing, held privately, then every timed candidate lowers its fresh
checked source, consumes the independent matcher, and compares the entire
candidate to that exact reference before building executable constants.
No caller-supplied plan is executed. Both the independent match and exact
comparison remain inside the timed path; the one-time reference generation
is explicitly outside it. Without that prequalified exact reference, a
general fresh-source admission would still pay regeneration, so shadow
timing must not be represented as arbitrary-source production performance.

All execution uses the unchanged R.1a evaluator and existing invocation
wrappers. The R.1b differential harness compares structured errors, cause,
spans, metadata, cancellation observations, budget and ordered checkpoints.
The expanded corruption suite challenges valid typed operator substitutions,
literal identity, initialized-slot substitutions, span changes, wrong
forward destinations, omitted charges and historical/lifetime/return
obligations. Reuse tests must still reject stale/modified inputs. Protected
and observation-bearing inputs remain canonical boundary controls.

## Reproduce

Pinned Go 1.26.4, Linux:

    R1_RACE=1 bash tools/benchmarks/runic/r1c/reproduce.sh
    R1C_CPUS=1,3 bash tools/benchmarks/runic/r1c/reproduce.sh

The scratch compiler retains R.1b trace hooks; the only additional frontend
overlay extracts the original semantic-validator body from Check into a
research helper. Check still parses then invokes that same body. This
allows separate parsing, semantic checking of freshly parsed batches,
combined CHECK, lowering of prechecked source, exact regeneration,
independent fidelity match, and constant preparation to be timed. Full
setup is measured without subtracting any phase. Scratch source coordinates
are not a production registry candidate; maintained source and previous
diagnostic artifacts are unchanged.

Amortization uses one setup (for all lanes, inside the timer) and N calls
with the same 32/32 balanced input sequence, same independent arithmetic
oracle and fresh canonical invocation state. Two CPU-pinned sessions,
GOMAXPROCS=1, 100 ms benchmark duration versus R.1b's 40 ms, rotated lane
order reversed between sessions. First block discarded. No other intentional
benchmark/build tasks overlap the timed sessions. Cloud host scheduling
cannot be guaranteed quiet; paired results must be assessed for noise.
No native Fold or production qualification is claimed.

## Iteration research readiness (not implemented)

After independent R.1c review and Creator direction, propose a separate
loop slice limited to ordinary INTEGER locals and comparisons. Canonical
`compiler/canonical_bridge.go` (Iteration case at lines 1107 onward on
ef70e8d) charges instruction entry once and ticks at each guard attempt,
including the terminating false guard and empty-body loops. It evaluates
the guard through canonical control admission and expression/lifetime
checkpoints before executing only the selected body, with a fresh child
scope where required. A returned body propagates directly; ordinary
termination follows the existing convergence/restoration behavior.
`canonical/validate.go` (Iteration at lines 632 onward) statically checks
the BOOLEAN condition and child-scope body but does not establish termination.
The first loop candidate must therefore introduce explicit backwards control,
distinguish reusable slots from fresh logical binding incarnations, and
specify mutation and its commit/refusal ordering before supporting mutable
counters. No hoisting of guard lifetime/authority checks, no budget batching,
no inferred totality. Differential cases should include zero/one/many
iterations, empty-body exhaustion, cancellation and allowance at each guard,
fresh local reuse, overflow before assignment, early return and canonical
protected-path controls. Measure one CHECK plus a single invocation at
multiple iteration counts, separately from prepared execution. No loop
implementation or adoption is authorized by this research note.

## Linux R.1c results

AMD EPYC 9V74 Linux AMD64, Go 1.26.4, PGO off; 420 raw rows including
warmups. Both sessions completed without intentionally overlapping builds.
Host timing remains variable (for example R.1b setup median is slower
than R.1a in session 2 despite fixed allocation reductions); exact
allocation counts and paired directions provide stronger evidence than
absolute times. Four measured blocks/session. No confidence bound or exact
crossover is claimed.

Phase median times (microseconds; each phase independently measured and
not necessarily additive):

| Boundary | CPU 1 | CPU 3 |
|---|---:|---:|
| Parse | 46.647 | 40.568 |
| Validate fresh parsed tree | 4.516 | 5.954 |
| Combined CHECK | 45.429 | 44.782 |
| Lower prechecked tree | 12.708 | 13.773 |
| Exact regeneration incl. CHECK/lower and equality | 102.401 | 90.474 |
| Independent fidelity match (prechecked tree) | 2.995 | 3.652 |
| Prepare constants from verified plan | 0.751 | 0.696 |
| R.1a full preparation | 240.986 | 194.234 |
| R.1b full preparation | 147.512 | 244.296 |
| R.1c shadow preparation | 80.799 | 106.033 |

Fidelity match uses 568 bytes and 7 allocations versus regeneration's
54,832 bytes / 113 allocations. The isolated phase comparison is not an
equivalent admission-cost comparison: the matcher receives a checked tree.
The full shadow lane includes CHECK, lower, independent match, comparison
to the prior exact private reference, and executable preparation.

Full shadow setup versus R.1b: 55.33% median paired time reduction, 8/8
wins; versus R.1a: 61.06%, 8/8. Allocated bytes R.1a / R.1b / R.1c:
165,232 / 110,624 / 56,586. Allocations: 337 / 226 / 122.
R.1c saves 54,038 bytes and 104 allocations over R.1b in this lane.
Reference regeneration outside the timer is not eliminated from the
general admission obligation.

### Single setup plus N invocations

Shadow R.1c versus canonical, paired median shorter time (negative slower):

| N | Session 1 | Session 2 | Across-session paired median | Wins |
|---:|---:|---:|---:|---:|
| 1 | -92.59% | -23.51% | -55.58% | 1/8 |
| 2 | -98.75% | -75.97% | -87.78% | 0/8 |
| 5 | -112.36% | -80.88% | -105.92% | 1/8 |
| 10 | -17.10% | -29.51% | -27.64% | 3/8 |
| 25 | +23.64% | +52.46% | +30.57% | 8/8 |
| 50 | +36.16% | +19.62% | +29.64% | 6/8 |
| 100 | +58.72% | +36.94% | +53.55% | 7/8 |
| 1000 | +55.40% | +61.83% | +56.45% | 8/8 |

25 is the first measured favorable batch in both sessions, but not a
deduced threshold. At 50 and 100 a few blocks still regress. Single
invocation remains slower, even under the prequalified-reference shadow
boundary. No claim about arbitrary manuscripts, loop workloads or
language-wide superiority follows. The evaluator has not been optimized
in R.1c; improvement is preparation efficiency.

### Qualification

Each existing R.1b fixture created through the test preparation helper is
now verified by the independent matcher and evaluated using a candidate
plan gated by an exactly regenerated private reference. The 1,965 prefix
comparisons, 256 concurrent calls, 320 distribution comparisons and all
R.1b boundary/structural tests passed. The new nested fixture matched exact
regeneration on 542 distinct corruptions, plus an operand-order corruption
check and a redirected-branch control admitted by the partial structural
audit but rejected by fidelity. The shadow reference ownership/stale-source
test passed. These are bounded experiments; independent GPT review and
native qualification are still outstanding.

The final scratch canonical, CLI, and compiler full package suites also
passed, as did go vet on those packages. R.0 and H.60/H.61 on the untouched
reference retain their previous separate recorded qualification; the
research overlay is not a new diagnostic-inventory adoption candidate.
Focused R.1 Linux race qualification passed on the final inventory.
