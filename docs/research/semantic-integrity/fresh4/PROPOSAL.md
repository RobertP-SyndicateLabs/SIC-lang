# FRESH.4 — Explicit, independently admitted observation renewal
Draft design proposal; prepared against maintained main
a8fd37749dd1f7df0f99e358e2850cccac679116
(tree 90cb3393cb15289052637a03b17c47db6ff28e4f).

## Problem and implementation boundary

The maintained observation scope accepts one acquisition epoch, with a
five-second maximum age. Ordinary OBSERVE uses observationScope.valueFor,
which checks scope freshness; it does not invoke generationValueFor.
The latter already implements synchronized generation replacement but is an
internal candidate path. Wiring it into OBSERVE is insufficient:
canonicalExecutor.observation accumulates the earliest historical deadline,
including observations discarded from the ordinary store. Publication still
checks historical and current-scope freshness independently. A new reading
cannot make the old history fresh.

FRESH.3 demonstrated resumption of a nonempty checked MAIN after a
host-owned cut with an independent ordinary INTEGER binding. It explicitly
refused the following SAY because old historical authority remained. It
did not permit use of a new observation in source-level computation,
discharge historical metadata, or implement a general continuation.
This is why merely permitting a second OBSERVE will not solve the issue.

## Proposed semantic distinction

1. Continuing pure computation does not imply permission to publish.
2. Refreshing acquisition does not refresh values, control decisions,
   or authority that came from the old acquisition.
3. A newly authorized isolated computational undertaking may consume a new
   observation and publish under its *own* valid observation scope,
   only if no old observation or old-dependent control/effect determines
   what it computes or publishes. The prior historical obligations remain
   binding on the original undertaking; no stale metadata is deleted,
   altered, or retrospectively discharged.
4. Renewal is explicit, bounded and independently checked. It is not an
   implicit retry of failed provider reads, stale actions, or potentially
   irreversible effects. No altered meaning for existing manuscripts.

The first useful target is a process that can perform ordinary setup,
let an old sample expire, obtain another sample within an explicitly
admitted isolated observation region, make a new decision solely from the
new sample and independent inputs, and publish that decision *inside*
the new region. Old-epoch values and results cannot enter this region.
The parent cannot treat the new region's result as a renewed parent value.
This differs from restarting the entire process and from editing the
historical gate. No new public grammar is fixed by this proposal;
the initial test-facing API should use an explicit host-owned admission
operation and actual canonical instructions.

## Minimal implementation-led candidate

A. Prove a straight-line boundary for a checked ordinary MAIN and a
single isolated named WORK: actual parsed AST, fixed supported shapes,
no dynamic reachability from observation-dependent conditionals,
no CHOIR, ALTAR, active OMEN, contextual/temporary/protected storage,
pending output, or restoration. Read and validate the whole accessible
live frame, not only the certificate's named bindings. Reject unknown
forms. Only ordinary immutable INTEGER or TEXT inputs without metadata
may cross; verify static origin and live ownership independently.
Initially no explicit observable effects before the cut. Retain retired
generation IDs and immutable original history in the parent.

B. Bind the cut to exact checked source, checked AST, owner invocation,
call/site identity, current PC, actual frame and relevant live values,
provider and authorized provenance, generation, live lifetime and
monotonic time, step allowance and consumed steps. Verify under a
serialized transition. The cut is single-use; generation IDs never wrap.
Expired successfully acquired snapshots only. Cancellation/provider
failure/unknown acquisition cannot be laundered into a new generation.

C. Create a new independently admitted observation scope and executor for
the isolated undertaking with the same host authority and inherited
lifetime; do not mutate or clear the parent's observation metadata.
Use maintained acquisition, arithmetic, evaluation, observation-dependent
control and publication gate. Resources are shared cumulatively,
including both attempts; never replenish a logical budget or extend
the host lifetime. Every new effect remains subject to the new original
deadline, including expiry during acquisition and output preparation.
No partial success or stale result leakage. Start with one controlled
final simulated decision, and no externally effectful actions.

D. Keep the maintained source path unchanged until project Creator approves
the exact public grammar and semantics, independent qualification,
Linux race, and physical Fold. Implement the first isolated candidate
as actual canonical execution, not a Python-only abstract demonstration.
The candidate must include a source-level fresh OBSERVE and a governed
publication, distinguishing it from FRESH.3. A proof of independent
inputs is required before any history-policy migration.

## Acceptance matrix

| Case | Required outcome |
| --- | --- |
| Maintained old sample, six-second wait, no renewal | C1-R020, no decision publication |
| Maintained fresh sample, one-second wait | Existing accepted decision |
| Admitted explicit renewal after original expiry | New provider measurement determines decision and still-fresh publication |
| Same numerical value in two different generations | Old identity/deadline remains retired; new sample is distinguishable |
| New reading changes high to low or low to high | Decision follows only new reading |
| Old value directly retained, copied, embedded or passed as argument | Refuse cut; no acquisition or publication |
| Old value determines branch, loop exit, call path, or failure | Refuse cut, even if the value is discarded |
| Earlier effect or pending output can influence the new action | Refuse cut until independently modeled; no repeat |
| Original parent subsequently attempts old-value or mixed publication | Original historical C1-R020 preserved |
| Fresh re-read prior to expiry | Existing generation semantics retained or explicit refusal; never duplicate acquisition silently |
| Provider failure, cancellation, invalid time/generation, incomplete prior acquisition | Refuse; no silent retry |
| Cancel before / during / after acquisition and at publication | No new decision on observed cancellation; no rolled-back committed effects |
| Insufficient remaining budget or intermediate numerical ceiling | Existing governed refusal precedence; cumulative accounting |
| Two concurrent contenders for same cut | At most one authorized transition; no replay |
| Mutate source, PC, dependencies, owner, lifetime, generation, or resource proof | Refuse |
| Existing conformance/AI static checks and explicit Runic routes | Unchanged except any separately qualified capability manifest rebinding |

Use synthetic measured/simulated host fixtures, deterministic accounting
and independent outcome oracle; natural monotonic expiry witness and
actual CLI demonstration later. Negative tests must prove that removing
old-control, old-value, historical publication, cancellation or budget
guards is detected. Full regression and Linux race separate from
physical ARM64 correctness. No performance claim.

## Subsequent expansion (not part of first candidate)

General ordinary collections/dependency graphs, multiple live bindings,
loops/calls and effectful transactions need separate admission coverage.
Configurable source-specific freshness budgets and external data
provenance need a dedicated language contract. Runic should adopt the
same semantics and independent qualification when it can legitimately
handle these observation/effect domains. No automatic execution selection
and no live AI preference trials.

This is an implementation direction, not a claim that recovery is
available in maintained SIC today.
