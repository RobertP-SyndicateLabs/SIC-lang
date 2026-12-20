# Guard overhead and binary expression dispatch

Scratch builds on the exact Fold-qualified source tree `ef70e8d`.
No runtime code changed in the branch.

Four lanes distinguish the overhead of preparing the previous guard
from the behavior of the new binary-expression experiment:

- Baseline: unmodified maintained source.
- Plan only: only the added full-control coverage bit and guard
  preparation, with no call to the trial lookup path. Timing control
  only; not an integration candidate.
- Always: previous guard shortcut built in, no environment gate.
- Expression: no guard shortcut. At binary dispatch, ask whether a
  short circuit has protected inputs only for AND and OR. For those
  two operators the same live decision still runs before the left
  operand, at the original point. Other admission checks, accounting,
  cancellation, output and metadata propagation are unchanged.

The check-only benchmark is parse and validation without execution.
The full-source benchmark repeats both stages in a resident host;
the prepared case reuses the checked tree. Separate count-only
binaries report attempts and operations without counters in the timing
lanes. None of these probes establishes formal whole-language
equivalence. The validation control and the code layouts differ, so
timing/activity is not a cycle-by-cycle attribution of overhead.

Three randomized sessions use distinct permitted logical CPUs on one
Linux host. Each has 21 interleaved warm prepared blocks, including 9
blocks with additional validation, full-source, checksum and governed
controls. Each session discards one startup block. The summary reports
paired percentages and approximate intervals that resample sessions
and then blocks. Small changes on one host require further review
and native evidence before adoption.

## Reproduce

From the repository root with Go 1.26.4 and Python 3:

```bash
bash tools/benchmarks/dot/evidence/2026-12-20-expression-dispatch/reproduce.sh 2 4 6
```

Use three allowed CPUs on Linux AMD64. New artifacts remain outside
the checkout. Results from this run are under [results](results/).

## Findings

**Guard.** The count-only build invoked the shortcut eligibility path
4,387 times for 512 rows. It used the shortcut 1,024 times and fell
back 3,363 times (76.7%). That is a concrete source of work the
successful-lookup count did not capture, but the counts alone cannot
quantify how much time it took. The plan-only lane did not reliably
change validation time versus the maintained build (-5.60%, interval
-13.80% to +2.92%). It also did not establish a warm runtime difference
(+0.90%, interval -2.74% to +5.70%). The always-on guard saved 2.21%
versus plan-only in the warm workload but did not reliably beat the
maintained lane (-1.33%, interval -6.93% to +1.19%). The exact cause of
the missing net gain has not been isolated; preparation time alone
does not explain comparisons with an already checked tree.

**Expression trial.** The separate counter build observed 10,532
binary operations in the successful policy run. 2,561 were logical;
the remaining 7,971 did not need the short-circuit dependency call.
Disassembly records that Go still emits this call for the logical
path. Despite the reduction in calls, the trial did not beat the
maintained checked-tree lane: +0.91% paired, with the interval from
1.10% faster to 10.90% slower and 0/3 sessions favorable. Full-source
(-1.98%) and checksum (-4.17%) point estimates favor the change, but
their intervals include no effect and the checksum varied by CPU.
No production adoption or speedup claim.

All four lanes matched 36 exact execution fingerprints. The expression
trial passed the full Go suite, vet, focused race checks, all 56
reference CLI cases, H.71 including its negative control, and the
H.7 interrupt/rebind test. See [684 rows of timings and validation
logs](results/) and the [complete summary](results/summary.txt).

The next worthwhile experiment should reduce repeated evaluator
dispatch across a bounded sequence of common operations, rather than
another one-helper substitution. A primary warm improvement should
hold before a production proposal.
