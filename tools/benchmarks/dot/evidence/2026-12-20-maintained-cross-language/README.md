# Fold-qualified SIC-Lang: fresh and warm cross-language re-benchmark

Measured on Linux x86-64, not on the Fold. The SIC candidate uses exact
maintained source `ef70e8d` already qualified on the Fold, with no
experimental switches. It is compared to Gate H and the pre-stack
maintained runtime in the capacity-policy cases. All builds are from
verified Git archives. Results are about these workloads, not languages
in general.

## What matches

- **Capacity policy:** SIC, Go, and CPython use identical JSON payloads and
  measured application row allowances; exact release arithmetic,
  reserve and quota rules, refusal precedence, and public success output
  are checked against the independent rational oracle. The existing
  560-input/allowance check is repeated on the maintained candidate.
  Timed cases include 8 and 512 rows, refusal after 17 inspected rows, and
  a bad final row. Go and Python do not reproduce SIC's general runtime
  authority, cancellation, resource accounting, or diagnostics.
- **Checksum:** SIC, Go, CPython, C, and JavaScript (Node) perform the
  unchanged 25,000-iteration recurrence and return the same exact
  result. A zero-iteration fresh process is a startup control, not a
  subtraction from the real workloads. C's timed driver and checksum
  are separate translation units, no LTO; output is checked in all lanes.

## Timing boundaries

Fresh is from process launch through exit and result capture, including
file read and normal runtime startup, not a forced cold filesystem cache.
SIC reads a manuscript with JSON embedded for policy; Go and Python read
the payload directly. Warm excludes process startup. The capacity
controls still parse the JSON each call. SIC is measured both with
source validation on every call and using a test-only checked-manuscript
entry point with fresh executor state (not a supported public API).
For checksum only, the direct-language warm loops exclude final result
formatting; SIC still executes its SAY operation. All results match the
oracle. Results cannot isolate a cost of individual SIC guarantees.

Each timed cell has 21 shuffled blocks of one fresh observation or the
median of seven warm observations. The existing SIC and host policy
timers use two discarded warm calls; direct checksum hosts use 30
discarded calls (including V8 warmup). Confidence intervals resample
the paired within-block percentages. Startup controls are descriptive.
No source integration, language-wide superiority, or new native
qualification claim is made.

From the repository root, with Go 1.26.4, CPython, GCC and Node installed:

```bash
SIC_BENCH_CPU=4 bash tools/benchmarks/dot/evidence/2026-12-20-maintained-cross-language/reproduce.sh
```

Choose a permitted, quiet CPU. The runner writes isolated source and
result directories outside the checkout.

## Results (medians in milliseconds)

| Runtime | Capacity, fresh | Capacity, warm source | Capacity, checked tree | Checksum, fresh | Checksum, warm |
|---|---:|---:|---:|---:|---:|
| SIC Gate H | 16.484 | 10.699 | 10.686 | not measured | not measured |
| SIC pre-stack | 13.028 | 7.159 | 6.826 | not measured | not measured |
| SIC maintained candidate | 11.203 | 5.870 | 5.467 | 46.267 | 36.750 |
| CPython | 24.530 | 0.409 | not applicable | 15.824 | 1.480 |
| Go | 2.936 | 0.403 | not applicable | 2.572 | 0.133 |
| C | not measured | not measured | not applicable | 1.535 | 0.118 |
| JavaScript (Node) | not measured | not measured | not applicable | 88.779 | 0.127 |

The 512-row capacity candidate used 52.30% less paired fresh-process time
than CPython (21/21 wins), but Go still won every fresh block. Against the
same host's pre-stack SIC it took 19.47% less paired time with a checked
tree, and 49.19% less than Gate H. Yet the warm host policy implementations
still finish in about 0.4 ms, versus 5.47 ms even after excluding SIC
validation. The small and refusal cases retain the same fresh/warm ranking.

For checksum, SIC beat Node fresh on this host but not C, Go, or CPython;
all four led warm. The ordinary warm SIC source path is shown in the
table. The checked-tree probe took 40.198 ms, 8.47% more paired time
than the full-source probe in this run. That unexpected result deserves
a repeat and profiling; it does not establish a mechanism. Faster
validation alone cannot account for most of the warm 512-row gap.

[Host](results/host.txt), [qualification](results/qualification.txt),
[all paired summaries](results/summary.txt), and six CSV files containing
all 1,428 measurement rows are under [results](results/).
