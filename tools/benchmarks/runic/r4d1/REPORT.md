# R.4d.1 — Explicit conditional preparation reuse and lease lifecycle

**Disposition: bounded explicit lifecycle API correctness-qualified within
the tested Runic subset. Performance-neutral/mixed against the existing
explicit prepared-handle API; preserve research, no production adoption.**
This is not a novel claim that reuse is faster than re-admission. The
maintained Runic preview and R.4c.4 already support reusing an explicitly
prepared WORK. The new experiment adds lifecycle/identity management and
measures its cost. No automatic cache, strategy selection, native lowering,
language restriction, grammar change or maintained-source change.

Pinned research `53ad8c6da465849d6908f65bc61ec2f9c1a097a0`; maintained
Integration I `e8c118f2e8ffba2c1f664214bd94b00d08883cb2`; immutable
conditional explicit-slot R.4c.4 `5f8ac0350dc000e0e49c982abc4118a8469951d2`.
No R.4c.5/R.4c.6/R.4c.7 mechanism is combined. All additions are
scratch test-overlay code and evidence.

## Semantics and ownership

The private research registry is an allocation-local, caller-created scope.
It has a fixed entry array, an exact owned key payload budget and an active
lease cap, all chosen explicitly. The prototype ceilings are 64 entries,
1 MiB per identity, 4 MiB total logical key payload and 128 active leases.
They constrain the **optional reuse API**, not valid SIC manuscripts or
the language admitted by the ordinary route. They are not a hard heap/RSS
bound: checked trees/verified plans, temporaries, Go allocator classes and
active evaluator state add physical memory overhead. Full source admission
is serial under the scope mutex; at most one new plan constructed per
scope at a time. Active invocation runs outside the mutex.

Identity is the exact source string, source/file label, selected case-sensitive
WORK and entire proof-domain sequence (all finite/infinite flags and
endpoints). SHA-256 is a prefilter only; a matching digest never bypasses
full byte and field equality. Domain arity and no-proof identities remain
distinct where their sequences differ (nil and empty sequences represent
the same zero-length premise). The source/label/name strings and domain
sequence are cloned before admission; no caller arrays/substrings are
retained. Caller must not concurrently mutate their input domain during a
method call, as with other Go slice APIs. The immutable private R.4c.4
plan, actual verified record/private operands, normal and proof-bearing
routes, and finite guard remain unchanged. Register executes frozen complete
CHECK, lowering, independent source regeneration/structural/slot/proof
checks and installation; it additionally binds actual plan source digest,
WORK, file label and actual finite guard bounds to the exact owned key.
An unknown, rejected or unproved finite premise does not authorize
specialization; existing generic exact fallback remains available. A new
source edit or different domain requires a separately requested admission.
Failures before registration do not consume capacity or generation.

- `register`: explicit full admission; duplicate exact identity refuses.
- `lookup`: explicit check of the complete identity, no implicit admission,
  fallback, replacement or eviction.
- `invoke`: privately scoped handle (registry owner pointer, slot, nonzero
  nonwrapping generation). Pins only a live matching entry. Sets no new
  logical charge, poll, mutation, diagnostic or effect. Calls the already
  admitted plan with the original context, typed invocation argument parsing,
  budget, guard and exact result/refusal semantics. Fresh invocation state
  remains independent. Host stale/foreign/capacity refusals are distinct
  from language refusal; no language invocation starts on those paths.
- `invalidate`: explicit revocation, no implicit eviction/re-admission.
  The pin and invalidate lock order defines the linearization. An already
  pinned invocation may finish or be refused by its own cancellation or
  budget; revocation is not cancellation/rollback. New lookup and pins
  reject a revoked handle before any evaluation/poll. The retained entry
  and key bytes remain charged until the final active lease returns, even
  if another slot is vacant. Generation never wraps; stale tokens cannot
  name a later replacement.

This is a bounded ownership protocol, not an authentication system for hostile
code in the same Go package. The registry instance itself constitutes the
explicit authority scope; passing the registry and handle is delegated
authority. There is no cross-scope lookup or handle invocation. External
file changes are **not** observed automatically: a handle names the original
immutable manuscript snapshot, not a mutable file's latest contents. To
replace a manuscript, the owner explicitly revokes old handles and requests
the new identity. No filesystem watcher, persisted authority, global token,
serialization or cache eviction policy is attempted.

## Correctness and independent evidence

- Frozen R.4c.4 suite replays 28,945 historical and 4,096 boundary prefix/API
  cases across four routes; 230,952 concrete PCs and 9,933 specialized
  arithmetic visits; 152 adversarial controls and independent math oracle.
- New actual register/lookup/private-pin/lease invocation path compared
  against canonical fingerprints and API result/refusal/poll counts over
  the full same 60-fixture/33,041 historical+boundary cases, including
  65,536-bit boundaries and outside-domain exact fallback. These reuse
  corpus counts are repeated comparisons of the historical inputs, not
  additional unique programs or broader language coverage.
