# Same-binary syntax memo comparison

Reference checkout: `5912a3e9c9b2ebe4f9a7ddad712d5b855b5eb326`.
The [preceding prototype](../2026-12-19-syntax-shape/README.md) compared
separately linked programs. This repeat selects plain or memo in the
same executable, reducing code-layout and build differences between
lanes. Plain has the shared selector with the table absent and runs
the original inspection functions. Memo is the same bounded,
syntax-only prototype. Neither lane caches authorization, storage
reads, observation provenance, step charges or cancellation results.

The benchmark measures source validation and execution through the
same internal entry point; both callers set a live cancellable stock
context. Each operation gets a new executor, so its table allocation
and syntax classification are included. The benchmark checks output
and diagnostics outside the timed loop. A separate probe matches
outputs, diagnostics and deterministic poll counts on six named
fixtures and eight host-cancellation cutoff settings. This is not a
production change, a secure cache API, or a Fold qualification.

## Reproduce

With Go 1.26.4 and Python 3.12, use a clean disposable checkout of the
reference and a checkout holding this evidence. Let TRY be the
disposable checkout's path, SOURCE the evidence checkout's root, and
D this evidence directory. Use a fresh output directory outside
both checkouts.

```sh
python3 "$D/prepare.py" "$TRY"
(cd "$TRY" && gofmt -w compiler/canonical_bridge.go compiler/same_binary_probe_test.go && go test -c -buildvcs=false -o "$OUT/probe" ./compiler)
SIC_CAPACITY_PROFILE_ROOT="$SOURCE" "$OUT/probe" -test.run '^TestDotSameSyntaxParity$' -test.v
(cd "$OUT" && GOMAXPROCS=1 taskset -c 4 python3 -O "$D/run_same_binary.py" "$OUT/probe" "$SOURCE")
(cd "$TRY" && SIC_CAPACITY_PROFILE_ROOT="$SOURCE" go test -race -count=1 ./compiler -run '^TestDotSameSyntaxParity$')
```

Use an available CPU if CPU 4 is not allowed. The procedure makes
scratch source changes only; it does not update the repo or deploy
anything. Allocation bytes per operation are not peak RSS.

## Results

Linux x86-64, AMD EPYC 9V74, CPU 4, Go 1.26.4, GOMAXPROCS=1.
Eleven shuffled paired blocks; each observation is a 75 ms Go
benchmark measurement from the same binary, with setup excluded.
Numbers below are median paired time differences and independent
median allocation bytes per operation. The
[full summary](results/timing.txt) and [raw samples](results/same-binary-raw.csv)
include absolute times and allocation counts.

| Case | Paired time change | Memo wins | Plain B/op | Memo B/op |
|---|---:|---:|---:|---:|
| Trivial output | +2.36% | 3/11 | 25,465 | 25,657 |
| 8-row capacity | +0.43% | 5/11 | 118,123 | 122,772 |
| 128-row capacity | -5.50% | 8/11 | 417,228 | 421,877 |
| 512-row capacity | -6.89% | 11/11 | 1,357,879 | 1,362,527 |
| Checksum, 25,000 iterations | -5.75% | 8/11 | 4,025,682 | 4,026,824 |
| Governed execution, 12,000 iterations | -1.90% | 6/11 | 4,651,149 | 4,652,308 |

A meaningful part of the larger capacity benefit survived using the
same binary. The 512-row case gained 6.89% paired and allocated
4,648 more bytes per operation (about 0.34%). The 8-row case added
roughly the same traffic, about 3.9%, with no consistent speed benefit.
This isn't a default-everywhere win. A follow-up should test reserving
the table for repeated expression sites, with the original path for
one-shot work, and repeat on the Fold. This does not measure peak
memory and does not authorize production adoption.

The [focused Linux race run](results/race.txt) passed the same-binary parity test.
