# Compact storage for a fresh loop-local scope

Benchmark-only experiment on `8f27f1c`. The previous [row
profile](../2026-12-19-policy-row-profile/README.md) found substantial
binding-read CPU and storage-write allocation traffic. This prototype
gives certain loops with three to six direct SIGIL declarations a
fresh table with six inline slots. The selector recognizes only direct
declarations, mutations, and conditionals. It does not give any
declaration a new lifetime or extend a previous iteration's lifetime.
It changes a storage representation, not serialized SIC instructions.

Each lookup still checks the same sequence of scopes and reads the live
entry and its live protection state under the same lock. No binding
values, owners, authorization decisions or observations are cached.
The original slot spill path stores entries and marker keys in the
same backing map when capacity is exceeded. Snapshots, typed values,
protection markers and storage identity use the existing rules.
The current two-slot WORK/capture choice stays two-slot in both lanes.

To fit both slot capacities, the overlay represents the compact
backing reference as a slice in **both** lanes. The baseline is the
same overlay binary with the six-slot selector disabled, not a clean
build of the production candidate. Absolute bytes/runtime can differ
from the exact production build due to this shared layout change.
Compare the two lanes within this experiment.

## Reproduce

Go 1.26.4, Python 3.12, Linux AMD64; use one available CPU for affinity:

```sh
taskset -c 5 bash tools/benchmarks/dot/evidence/2026-12-19-loop-local-slots/reproduce.sh
```

The scratch runner does 11 screening blocks and 21 fresh paired
blocks on the capacity and checksum cases, with a live host context.
The six timed screening fixtures include the 512-row policy and a
checksum control that does not use this path. The runner also checks
actual selector eligibility, fresh-scope resolution, six entries
before forced protection-marker spill, and preservation of typed
value, marker and visible snapshot after the spill. It reuses the
bounded-execution comparator for exact output, diagnostics, step
counts, cancellation polls and observation facts, and runs the full
compiler-package suite with the selector on.

## Results

The screening run was inconclusive on timing. The follow-up on the
512-row policy recovered a small paired gain:

| Workload | Paired change | 95% paired bootstrap | Wins |
|---|---:|---:|---:|
| 512-row policy | -3.52% | -5.51% to -1.76% | 18/21 |
| Checksum control | +0.99% | -1.22% to +2.01% | 9/21 |

The policy's allocation traffic fell **65,537 bytes per run** (4.75%)
and allocation count fell **1,024 per run** (10.52%), from 9,735 to
8,711. That is two fewer allocations per admitted row in this fixture,
not a peak-memory result. There was no clear timing change in the
checksum control. Both builds use the same binary and selection code;
this is not a new Python/Go measurement.

End-to-end parity and directed storage tests passed. The focused
race-enabled run and the full compiler-package suite passed as well. See the [screening](results/timings.txt),
[confirmation](results/confirm.txt), [raw confirmation blocks](results/confirm-raw.csv),
[parity](results/parity.txt), and [race](results/race.txt).

Keep this as a promising storage candidate, not a production change.
Before adoption, compare against a clean current-runtime build and
qualify both short and long native workloads, especially two-slot
call-heavy code and protection-marker/spill behavior, where the
shared slice change is outside this benchmark's control. No Fold
timing is claimed.

The reported measurements use one benchmark launcher pinned to CPU 5.
Overlapping trial launchers on CPU 4 were excluded from the timing evidence.
