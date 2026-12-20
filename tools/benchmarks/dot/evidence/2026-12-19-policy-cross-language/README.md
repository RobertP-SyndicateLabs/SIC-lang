# Exact capacity policy: fresh processes and reused execution

Re-benchmark of the same row-budget policy on a single Linux x86-64
machine. This is not a ranking of whole languages. All lanes perform the
same case-tested exact scaled arithmetic, reserve/quota rules and ordered
admission, match the same application row allowance and refuse without
public policy output. The oracle is the pre-existing rational rule model.
SIC still performs its own resource accounting, cancellation, live
authority and source-positioned diagnostics. Python and Go do not
reimplement those engine guarantees. Generic JSON semantics outside the
tested corpus are not claimed equivalent.

The SIC lanes are Gate H main, the maintained optimized branch (plan
off), and a benchmark overlay of its validation-prepared compound-guard
plan. No production code is changed. The fused variant is not used.

- **Fresh** times file read, process start, parsing, validation as
  applicable, and result/refusal. SIC runs its actual CLI on a manuscript
  with the JSON embedded. The standalone Go binary and CPython script
  read the same JSON from a file. Cold denotes a new process, not an
  evicted filesystem cache.
- **Warm, source** keeps the runtime process and input resident, but
  SIC parses and validates the manuscript on every call.
- **Warm, prepared** gives SIC a checked tree, fresh execution state,
  and a live host context. All three still parse the JSON payload and run
  the policy. This is not an already released public prepared-execution API.

The contract probes ran all 560 input/allowance combinations for each SIC
revision against the independent oracle and exercised both host lanes.
The separate timed entry points check output and success or refusal on all
four measured cases, including an early allowance refusal with 512 rows
supplied and a malformed final row after admitting all 512. The source
review from earlier turns, not this timing run, covers detailed lifetime
and authority observables. This run did not use the physical Fold.

Timing: 21 shuffled paired blocks on CPU 4, one observation per launch, or
seven timed calls following two warmup calls for each warm block. Reported
lane medians are medians of block medians. Confidence intervals use
bootstrap resampling of paired differences in relative time. See
`results/host.txt` for the hardware and exact interpreter/compiler versions.

Reproduce from a checkout of the branch with
`taskset -c 4 bash tools/benchmarks/dot/evidence/2026-12-19-policy-cross-language/reproduce.sh`
using Python 3, Git, and Go 1.26.4. Work happens in isolated clones of
pinned revisions. If CPU 4 is unavailable, use a permitted single CPU.

## 512-row exact result (milliseconds)

| Lane | Fresh process | Warm, revalidate source | Warm, checked manuscript |
|---|---:|---:|---:|
| SIC Gate H | 16.016 | 11.038 | 10.753 |
| SIC maintained optimizations | 12.603 | 7.551 | 6.971 |
| SIC with compound-guard plan | 13.310 | 6.826 | 6.314 |
| CPython standalone policy | 23.837 | 0.400 | 0.400 |
| Go standalone policy | 2.838 | 0.384 | 0.384 |

Python and Go use a single warm measurement; it is duplicated above to
show what each SIC path is compared against. The guarded SIC prototype
won 18/21 fresh-process blocks against Python, with 45.47% less paired
time (95% interval: 41.58% to 48.81% less). Go still led cold on every
512-row block, and both host implementations led warm on every block.
The medians put them roughly 16 times ahead of the prepared SIC entry
point in this workload. This does not quantify the cost of equivalent
host guarantees that the harness does not implement.

On the full 512-row warm **prepared** path, the new plan lowered paired
time 6.79% versus the maintained optimized build (95% interval: 1.93%
to 12.26% less; 15/21 blocks). The cold comparison and full-source warm
comparison against the maintained build were inconclusive. The smaller
case and both early/late refusals are listed in the complete timing log.
This corroborates a focused improvement, not broad parity. With
validation removed the 512-row policy still takes 6.31 ms: prioritize
work done during each row of execution over further startup tuning.
