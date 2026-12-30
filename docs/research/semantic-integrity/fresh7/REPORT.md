# FRESH.7 — explicit, bounded observation renewal preview

## Disposition and identities

Isolated candidate for independent review and physical Fold qualification.
No production/main merge, real external action, automatic dispatch, AI
trial or skill distribution is part of this work.

- Maintained parent `540cd017fc7090c27f6e1944537b5027230982f7`,
  tree `706d4c36c212d0002a614fd42e2e71036c7d95f9`.
- Research predecessor FRESH.6 `ac435f097ed3a7ac944feeb68dc56a94844aa925`.
- Candidate `229fe5355a949979c978a0a75f1ca82d2d4b6184`,
  tree `603e2c2d16d5d411e0c0fc5240f478191e3bf5af`.
- Exact patch SHA-256 `9655bb85b8f970712695c9ffd392c68aa7c34b521954269914ba4a678ea652f1`.
- 22 changed paths; exact inventory supplied.
- Pre-rebind snapshot `f4a3574492bc4b152bcf72f513226e5a5dda77c0`,
  tree `e8879a349eb7a24ae7e053905b11314614f6ab7c`.
  These are local deterministic Git identities, not public commits.
  Reconstruct via the two patches and explicit metadata in reproduce.sh.

The cloud executor rolled back while the full-package race run was in
progress, losing its local evidence and exact source checkout. The
provisional patch survived. The final candidate and prebind source were
reconstructed from recorded implementation steps; both commit/tree
identities and both patch SHA-256 values matched the original exactly.
The exact source is separately preserved in a durable private archive.
Qualification evidence in this packet is from fresh replays after recovery,
not fabricated reconstruction of missing logs. The pre-rollback focused
ordinary and focused race runs, full ordinary H7/H68 pre-race gates, all
eleven mutant controls, AIC parity and supplemental tests had passed.
A prior full race result was not observed and cannot be asserted. The
current recorded race standing is stated in the evidence inventory.

## Delivered implementation

Actual contextual parser/CHECK syntax marks each invocation site:

```sic
SUMMON WORK Reassess
    WITH SIGIL threshold
    RENEWING OBSERVATIONS
```

Candidate-only explicit `sic renewal-preview manuscript.sic` CLI and
host API use existing canonical execution machinery for expressions,
WORK frames, arithmetic, accounting, observation provider and lifetime.
The bounded MAIN scheduler separately qualifies direct renewal sites
and independent loops. An ordinary site to the same WORK reuses the
existing scope, and refuses if it expired. No implicit renewal.
Ordinary canonical, stream and both Runic routes refuse renewal-bearing
manuscripts before execution, not silently reinterpret or fall back.
Non-renewal syntax is unchanged. Contextual words are not globally
reserved. CHECK performs normal validation followed by the bounded
profile check, reports retired-name use before acquisition, and
conservatively rejects aliases/possible loop retirement without
embedding source identifier payload in retirement errors.

MAIN permits one initial memory observation, INTEGER bindings, total
discarded arithmetic, simulated SAY, independent AWAIT and bounded loops
with independently controlled mutation. Targets begin with ordinary
OBSERVE "memory.available", take ordinary INTEGER parameters and return
nothing. No protected, sealed, contextual, TO ALTER, lifetime, capture,
nested loop or external effects. Admitted data-dependent operations
are total in the supported domain: atomic integers, x+0, x-x, quotient
by nonzero literal, bounded literal prefix or suffix to INTEGER TEXT,
and simple pairwise INTEGER comparisons. Arbitrary overflow-prone
operations and variable divisors are excluded. Two-way decisions require
OTHERWISE and equal action count and per-action logical charges. This
blocks tested budget-derived differences in later successful
continuation; it is not a general proof of failure or timing
noninterference.

The scope is derived directly from the original host lifetime, not a
chain of retired contexts. Cumulative canonical logical charges and
cancellation are preserved. Root observed entries are discarded at
renewal and static retirement cannot be undone by equal payload or a
new measurement. Successful total operations and qualified target
completion restore only predecessor reachability/control marks, not
blanket discharge of historical or unresolved caller obligations.
There is no retained old-frame list.

## Historical simulated actions — not live external effects

SAY events in the candidate preview are accepted into a private in-memory
ledger. The report is explicitly historical-simulated-actions, with
generation, accepted time and original deadline (null for independent
MAIN SAY). Freshness and cancellation are rechecked immediately at the
simulated acceptance boundary. No external writer, callback, remote
action or real actuator decides whether a simulated action succeeds.
Earlier accepted events remain historical records after refusal and
cannot confer later authority. A target invocation is not an atomic
transaction; accepted prefix events are retained if a later action fails.

