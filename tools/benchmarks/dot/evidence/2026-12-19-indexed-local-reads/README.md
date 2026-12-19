# Indexed ordinary locals: isolated read cost

The [lexical-depth experiment](../2026-12-19-lexical-depth/README.md)
found most evaluated and protection lookups already find their
binding in the current scope. This probe measures a separate change:
use an ordinal to access a local's live value and live protection
marker without searching by name. The experimental table is defined
only in the test. It is not a maintained-runtime representation.

The ordinary comparator uses the actual locked SIC read. Six cells
use a lazy map, and two use maintained compact construction. The
marked two-cell case spills to a map after adding a third raw key
(the marker). A scratch table uses the same mutex type but keeps
one marker per cell. The **guarded** read checks occupancy, range,
and the name as well as the ordinal; **proven** does not compare names
and assumes a correct address. The guarded read rejects a mismatch;
it does not implement a runtime fallback. Both paths retain live
locking and protection metadata. The test compares updates including
empty raw values, validity, sticky markers, wrong ordinals and
out-of-range addresses.

Each benchmark cycles through every cell, checks exact stored entry and
marker, and measures reads only. Its slots and names are already set
up; proof, writes, layout integration, and frame lifetime costs are
not timed. There is no claimed whole-manuscript win. Go 1.26.4,
Linux AMD64, 19 shuffled paired blocks and fixed CPU affinity.

```sh
taskset -c 4 bash tools/benchmarks/dot/evidence/2026-12-19-indexed-local-reads/reproduce.sh
```

## Results

| Frame | Current | Guarded ordinal | Proven ordinal |
|---|---:|---:|---:|
| Six ordinary locals | 17.21 ns | 11.58 ns | 9.87 ns |
| Six, one protected local | 49.48 ns | 10.32 ns | 8.94 ns |
| Two ordinary compact locals | 12.41 ns | 11.23 ns | 9.96 ns |
| Two, one protected local (current spills) | 43.79 ns | 10.71 ns | 9.44 ns |

In paired blocks, guarded six-local reads reduced time 40.31% with
no protected keys and 79.37% with one. The marked comparison combines
direct indexing and changing how the live marker is represented;
it is not the effect of indexing alone. All measured lanes allocated
zero per read. The plain six-local result matters more for the policy:
at the observed read count, even the generous assumption that 40,020
local reads are eligible and save the isolated 5.63 ns suggests about
0.23 ms, before setup, writes, guards outside the read, or fallback.
That is a scale estimate, not a whole-run result.

**Decision:** enough evidence to try a narrow real-manuscript prototype,
not enough to adopt an alternate table or alter the ordinary WORK
layout. Require a path-sensitive proof of a fixed nearest owner and
definite establishment, and read the live entry through one
authoritative store. Do not mirror values in a side cache. Compare
against clean SIC and keep ordinary WORK and checksum controls.
No maintained source, main, or Runic changes.
