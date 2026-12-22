# R.2b readiness — proposed loop lowering, not yet implemented

Pinned canonical source: ef70e8da56827e913befd8228362f090f64dc88d.

| Source | Required representation |
|---|---|
| compiler/canonical_bridge.go: instruction entry | one charge per entry, outside backward edge |
| compiler/canonical_bridge.go: Iteration | charge every guard attempt, even false or empty body |
| compiler/canonical_control_admission.go: evaluateCanonicalControl | control lifetime poll at iteration span, expression admission poll at root span, then expression charges in evaluation order |
| compiler/canonical_observation_control.go: markObservationDestinations | no-op only under the proven ordinary non-observation subset; no protected/observed input or external effect |
| compiler/canonical_loop_frame.go: canonicalLoopNeedsFrame | new logical scope per iteration when declarations can exist; pure mutation bodies share enclosing destinations |
| compiler/computed_mutation.go: publishComputedMutation | distinct uncharged lifetime checkpoint and commit only after successful evaluation |
| canonical/validate.go: Iteration | BOOLEAN guard and child lexical scope; no inferred termination |

Proposed control-flow shape: entry charge → guard-attempt charge → control poll →
root poll → typed comparison → false exit or body → destroy each body's lexical
incarnations → backward edge to guard-attempt charge. The entry charge is not
inside the back edge. Early BESTOW abandons all private invocation storage
through the existing return and lifetime boundary.

The independent source matcher must compute the backward target from its own
cursor (not follow untrusted targets) and independently verify scope-exit slot
ranges. Static declaration IDs may be reused per iteration, but live instances
must be initialized only upon a successful establishment; expired local slots
cannot be read by the next guard or a sibling scope. No loop or iteration count
is assumed finite: the canonical budget and cancellation remain authoritative.

R.1c's forward-only flow audit must not be relabeled as a loop verifier.
R.2b should retain exact regeneration and separately verify bounded
control-flow correspondence. R.2c should test mutations of backward targets
to the instruction-entry charge, body start, guard expression and after the
guard-attempt charge; each must be refused before execution. Also test
fresh-local/ancestor mutation, early return, nested conditional branches,
empty-body exhaustion, resource vs cancellation precedence and the exact
terminating false guard. Add generated structures and independent expected
arithmetic results. Performance tests must distinguish prepared invocation
from full fresh canonical checking vs full Runic exact-regeneration admission.
Fixed-source shadow is a separate lane, not an arbitrary-source claim.