The CLI writes the historical report after computation or refusal, not
a fresh recommendation or instruction to act. A failed report writer
can write a prefix; no arbitrary external writer atomicity, timing or
freshness guarantee is claimed. A blocked host file open/read or report
write cannot be guaranteed interruptible by context; cooperative
provider/lifetime checkpoints and normal signal handling apply. Regular
file path checking is not adversarial host-filesystem race protection.
AWAIT preserves the normal representable duration range; logical budget
does not impose a wall-clock deadline. The host must cancel excessive
waits. Generation count describes assigned scopes, so an early failure
may precede acquisition in an assigned generation.

Limits: 1 MiB source, canonical 1,000,000 cumulative logical charges,
unchanged 5-second maximum observation age, 1,024 historical action
slots, each a fixed worst-case text bound (4,096 literal bytes plus
largest signed INTEGER rendering). A two-action-per-sample monitor
may stop after approximately 511 complete renewals, depending on other
events. The action cap is independent of chosen payload and does not
cap renewal count: the supplemental no-action witness reached 1,300
renewals and one event. This is **not** an arbitrary indefinite daemon.
Physical timing, branch-specific diagnostics/refusal source positions,
host scheduling and memory exhaustion, comparison of new and retired
readings, arbitrary providers, general state, and real external action
publication remain outside the result.

## Focused qualification

Go 1.26.4 Linux AMD64, existing canonical accounting.

| Gate | Result |
|---|---|
| Platform memory, three actual six-second waits | 4 acquired generations, 97 steps, 8 accepted events |
| Independent source-schedule budget cutoffs | 98/98 (reads, events, generations and charges) |
| Changed-reading pairs | 75 tested successful pairs |
| Pre-input profile negatives | 19 refusals, no acquisition or event |
| Mixed ordinary and renewing sites | 2 reads, 2 generations, 5 events, 53 steps |
| Ordinary expired site vs renewal | ordinary refuses, renewal reacquires |
| Signed full-domain totality | +/-65,536-bit maximum, quotient -1, x-x, x+0, suffix |
| Action-boundary cancellation and expiry | both refused, accepted historical prefix retained |
| Beyond former 64-renewal cap | 70 renewals, 71 generations, 142 events, 1,839 steps |
| Historical event capacity | stops at 1,024 accepted slots; 513 scopes assigned/acquired |
| Concurrent isolated evaluations | 32 independent |
| Provider failure | refuses with 3 historical events, no retry |
| Contextual word compatibility | ordinary identifiers, lower/multiline phrase, malformed variants |
| Default/stream/Runic isolation | all refuse explicit renewal-bearing manuscripts before effects |
| Supplemental independent SAY while expired | 3 loop iterations, no stale authority |
| Supplemental no-action long renewal | 1,300 renewals; 1,301 scopes, 1 event |
| Supplemental opposite decision budget pairs | 294 paired prefix controls |
| Supplemental changed-sample pairs | 1,024 deterministic seeded pairs |
| Planted faults | 11/11 detected compiling test failures, zero invalid/compile/panic cases |

Supplemental controls modify only test source through an overlay, never
production tree. Prefix oracle is independent arithmetic for a fixed
monitor schedule, not a proof of arbitrary program semantics. Mutation
controls are deliberately selected (per-site clause, retirement,
balanced branches, nonzero divisor, route gate, implicit/missing
renewal, cumulative budget reset, event cap, final cancellation and
expiry omissions), not exhaustive mutation coverage.

AIC: 118 exact static CLI comparisons (40 pass, 78 refuse), 57 malformed,
stale and unsupported controls, 175 schema rows plus 6 negatives.
Historical 165 process rows reconcile as a multiset with the three
rebound capability identity fields removed. Diagnostic identities 53,
static identities 31, source fingerprints 32, AIC authority files 116.
AIC remains static and never executes a renewal action.

## Full regression and race standing

Recovered exact-tree H7/H68 normal qualification passed (all five packages,
compiler 80.542s; full vet/build; H66 12 process controls; H7 CPU 1/4;
21 named decoys rejected). Focused race passed in 23.842s and independent
ordinary/race oracles both passed. Full Linux all-package race replay separately passed on the same exact
tree using go test -race -p=1 -count=1 -timeout=25m ./...; compiler
169.124s, all five packages PASS. H7 is explicitly logged race=0 and
the full race result is separately archived, not labeled as H7 race=1.
Eleven mutation controls were re-executed and all caught. Raw evidence
preserved after recovery.

## Reproduce

Use reproduce.sh with a repository containing the exact maintained base
and an unused output directory. It authenticates the packet, reconstructs
the prebind and candidate trees/commits, then executes focused checks,
the independent oracle, supplemental controls, H7/H68, vet/build and AIC
parity. Linux runs race and eleven mutation controls; Android explicitly
does not request race or mutation overlays. Optional schema validation
runs when jsonschema is installed. The deterministic AIC result bytes are
hash checked; timings and actual memory samples are not cross-platform
identity claims. The wrapper itself is not independently executed in full.
Physical Fold qualification remains pending; no performance or general
production-readiness claim.
