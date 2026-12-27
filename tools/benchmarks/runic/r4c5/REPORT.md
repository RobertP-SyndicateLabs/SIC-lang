# R.4c.5 — Direct conditional explicit-slot production

## Scope, authority and architecture

Isolated research against Integration I
`e8c118f2e8ffba2c1f664214bd94b00d08883cb2`, R.4c.2
`0f4971643805caa2a686eb032a1a1c70df77afcc`, R.4c.4
`5f8ac0350dc000e0e49c982abc4118a8469951d2`, and the preserved
redacted ARM64 evidence at `2bd46ce577629d374f13c19bd644b5ffd533ee43`.
No production, automatic strategy selection, unrelated candidate, representation
sharing, native lowering, or maintained grammar change.

R.4c.4 first prepared/admitted the numeric stream, then built, independently
validated and installed an ordinary explicit-slot projection; for an admitted
finite domain it supplied mathematical facts, claimed specialized records
and independently validated them before installing a private guarded variant.

The candidate first CHECKs source and invokes the byte-identical R.4c.2
exact-size count/fill producer. It emits 8-byte explicit-slot records directly
with exact spans, constants, source digest, identity and resource obligations.
There is no generic producer operation stream. The overlay copies the
R.4c.2 independent direct admission routine verbatim except for its internal
return boundary: it leaves the *verification-only* numeric lift alive during
preparation, returning a private scratch plan rather than a public preview.
The lifted records derive exclusively from actual cloned submitted slot
records, not a generic producer or certificate claim. The independent
admission re-decodes, independently CHECKs and regenerates exact source,
compares fidelity, verifies structural/cycle properties, and checks submitted
explicit operands and explicit flow on the actual private record snapshot.
Private wide constant ownership is preserved.

Only after this gate does the candidate use the same R.4c.4 fact supplier,
claim constructor and independent conditional proof checker/install. The
ordinary and variant final plans have null numeric code; the temporary lift,
proof and normalization do not survive. The existing exact finite domain
guard still authorizes the existing R.4c.4 evaluator only on eligible typed
invocations; all other invocations use ordinary exact slots. CHECK failure
preserves its diagnostic; producer rejection consults the prior route only
to reproduce its refusal classification, never adopts a prior admitted plan.
No change to evaluator, provenance, charging, polling, cancellation ordering,
mutation atomicity, logical event order or result ownership.

The new preparation is a composition of already independently qualified
components, not an assumption that qualifying each component proves the
composition. Reproduction transforms only test-overlay files of a disposable
checkout. The actual existing evaluator and direct producer are compared
byte-for-byte against the frozen artifacts before qualification.

## Measurement design

Five routes: A maintained generic Runic, C ordinary explicit-slot R.4c.1,
D unchanged conditional explicit-slot R.4c.4, E candidate R.4c.5 direct
conditional slots, D-noise identical to D. Prepared invocation reuses the
same admitted plan; fresh includes full CHECK, source regeneration, all
verification, proof generation/checking and invocation. Preparation times
only admission. Producer-only separates production after a shared CHECKed
tree: old r1LowerChecked/r3bEncode/r4cBuild versus exact direct lower; the
independent admission is excluded from both this isolated component timing
but fully included in the actual prepare/fresh lanes. No interpretation of
isolated producer ratio as full-route speedup.

Same-code D/D-noise control throughout; two pinned CPU sessions, reversed
lane order and rotating balanced positions; block zero warmup excluded.
The full timing matrices contain five measured blocks per session per lane
after warmup; producer separately six measured blocks per session for its
three lanes. Focus is a longer independent campaign, not a selective rerun
of favorable cells: eligible counter, dense, nested and out-of-domain wide,
512 and 10,000 iterations. Batch includes complete preparation and actual
N=1,4,16,64 invocations at 512 iterations. All timings use PGO off. Paired
medians from same cell/session/block, ratios >1 favor E for D/E and D-noise/E.
Memory uses retained heap after forced GC and no-GC occupancy increase
after preparing 128 plans; no-GC is not peak-live heap or resident memory.

## Correctness

