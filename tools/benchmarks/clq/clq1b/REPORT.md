# CLQ.1b — Numerical boundary qualification (research)

This experiment separates numeric equivalence from governance and speed claims.
It uses the exact independently reviewed R.3b.1a PC-indexed executor, the
unchanged R.2b original Runic executor, and optimized canonical SIC via the
historical trace overlay. No runtime files are modified or merged.

## Contract and oracle

All inputs are admitted INTEGERs with magnitude up to 65,536 bits. Given
mathematical integers a, b, a fresh local x begins at a. Test seven source
forms: x+b, x-b, x*b, -x, (x+b)-b, (x*b)-x, and sequential x+b then x*b.
Check every arithmetic intermediate; either publish the complete expression,
or refuse at the offending intermediate and retain the last committed x.
For sequential operations a successful first mutation remains observable
if the second mutation fails. No divide/remainder, fractional arithmetic,
input-admission refusal, or unbounded host-memory exhaustion is tested.

37 fixed input pairs per form (259 total) cover signed int64 extrema,
promotion and demotion, zero/cancellation, positive and negative wide
values, limit-1/limit/over-limit results, multiplication with 32,768-bit
inputs, overflow with small eventual algebraic result, and second-mutation
failure after a successful commit.

fixtures.py computes an independent Python arbitrary-precision oracle using
absolute comparison with 2^65536-1. The Python comparator instead uses
bit_length, Node BigInt compares precomputed signed bounds, Go math/big and
GMP use magnitude bit length. These are intentionally straightforward
complete-expression implementations using private arithmetic state.
Always-exact storage is legitimate; external comparators are not claimed
to use SIC's physical promotion/demotion representation. The C and C++
lanes deliberately share one GMP kernel; not independent arithmetic
implementations.

The SIC harness independently checks complete canonical/reference/PC
execution fingerprints (diagnostics, cause, source positions, accounting,
lifetime and restoration), the independent oracle's numerical result or
failure type, exact old value recorded from actual canonical mutation
state at refusal, unchanged original arguments and restored call depth.
The external comparators do NOT match diagnostic spans, logical charges,
cancellation, authority, publication, or whole runtime semantics. They
return only numerical status and result/last committed local.

## Reproduction and privacy of large evidence

Run bash reproduce.sh OUT from this research folder with exact Go 1.26.4,
Python3, Node, GCC/G++, libgmp development files, and full git history.
The script independently builds all runners and a pinned trace overlay,
generates exact full decimal fixtures, compares byte-for-byte outputs with
the oracle and retains SHA256SUMS, case identifiers, bit lengths, status
and hash of the final observed local value. Very large decimal strings
are regenerated rather than committed as multi-megabyte evidence.
All full data remain reproducible from the source. PGO off.

## Follow-on performance boundary

The correctness qualification above is separate from performance comparisons.
No numerical superiority claim follows from correctness alone. A matched timing design would use prepared, trace-free
SIC execution and preloaded comparator kernels, all paying exactly the
same numerical checks, with runtime-dependent operands covering these
widths and both successful and refusal paths. Full initialization,
verification and fresh admission should remain separately labelled for SIC.

For process startup, use one CLI/harness command per language with identical
stdin size, parse, exact calculation, output size and oracle check outside the
timed region; separate process startup/no-op and in-process prepared
measurements, avoid subtracting startup measurements, and pin compiler,
runtime/flags, affinity, session order and warmed versus cold boundary.
A Go test harness is not actual SIC CLI, so production CLI comparisons
remain pending. Follow-on CLQ.2 must separately implement and qualify
logical charging, cancellation, last-commit ordering, refusal precedence
and observable diagnostic provenance; mathematical equivalence alone is
not equivalent governance.

## Recorded outcome

All 259 cases passed: 206 successful exact results and 53 required
numerical-limit refusals. All 259 canonical/original Runic/PC Runic
fingerprints matched; 777 SIC invocations in this explicit test.
Each of Python, Node, Go, C/GMP and C++/GMP independently matched all
259 expected state/result/refusal outcomes (1,295 external invocations).
All six result streams (five external lanes and the validated SIC
fingerprint lane) were byte-identical to the independently generated
expected stream. Exact compact case inventory and hashes are under
results/, including the complete qualification log and environment.
This is the initial bounded numeric qualification only; no elapsed
speed claim is made from test duration.

