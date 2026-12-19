# Where the operand work repeats

The measurement has two entirely separate lanes. CPU profiles use
unchanged production source with benchmark harnesses only. An
invasive count-only build observes visits, separate checks and repeated
binding searches; it is never benchmarked. Both execute real checked
manuscripts and check output. Capacity uses the independent policy
oracle; checksum uses the fixture's independent integer recurrence.

In the count-only lane, a preflight is one invocation of the
consequence admission function after its lifetime check. Within that
one preflight, a repeat is a second or later lookup of an identifier
in the same frame chain, whether in the same scanner or another
scanner. No source names or values are printed. These are counts of
logical searches, not internal hash probes. A fraction check inspects
a retained value kind while an authority/protection check inspects
whether the binding is marked; these checks are not interchangeable.
References actually evaluated after preflight and the separate
control-admission passes are deliberately not deduplicated.

| Count | Zero rows | 512 rows | Checksum |
|---|---:|---:|---:|
| Preflights | 11 | 6,015 | 75,005 |
| Expression nodes actually evaluated | 24 | 31,180 | 325,007 |
| Evaluated reference reads | 6 | 12,956 | 125,003 |
| Binding searches inside preflight | 8 | 23,710 | 125,003 |
| Repeated name within that preflight | 3 | 12,291 | 0 |

For 512 rows the repeats break down as 1,537 within the fraction
family, 6,144 within protection inspection, and 4,610 across the two.
About 52% of preflight lookups revisit a name in that preflight.
Checksum is the negative control: its tested expressions do not
offer this same reuse opportunity.

```sh
taskset -c 4 bash tools/benchmarks/dot/evidence/2026-12-19-operand-cost/reproduce.sh
```

## Uninstrumented CPU profiles

Two 3-second samples per workload, Linux AMD64 EPYC 9V74, Go 1.26.4,
GOMAXPROCS=1 and CPU-4 affinity. Row profiles use a checked manuscript
and fresh executor state so that source checking does not obscure
the runtime. The checksum uses the public path.

| Inclusive CPU sample share | Zero rows | 512 rows | Checksum |
|---|---:|---:|---:|
| Consequence admission | 0.28–0.58% | 17.69–19.48% | 19.29–20.71% |
| JSON interpretation | 95.36–96.90% | 6.69–7.95% | 0% |

Cumulative times include callees, overlap, and must not be added.
The 52% search repeat rate is neither 52% of time nor a speedup
forecast. Checksum spends time in admission despite **no lookup
repeats within one preflight**, so it is useful as a no-opportunity
control, not an assumed beneficiary.

**Next test:** share the result of fetching the same live binding
within one eligible preflight while independently applying both
rules in their original order. First verify the owner, retained
kind, and visibility semantics are identical and that no effect,
mutation, or lifetime boundary is crossed. A tiny bounded local
record with simple fallback avoids another global lookup table.
Keep checksum and short input in the guardrails and compare clean
source as well as the same binary. This is a profiling result;
nothing has been changed in the maintained runtime or merged.
