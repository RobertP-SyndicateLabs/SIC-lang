# Check whether compact checkpoints transfer to exact matrix arithmetic

This benchmark applies the ledger's compact checkpoint layouts to a
different workload. A fixed public SIC manuscript runs 1,024 exact 2x2
matrix products, incrementing the top-left input and decrementing the
bottom-right input each round. It accumulates all four output entries.
There are eight multiplications per round. Initial operands have mixed
signs and either 128 or 1,024 bits. No modular arithmetic or narrowing
is used. The largest possible intermediate is below the SIC integer
limit over this finite fixture. No Runic, production, or main changes.

Reference: `69870597316c90022bf125b30793e2228d49ebcc`.
The test overlay reuses the [ledger checkpoint fixture](../2026-12-18-checkpoint-layout/README.md)
for the three replay layouts. It verifies generated source through the
canonical frontend and derives the replay groups and spans from that
source. Arithmetic executes in private typed slots. The prefix and
suffix use the original interpreter.

- **Reserved:** original span-and-charge tape with a conservative
  whole-iteration step-budget precheck.
- **Compact:** same original polls and charges using a dense cost array.
- **Prefix:** same original polls in order; the private group records
  all charges on success or its exact prefix at the first failed poll.
- The three lanes use the same computations and live stock cancellation
  context. Tight budgets replay individual step checks; unrecognized
  contexts fall back to the original reserved layout. Bare Go/Python are
  arithmetic/output references and do not implement these checks.

Actual output, failure diagnostics, charged prefix and observable poll
count are compared to the tree walker on shorter mixed-sign manuscripts,
every quota cutoff and every injected cancellation position, including
a combination of quota and cancellation. The injection hook runs
the compact replay directly for deterministic fault tests only; live
timed trials use a real stock cancellable context. Every timed batch
is checked against the tree walker and a closed-form arithmetic oracle.
Go and Python bare lanes are also checked against the closed form.
This is not a general eligibility rule or a proof of arbitrary schedules.

## Reproduce

Copy this evidence directory to a scratch directory and use a disposable
checkout of the reference. On Linux with Go 1.26.4 and CPython 3.12.16:

```sh
WORK="$(pwd)"
cp "$SOURCE/tools/benchmarks/dot/evidence/2026-12-18-checkpoint-layout/dot_checkpoint_layout_test.go.txt" "$SOURCE/compiler/dot_checkpoint_layout_test.go"
cp dot_matrix_checkpoint_test.go.txt "$SOURCE/compiler/dot_matrix_checkpoint_test.go"
(cd "$SOURCE" && go test -c -buildvcs=false -o "$WORK/probe" ./compiler)
GOMAXPROCS=4 taskset -c 4-7 python3 run_matrix_checkpoints.py --blocks 9
(cd "$SOURCE" && go test -race -count=1 ./compiler -run '^TestDotMatrixCheckpointParity$')
rm "$SOURCE/compiler/dot_checkpoint_layout_test.go" "$SOURCE/compiler/dot_matrix_checkpoint_test.go"
```

Adjust affinity to match the host. The timings exclude validation,
plan creation, startup, and Python pool startup, but include host job
dispatch and output string creation. Python uses a resident process pool
for four workers; Go uses in-process workers. This compares execution
of the benchmark, not complete program/toolchain performance.

## Results

Linux x86-64, AMD EPYC 9V74, CPUs 4–7, GOMAXPROCS=4, Go 1.26.4 and
CPython 3.12.16. Nine randomized blocks, two warm observations per lane
per block following one warmup. Independent medians are milliseconds.
See [raw observations](results/matrix-raw.json) and
[paired comparisons](results/results.txt).

| Operand bits; jobs / workers | Reserved | Compact | Prefix | Bare Go | Bare Python |
|---|---:|---:|---:|---:|---:|
| 128; 1 / 1 | 0.912 | 0.946 | 0.926 | 0.311 | 0.637 |
| 128; 32 / 4 | 13.349 | 12.134 | 14.066 | 4.463 | 10.389 |
| 1,024; 1 / 1 | 2.375 | 2.508 | 2.412 | 1.765 | 8.817 |
| 1,024; 32 / 4 | 29.784 | 24.797 | 23.162 | 25.025 | 80.225 |

Prefix reduced paired time by 11.03% versus reserved on the wide
four-worker batch and won 7/9 blocks. It was 1.47% slower on the wide
single-job run, and 3.07% and 15.49% slower on the 128-bit runs in the
paired medians. Retain the ordinary reserved path as the default of
this experiment rather than assuming compact prefixes are universally
faster. Bare Python led on the smaller sizes; all three SIC prototypes
had lower independent medians than Python on wide cases, and the
prefix lane beat Python in all nine paired blocks for each wide case.
That language comparison measures the whole warm lane, not an isolated
runtime or multiplication implementation.

Bare Go still leads head-to-head. In the wide parallel case, the
prefix lane's independent median looked quicker, but it won only
2/9 paired blocks and its median paired time was 19.80% higher.
No Go lead is claimed. Investigate a workload-dependent selection rule
only after independent corroboration, especially for concurrent cases.
The [focused Linux race test](results/race.txt) passed. No physical Android run occurred.