The main candidate differential suite compares exact canonical fingerprints and
API behavior across A/B (R.3c.2 conditional stack)/C/D/E: 60 historical
manuscripts, 28,945 prefix/API cases and 4,096 numerical boundary cases
including signed int64 extrema, promotions/demotions, 65,536-bit numerical
ceiling and unknown/out-of-domain behavior. All 24 concrete mathematical
traversal cases match; 230,952 actual PC visits, 14,631 arithmetic visits,
9,933 specializations. The exact privately retained code, constants, source
identity, temporary depths and verified guard premises match prior
R.4c.4, as tested directly for the five-route differential. The 152
specialized projection/proof adversarial controls are replayed.

A separately adapted R.4c.2 suite invokes the actual new direct candidate
admission and specialization. It replays 23,226 historical prefix comparisons,
283 wide/API cases, 418 deep-expression prefixes (32 simultaneous temporary
slots), and rejects 36,984 submitted corruptions of records, spans, literals,
width, identities, header, stale source and bounds before authority. Tests
include submitted-array mutation after admission and wide constant mutation,
4095/4096/4097 operation and 512/513 binding boundary, invalid inputs and
exact prior refusal classification. These corpora overlap the prior campaigns;
counts describe executed checks, not distinct independent manuscripts.
The direct and combined concurrent tests each run 128 shared invocation and
32 independent preparation checks. Both direct and combined live context
cancellation pass in all exercised lanes. Scratch diagnostics preserve all
53 identities/families; three additional research C1-R018 source references
do not alter diagnostics. Full regression (compiler suite 46.617s) and vet pass.

The original scratch environment was lost during an initial full-regression run
after the first R.4c.5 positive qualification. All artifacts and the full
qualification were reconstructed and rerun in durable workspace storage;
the authoritative evidence below describes the completed rerun, not the
interrupted run. No timing campaign preceded the interruption.

The Linux race run passed the complete R.4c.5 focused suite (60.845s).
The deliberately unguarded negative control correctly detected the exact
required -27670116110564327413 versus erroneous -9223372036854775797
(route 3). The guarded source was restored and the uninstrumented benchmark
built. Its SHA-256 was
`34ce184a3fd9c416ef5d704652df2cef26fded8e961c89a8755ae3531f7a12ec`.
The independent disposable trace checkout passed 28,945 ordered PC/bind/
read-before/commit/clear/snapshot traces, dispatched mask ffffffe (all 27
original and private specialized tags). A second host reconnect interrupted
the CLQ test after that trace PASS (see trace.txt); the same persisted
trace checkout and pinned oracle were used to resume and complete CLQ:
6,157 independently preserved witnesses per route, five routes (30,785
row comparisons), PASS. Guarded benchmark integrity and source restoration
were checked before timing. All timing/heap sessions completed without
further interruption on one recorded Linux AMD64 AMD EPYC 9V74 host, PGO off,
Go 1.26.4, affinity CPUs 0/1; the host evidence records the same binary
hash for all sessions. Android was not tested for this candidate.

## Results

6,594 raw timing observations (producer 294, primary 4,380, focused 1,200,
actual batches 720); 5,502 retained after designated block-zero warmups
(252/3,650/1,000/600 respectively). 48 memory observations, three per
shape/route. The summary script validates exact row inventory, lane order,
paired blocks and session count. All raw observations, including unfavorable
results, are retained.

### Isolated producer

| Shape | D/ E paired speedup | Noise/E | D bytes | E bytes | D allocs | E allocs |
|---|---:|---:|---:|---:|---:|---:|
| Accumulation | 2.653 | 2.611 | 19,104 | 4,608 | 21 | 6 |
| Conditional | 2.423 | 2.393 | 27,392 | 6,496 | 26 | 10 |
| Counter | 3.110 | 2.529 | 13,280 | 3,200 | 20 | 6 |
| Dense | 2.362 | 2.218 | 41,002 | 11,008 | 33 | 14 |
| Fresh locals | 2.849 | 2.760 | 26,752 | 5,856 | 22 | 6 |
| Nested | 2.249 | 2.490 | 40,800 | 10,816 | 29 | 12 |
| Wide | 2.427 | 2.554 | 19,136 | 4,640 | 21 | 6 |

