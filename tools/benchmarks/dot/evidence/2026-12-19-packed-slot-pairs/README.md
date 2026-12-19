# Layout-preserving compact loop-local storage

The [slice prototype](../2026-12-19-slots-clean-control/README.md) saved
allocations in capacity-policy rows, but grew ordinary compact tables.
The new research overlay retains a one-word pointer in the table and
packs occupancy outside the two slots. Space previously used for
per-slot occupancy and alignment now holds a small mask and a link.
Ordinary compact frames use a single pair. Eligible loop bodies use
one allocation containing three linked pairs, with fresh frame identity
each iteration. No unsafe pointers, pooling, or new lifetime rules.

The experiment does not bypass existing locks, marker checks, spill,
or snapshot semantics. A mask, rather than an empty name or nil payload,
tracks occupancy. The tests explicitly include an empty key, update
following snapshot, and overflow in both capacities.

## Reproduction

From this branch with Go 1.26.4 and Python 3:

```sh
taskset -c 4 bash tools/benchmarks/dot/evidence/2026-12-19-packed-slot-pairs/reproduce.sh
```

The runner pins the source and builds three lanes: clean source with
test harness only, the packed-pair overlay with loop selection off,
and the same overlay binary with loop selection on. Timing includes
checking and execution with fresh runtime state, but no process startup.
Comparing the two overlay lanes controls for executable code layout;
the clean lane is the net decision check. Benchmarks run in shuffled
paired blocks; intervals are paired bootstrap percentile intervals.
No Android result, production adoption, or branch merge is implied.

## Behavior and layout checks

Linux AMD64, AMD EPYC 9V74, Go 1.26.4. Both the ordinary table
(56 bytes) and two-slot compact allocation object (168 bytes) have
the same Go type sizes in the clean and overlay builds. The full
compiler suite and focused storage/loop race run passed. All three
lanes produced identical fingerprints across 200 output, diagnostic,
budget, and cancellation combinations. These are bounded checks,
not a proof for every manuscript or other platform.

## Timing and memory

In 19 confirmation blocks the full 512-row candidate retained the
**1,024 fewer allocations** (9,735 to 8,711) and allocated about 57 KB
less per run. Against clean source it was 5.86% faster at the paired
median, winning 13/19; the 95% interval reaches zero at the shown
precision. Against the same-binary pairs-only lane it was 4.53%
faster (95% interval 0.27% to 13.62% faster).

For 25,000 typed WORK calls, clean and six-packed used exactly the
same median allocated bytes (20,442,432) and allocations (225,103).
This corrects the earlier representation's 3.91% allocation-traffic
penalty on that workload. WORK timing was inconclusive
(0.21% faster, 95% interval 8.43% faster to 9.02% slower).

A separate 19-block retest confirmed the checksum guardrail:
six-packed took 7.32% longer than clean (95% interval 6.39% to
8.30% slower, 4/19 wins); pairs-only took 6.61% longer. Within the
overlay binary the loop selector made no clear difference for
checksum. This attributes the observed difference to the shared
build rather than the selector; it does not separate source changes
from code placement or identify a specific hot function.

**Decision: retain as a research comparison, do not adopt.**
The allocation-size correction worked, but the row timing gain is
not yet robust against clean source and the checksum loss outweighs
it for this candidate. Keep the original two-slot runtime intact.
Before another shared storage change, profile the checksum guardrail
and verify any proposed fix head-to-head with the clean build.
