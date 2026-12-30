# APP.4: bounded resource monitoring acceptance

This is an application specimen for the isolated FRESH.7 candidate, not a
maintained SIC feature. It does not launch, stop, or allocate any actual
processes or memory. It reports simulated START/DEFER recommendations only.

The application begins with a measured memory sample. It waits six seconds
(the current built-in numeric observation policy has a five-second age
limit), then explicitly summons an independent observation scope and
uses that generation's measured available memory for a recommendation.
It repeats three times. The ordinary loop counter and threshold are not
derived from an observation. The recommendation occurs in balanced
decision branches with a fixed SAY in each branch.

The manuscript contains the entire application logic; Python and Go test
overlays are **qualification infrastructure**, not a runtime requirement.
The candidate qualification exercised the direct entry point:

```sh
sic renewal-preview monitor.sic
```

The candidate explicitly owns historical simulated SAY records. A result is
not a live authorization, and displaying a historical record after expiry
does not revive it. The monitor is not an interactive daemon: it is a
finite acceptance application that evaluates each decision at its qualified
record-acceptance boundary and returns the historical ledger. A real
external action requires separately qualified cancellation, host I/O
failure, publication, and authority semantics.

## Configuration

Edit the ordinary constants in MAIN:

- threshold: available memory in KiB; START only when the new reading is
  strictly greater than it; equality DEFERs.
- loop limit: number of subsequent independently acquired samples.
- AWAIT interval: six seconds here to intentionally exceed the present
  five-second policy. One-second and zero-delay controls are qualified as
  separate cases; neither requires prior observations to have expired.

Only the supported built-in numeric provider is used. No arbitrary
filesystem permissions, arbitrary host sensors, networking, or cross-sample
trend analysis is claimed. The earlier reading is displayed while
authorized but never consulted to make a new decision.

## Acceptance criteria

- Default canonical and existing Runic routes remain separate; an explicit
  renewal invocation is not implicitly enabled on ordinary execution.
- Existing maintained CHECK rejects the new clause. Removing it produces
  an ordinary call that refuses on expired data without a recommendation.
- The candidate's actual CHECK accepts the qualified manuscript and rejects
  an old-name reference, observed duration, unbalanced branch, non-total
  division, and absent reacquisition in the supported profile.
- The actual CLI and built-in measured memory provider produce independent
  generations after both 6-second and 1-second waits. A reading and its
  corresponding recommendation are accepted before the same deadline.
- A deterministic provider supplies distinct inputs including equality;
  actual output agrees with an independent mathematical decision oracle.
- Repetition retains old accepted historical records, never old authority.
  Concurrent or failed/cancelled acquisition cannot manufacture another
  recommendation or a completion record.
- The logical schedule, bounded storage, cancellation, and final completion
  agree with the exact FRESH.7 candidate contract, without resetting budget.

The Fold qualification procedure must authenticate the exact candidate
tree and use Go 1.26.4, android/arm64. Until the physical Fold procedure
runs, the physical result is pending.