- Seventeen targeted identity/stale/foreign controls reject exact source
  change with matching synthetic digest, source label, WORK domain mismatch,
  foreign scope, forged generation and invalid slots. Separate tests admit
  two WORKs within one manuscript and distinguish nil, unknown, zero point,
  overflow/no-proof and broad finite domains. Caller domain mutation does
  not modify private identity or guard. Invalid admission diagnostic matches
  reference, exact source label retained on sourced failures. Capacity,
  active limit, nonwrapping generation, replacement and generic fallback
  pass. Adversarial digest prefilter alteration is an internal test-only
  witness, not a claim of actual SHA-256 collision.
- Deterministic channel handshake holds the first API context poll after a
  successful pin. The owner invalidates while it is blocked. New lookup and
  invoke refuse, and the byte capacity remains charged even with a vacant
  slot. Existing invocation returns correctly, then final release clears
  the entry. All stale API checks observe zero execution polls.
- 128 concurrent shared lookup/invoke tests; 128 racing old-generation
  calls across 16 invalidation/replacement cycles. Live sourced cancellation
  from actual context: 12/12 inside and 12/12 outside on the new lane, both
  regular and race. Frozen reference's regular live witness outside domain
  was 10/12; no claim of a scheduler-independent probability.
- Full ordinary regression and vet pass; diagnostic regeneration preserves
  53 identities (only three extra scratch evaluator references). Focused
  Linux race passes at GOMAXPROCS=2. Separate instrumented copy reproduces
  28,945 ordered trace prefixes for frozen four routes and 28,945 for the
  additional actual registry lease (mask ffffffe). CLQ 6,157 exact last-
  committed witnesses per route, frozen four and new one. The instrumented
  copy is never benchmarked.
- Four negative controls: guard omission produces wrapped
  -9223372036854775797 instead of exact -27670116110564327413; removing
  exact source-byte comparison admits synthetic digest conflict; omitting
  exact domain equality admits a different proof premise; omitting the
  stale generation comparison makes a stale invocation reach the private
  release assertion ("R4d1 invalid release") instead of refusing before
  execution. Each deliberate defect is detected. The initial generation
  witness is preserved separately; the expected negative script wording
  was adjusted to match the actual panic, then repeated. No candidate
  logic changed. Both ordinary candidate source and guarded evaluator
  restored before the benchmark.

Environment replaced once before completion during race build. Regular
qualification, diagnostics, full suite (compiler 38.410s) and vet were
already checkpointed. Restored exact source/guard hashes and generated
diagnostic metadata against pinned inputs, verified complete saved logs,
and finished missing race (compiler 21.996s), negative, trace and CLQ
gates. No completed timing had been run before recovery. Subsequent
measurement sessions carry independent host/CPU/executable stamps, and
the identical benchmark hash was preserved for all of them.

## Measurements

Linux AMD64, Go 1.26.4, PGO off, GOMAXPROCS=1 for timed sessions, CPU
affinities 0 and 1, balanced rotation/reversal and block-zero warmup
exclusion. Correctness used GOMAXPROCS=2. Benchmark SHA-256
`43030f364c63b9d3005f06e36443d1a7d5927929862ad81a6b3db2023ad1dd5e`.
2,432 B.Loop observations plus 36 fixed invalidation probes = 2,468 total
timing records (2,104 retained). 36 separate forced-GC heap observations.
Primary prepared panel includes empty, 512 and 10k internal iterations;
actual batch panel is 512 internal iterations, with N = actual invocations
1/4/16/64, four shapes (counter/dense/nested/wide-out). Each measured
batch includes one fresh registration/lookup/invalidation plus invocation
sequence for lease lanes, one explicit prior preparation in prepared D,
or new full prep per invocation on fresh D. Every result is checked against
an independent canonical result. Prepared panel reuses pre-admitted plan
or handle and times only invocation/optional exact-key lookup. Both D and
lease have identical-code controls. Ratios are medians within paired
session/block, >1 favors denominator; aggregate values are medians of
cell medians. No control division or unsupported causal speed attribution.

| Panel | D/lease | D-noise/lease | D/D-noise | Lease/lease-noise |
|---|---:|---:|---:|---:|
| Prepared | 1.0003 | 1.0218 | 0.9953 | 1.0144 |
| Actual admission + N | 1.0019 | 1.0060 | 1.0072 | 1.0000 |

Prepared 62/120 paired victories against D, 68/120 against D-noise; only
three of 12 cells favor lease against both controls in both sessions.
Batch 96/192 against D and 95/192 against D-noise, only one of 16 cells
favors lease against both controls in both sessions. No general speed
advantage against the existing explicit prepared API. At n=0 counter
D/lease 0.903 (median individual 1.36/1.48 us); nested 0.968. At 10k
nested apparent prepared ratio 1.203; D and D-noise differ and lease has
no changed execution algorithm. Treat large apparent improvements as
host/run variability, not new execution efficiency. Timed same-code
probe differences reinforce caution.

