# Exact small-integer dispatch in the canonical walker

Scratch-only pre-Runic experiment at `50e82b0`. The
[row profile](../2026-12-19-policy-row-profile/README.md) put
the largest sampled CPU share in expression evaluation. This change
tests one narrow part of that stack, the final dispatch after both
binary operands have already been evaluated. It preserves the existing
step charges, operand order, observation aggregation, admission and
lifetime operations; it does not coalesce evaluations or skip lookups.
Protected values use the generic path. Wide integers, other types, and
unsupported operations do as well.

All six comparisons are exact for operands already represented as
signed 64-bit integers. Direct arithmetic accepts signed 32-bit
operands only: sum, difference, and product are exactly representable
in signed 64 bits; nonzero division and remainder use the same
truncated quotient semantics as the generic small-integer path.
Larger operands and zero divisors retain generic treatment, including
error spans. No static specialization, cached runtime values, or
changes to protected rules.

## Reproduce

Go 1.26.4 and Python 3.12 on Linux AMD64:

```sh
taskset -c 4 bash tools/benchmarks/dot/evidence/2026-12-19-small-int-dispatch/reproduce.sh
```

The runner checks the pinned source tree, adds the overlay to a fresh
scratch checkout, and compiles one Go test binary. The selector in
this test binary changes the dispatch lane, not the build layout.
Timings use one logical CPU and `GOMAXPROCS=1`, 11 randomized paired
blocks, minimum 75 ms per sample, and live cancellable contexts. The
three row-policy timings include parsing, execution and outcome checks.
The other three cases are guardrails. Bootstrap intervals are paired,
descriptive, and unadjusted for multiple comparisons.

## Results

The boundary test checked 140,459 operation/operand combinations
against the existing integer operations. Full execution agreed across
13 specimens, eight logical allowances, and four cancellation
checkpoints per allowance: observable output, exact diagnostic object,
charged steps, poll count, and retained observation metadata agreed.
The specimens include policy success/refusals, checksums, governed
computation, protected refusal, zero division after prior output,
and integer expansion. No native Fold run.

The first run was inconclusive on all six workloads. I repeated the
512-row policy and checksum with a different seeded order and 21 paired
blocks on the same Intel Xeon Platinum 8573C host:

| Workload | Fast-path paired change | 95% paired bootstrap | Wins |
|---|---:|---:|---:|
| Capacity, 512 rows | -1.27% | -3.52% to +1.59% | 14/21 |
| Checksum, 25k iterations | -3.64% | -7.89% to -3.07% | 17/21 |

No meaningful allocation change. The low single-digit checksum gain
is real evidence for this workload on this host; the capacity result
does not establish a gain. These are SIC-to-SIC comparisons, not new
Go or Python timings. The different host also rules out comparing
absolute milliseconds with the preceding AMD policy profile.

Keep the prototype out of production. The large evaluator share in
the profile was not a measure of arithmetic dispatch alone: both
operands, reference accesses and admission checks are already
complete before this fast path runs. Next isolate the cost of repeated
typed reference resolution or expression-tree work rather than further
tuning integer operators that already execute quickly. See
[screening results](results/timings.txt), [confirmation](results/confirm.txt),
and [parity](results/parity.txt).

The [full compiler-package test run](results/full-fast.txt) passed with
the scratch fast path enabled. No native or race qualification claimed.
