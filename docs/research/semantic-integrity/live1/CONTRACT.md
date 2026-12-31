# LIVE.1 — owned historical telemetry during observation renewal (isolated research)

This candidate is not a maintained or production route. Use `sic
renewal-live-research <manuscript.sic>` only on the isolated research binary.
The existing `sic renewal-preview` route, ordinary `run`, `stream` and both
Runic routes retain their original admission and outputs. No grammar or
observation provider expansion, one-sided decisions, arbitrary external
actions, or longer-running ledger has been added here.

## Two different boundaries

1. **Acceptance:** the same private bounded historical ledger accepts a simulated
   SAY. A single producer owns the canonical executor. In this research route,
   a private mailbox lock orders append, current generation advancement, claim
   and completion. The final lifetime and dependent freshness checks occur
   *after acquiring* the lock, before append. No caller writer receives action
   authority. A stale or cancelled queued acceptance does not append.
2. **Claim:** a consumer takes one accepted record, in monotonic sequence order,
   at an owned handoff. The lifetime and waiting consumer context are checked
   after lock acquisition and again immediately before cursor advance. A
   dependent payload is only supplied if its generation is current and its
   deadline has not passed at the sampled claim instant. An old generation or
   expired record yields metadata only with `claim: retired` or `expired`;
   independent historical events have `claim: independent`. A delivered current
   historical event says `fresh-at-owned-claim`; this is **never** a permission
   to start a job, a live capability, or a guarantee of receiver freshness.
   Cancellation stops all further claims. Explicit lifetime, observation source,
   and normal canonical semantics remain unchanged. Cooperative standard Go
   contexts and platform memory provider are assumed; arbitrary hostile Go
   implementations of context/provider are outside the guarantee.

An independent historical message has a null deadline. Claiming an expired or
retired record consumes its sequence exactly once but preserves the original
accepted event in the report. `Wait()` returns an owned copy of the stable
report after execution, even on cancellation/refusal. There is no replay,
re-authorizing old values, old scope chain, extra payload copy in the queued
mailbox, or acknowledgement-based scheduler coupling. `Next()` can wait for an
available record; the caller's cancellation affects only that wait. The
original run context governs execution and claims. Multiple callers compete
for one cursor; return order across concurrent callers is not guaranteed.
There is no asynchronous publisher worker per event. One goroutine executes
one session. The existing 1,024-event capacity and per-event bound apply even
if no consumer drains records; no new logical charges are introduced. No
physical scheduling/latency or constant-time claim is made.

## CLI wire and its limit

The explicit experimental CLI writes LF-terminated JSON frames *while the
program executes*. A receipt has `kind: historical-simulated-telemetry`, a
one-based sequence, generation, acceptance and claim timestamps, claim status,
nullable deadline, and text only for independent or fresh-at-owned-claim
records. The completed/refused summary has kind `historical-telemetry-summary`
with status, accepted event count, generations and cumulative steps; it does
not repeat payload. The original historical-preview CLI remains available for
the complete ledger. The external CLI stream is not itself the acceptance or
claim boundary; its entire wire is labeled historical telemetry. A consumer
may receive a frame too late even if that frame was fresh at the owned claim.
A partial write or write error aborts the adapter, requests execution
cancellation, and is never retried (already exposed bytes cannot be revoked).
No arbitrary `io.Writer` callback runs inside the mailbox lock or executes
from the canonical evaluator.

A blocked physical writer cannot be forcibly interrupted by this adapter.
It can expose a prefix, or a whole frame, after the claim expires or after
cancellation. An actual externally timed action would need a cooperative
transactional destination capable of validating deadline, cancellation,
and current authority **at its commit point**, with an explicit publication and
failure contract. No generic physical I/O atomicity, exactly-once delivery,
receiver freshness, guaranteed cancellation latency, or rollback is asserted.
The controlled blocked-writer and cancellation tests demonstrate this limit
rather than obscure it with a worker timeout. The bounded executor can finish
or cancel independently of blocked historical output, and its report remains
available through the session API; the synchronous adapter cannot exit until
that writer returns. Execution also inherits existing cooperative host-provider
and lifetime limitations. This is not general live effect support.
