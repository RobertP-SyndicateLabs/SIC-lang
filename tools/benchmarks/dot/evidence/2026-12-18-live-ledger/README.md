# Precheck budget without removing live cancellation polls

Fixed public ledger prototype only, not a production runtime path.
Reference: `d56604b1674653ba6b4c929c870bd888e2ead0fe`. This extends the
[guarded inert-context experiment](../2026-12-18-batched-ledger/README.md).
No source grammar, native interface, authorization, quota rules, production
code, or main branch changed.

## What is being tested

The strict typed lane visits the original checkpoint tape with the
original step-limit comparison and the host's Err check at every event.

In the **Err precheck** lane, an iteration first verifies remaining
budget can pay its longest path. If it fits, the iteration retains
each original Err call, phase order, and incremental logical step count,
but does not repeat the budget-limit comparison at each event. On the
normal path it loads no source span merely to check a healthy lifetime;
on error it supplies the same error and span. If the longest path does
not fit, it uses strict tape replay from the beginning of the iteration
so the first actual refusal and step count are unchanged. The proof is
limited to total exact arithmetic in this closed, public, private-slot
ledger template. It does not permit skipping effect, output, or authority
checks in arbitrary loops.

A **channel-only control** was measured separately as a potential upper
bound, not a qualifying replacement. The pinned Go implementation of
cancelCtx.Err may observe the recorded error and wait for Done to close,
whereas a nonblocking channel poll can see the still-open channel during
that transition. Matching already-cancelled observations does not erase
that difference. No performance result from this control is used to
claim the Err precheck lane's equivalence. A custom context cannot select
the signal path merely by returning a non-nil channel.

## Validation and reproduction

The normal/race suites compare output, logical charge prefix, diagnostic
text and source positions at all quota boundaries on the test fixture,
and at every deterministic cancellation poll. They include a genuine
cancelled stock context, a wrapped context with an observable Err,
stable closed-channel boundary tests for the exploratory control, and
ordered independent batch results from the preceding probe.
These are controlled checkpoint tests, not a proof of every possible
asynchronous interleaving. No physical Fold run occurred.

Use the pinned baseline in a disposable worktree, Linux, Go 1.26.4 and
CPython 3.12.16. From a scratch copy of this evidence directory:

```sh
WORK="$(pwd)"
cp dot_live_ledger_probe_test.go.txt "$SOURCE/compiler/dot_live_ledger_probe_test.go"
(cd "$SOURCE" && go test -c -buildvcs=false -o "$WORK/probe" ./compiler)
(cd "$SOURCE" && go test -race -count=1 ./compiler -run '^TestDot(Tandem|BudgetBatch|LiveLedger|TrustedLive)')
GOMAXPROCS=4 taskset -c 4-7 python3 run_live_ledger.py --blocks 5
rm "$SOURCE/compiler/dot_live_ledger_probe_test.go"
```

Change the affinity if needed. The runner writes the raw samples.
Go/Python are bare arithmetic/output references, not implementations of
SIC's diagnostic or lifetime checks.

## Measured result

AMD EPYC 9V74, Linux x86-64 with affinity to four logical CPUs (4–7),
GOMAXPROCS=4, Go 1.26.4, CPython 3.12.16. Five randomized blocks, two
measured samples per lane per block and one warmup per host.
Every timed result was checked against the independent arithmetic
oracle. Times include forming ordered output strings, but exclude
plan construction, validation, host process startup and Python pool
startup. Values in the table are medians in milliseconds.

| Jobs / workers | Strict typed, live | Err precheck, live | Channel-only control | Go bare | Python bare |
|---|---:|---:|---:|---:|---:|
| 1 / 1 | 3.527 | 2.112 | 2.677 | 0.488 | 2.093 |
| 64 / 1 | 235.796 | 145.162 | 178.556 | 34.173 | 137.857 |
| 64 / 4 | 77.958 | 49.394 | 60.562 | 11.977 | 49.246 |

The Err precheck won every paired block: median paired time fell
41.25% for one ledger, 38.57% for the 64-job single-worker batch,
and 31.23% for the 64-job four-worker batch. It approximately
matched Python at one and four workers in this run, with Go ahead.
The bare peers do not perform SIC's exact charge or checkpoint
accounting, so this comparison locates the remaining performance gap
without asserting equivalent enforcement.

The full focused suite passed under Linux's race detector. The
channel-only control is not required for these gains and is not
proposed for adoption. The public branch contains the tested
benchmark template and raw evidence, not a changed runtime.
