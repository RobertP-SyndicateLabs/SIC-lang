# R.4m.0 — Independent memory and deterministic cancellation qualification

**Disposition:** independent Linux variable-count memory qualification and
deterministic actual-context cancellation witness complete. The retained
allocator model reproduces exactly for the tested shapes. No new
optimization, automatic execution selection, production adoption, or
main changes. Independent physical ARM64 memory replication remains open.

## Provenance and protocol

Source pin `53ad8c6da465849d6908f65bc61ec2f9c1a097a0`, tree
`ad8807bc66ec492ac86f55e043d319b9e033c33e`; maintained baseline
`e8c118f2e8ffba2c1f664214bd94b00d08883cb2`. Extract and authenticate
prior R.4c.6 overlay, including original R.4c.4 and maintained sources.
Compare A generic, B conditional stack, C ordinary explicit slots, D
original conditional explicit slots with two plans/streams, E R.4c.6
shared plan/stream. No R.4c.5 or R.4c.7 combination. The memory executable
adds only a test harness, not altered runtime semantics. Cancellation
uses a separately instrumented disposable copy.

Actual Linux AMD64, kernel 6.18.64, Go 1.26.4, Python 3.12.16, PGO off,
GOMAXPROCS=1 for memory children. Host label linux-independent-amd64;
campaign `2a4c0fbefb1b55575895dfd9`, seed 6102774656983483454.
Benchmark SHA256 `63febbf2b81c38ca82e5680181334205b8a97bfa85f6fbacca5ac780e69caecc`;
assembled source manifest digest
`ecfc29ad3b8d2a59e4feb88ac208704ce01dc177326e3916639557e06e4fc334`.
The instrumented cancellation source/benchmark has separate manifest
and checksum. Each future host campaign has its own label, seed,
campaign identity, independent order and executable checksum; this is
a new separately executed Linux campaign, not proof of a different
physical machine. No device serial, nickname, hostname, unique kernel
build suffix or personal path collected in new host metadata.

Independently permuted three repeat blocks, each of 4 manuscript shapes,
5 routes, 5 admitted-plan counts (31,64,127,128,257). One isolated fresh
OS process per batch; 300 plan batches plus 3 interleaved zero-plan
scaffold controls. Holder array allocated before baseline forced GC.
Automatic collection disabled during preparation; recorded GC counters
verify no holding-interval collection. Record no-GC holding HeapAlloc,
TotalAlloc/Mallocs traffic, then retained HeapAlloc after a second forced
GC. KeepAlive preserves admitted plans. Record unique code capacities,
actual exported Go size classes and guard/domain layout. After all heap
snapshots, every batch validates uniform plan shape and first/last actual
invocations versus independently parsed canonical source, eligible and
wide outside-domain arguments. All 303 processes passed.

For each shape/route, fit Theil-Sen and ordinary least-squares linear
slopes/intercepts across the five batch-size medians, not forced-origin
ratios. All raw individual trial numbers, min/max cells and fit residuals
retained. Process high-water is measured separately via /proc VmHWM
(snapshot before validation) and per-child wait4 ru_maxrss (complete
child lifetime), in KiB on Linux/Android. These are full process metrics,
not per-plan peaks or no-GC holding. No speed interpretation of child
test durations.

## Retained plan-count results

Every one of **300 individual plan-batch retained-heap deltas**, not
just the grouped medians, fits exactly:

    retained_heap_delta(n) = slope*n - 272 bytes

All 20 median series have OLS R² 1.0 to roundoff.

| Shape | A B/plan | B B/plan | C B/plan | D B/plan | E B/plan |
|---|---:|---:|---:|---:|---:|
| Counter | 6408 | 7256 | 6120 | 6680 | 6184 |
| Dense | 18728 | 21048 | 17704 | 19000 | 17768 |
| Nested | 19400 | 21720 | 18376 | 19672 | 18440 |
| Wide | 9000 | 10168 | 8552 | 9272 | 8616 |

