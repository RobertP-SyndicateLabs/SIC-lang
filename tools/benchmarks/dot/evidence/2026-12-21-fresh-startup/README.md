# Where fresh SIC command time goes

**Result:** Measurement only. No compiler, CLI, host-lifetime, language
contract, or default build change. The stripped Linux executable is about
30% smaller, but it did not reliably start or execute faster. It is not
proposed as a speed optimization.

- Source: `c4b7d44e71cf5af3446958f47d685b6f1e4b1fe5`, tree
  `2a4018dc51ee563a8d6e04674d2be13be137eb91`. Runtime matches H.8g.
- Native Linux amd64, AMD EPYC 9V74, Go 1.26.4, PGO disabled.
- Each sample launches a new process; files may already be in the OS page
  cache. These are fresh-process latencies, not cold-disk latencies.
  Affinity is inherited from the Python runner (no extra taskset
  process per sample). GOMAXPROCS=1, three sessions with 41 shuffled
  paired blocks apiece after three warmup blocks. Every sample checks
  exit status, stdout, and stderr (plus probe stage shape).
- Paired estimates are the median of session paired medians; the
  reported interval resamples blocks within each of these sessions.
  It is not an estimate of variation across devices.
- Outside-main timings subtract the in-process main timer from the
  parent wall clock for that sample. That remainder includes subprocess
  setup, child startup, Go/dependency initialization, teardown,
  and pipe collection. It is not a direct measurement of the loader.
  The instrumented executable is a scratch probe and emits timings on
  stderr; compare rough stage magnitudes, not precise speed deltas.

## Findings, primary run (CPUs 1, 3, 7)

| Command | Median of session medians (approx.) |
| --- | ---: |
| Empty Go process | 1.06 ms |
| Go process importing net/http (no network activity) | 2.84 ms |
| SIC CLI, no arguments (no manuscript) | 3.19 ms |
| SIC launch and print | 2.97 ms |
| SIC 512-row policy | 9.37 ms |

Instrumented policy: about 6.23 ms executing and 0.35 ms checking
the manuscript; about 3.23 ms outside the main-body timer. The small
launch is about 3.24 ms outside the timer and 0.49 ms inside it.
Opening the file, grammar selection, and registering/unregistering
the signal handler together take on the order of a quarter millisecond
in the probe. There is no case for diverting effort to weakening or
moving safety checks on the strength of these measurements.

The net/http control is a clue that dependency initialization and the
larger executable account for part of the fixed cost. It does not show
what a smaller SIC dependency graph would save. No feature was removed
and this control never opens a socket. This is a lead for a separate
scratch experiment, not an argument for splitting user-facing tools.

Stripped size: 10,530,399 to 7,368,969 bytes. Paired time changes were
-1.04% (no arguments), -0.50% (launch and print), +0.07% (512 rows),
each with an interval spanning zero. The first exploratory run likewise
showed no reliable win. The stripped build passed the 56 exact CLI
comparisons, H.71 parity including its output-drift negative control,
and H.7 SIGINT/rebind. This does not change the opt-in PGO result: PGO
has replicated warm wins but its fresh startup gains are still unproven.

## Reproduce

With Go 1.26.4 and Python 3 on native Linux amd64, choose three allowed,
distinct logical CPUs. From anywhere:

```sh
bash /path/to/2026-12-21-fresh-startup/reproduce.sh 1 3 7
```

The script archives the pinned source twice, changes only the probe
copy, and stores all output in a new scratch directory. It does not
change the source checkout, install a binary, use the network during
the test, or enable PGO. See `results/` for measured samples.

## Repeat run (CPUs 2, 4, 6)

The checked-in reproducer completed from its two clean source exports
and repeated all 56 CLI checks plus the H.71/H.7 checks. Timings again
put the outside-main process floor at roughly 3.2 ms on both manuscripts,
and the policy's invoke stage at about 6.1 ms. Stripping showed
+1.93% for the full policy (interval -1.85% to +5.42%), and a favorable
but inconclusive -4.70% for launch/print (-11.22% to +0.11%). All three
launch/print session medians favored stripping in the repeat, but not
in the primary run. No consistent end-to-end win. See `results/replay/`.
