# Single-owner reads for a private row frame

Diagnostic prototype on the prepared compound-guard overlay. No maintained
source changes. The previous profile attributed about 45% of sampled CPU
to binding work, including about 21% in RWMutex reader atomic operations.
This tests a bounded portion of that cost, not removing locks globally.

A synchronous, bounded syntax allow-list at REPEAT entry rules out WORK
invocation, contextual transfer, ALTAR, observation, parallel passages,
lifetime blocks, suspension, publication, and unknown forms. Only an
independently constructed row table can be marked private. Parent tables,
nested branch tables, and all other runtime storage keep the existing
locking path. If a local table ever receives a protection marker, it
falls back to the original reader for the remainder of its life.
The two private read helpers still look up the exact entry and preserve
existence, empty entries, nearest scope, and marker semantics. Writes,
snapshot generation, cancellation, resource charges, and admission checks
are unchanged. The optimizer does not cache values or protection decisions.

In the separate counter build the successful 512-row run used the private
read path 59,781 times (17,957 payload captures and 41,824 visibility reads,
including local misses). This is a count of operations that use the private
path, not a percentage of time saved. The count executable is not timed
and must not be run concurrently.

Tests cover the exact policy via its independent rational oracle, all six
row allowances and six cancellation cutoffs against the disabled build,
eligibility and rejection of unsupported instructions, nearest-scope empty
shadowing, protected transitions, and concurrent calls sharing one checked
manuscript but not execution state. Retained dynamic marker coverage still
uses the standard guarded path. The focused race run exercises those
independent calls and the live-marker/parity checks.

Reproduce: `taskset -c 4 bash tools/benchmarks/dot/evidence/2026-12-20-private-row-reads/reproduce.sh`
on Linux with Go 1.26.4, Bash, Python 3 and Git. Use another valid CPU where
needed. "Clean" here means the previous experimental prepared-guard build
without the private-table modifications. The same-binary off control has
the code but doesn't enable it. The two linker layouts share one machine;
this is not a physical Fold or cross-language re-run.

## Performance

Initial timing used 15 paired blocks, two linker layouts, the 512-row
policy, and checksum/governed sentinels. The two policy phases were then
confirmed on the same binaries with 19 fresh blocks, longer observations,
different randomization, and no concurrent qualification.

| 512-row phase and layout | Median paired vs prior build (95% interval) | Median paired vs same binary off (95% interval) |
|---|---:|---:|
| Revalidate and run, default | -6.88% [-13.32%, -2.68%] | -5.53% [-8.35%, -0.41%] |
| Revalidate and run, seed 7 | -9.24% [-11.72%, -3.08%] | -11.08% [-14.61%, -4.69%] |
| Reuse checked manuscript, default | -6.92% [-9.85%, -3.83%] | -5.41% [-15.59%, +1.23%] |
| Reuse checked manuscript, seed 7 | -4.41% [-8.34%, -1.27%] | -5.52% [-9.47%, -2.20%] |

In the confirmation, reused-policy standalone medians went from
6.474 to 6.035 ms and 6.463 to 5.928 ms. Median allocation counts were
unchanged. Revalidation is inside a benchmark host, not a fresh OS
launch. The same-binary default reused result was still inconclusive.
The initial sentinels did not establish a slowdown; their wide intervals
do not establish the absence of one.

The complete canonical/compiler suites and focused race run passed.
Retain as a candidate for independent review and second-host/Fold
qualification, not a change to the maintained runtime. Further work
should measure the cost of repeatedly resolving and publishing write
destinations; these experiments deliberately kept writes unchanged.