The zero-plan controls: retained delta −624 B and no preparation
allocations/holding. This is unrelated scaffold cleanup between
baseline and later GC, not negative memory consumption. Nonzero
intercept is +352 B relative to the controls, consistent with fixed
one-time overhead; exact cause of this fixed intercept not separately
established. A single n=128 division includes this intercept.

| Shape | A rounded code B | D rounded total code B | E rounded code B | D−A model/observed | D−E model/observed | E−C model/observed |
|---|---:|---:|---:|---:|---:|---:|
| Counter | 576 | 576 | 288 | 272/272 | 496/496 | 64/64 |
| Dense | 2048 | 2048 | 1024 | 272/272 | 1232/1232 | 64/64 |
| Nested | 2048 | 2048 | 1024 | 272/272 | 1232/1232 | 64/64 |
| Wide | 896 | 896 | 448 | 272/272 | 656/656 | 64/64 |

Actual layout 200-byte private object rounds to class208; 32-byte
conditional object, two 16-byte bounds class32; numeric record16,
slot8. For these specific capacities, A's rounded numeric array is
exactly D's two rounded slot arrays, so D−A = 208+32+32=272. E
removes one D code array plus one private object (208); guard+domain
64 remain above C. All 12 model contrasts match independently measured
slopes exactly, zero residual. E vs D savings 7.43%, 6.48%, 6.26%,
7.08% respectively. Scope: four tested shapes/arity, allocator,
Go version and architecture, not universal constants.

## Holding, allocation traffic and process RSS

D/E Theil-Sen holding and TotalAlloc slopes match exactly, including
allocation object slope:

| Shape | D/E hold/allocated B per plan | D/E Mallocs per plan |
|---|---:|---:|
| Counter | 114128 | 547 |
| Dense | 318792 | 1417 |
| Nested | 369728 | 1600 |
| Wide | 194480 | 768 |

D and E perform full original admission before sharing, so the
retained savings do not remove transient preparation allocation.
For all 300 rows, noGC/allocated-byte fits have 246 exact residuals
and 54 residuals of −8 B. Individual allocation-object fits all
exact (+5-object intercept). Full route tables in fit-summary.csv.

Zero-plan VmHWM 9396/9440/9412 KiB; wait4 peak 28928 KiB all three.
138/300 plan rows have the same wait4 floor. This is consistent with
pre-exec launcher high-water accounting but the exact cause was not
directly instrumented; wait4 alone cannot establish incremental peak
of small measured children. No per-plan baseline subtraction.

At 257 plans (absolute process median and min/max in KiB):

| Shape | Route | VmHWM median [min,max] | wait4 median [min,max] |
|---|---|---:|---:|
| Counter | D | 40632 [40632,40632] | 40888 [40760,40888] |
| Counter | E | 40624 [40588,40632] | 40760 [40760,40888] |
| Dense | D | 93608 [93524,93628] | 93880 [93624,93880] |
| Dense | E | 93712 [93700,93732] | 93880 [93880,94008] |
| Nested | D | 105976 [105936,106012] | 106296 [106168,106296] |
| Nested | E | 106020 [105964,106036] | 106296 [106168,106552] |
| Wide | D | 59324 [59312,59328] | 59448 [59448,59704] |
| Wide | E | 59472 [59460,59520] | 59576 [59576,59704] |

No robust absolute RSS peak reduction. Nested E saves 1,232*257 =
316,624 retained bytes, but does not reduce holding slope 369,728
bytes/plan. These are distinct metrics.

## Historical raw-evidence audit

The 48 original R.4c.4 Linux MEMORY lines and 48 owner-reported R.4c.4a
Fold MEMORY lines are byte-identical:
`a4218397e0ed0d1f181e1716c259bd93c3bfa1c4a4f5c37b018013f2d74b0764`.
Their CSV summaries are also byte-identical
`50766b60101f12480cba1ecb7521ea5251cc82f268c829c6795432cfc160af11`.
This is an observation, **not an allegation of fabrication**, nor
evidence of independently varying physical memory measurements.
The archived owner provenance is preserved. Later R.4c.6 Linux raw
memory lines differ.

