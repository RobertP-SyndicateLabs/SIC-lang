# H.8b: measure and qualify the complete optimized runtime on Linux

The comparison holds the SIC manuscripts fixed. It includes the final
production changes, which the earlier `8b0c5d4` timing did not cover.
This commit records evidence only, not a change to language behavior.

| Lane | Commit | Tree |
|---|---|---|
| Gate H | `391e294fb69601335d55c3451f3d49e74247a17c` | `650ba5d48eb86e1d8ee86ca8fac9fbdd9213eae3` |
| Full optimized candidate | `3b9f461fb686b4bba3503cda0613a3c9285e70c9` | `dd64cc70fc7cc3076283b76d47a51b1db859154c` |

Candidate Go source, package tests and module configuration in
`canonical`, `compiler`, `cli` and `go.mod` match the last production
commit, `e3e08e875ad92246891f3215a23a29c47841a495`.
The H.8a harness fix is an unchanged ancestor on `dot/optimizations`.

## Results

Linux x86-64, AMD EPYC 9V74, Go 1.26.4, Python 3.12.16. The
[cumulative fixture corpus](../2026-12-18-cumulative/README.md) is
unchanged. The two CLIs matched status, stdout and stderr byte for
byte on 56 cases: 42 successful, 13 refusals without output, and
one refusal that preserves authorized prior output. Each timed case's
expected stdout is also checked independently on every sample. The
new comparator runs its validations even under optimized Python.

Fresh-process timings are pinned to CPU 4 with GOMAXPROCS=1.
Two untallied warmup blocks precede 31 measured paired blocks;
case and lane order are shuffled deterministically. Medians are in
milliseconds. See the [raw measurements](results/runtime-raw.csv)
and [paired summary](results/timings.txt) for block wins and
descriptive bootstrap intervals.

| Workload | Gate H | Optimized | Paired time change |
|---|---:|---:|---:|
| Launch and print | 3.915 | 4.020 | +8.57% (inconclusive) |
| Checksum | 74.001 | 46.193 | -36.32% |
| Branch and WORK invocation | 157.480 | 107.354 | -31.60% |
| Exact arithmetic | 45.210 | 21.137 | -55.20% |
| Governed execution | 46.855 | 33.416 | -30.19% |
| Governed storage spill | 33.150 | 26.623 | -17.35% |
| JSON | 79.001 | 69.051 | -11.31% |
| Wide integer, 128-bit operand | 66.801 | 31.203 | -54.04% |
| Wide integer, 1,024-bit operand | 76.148 | 34.177 | -53.72% |
| Wide integer, 4,096-bit operand | 104.804 | 49.996 | -51.33% |

Launch-and-print did not show a clear improvement; its interval
crosses zero and doesn't rule out a startup regression. The
execution gains are comparisons to Gate H on this host, not
comparisons to other languages or estimates of future Runic gains.

## Repeat

In a checkout with both pinned commits available and native Linux
Go 1.26.4, Python, and Bash:

```sh
SIC_H8B_CPU=4 bash tools/benchmarks/dot/evidence/2026-12-19-h8b-runtime/repeat.sh
```

Use another available CPU or omit the affinity variable. Add
`--qualify-only` to skip timings. The script archives both inputs in
scratch space without changing any branch or checkout. The focused H.8c
JSON-boundary expansion and physical Fold qualification remain separate.

The candidate CLI also [cross-built for Android ARM64](results/android-cross-build.txt)
with CGO disabled. It was not executed on Android.

Both [Gate H](results/qualification-h.txt) and the
[full candidate](results/qualification-dot.txt) passed their complete
Go suites, vet, race tests, eight H71 CLI pairs with drift detection,
and the H7 native Linux interrupt/shutdown check.
