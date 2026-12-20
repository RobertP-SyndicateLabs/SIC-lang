# Does the small local-control gain repeat?

This follow-up retests the [guard shortcut](../2026-12-20-local-control-plan/README.md)
without changing maintained SIC source. The 512-row warm policy is
primary. The [protocol and decision criteria](PROTOCOL.md) were fixed
before collecting these observations. The six sessions use three
logical CPUs on one Linux host, not six systems. All source builds are
from the same pinned Fold-qualified tree; the no-toggle lane changes
only the trial flag to a compile-time constant. No phone run is claimed.

## Reproduce

From the repository root with Go 1.26.4, Python 3 and three selected
permitted cores on an otherwise idle host:

```bash
bash tools/benchmarks/dot/evidence/2026-12-20-control-plan-replication/reproduce.sh 2 4 6
```

The script archives the exact source and writes to a temporary directory.
The reported qualification and timing steps were scheduled on disjoint
logical CPUs. Timing uses fixed single-threaded test processes and fresh
randomized lane ordering. Each process times repeated resident work;
this is not a fresh-process performance test. See the raw CSVs for
allocations, iterations and per-block timing.

## Outcome

| Warm checked 512-row policy | Paired change | Approx. 95% interval | Favorable sessions |
|---|---:|---:|---:|
| Same experimental binary, on vs off | -2.20% | -3.37% to -0.85% | 6/6 |
| Experimental on vs maintained | -1.15% | -2.17% to +0.21% | 6/6 |
| Always-on build vs maintained | +1.01% | -0.88% to +2.38% | 2/6 |
| Experimental off vs maintained | +1.48% | +0.21% to +2.65% | 0/6 |

Negative is less elapsed time. The same-binary savings repeated across
all six sessions, including both visits to each CPU. The direct
comparison did not establish a net gain over maintained SIC in either
enabled build. In particular, a repeatable shortcut in an experimental
binary is not the same as a repeatable improvement in the proposed
runtime. The source, checksum, and no-toggle comparisons do not isolate
the exact cause. The frozen review bar was **not met**; no production
code or branch integration changed.

The no-toggle scratch build passed full Go tests, vet, focused race,
H.71 with its deliberate drift check, H.7 interrupt/rebind, and all
56 reference CLI cases. All four timing lanes matched the same 36
source fingerprints. There are [1,080 raw rows](results/) across the
six sessions. See the [session and interval summary](results/summary.txt)
and [qualification log](results/qualification.txt).
