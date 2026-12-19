# Delay the syntax table until a loop has demonstrated reuse

Reference: `76bd1e07ee4288d84ce9da467feea060cc4d41df`.
This same-binary experiment compares four ways to run the existing
tree walker:

- **Plain:** original consequence inspection, no syntax table.
- **Eager:** create the bounded syntax table when the executor starts.
- **Repeat 1:** create it only after one `REPEAT` body completes
  normally, so the executor is about to revisit the same condition.
- **Repeat 16:** require 16 normally completed bodies in one invocation
  of a `REPEAT` before creating the table. Several unrelated short
  loops are not combined. An early return or failure does not activate
  the table. Repeated WORK calls without a qualifying loop are not
  covered by this heuristic.

After activation the table is identical to the
[syntax-only prototype](../2026-12-19-syntax-shape/README.md).
This adds no cached execution decisions, values or authorities and
does not skip any lifetime polls or change logical charges.
Tests compare output, diagnostic text and deterministic cancellation
poll counts across six fixtures and eight cutoffs, and verify the
specified activation behavior below, at and across thresholds.

## Reproduce

Use Go 1.26.4 and Python 3.12. TRY is a clean disposable checkout at the
reference; SOURCE is the root of the checkout containing this evidence,
D is this evidence directory, and OUT is an empty scratch directory.

```sh
python3 "$D/prepare_delayed.py" "$TRY"
(cd "$TRY" && gofmt -w compiler/canonical_bridge.go compiler/delayed_syntax_probe_test.go && go test -c -buildvcs=false -o "$OUT/probe" ./compiler)
SIC_CAPACITY_PROFILE_ROOT="$SOURCE" "$OUT/probe" -test.run '^TestDotDelayedSyntax' -test.v
(cd "$OUT" && GOMAXPROCS=1 taskset -c 4 python3 -O "$D/run_delayed.py" "$OUT/probe" "$SOURCE")
(cd "$TRY" && SIC_CAPACITY_PROFILE_ROOT="$SOURCE" go test -race -count=1 ./compiler -run '^TestDotDelayedSyntax')
```

Use another available CPU if needed. This is a benchmark-only
experiment; nothing here applies the candidate to `main` or changes
the previously Fold-qualified runtime.

## Linux results

Linux x86-64, AMD EPYC 9V74, CPU 4, GOMAXPROCS=1, Go 1.26.4.
Eleven randomized matched blocks, 75 ms Go benchmark windows.
All lanes use the same binary and include parsing, validation and
execution. Differences below are paired time changes against plain
(negative is faster); bytes per operation are allocation traffic,
not peak memory. See [paired report](results/timing.txt) and
[raw results](results/delayed-raw.csv).

| Case | Eager | Repeat 1 | Repeat 16 |
|---|---:|---:|---:|
| Trivial output | +0.02% | +0.85% | +0.71% |
| 8-row policy | +5.60% | +0.43% | -1.20% |
| 128-row policy | -13.59% | -6.18% | -7.73% |
| 512-row policy | -4.46% | -7.22% | -1.89% |
| Checksum loop | -14.56% | -16.87% | -15.73% |
| Governed loop | -10.69% | -9.25% | -4.05% |

Repeat 16 allocated exactly the same as plain on the trivial and
8-row cases. On the latter it avoided the eager lane's additional
4,649 bytes and 11 allocations per operation. The eight-row timing
was mixed (6/11 repeat-16 wins versus plain). Delaying to 16 retained
the checksum gain in this run but not all of the policy benefit.
Repeat 1 retained more of the larger-workload benefit in several
cases, but it still paid the table allocation at eight rows. None
of the policies established a general win, and the same-binary run
does not establish which threshold to ship. Native Fold measurements
and more workload mix remain useful before selecting an activation
rule. No production runtime change was made.

The [focused Linux race run](results/race.txt) passed both parity and activation tests.
