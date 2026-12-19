# Bounded exact-integer JSON arrays

Baseline source: `8b0c5d4820b9d528aa39f4357f6bc6eea2fc5922`.
Candidate code: `1002bdc34a3e3a4725dc3afcce303cbfce8edbab`.
Candidate code tree: `2ec2ceba80405008c8658b1268a757fc3bfbe450`.
The documentation-only intervening commit does not change the baseline compiler.

A document of at most 64 KiB whose root is an array, whose bytes are
limited to array syntax, JSON whitespace and integer spellings, and
whose syntax passes the Go standard JSON validator can use a narrow
decoder. It avoids generic token boxing, uses the ordinary exact integer
parser and immutable list constructor, and traverses values in the same
order with the same pre-node liveness, node, and depth checks. The
existing UTF-8 and scalar-escape pass remains before either path. The
additional preflight consumes at most 64 KiB before the next
decoder checkpoint; it does not publish anything. Documents outside
that proof go unchanged through the general decoder. No shape or value
is cached across executions.

The differential tests compare kind/value identity, captured accounting,
error type/text, and exact polling counts with the general decoder.
They exercise 700 seeded valid nested arrays and malformed counterparts,
plus boundaries for depth, expanded integer size, the eligibility cap,
mixed domains, and Unicode. Full Linux tests, vet, race checks and Gate H
H71/H7 CLI boundaries are the qualification used for this change. Native
Fold execution remains pending.

## Measurements

Linux x86-64 AMD EPYC 9V74, Go 1.26.4 with GOMAXPROCS=1, single logical
CPU (CPU 4 for end-to-end, CPU 5 for decoder allocation benches).
All percentages below are medians of within-pair changes.

| Workload | Before | After | Paired time change |
|---|---:|---:|---:|
| Decode the 512-row policy JSON only | 0.778 ms | 0.287 ms | -63.1%, 11/11 wins |
| Decode 1,024 nested integer rows only | 2.076 ms | 0.961 ms | -53.7%, 10/11 wins |
| Decode small mixed object, unaffected control | 4.07 us | 3.91 us | +0.36%, 5/11 wins |
| End-to-end 512-row policy, resident API | 7.215 ms | 6.739 ms | -5.59%, 9/11 wins |
| End-to-end 512-row policy, fresh CLI | 12.264 ms | 10.957 ms | -5.97%, 20/31 wins |

The policy decoder alone used 12,185 to 2,059 allocations per call,
with 30.5% less allocation traffic (not a peak RAM claim). The mixed
object control had identical allocation counts. All 35 matched-policy
cases passed the reference oracle in each of four implementations.
Resident Python (1.648 ms) and Go (0.807 ms) remain faster for the
complete 512-row application benchmark. No claim is made for large
documents above the fast-path limit, arbitrary JSON, or language-wide
speed. The broader CLI regression spot checks are saved in the raw CSVs.

## Reproduce

Use the adjacent cumulative evidence folder as a disposable benchmark
workspace. It provides the policy source templates, fixtures, and
sentinels. Follow its build recipe with this baseline and candidate,
but name the CLI binaries sic-base/sic-num and resident binaries
warm-base-bin/warm-num-bin. Run these scripts from that workspace:

```sh
GOMAXPROCS=1 taskset -c 4 python3 /path/to/compare_num_fresh.py --sic ./sic-num
GOMAXPROCS=1 taskset -c 4 python3 /path/to/compare_num_warm.py
GOMAXPROCS=1 taskset -c 4 python3 /path/to/run_num_sentinels.py
```

For decoder allocation tests, temporarily copy
numeric_decoder_bench_test.go.txt to compiler/perf_local_test.go in each
disposable worktree. Build each with go test -c -buildvcs=false, naming
the outputs decode-bench-base and decode-bench-num. From the benchmark
workspace set SIC_JSON_FIXTURES to its absolute fixtures directory and
run run_numeric_decoder_alloc.py. Remove the temporary harness afterward.
