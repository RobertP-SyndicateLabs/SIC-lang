# Isolating the index lookup from the indexed read

The [actual-policy overlay](../2026-12-19-indexed-runtime)
did not establish an end-to-end speed win. To isolate one possible
cause, this same-binary test factors out its guarded locked read.
The existing runtime hint lookup and a caller that already knows
the ordinal both call that **same** helper. A third lane uses
the ordinary name scan on the **same** packed table. A fourth lane
uses ordinary name-based map storage as context.

All lanes cycle through the same six reference sites and check
identical retained values, existence and markers. The hit case has
six established unmarked bindings. The mixed case lacks one
binding and one site hint. The spill case has a raw protection
marker and uses the live fallback map. The direct lane still
checks the slot range/occupancy and key before a hit; it falls
back on a miss and never avoids the lock or live marker check.

Go 1.26.4, Linux AMD64, 19 shuffled paired blocks. Excludes proof,
planner setup, writes and runtime effects. It does not implement
a mechanism to give real interpreter use sites direct ordinals.
No maintained compiler or main changes.

```sh
taskset -c 4 bash tools/benchmarks/dot/evidence/2026-12-19-slot-read-cost/reproduce.sh
```

## Result

| Scenario | Ordinary map | Packed name scan | Slot supplied directly | Site map then slot |
|---|---:|---:|---:|---:|
| All six hit | 17.88 ns | 12.69 ns | 11.97 ns | 17.06 ns |
| One of six missing | 17.43 ns | 13.01 ns | 13.42 ns | 17.40 ns |
| Spilled to map | 49.57 ns | 48.25 ns | 50.89 ns | 56.04 ns |

For hits, the extra site lookup and dispatch cost **4.74 ns** at the
paired median (38.73% over the direct helper). It erased most of the
direct read's **5.66 ns** advantage over ordinary map storage.
Against the packed name scan, direct indexing saved only 0.78 ns
in the hit lane and had no established advantage in the mixed case.
All timed lanes had zero per-read allocations. Accounting for
the 35,604 indexed hits in the earlier policy suggests about
0.17 ms of map-route overhead at this isolated rate, of the
same order as the earlier net gap. That multiplication is a scale
check, not proof of causality in the whole interpreter.

The helper refactor reproduced the 200-vector clean runtime
fingerprint and the focused read/guard/spill tests passed.

**Decision:** discard the per-use side map. A direct ordinal is
worth testing only as part of a design that changes more than
the remaining sub-nanosecond packed scan, or which retains isolated
storage savings without touching ordinary frames. The result does
not justify expanding shared frame layout or reclaiming the whole
end-to-end timing gap based on arithmetic alone.