Median across cells: 2.427x D/E, 2.529x D-noise/E, 1.006x D/D-noise.
84/84 pairs favor E vs D, every shape in both sessions. Allocated bytes
reduce 73.15–78.11%; allocation events reduce 57.58–72.73%. This replicates
the previously isolated improved producer mechanism, not a 2.4x complete
conditional preparation gain.

### Complete preparation, execution and reuse

Median across paired cell medians (larger ratio favors denominator):

| Campaign | Phase | D/E | D-noise/E | D/D-noise | E wins vs D |
|---|---|---:|---:|---:|---:|
| Primary | Prepare | 0.996 | 1.023 | 0.975 | 56/110 |
| Primary | Prepared | 1.009 | 0.988 | 1.003 | 149/310 |
| Primary | Fresh | 1.026 | 1.000 | 1.013 | 172/310 |
| Focus | Prepare | 1.018 | 1.009 | 1.065 | 23/40 |
| Focus | Prepared | 1.004 | 1.026 | 0.998 | 44/80 |
| Focus | Fresh | 1.031 | 1.017 | 0.985 | 44/80 |
| Actual reuse | Batch | 1.014 | 1.034 | 0.985 | 66/120 |

Full preparation reduces allocated bytes in *every* primary and focus cell:
7.49–9.60% primary and 7.49–9.43% focus, allocation events 1.19–4.37%
primary and 1.19–2.93% focus. Example observed medians:
counter 114,134 to 103,981 B, 547 to 531 allocs; nested 369,747 to
339,690 B, 1,600 to 1,581 (focus); dense 318,809 to 288,743 B,
1,417 to 1,396. This is a full-route allocation improvement, not
a reduction in independent verification or proof obligations.

The elapsed-time outcome is mixed. No complete preparation cell has
favorable session medians against both D and D-noise in both sessions, in
either campaign. Focus preparation D/E median 1.018 is smaller than D/D-noise
1.065; this is not demonstrated full preparation latency improvement.
Prepared execution is expected to be neutral because both D and E enter
the same evaluator with equivalent ready streams. Measured ratios support
neutral broadly, including unchanged invocation allocation counts. Focus
nested10k fresh is 0.900x vs D (2/10 wins), 1.008x vs D-noise, an important
unfavorable and noisy result, not discarded by the positive aggregate.
Focus nested512 fresh favors E 1.046x against D, 1.019x against D-noise,
both session medians favorable, but primary nested512 session medians do not
both independently favor E against both controls. No claim of a new fresh
speedup or amortization crossover. Batch comparisons measure actual full
admission plus repeats, not modeled projections; overall ratio 1.014 vs D
and 1.034 vs D-noise is small/mixed and only counter 4 has favorable
session medians against both controls in both sessions.
The separately recorded A and C lanes contextualize the result; they do not
authorize multiplying speed ratios from historical campaigns.

### Memory

| Shape | D retained B | E retained B | D no-GC B | E no-GC B |
|---|---:|---:|---:|---:|
| Counter | 6,677.938 | 6,677.938 | 114,129.25 | 103,977.25 |
| Dense | 18,997.938 | 18,997.938 | 318,793.25 | 288,729.25 |
| Nested | 19,669.938 | 19,669.938 | 369,729.25 | 339,673.25 |
| Wide | 9,269.938 | 9,269.938 | 194,481.25 | 179,913.25 |

Retained heap, code backing capacities and guard metadata match D exactly
across these four measured shapes. No-GC occupancy per plan decreases
7.49–9.43%, consistent with allocation traffic observations. This is not
peak physical memory; no process RSS/peak measurements claimed. E still
retains both ordinary and specialized slot streams, so observed retained
difference vs A remains 272 bytes for these shapes. Representation sharing
belongs to the separately isolated R.4c.6 investigation.

## Disposition

**Qualified allocation-efficient direct conditional-slot research
producer.** Preserve E as preferred direct conditional producer research
mechanism on measured component/allocation evidence. Retain D and all
prior candidates unmodified as references. End-to-end elapsed benefits
are not reliably established; replication and/or further admission work
is required before any broader performance adoption. No production,
automatic selection, candidate combination beyond this specific producer
experiment, or native generation. No physical Android reproduction of E.
