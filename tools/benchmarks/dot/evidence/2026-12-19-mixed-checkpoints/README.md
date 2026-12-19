# Compare static and selected checkpoint layouts on mixed workloads

Benchmark-only test of whether the live ledger and matrix results predict
a useful layout choice in mixed batches. Reference:
`b8f0d7a179f062532903bf689190120a6ac7aa0a`.
The test reuses the two existing fixed public integer fixtures and mixes
3,072-bit ledgers with 128- and 1,024-bit matrix arithmetic. Job order
interleaves families where possible. Each job uses a changed input
index and iteration count, but the fixture families are not new. There
is no runtime shape discovery or adaptive feedback in this experiment.

The four rules were set before timing:

1. **Reserved:** replay the existing source-positioned checkpoint tape
   with step-budget precheck on all jobs.
2. **Prefix:** use the compact group prefix layout on all jobs.
3. **Ledger-only:** use prefix on ledgers, reserved on every matrix.
4. **Shape:** use prefix on ledgers and on wide matrices in parallel
   batches; reserved on every other job. This is the prior-result
   heuristic, not a general policy.

The rule picks only bookkeeping layout. The arithmetic, quota,
checkpoints, original diagnostics, host cancellation, worker count,
and job order stay fixed. Budget limits are finite. Tight budgets and
custom contexts follow the established replay fallbacks. Each timed
result is checked against the original tree walker and the reference
was checked against a separate arithmetic witness before timing.
Tests check all shorter-fixture quotas and deterministic custom-host
cancellation points, plus mixed-batch ordered results with two
independent, no-output refusals. No production code or main change.

## Reproduce

Use a disposable checkout at the reference, Linux, Go 1.26.4 and
Python 3.12 for analysis:

```sh
WORK="$(pwd)" # this evidence directory copied to scratch
P="$SOURCE/tools/benchmarks/dot/evidence/2026-12-18-checkpoint-layout"
Q="$SOURCE/tools/benchmarks/dot/evidence/2026-12-18-matrix-checkpoints"
cp "$P/dot_checkpoint_layout_test.go.txt" "$SOURCE/compiler/dot_checkpoint_layout_test.go"
cp "$Q/dot_matrix_checkpoint_test.go.txt" "$SOURCE/compiler/dot_matrix_checkpoint_test.go"
cp dot_mixed_checkpoints_test.go.txt "$SOURCE/compiler/dot_mixed_checkpoints_test.go"
(cd "$SOURCE" && go test -c -buildvcs=false -o "$WORK/probe" ./compiler)
for run in 1 2; do
    GOMAXPROCS=4 taskset -c 4-7 env SIC_MIXED_CHECKPOINT_TIMING=1 ./probe -test.run='^TestDotMixedCheckpointTiming$' -test.count=1 > "run-$run.txt"
done
python3 summarize_mixed.py run-1.txt run-2.txt
(cd "$SOURCE" && go test -race -count=1 ./compiler -run '^TestDotMixedCheckpointBoundary$')
rm "$SOURCE/compiler/dot_checkpoint_layout_test.go" "$SOURCE/compiler/dot_matrix_checkpoint_test.go" "$SOURCE/compiler/dot_mixed_checkpoints_test.go"
```

## Results

Linux x86-64, AMD EPYC 9V74, CPUs 4–7, GOMAXPROCS 4. Two process
invocations on the same host, not two independent hardware runs.
Within each mix and invocation: 16 matched blocks, three timed
observations per lane per block, with fixed balanced rotations and
reversals. Each lane is warmed before measurement. Values are warm
execution with job dispatch and output strings, not plan preparation.
The [raw samples](results/mixed-raw.json) declare their column order.
The [paired report](results/summary.txt) compares block medians and
keeps process invocations separate as well as reporting aggregate
matched deltas.

Paired changes in time; negative is faster. The first column is
shape selection versus existing reserved replay.

| 12-job mix (ledger / small matrix / wide matrix) | Shape vs reserved | Shape vs prefix | Shape vs ledger-only |
|---|---:|---:|---:|
| Balanced serial (4 / 4 / 4) | -2.01% (22/32) | +0.91% (13/32) | -0.20% (16/32) |
| Balanced parallel (4 / 4 / 4) | -1.38% (19/32) | +0.30% (15/32) | +0.10% (16/32) |
| Ledger-heavy parallel (8 / 2 / 2) | -2.54% (22/32) | +0.16% (16/32) | +0.72% (13/32) |
| Matrix-heavy parallel (2 / 5 / 5) | -2.93% (21/32) | -2.23% (22/32) | -1.05% (18/32) |

The shape rule was modestly ahead of reserved in these mixes, but it
did not consistently win against the simpler choices. The same
numerical mode choice is made by shape and ledger-only in balanced
serial; their small measured difference is a useful noise check, not a
different execution algorithm. In matrix-heavy batches both invocations
favored the shape rule, but by too little here to justify an automatic
selector. Keep benchmark candidates separate and do not integrate the
heuristic. Next use a more representative governed workload, with
a larger independent input corpus and native device measurements
before adopting a tuning rule. No physical Fold execution occurred.
The [focused Linux race run](results/race.txt) passed.
