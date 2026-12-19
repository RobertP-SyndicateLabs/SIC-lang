# Governed capacity-release policy: exact arithmetic without per-row fractions

This executable operations-policy fixture checks eligible requests,
leaves at least 3/2 of each row's capacity in reserve, and commits eligible
releases in input order subject to a batch quota of 320. It refuses a
malformed or out-of-range declared row and publishes the total only
after the full declared batch is validated. Ordinary ineligibility is
not a malformed-batch refusal. This is a realistic fixture, not a
deployment against live operations.

The new SIC manuscript changes application arithmetic, not the SIC
runtime. Because denominators must be in 1..12, every request can be
represented exactly in units of 1/27,720. All unit variables fit in
ordinary signed integers: each capacity and request is at most
14,192,640 and 170,311,680 units, respectively, and a running candidate
total is at most 179,182,080 units. These are bound calculations, not
benchmark observations. The implementation converts the final total to
a FRACTION once. Parsing, row order, and failure-before-output behavior
are retained. The rewritten manuscript has its own source coordinates
and its own logical step schedule; it is not a drop-in replacement for
a caller depending on the original manuscript's exact steps or spans.

## Qualification and comparison

- 35 historical cases plus 71 new cases. Across all six lanes: 44
  successful exact values and 62 categorized no-output refusals per lane.
- The two SIC manuscripts also pass a pre-cancel check and two
  deterministic host cancellation points each, with no output. SIC
  preserves the original engine's cancellation mechanism. The
  [diagnostic snapshot](results/capacity-diagnostics.json) retains the
  full SIC diagnostics, rather than equating shifted source locations.
- Go and CPython each have a rational and a scaled-integer policy lane.
  They enforce the same case-tested business rules and integer JSON
  numeric tokens, not SIC's complete interpreter, lifetime, diagnostic
  geometry, structured resource, or authority model. The corpus is
  bounded; this is not full JSON-frontend equivalence.
- Host process and file startup are excluded. SIC's public
  ExecuteCanonicalContext entry point validates the source on each
  call; all lanes parse the input and produce the result or refusal.
  SIC alone receives a live host cancellation context. No Fold timing
  is reported here.

## Linux results

AMD EPYC 9V74 x86-64, CPU 4 only, Go 1.26.4, CPython 3.12.16.
13 randomized blocks and seven observations per lane after two
warmups; independent medians in milliseconds. See [raw data](results/capacity-raw.json)
and [paired comparisons](results/results.txt).

| Case | SIC fractions | SIC scaled | Go rational | Go scaled | Python rational | Python scaled |
|---|---:|---:|---:|---:|---:|---:|
| 8 rows | 0.248 | 0.192 | 0.013 | 0.003 | 0.029 | 0.008 |
| 128 rows | 1.999 | 1.600 | 0.220 | 0.053 | 0.407 | 0.089 |
| 512 rows | 7.340 | 5.967 | 0.972 | 0.276 | 1.662 | 0.356 |
| 512 rows, late refusal | 7.176 | 6.108 | 1.015 | 0.216 | 1.619 | 0.357 |

The rewrite cut paired median time 20.69% for 128 rows (12/13
blocks), 19.21% for 512 (12/13), and 13.83% for late refusal (13/13).
Small results were mixed. Using the same algorithm in all languages,
SIC still trailed the scaled Go and Python references in every block.
This is a real improvement in the SIC manuscript, not a language
speed win or equivalent enforcement claim. The residual gap justifies
profiling row extraction, value dispatch, and other interpreter costs
separately instead of tuning more arithmetic microbenchmarks.

## Run on a physical Fold (Termux) or Linux

From this checked-out optimization branch, with git, Go, Python 3, and
Bash available:

```sh
bash tools/benchmarks/dot/evidence/2026-12-19-capacity-policy/reproduce.sh
```

Use `--qualify-only` to skip timing. On Linux, the measured affinity can
be recreated by prefixing the command with `GOMAXPROCS=1 taskset -c 4`.
On Android report the physical device, reported architecture, and any
affinity or thermal conditions; do not assume Linux values transfer.
The script verifies the pinned tree, copies its source to a temporary
directory, compiles there, and keeps the raw data and log there. It
does not write to the checkout or change branch refs.

The [Linux reproduction rehearsal](results/rehearsal.txt) and
[race-instrumented policy parity run](results/race.txt) passed.
The launcher [cross-built for Android ARM64](results/android-cross-build.txt);
that does not establish physical Fold results.
