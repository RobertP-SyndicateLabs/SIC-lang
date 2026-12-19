# Capacity policy on equal row budgets

Pre-Runic experiment at runtime parent `82bfbc3`, with no maintained
source changes. Previous [capacity results](../2026-12-19-capacity-policy/README.md)
matched business rules but did not match an instruction or work limit.
This experiment adds the same **application-level row work budget** to
the scaled-integer SIC, Go and CPython lanes. It is an independent bound
on inspected declared rows, separate from the 512-row admission limit
and the exact release quota. The caller knows this limit before execution.
The experiment does not replace SIC's internal step accounting or
make the host runtimes equivalent.

## Observable contract

1. Parse JSON and validate the declared count. Frontend parse errors
   precede the row budget.
2. Before inspecting each declared row, refuse if the row allowance
   is depleted. A malformed admitted row still fails. An uninspected
   out-of-range row does not overwrite a prior row-budget refusal.
3. Apply exact arithmetic, the 3/2 reserve floor, the 320-unit quota, and
   input ordering. Publish only the final reduced fraction on success.
   Every tested refusal must produce zero policy output.

The oracle uses the existing independent rational implementation on the
affordable prefix after original parse/header checks. It does not call
any timed policy implementation. Twelve literal controls cover exact
reserve, one quantum below reserve, distinct order-dependent totals,
early malformed values, budget and shape refusal precedence, and
invalid numeric lexemes. All 106 existing fixtures remain in the
corpus; the new experiment adds six fixtures and five row limits.
Go and Python use direct host implementations; SIC uses the maintained
public interpreter with an altered **fixture**, not an altered runtime.

| Axis | Matched in the new timed comparison? |
|---|---|
| Exact final fraction, order-dependent releases, reserve, quota | Yes, within the test corpus |
| Row work limit and classification of policy refusals | Yes, within the test corpus |
| No policy output on failures | Yes, within the test corpus |
| Source-positioned diagnostics | No; checked for presence in SIC, not reproduced in the host references |
| Runtime steps, cancellation schedule, authority/effects | No; still separate qualification axes |
| Generic JSON frontend, input depth/size bounds | No; comparison is only on the tested JSON corpus |
| Portability/Distillation, memory, readability | Not measured by this experiment |

## Reproduce

Linux AMD64, Go 1.26.4 and CPython 3.12.16:

```sh
taskset -c 4 bash tools/benchmarks/dot/evidence/2026-12-19-policy-contract/reproduce.sh
```

Use `--qualify-only` to skip timings. The runner creates a verified
scratch checkout. No credentials, production services, or real
operational records are used. Measured resident times exclude process
startup. SIC validates the manuscript each time; all three lanes parse
the input, apply the policy, and return either an exact formatted result
or refusal. Time is measured within the resident host for each lane.
Fifteen shuffled paired blocks per case have seven observations per
lane after two discarded warmups. The recorded medians are descriptive,
not statistically estimated speedup claims.

## What the stricter comparison showed

All **560 input/budget combinations passed in all three languages**.
Selected resident medians (milliseconds):

| Workload | SIC | Go | CPython |
|---|---:|---:|---:|
| 512 rows, success | 5.930 | 0.252 | 0.363 |
| 512 rows supplied, refuse after 17 inspected rows | 0.856 | 0.243 | 0.097 |
| 512 rows supplied, refuse after 511 inspected rows | 5.902 | 0.217 | 0.387 |
| Declared last row invalid, inspect all 512 | 6.144 | 0.199 | 0.367 |

Both controls led SIC in every paired block of all six timed cases.
The extra matched row allowance does not explain away the gap; it is
also not a measurement of the cost of the remaining unmatched SIC
guarantees. Within SIC, the small allowance paths finish much sooner
even though JSON parsing still precedes row accounting. The next
optimization target is the work done on each admitted row, separated
from parsing and publication in a phase measurement, while retaining
the same refusal precedence and exact outcomes.

`results/policy-raw.json` contains all 1,890 timings, indexed by case
and mode. `results/paired.txt` gives medians of within-block ratios;
those can differ from ratios of the standalone lane medians.
