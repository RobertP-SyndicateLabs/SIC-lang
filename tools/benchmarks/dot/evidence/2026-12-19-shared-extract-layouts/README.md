# Cross-layout confirmation for shared extraction fetches

This retests the exact [shared-fetch overlay](../2026-12-19-shared-extract-preflight)
without additional runtime changes. The previous 19-block trial found
a 2.03% end-to-end gain on one Linux build and left checksum uncertainty.
The current test asks whether the gain survives changes in machine-code
placement, rather than selecting a favorable layout.

Compile two binaries with the default Go linker layout and with fixed
shuffled linker layouts 7 and 23. In each shared overlay binary compare
the selector disabled, syntax-only, and shared-fetch modes. The clean
binary gets the same benchmark harness without changing maintained
source. The four lanes run the real 512-row policy, checksum loop, and
governed-execution sentinel in 13 blocks with globally shuffled trial
order. Net performance requires a repeatable advantage over clean;
the same-binary syntax lane asks whether reuse itself adds value.
Checksum and governed execution are guards, not expected beneficiaries.

All measurements are Linux AMD64, Go 1.26.4 and CPU-4 affinity,
with one Go scheduler thread. There is no Fold measurement.
The same behavior tests run on each layout. Results are paired
medians with 95% bootstrap intervals per layout; they are not
evidence about the statistical distribution of all possible layouts.
For a keeper, expect the timing advantage to hold across layouts
and no consistent guardrail slowdown. Individual favorable seeds or
an unbounded checksum interval are not sufficient to ship.

```sh
taskset -c 4 bash tools/benchmarks/dot/evidence/2026-12-19-shared-extract-layouts/reproduce.sh
```

## Results

On Linux AMD64 (AMD EPYC 9V74), all three layouts passed the same
864 preflight comparisons and the bounded manuscript suites.

| Shared vs. clean | Default | Seed 7 | Seed 23 |
|---|---:|---:|---:|
| 512-row policy | -0.35% | -3.57% | -2.70% |
| Checksum | -1.69% | +1.07% | -1.89% |
| Governed execution | -0.29% | +2.07% | +0.03% |

Negative is faster. The policy favored the shared-fetch mode at the
paired median in all three layouts, but only seed 7 excluded zero
against clean source (95% interval 2.65% to 8.23% faster). The
same-binary comparison to syntax-only excluded zero only at seed 23
(2.70% faster, interval 1.24% to 5.50% faster). Neither control
showed a consistent slowdown versus clean, but the default checksum
was 1.00% slower with the selector on vs off in the same binary.
Allocation counts did not change. See the complete intervals and
raw data in results.

**Research-only.** There is a small, consistently favorable direction
for the policy, not a stable enough net gain to adopt this version.
The repeat work concentration in compound checks remains worth
studying separately, with a meaningful gain and clean guardrails
needed before any maintained-runtime change. Main stays unchanged.
