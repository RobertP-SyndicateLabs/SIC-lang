# Exact budget batching in an uncancellable typed-ledger probe

This is benchmark-only work built on
[the typed ledger and tandem probe](../2026-12-18-tandem-ledger/README.md).
No production engine, CLI, runtime policy, source grammar, or main branch
change. Reference revision: `c7ec6e11ee9f99e02d18771fdd80e88b920aae26`.

The existing typed probe derives a tape of the original loop's
instruction/expression charges, diagnostic source positions, and
liveness polls. This experiment computes the cost of the ordinary and
correction paths from those tapes. For this bounded public template, it
can coalesce an iteration's accounting only if two guards hold:

1. The supplied context is exactly Go's inert context.Background. A
   wrapped context, live cancellable context, and any other value
   retain strict polls. Merely seeing a nil Done channel is not enough.
2. Remaining step allowance can cover the **longest path** through this
   iteration. The actual path taken is charged; if there is not
   sufficient headroom, the original tape runs one event at a time so
   the original refusal still identifies the correct source location.

The loop is restricted to this known template and private, public
integer slots. The generated widths and counts bound every temporary
integer below the SIC ceiling. There is no external effect or observer
inside the region; ordinary interpretation handles setup and output.
This is not a license to batch protected operations, skip authorization,
move an effect, or weaken cancellation. It is not offered as an
optimization for a live CLI context.

The executable tests compare the typed and batched variants against
the original walker for exact success, output, source diagnostics and
step count at every tested quota cutoff, including mid-iteration.
A synthetic wrapped context cancels at each successive poll and
validates that the live path polls with the same ordered outcomes and
counts. Tests also cover a pre-cancelled context, a wrapper with nil
Done, and ordered batch successes and refusals at four workers.

## Reproduce

Linux, Go 1.26.4, CPython 3.12.16. From a scratch copy of this evidence
directory, set SOURCE to a disposable checkout of the pinned reference
revision and save WORK as the absolute evidence folder:

```sh
WORK="$(pwd)"
cp dot_batched_ledger_probe_test.go.txt "$SOURCE/compiler/dot_batched_ledger_probe_test.go"
(cd "$SOURCE" && go test -c -buildvcs=false -o "$WORK/probe" ./compiler)
(cd "$SOURCE" && go test -race -count=1 ./compiler -run '^TestDot(Tandem(LedgerCheckpointParity|BatchIndependence|OrderedBatchRefusal)|BudgetBatchRejectsLiveAndWrappedContexts)$')
GOMAXPROCS=4 taskset -c 4-7 python3 run_budget_batch.py
rm "$SOURCE/compiler/dot_batched_ledger_probe_test.go"
```

Choose four valid logical CPUs. The strict, batched and both live variants
receive the same generated inputs. Every timed result is checked against
the closed-form ledger oracle. The Go/Python lanes are application result
references, not implementations of SIC's step ledger.

## Measured result

AMD EPYC 9V74, Linux x86-64 with logical CPUs 4–7, GOMAXPROCS=4,
Go 1.26.4, Python 3.12.16. Seven randomized blocks with two measured
samples per lane per block (one warmup per host). Times below are
medians in milliseconds for the complete job or batch.

| Workload | Strict typed, inert context | Batched, inert context | Strict typed, live context | Batched variant, live fallback | Go | Python |
|---|---:|---:|---:|---:|---:|---:|
| 1 ledger, 1 worker | 2.956 | 0.548 | 3.319 | 5.326 | 0.605 | 2.047 |
| 64 ledgers, 1 worker | 205.298 | 37.083 | 211.053 | 221.696 | 33.575 | 144.711 |
| 64 ledgers, 4 workers | 73.726 | 15.519 | 79.274 | 84.486 | 16.800 | 67.307 |

Budget batching used about 80% less paired time in every inert-context
configuration, winning all seven paired blocks. At four workers it used
78% less paired time than Python and 17% less paired time than Go
(5/7 wins). That Go comparison is promising, not established
superiority. On one ledger, the raw batched median was lower than
Go's, but within-block comparison favored Go in 5/7 and the batched
paired median was 5.17% slower. On one worker with 64 jobs the
paired median was 3.29% slower than Go.

There is no speed claim for live cancellable contexts. A noisy
initial result suggested overhead on fallback. An isolated single-ledger
live-only rerun (13 randomized blocks, five timings per lane, one
pinned core) measured strict 3.596 ms versus fallback 3.599 ms
(+1.63% median paired; 6/13 wins). Run rerun_live.py to reproduce it.
The difference was not decisive; both replay their checkpoints.

All focused tests passed with the race detector. The scope includes exact
output, step numbers, diagnostic locations, deterministic poll counts,
and ordered batch outcomes in this test fixture, not arbitrary SIC
programs, a production deployment, environmental cancellation timing
equivalence, or native Fold qualification.
