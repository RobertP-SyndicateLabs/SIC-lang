# Dynamic indexed locals on actual SIC execution

Unlike the earlier [setup model](../2026-12-19-dynamic-local-setup),
these timings execute the real, checked 512-row capacity manuscript
and controls through the canonical executor. Clean source gets only
a benchmark harness. An overlay binary is tested with the selector
off and on. The same-binary difference separates the new path from the
shared overlay and code placement; the clean lane measures net effect.
All maintained Git source stays unchanged.

After 16 bodies, the scratch executor tries a bounded reference-to-slot
plan for a fresh loop scope with 3 to 6 eligible direct establishments.
It indexes checked expression use sites without mutating the AST;
later executions get fresh frames, never cached values. Packed
storage preassigns the names. Ordinary generic writes still go to
the authoritative table; unexpected keys (including a protection
marker) spill to the existing map path. The indexed load uses
the current lexical walk, verifies occupancy and name under the
existing lock, reads the live marker, and falls back on miss or spill.
The executor still performs original admission and expression
steps, cancellation polls, diagnostics, and publication.
No async worker or Runic representation is used.

Successful and refusing policy fixtures use the independent oracle.
Cross-build fingerprints compare 200 combinations of status/output,
diagnostic, budget and cancellation. The focused test additionally
exercises unestablished entries, the wrong ordinal, spill with a live
marker, and nearer shadowing. Counters run in a separate binary and
are never timed.

Linux AMD64, AMD EPYC 9V74, Go 1.26.4; 11 shuffled screening blocks
and 19 shuffled confirmation blocks, same CPU affinity.

```sh
taskset -c 4 bash tools/benchmarks/dot/evidence/2026-12-19-indexed-runtime/reproduce.sh
```

## Activation and behavior

The full policy used 496 indexed iteration frames and made 35,604
successful direct reads. The zero-row case made none, while the
17-row refusal lane built two frames (including the refusing body)
and made 71 successful direct reads. The clean, selector-off and
selector-on fingerprints matched. The focused race suite passed.
The full compiler suite with the selector enabled also passed.

## Confirmation (19 blocks)

| Benchmark | Clean median | Indexed median | Paired time change vs. clean |
|---|---:|---:|---:|
| Full 512-row policy | 6.224 ms | 6.413 ms | +2.46% [-6.66%, +4.35%] |
| 25,000 WORK calls | 73.037 ms | 69.675 ms | -0.98% [-8.37%, +4.43%] |
| Checksum loop | 38.500 ms | 39.966 ms | +2.09% [+0.76%, +9.68%] |

Positive is slower; intervals are paired bootstrap 95% intervals.
The indexed policy also did not beat the same-binary off lane
(+0.74%, interval -2.10% to +6.96%). It did make 986 fewer
allocations (9,735 to 8,749), down 10.1%, with 38,952 fewer
allocated bytes versus clean. Ordinary WORK calls, however, used
800,016 more allocated bytes, roughly 3.9%, at unchanged allocation
count. Both overlay lanes incur that memory cost, so the new
selector is not necessary for the overhead to occur.

**Do not adopt this overlay.** The isolated saving did not yield
an actual runtime speedup and the clean checksum regressed on this
build. The measurements do not distinguish all sources of the
difference (notably code placement and shared frame layout).
A future attempt should first avoid the additional use-site map
lookup per read and preserve the original frame footprint. These
are design targets, not measured explanations of the slowdown.
No maintained changes, no Fold qualification, no merge.
