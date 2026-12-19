# Match Go's ledger checks before comparing speed

This is a benchmark-only comparison on the exact public 3,072-bit
integer ledger used in the [live precheck experiment](../2026-12-18-live-ledger/README.md).
It does not generalize to arbitrary SIC programs or Go services. No runtime
or main-branch changes. Reference: `69c1a2b87b207ec67d59396c80d4943c041971ea`.

## What is actually matched

- **SIC strict tape:** previously tested typed loop with step limits
  checked at each charged event and live cancellation at every checkpoint.
- **SIC reserved tape:** previously tested typed loop. The remaining
  budget must cover the longest iteration path before repeated limit
  comparisons can be omitted. Original Err calls, steps, and their order
  remain intact. Tight budgets fall back to individual comparisons.
- **Go checked / Go reserved:** the same arithmetic written as direct
  Go control flow, explicitly placing every poll and charge instead of
  interpreting the tape. Both use the same real host Err and the same
  SIC step accounting and source-positioned faults as their corresponding
  SIC lanes. The prechecked version uses the same longest-path rule.
  These four lanes share the SIC prefix/suffix, output renderer,
  finite budget (reference charge count plus 64), and parallel worker
  harness. The direct kernels still use the tape's stored source positions
  to report faults; they do not dispatch on its event costs.
- **Bare Go / bare CPython:** exact arithmetic and result strings, but
  no live cancellation schedule, SIC charge accounting, or SIC shell.
  Their gap to a governed lane is not a pure measure of check costs.
  The Python pool is resident and distributes chunks, whereas the Go
  binary uses in-process workers. Interpret these as context, not as
  comparisons of entire languages or independent policy implementations.

The direct controls are checked against the canonical interpreter under
every quota cutoff and every deterministically injected cancellation
poll on positive and negative ledgers of 0, 3 and 23 updates, including
combined quota/cancellation tests and pre-cancelled stock contexts.
Assertions compare result, partial published output, full diagnostic
text/location, charged prefix, and observable poll count on injected
cancellation. The cases are checkpoint tests, not a claim about all
asynchronous interleavings. The [focused Linux race run](results/race.txt)
passed. No physical Fold run occurred.

## Reproduce

Use a disposable checkout of the reference, Linux and Go 1.26.4:

```sh
WORK="$(pwd)" # scratch copy of this evidence directory
cp dot_matched_go_ledger_test.go.txt "$SOURCE/compiler/dot_matched_go_ledger_test.go"
(cd "$SOURCE" && go test -c -buildvcs=false -o "$WORK/probe" ./compiler)
(cd "$SOURCE" && go test -race -count=1 ./compiler -run '^TestDot(Tandem|BudgetBatch|LiveLedger|TrustedLive|MatchedGo)')
GOMAXPROCS=4 taskset -c 4-7 python3 run_matched_go_ledger.py --blocks 9
rm "$SOURCE/compiler/dot_matched_go_ledger_test.go"
```

Change the CPU list to fit the host. Use CPython 3.12.16 for the bare
Python reference. Results are warm execution, including output strings
and job dispatch but excluding program validation and host process or
Python pool startup. Every timed governed result's output and charged
steps are verified outside the timing interval.

## Results

AMD EPYC 9V74, Linux x86-64, CPUs 4–7, GOMAXPROCS=4. Nine randomized
blocks, two samples per lane per block after one warmup per host.
Values are independent lane medians in milliseconds. The
[raw blocks](results/matched-go-ledger-raw.json) and
[paired summary](results/results.txt) retain the pairing and noise.

| Jobs / workers | SIC strict tape | SIC reserved tape | Go checked | Go reserved | Bare Go | Bare Python |
|---|---:|---:|---:|---:|---:|---:|
| 1 / 1 | 3.391 | 2.076 | 4.529 | 2.640 | 0.470 | 2.018 |
| 64 / 1 | 226.597 | 136.174 | 282.934 | 178.130 | 32.980 | 140.633 |
| 64 / 4 | 82.034 | 50.238 | 71.455 | 56.158 | 14.075 | 49.361 |

The SIC reserved tape beat this direct Go reserved control in 9/9,
9/9, and 7/9 paired blocks, respectively. Median paired Go-reserved
time relative to SIC-reserved was +31.92%, +23.94%, and +21.91%.
Headroom prechecks also beat strict SIC in all blocks. For four
workers the strict pair was mixed: direct Go won 5/9. Bare Go
remains substantially faster, and bare Python is close to the
SIC prototype on this ledger. Different event layouts and inlining
can affect the direct Go controls; they are not a lower bound on
what a tuned Go implementation could achieve. This is a matched
result for that kernel and policy, not a claim that SIC is generally
faster than Go. It identifies retaining the reserved replay and
profiling the remaining live-poll cost as better next experiments
than replacing it wholesale with direct Go control flow.
