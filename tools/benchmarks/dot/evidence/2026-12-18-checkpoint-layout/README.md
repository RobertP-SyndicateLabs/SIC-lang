# Profile and compact the live checkpoint tape

Benchmark-only experiment for the closed, public 3,072-bit exact-integer
ledger. Reference: `57289c73d25a7d74673d159385f672d2eeaaa8d3`
([matched Go controls](../2026-12-18-matched-go-ledger/README.md)).
No production path, native API, or main change.

A baseline warm single-job CPU profile sampled 3.27 s. Host lifetime
checking accounted for 51.68% cumulative, of which stock Go
`cancelCtx.Err` accounted for 35.17%; approved tape replay accounted
for 66.67% cumulative, including the checks. These nested percentages
are not additive. That points to reducing the work around each check,
not replacing Err with a weaker substitute.

- **Reserved baseline:** the earlier tape of spans and charges. Keeps
  every original Err call and accrues actual costs in checkpoint order.
- **Compact costs:** use a dense byte array of the same charges on the
  successful path. Keep source spans in the original tape for a fault.
- **Compact prefixes:** for a contiguous group with no intervening
  guest operation, record its total charge after all polls succeed.
  On a failing poll first restore the exact prefix charge, then raise
  the original diagnostic at its original source location. Arithmetic
  and local mutation boundaries still split the groups. Every original
  Err call remains, in order. This is an internal accounting layout,
  not permission to move or omit a poll.
- **Bare Go and CPython:** exact workload/output only; no matching live
  checks or step accounting. Startup, validation, and pool startup
  are excluded from the warm timings.

Both new lanes require the benchmark's internal stock cancellable host
and the same longest-path budget precheck. Arbitrary custom contexts
use the earlier reserved tape; a tight budget replays original
per-checkpoint charges. The private group cannot call user code other
than the stock context's Err, publish guest output, or perform guest
arithmetic/effects. Do not generalize this admission to arbitrary loops.
The new plan is prepared outside timing; its cold preparation cost and
memory are unmeasured.

Validation: every shorter fixture quota cutoff, both signs and three
lengths; injected cancellation at every position of each new replay
group, plus all-polls-successful controls; stock pre-cancel and
custom-context fallback; 64 full-size ledgers checked against the tree
walker and closed-form result. Diagnostics, step prefixes, poll counts
(in the injected tests), and output are compared. Neither exhaustive
interleaving verification nor native Fold measurements were performed.
The [focused Linux race suite](results/race.txt) passed.

## Reproduce

In a disposable checkout of the reference, with Go 1.26.4 and
CPython 3.12.16:

```sh
WORK="$(pwd)" # scratch copy of this evidence directory
cp dot_checkpoint_layout_test.go.txt "$SOURCE/compiler/dot_checkpoint_layout_test.go"
(cd "$SOURCE" && go test -c -buildvcs=false -o "$WORK/probe" ./compiler)
GOMAXPROCS=4 taskset -c 4-7 python3 run_checkpoint_layout.py --blocks 9
(cd "$SOURCE" && go test -race -count=1 ./compiler -run '^TestDot(Compact|Tandem|BudgetBatch|LiveLedger|TrustedLive|MatchedGo)')
for lane in precheck-live prefix-live; do
    taskset -c 4 env GOMAXPROCS=1 SIC_TANDEM_MODE="$lane" SIC_TANDEM_COUNT=1 SIC_TANDEM_WORKERS=1 SIC_TANDEM_SAMPLES=1500 ./probe -test.run='^TestDotTandemTimingLane$' -test.cpuprofile="$lane.pprof"
    go tool pprof -top -nodecount=24 ./probe "$lane.pprof"
done
rm "$SOURCE/compiler/dot_checkpoint_layout_test.go"
```

The historical baseline profile used the matched-control fixture
before the compact layout was added. Adjust the affinity to the host.

## Measured results

Linux x86-64 on AMD EPYC 9V74, affinity to CPUs 4–7 and GOMAXPROCS=4.
Nine randomized blocks with two measured observations after warmup
per lane per block. Medians below in milliseconds; see the
[raw blocks](results/checkpoint-layout-raw.json) and
[paired summary](results/results.txt).

| Jobs / workers | Reserved tape | Compact costs | Compact prefixes | Bare Go | Bare Python |
|---|---:|---:|---:|---:|---:|
| 1 / 1 | 2.073 | 1.937 | 1.830 | 0.500 | 2.071 |
| 64 / 1 | 140.727 | 131.823 | 124.246 | 32.215 | 139.978 |
| 64 / 4 | 57.177 | 51.972 | 44.930 | 13.925 | 49.830 |

Compact prefixes reduced median paired time against the reserved
baseline by 11.27%, 8.30%, and 15.20% (8/9, 8/9, and 7/9 block wins).
Against bare Python the median paired changes were -11.91%, -9.63%,
and -3.40% (8/9, 7/9, and 6/9 wins). The parallel Python margin is
small and noisy despite the independent medians. Bare Go remained
ahead in all three configurations. Prefer the prefix variant for
further benchmark-only evaluation, not adoption on the basis of
one ledger. Next validate the same layout across varied, independently
chosen exact-arithmetic shapes and only then consider a formal
eligibility rule ahead of Runic.

With both lanes in the same binary, 1,500 runs per lane pinned to one
core yielded [3.35 s baseline samples](results/precheck-live-profile-top.txt)
and [2.85 s prefix samples](results/prefix-live-profile-top.txt).
Absolute samples attributed cumulatively to the lifetime check stayed
close (1.69 s vs 1.64 s). The sampled attribution is approximate, but
consistent with reducing work around a check rather than its frequency.