The narrow follow-up harness (`timing.sh`, `timing_*.py`,
`timing_sic.go.txt`) times same-input checked add/sub expression cases
across sign transition, wide, near-ceiling success and required-intermediate
refusal, with alternating independent operands, no decimal conversion
inside timing, nine rotating lanes including identical-PC placebo,
two sessions and explicit warmup. It was executed and the raw observations are retained separately from
numerical correctness. For refusal, timed trace-free SIC checks the
actual error category, not the previous local value; that state was
observed in the separate trace qualification. External timed lanes still
compare the actual unchanged local. Timing preparation and CLI startup
are not included; cross-language governance still differs.

## Measured numeric-boundary timing

The pinned trace-free PC executor, unchanged original Runic and optimized
canonical paths were compared with the five qualified comparator kernels.
Same Linux AMD64 host (AMD EPYC 9V74), CPUs 0 and 8 in separate sequential
sessions, GOMAXPROCS=1, Go PGO off. Workloads alternate preconstructed
runtime operands; each call verifies actual success value or refusal.
SIC pays normal invocation, logical resource and cancellation obligations.
The other lanes pay the equivalent tested numeric obligations only.
Calibration targets at least 20 ms, with extra 50 ms JIT warmup for Node.
First block discarded; remaining nine blocks rotate/reverse all lane
positions in each session. Median ns/call and median paired ratios are
different statistics. No subtraction of launch/setup; none of these
measures full fresh CLI admission. Full raw 720 rows / 648 retained,
per-session paired medians, wins and placebo are in results/timing/.

PC compared with raw checked external execution (paired PC/external
latency ratio; above 1 favors the external lane):

| Group | Python | Node | Go | C/GMP | C++/GMP |
|---|---:|---:|---:|---:|---:|
| Signed transition | 5.967x | 28.682x | 13.424x | 26.298x | 27.823x |
| Wide | 4.703x | 19.500x | 9.537x | 22.670x | 22.973x |
| Near-limit success | 1.055x | 1.961x | 2.546x | 4.259x | 4.370x |
| Intermediate refusal | 1.095x | **0.671x** | 1.586x | 2.375x | 2.442x |

The original exception-based Node comparator appeared slower than PC
on the intermediate refusal workload (PC 16/18 wins, about 1.49x faster).
However an exception allocation and its traceback are not logically required
for external numerical equivalence. Therefore we explicitly challenged the
apparent advantage without changing SIC or its obligations. The targeted
follow-up ran both original exception-based and direct status-return Python
and Node, PC and identical PC placebo, on the same two CPUs and same
near-ceiling success and intermediate-refusal fixtures. Status-return
variants use the same exact signed ceiling and every intermediate check,
returning the previous local on refusal; each timed outcome is checked.
All six positions rotate through six retained blocks per session.
Raw 168 / retained 144 observations are in results/timing-status/.

| Group | PC median ns | Python status median ns | Node status median ns |
|---|---:|---:|---:|
| Near-limit success | 4,956.5 | 5,469.7 | 3,046.0 |
| Intermediate refusal | 3,954.4 | 3,104.8 | 1,821.8 |

Corrected paired results:
- **Node status is 2.136x faster than PC on intermediate refusal.**
  Session medians 2.219x and 1.988x, all 12 pairs favor Node;
  exception-based Node still loses at 0.654x comparator/PC speedup.
  The apparent PC victory disappears with a legitimate cheaper diagnostic
  mechanism. This does not reduce numerical fidelity.
- Python status is 1.251x faster on intermediate refusal, both session
  medians favorable. Near-ceiling success PC is about 1.13x faster than
  Python status in targeted measurements, with 9/12 wins; but the original
  primary comparison slightly favored Python (1.055x) and identical-PC
  placebo varied materially (up to 1.105x paired near-limit success).
  This is a scoped observation, not dependable superiority.
- Short prepared kernels, invocation boundaries, per-call checks and
  comparator language implementation choices matter. The native
  GMP kernels use fresh private scratch each invocation; faster legitimate
  implementations may exist. No language-wide or fully governed speedup
  follows from this table.

888 total raw observations, 792 retained, validated unique keys,
positive durations/counts and complete balanced retained positions.
No timing rows discarded except defined initial block. Reproduce with
`bash timing.sh OUT` and `python3 timing_summary.py OUT`, then
`bash timing_status.sh OUT2` and `python3 timing_status_summary.py OUT2`.
Status variants are generated from the same source; the independent
oracle check runs during every measured invocation. Main stays untouched.