Actual batch throughput relative to fresh R.4c.4 repeated admissions:

| Shape | N | Fresh D / lease | Fresh D / existing prepared D | Existing prepared D / lease |
|---|---:|---:|---:|---:|
| Counter | 1 | 1.079 | .980 | .991 |
| Counter | 4 | 1.773 | 1.803 | 1.013 |
| Counter | 16 | 2.362 | 2.267 | 1.053 |
| Counter | 64 | 2.556 | 2.624 | 1.015 |
| Dense | 64 | 2.531 | 2.582 | .982 |
| Nested | 64 | 1.681 | 1.665 | .983 |
| Wide-out | 64 | 1.728 | 1.679 | 1.027 |

Across all 16 cells, median fresh D/lease 1.6584 (171/192 pairs) and
fresh D/existing prepared D 1.6417 (167/192) demonstrate the value already
available from **one explicit successful preparation and reuse**. They
do not establish new economics from the registry. Lease/on-per-invocation
lookup lane ratios .9599 prepared and .9973 batch, noisy; lookup's extra
allocations are consistent. On the empty workloads lease invocation
allocation bytes/accounting exactly match direct D; lookup-each adds one
source-sized allocation (288–576 B, or 352 B wide-out), due to conversion
for SHA-256 in this implementation. Each batch lease adds eight allocation
events and about 1.18–2.03 KiB over one-admission direct D; per-call lookup
adds an additional allocation per invocation. Do not confuse Go cumulative
allocation traffic with retained heap or peak RSS.

### Component overhead

| Two key shapes | Counter (282 source bytes) | Nested (535 source bytes) |
|---|---:|---:|
| Exact lookup (same key) | 498 ns | 783 ns |
| Identical-code lookup | 455 ns | 781 ns |
| Cloned equal key | 425 ns | 759 ns |
| Source miss | 446 ns | 726 ns |
| Domain miss | 424 ns | 771 ns |
| Synthetic digest-match source miss | 463 ns | 802 ns |
| Pin and release | 19.6 ns | 18.8 ns |
| Stale invoke refusal (no eval) | 17.4 ns | 16.8 ns |

Lookup allocates 288/576 B even on hits; pin/release and stale rejection
allocate zero. False hash-prefilter witness uses private test metadata,
not a real digest collision: this timing case differs in source length
and is not an upper bound for equal-length mismatch. Only one-entry
component lookup measured; no general scaling or contention claim.
The full register/invalidate component includes a new registry, full
admission and revocation. Counter allocated bytes 114,134 (547 events)
direct vs 115,022 (554) register/invalidate; nested 369,748 (1,600)
vs 371,212 (1,607). Elapsed pairs mixed: D/register-invalidate 1.054
counter and .998 nested; controls 1.124 and .905. Revocation isolated
fixed 16-handle probes median 41.3 ns each and identical-code label
55.4 ns, paired ratio .685; timer overhead and same-code noise substantial,
not an isolated reliable latency guarantee.

### Bounded storage witness

Separate forced-GC heap deltas (median of three trials; distinct file labels
force independent admissions) show extra registry/owned key costs. Values
are total bytes for n=64; direct route holds its ordinary private prepared
plans, registry retains 64 explicitly admitted identities.

| Shape | Prepared D held | Registry held | Extra | Registry after invalidate+GC |
|---|---:|---:|---:|---:|
| Counter | 429,168 | 462,240 | 33,072 | 8,792 |
| Dense | 1,217,648 | 1,264,832 | 47,184 | 8,568 |
| Nested | 1,260,072 | 1,311,856 | 51,784 | 8,504 |

Per-plan incremental held bytes approximately 517/737/809. For n=31,
extra 16,080/22,800/24,720. Logical owned key payload at n=64 is
22,528/36,288/38,720 B. Every invalidation clears plan/key when no pins;
fixed entry storage and generation bookkeeping remain in the live scope.
Direct-control released heap deltas are slightly negative vs before,
demonstrating background measurement/accounting offset; not literal
negative physical memory. No physical/RSS cap measurement. The structural
key/entry/active caps and pinned byte-accounting witness are independent of
forced-GC measurement. No other scope is charged or granted authority.

## Limits and next investigation

Preserve as explicit host-side lifecycle feasibility. No general speed
gain, automatic adoption or new language claim. Potential later design
choices include avoiding source-sized allocation in exact identity hashing
without weakening equality, contention and higher-cardinality testing,
owner-specific provenance/version management, and explicit policy for
revocation of in-flight work if desired (currently deliberately no forced
cancellation). Further adoption requires independently specified lifecycle,
memory accounting and cancellation semantics. No automatic selector,
cache, foreign authority, serialization, broader WORK or native target
authorized. No physical Android/Fold reproduction or Android race test
performed. Preserve negative and noise observations; source and benchmark
evidence available in private checkpoint; public packet redacts only
incidental internal paths/hostname, not the observations.
