# H.2.9 - Invocation convergence

## Creator-directed research closure

Return to architectural unification, as directed on 2026-12-11.
The eager storage implementation remains the convergence foundation.
Preserve the following isolated research revisions:

- Copy-on-write: d902cca4e2ce4a2a9749347e8eb8cf6e0b9b7a3f
  Native evidence: SIC-H28-DEFERRED.6PFRfX.txt
  SHA256: ad5adc58f314d177c0f794f01669e39b5fd96c8edebbe06806b94ae5257563b1
- Sparse overlay: f84d638a00044019b13de4169ddc1bbdf8245111
  Native evidence: SIC-H28-SPARSE.HSeTQV.txt
  SHA256: 217a5379b3993cae5888aeb8db73f33e3f55f4e399da945ae3fda61c60c5d404

Neither research architecture is adopted. Defer further optimization to
the pre-release Optimization and Comparative Excellence gate.

## Binding lifetime convergence

Historical owned WORK uses one ephemeralScope against one environment.
Canonical lifetime scopes can restore bindings in several lexical
environments. Both already share exact predecessor capture/restoration.
Unify the ledger by storage identity, not by grammar or frame identity.
Preserve first capture, exact payload, marker existence, and cleanup
before outcome propagation or OMEN recovery. Retain existing defer sites.
Borrowed historical blocks continue sharing their enclosing scope.
Do not conflate cancellation, ownership, or binding restoration.
No grammar changes. No new executor. No new optimization campaign.

## Remaining sequence

H.2.9a binding lifetime orchestration; H.2.9b ownership and cancellation;
H.2.10 broad-context contract; H.2.11 common WORK responsibilities;
H.2.12 integrated qualification and adoption. Then H.3-H.7 and Gate I.
These are proposed increments, not completed milestones.

## H.2.9a native qualification

Candidate 458a9578eee2a122c307cc76782e2326da6cae90 passed native
formatting, compilation, 80 targeted lifetime test executions, integrated
regression, complete regression and vet.
Report: SIC-H29-LIFETIME.MnfojJ.txt
SHA256: ed0d3271b03d30619c5adcd29eb856f0c17306405397ab18f115293b52b59727
Independent reviewer Claude reports full race-enabled suite and vet pass
at this tip; raw independent logs have not been independently inspected.

## H.2.9b ownership and cancellation reconciliation

Existing primitives already converge: claimCoreOwnership,
releaseCoreOwnership, coreOwnershipComplete and executionLifetime.err.
Do not introduce a redundant abstraction solely to rename these rules.
Existing historical tests explicitly require a sequential called WORK
to release a caller-owned CORE (including expression invocation and WEAVE).
Canonical tests explicitly reject ordinary WORK ownership inheritance.
Preserve both policies pending a Creator-ratified explicit ownership
delegation contract. DRAWING UPON transfers data, not ownership.
Fresh CHAMBER, CHOIR and request boundaries retain their existing isolation.
Host cancellation remains inherited where currently supplied; fresh
ownership does not create a new host cancellation lifetime.
Maintain existing error precedence and restoration boundaries. No
automatic CORE release on binding restoration or cancellation.

## Independent review obligations before adoption

Claude reported a protected-control-flow disclosure reproducer at
458a957: a drawn INVISIBLE integer controls a branch returning public
literal TEXT. Direct protection checks are not comprehensive information
flow control. The behavior predates DRAWING UPON but extends across calls.
Current guarantees must be described narrowly; governed confidentiality
is a proposed direction, not a ratified or implemented guarantee.
Require Creator decision on protection contract before stack adoption;
track expression/control dependencies in H.3 and governance in H.5.
Preserve the existing observation freshness defect (reported 132 expired
responses accepted over 33 trials) as an elevated correctness obligation.
Do not conflate freshness with confidentiality.
Require independent combined-diff review from cb0e5f2 through the final
adoption candidate, not just isolated commits. General-purpose language
is intended scope, not demonstrated comparative superiority.