The new separate randomized process campaign gives exactly deterministic
retained slopes for all 300 plan-batch rows. Explicit size classes
and fixed intercept make exact allocator accounting coincidence
plausible. At n=128, new A/B/C/D medians differ from prior reported
retained by −0.0625 B/plan (old rounded to 3 decimals); noGC holding
medians differ +1.5 B/plan. This illustrates reproducibly deterministic
allocator accounting and the limitations of one fixed count. It does
not prove or disprove independent run provenance of the earlier Linux
and Fold. A separate independently ordered host-tagged physical
memory run remains necessary; the pinned Termux script is prepared
but no new device result is asserted.

## Deterministic real-context cancellation

The original R.4c.6 GOMAXPROCS=1 failure preserved. Repeated unchanged
original D/E wall-clock live tests (50-us sleep before cancel) twice
at GOMAXPROCS=1 and twice at 2, unmodified memory executable. Both
single-thread repeats failed "no sourced live cancellation" in both
D and E; both two-thread repeats passed, 12/12 sourced inside and
12/12 outside domain in both routes each run. This means coverage
depends on scheduler/timing; no sourced witness is not proof of
wrong runtime cancellation semantics.

Separate instrumented copy: private test-interface hook just before
original executionLifetime.err ctx.Err() (after nil check). Original
return/check semantics unchanged. Context counts actual lifetime
checkpoints; at designated poll a channel handshake pauses until
a separate goroutine calls real context.WithCancel and acknowledges;
the original ctx.Err reads underlying cancellation. Even when
cutoff is unreached, worker joined and actual state checked. No
elapsed-time/preemption assumption; no runtime optimization or new
logical charge/poll.

For each of four shapes in eligible, small outside and wide outside
domains, every logical poll cutoff including host pre-cancel and
one beyond final poll; competing severe budget=1; every budget with
no requested cancel. Scripted canonical/five route fingerprints
checked independently (steps, polls, calls, outputs, spans/cause,
refusal precedence). Actual entrypoint invoked using real context;
check value/refusal identity, source/span/cause, poll count, actual
context canceled status and handshake reach. Separate mutating ledger
ordered trace verifies actual PC/bind/before/commit/clear/exit state
against scripted oracle and last committed snapshots.

| Outcome | GOMAXPROCS1 | GOMAXPROCS2 | focused Linux race (2) |
|---|---:|---:|---:|
| Cases | 5022 | 5022 | 5022 |
| Route API comparisons | 25110 | 25110 | 25110 |
| Real cancellation acknowledgements | 9480 | 9480 | 9480 |
| Sourced canceled | 9360 | 9360 | 9360 |
| Host pre-cancel | 120 | 120 | 120 |
| Resource refusal | 15450 | 15450 | 15450 |
| Successful | 180 | 180 | 180 |
| Other refusals | 0 | 0 | 0 |
| Ordered trace route comparisons | 1420 | 1420 | 1420 |
| Trace real cancellation acknowledgements | 720 | 720 | 720 |

All three campaigns pass; same corpus replicated, not distinct extra
cases. One focused positive single case each. Deliberate negative
acknowledges channel without actual cancel; returned "23" with
hit=true/realCancel=false instead of sourced C1-R018 expected at
poll9. Detected failure, showing acknowledgement alone cannot pass.
Original wall-clock witnesses retained for timing-dependent integration,
deterministic witness supplies separate semantics qualification.

## Limits and reproduction

Complete 303 process raw outputs,100 grouped cells,80 slope/intercept
fits,12 model contrasts, source and executable identities, original and
deterministic cancellation tests, race and negative control preserved.
Read README for Linux replay and future physical Termux qualification.
No Android race or new Fold measurement. Bounded prior-route evidence,
not proof of universal memory or all possible cancellation behavior.
