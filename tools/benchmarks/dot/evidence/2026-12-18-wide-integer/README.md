# Exact wide-integer arithmetic: ledger workload

Baseline: `e53bac18384e429a028e7b08cbb079d8c0876334`.
Candidate source commit: `e3e08e875ad92246891f3215a23a29c47841a495`,
exact code tree `7ab687caff6a3f378a1e8c1de151324f27ff83f4`.

Expanded integer addition and subtraction now read immutable operands
into a distinct, fresh result. Transferring that fresh result avoids a
second copy after the same magnitude ceiling and signed-int64
normalization check. Comparison reads the same immutable operands
without copying their backing values. Construction from possibly
caller-owned operands still copies. Multiplication, division,
resource charging, authority, observation and publication behavior
were not changed. New tests exercise mixed magnitudes and signs,
int64 promotion and demotion, full-ceiling overflow, retained snapshot
independence and an exact big.Int oracle.

## Contract and timing

A deterministic running exact-integer ledger adds one credit, wraps
the balance by four credits when it passes the upper threshold, and
prints the final balance and count of wraps. The oracle uses the
closed-form four-step cycle instead of the loop. Three timed cases
use 12,003 updates and 128-, 768- (negative start), and 3,072-bit
opening balances. A 48-bit control and zero-iteration case were also
qualified against the oracle. This is exact arithmetic/ordering
with the same application inputs, not comparative authority or
resource-accounting parity.

Linux x86-64 AMD EPYC 9V74, Go 1.26.4 and CPython 3.12.16,
GOMAXPROCS=1. Single pinned core for primary wall times, 21 randomized
fresh rounds (two excluded warmups), and seven randomized resident
blocks with five timed executions per host and two warmups. Go and
Python load their parameter object outside resident timing but
convert its decimal integers on each execution. SIC uses the
existing ExecuteCanonical API, including source checking. Measurements
include the output rendering work in all cases. These are
workload-specific, not general language rankings.

| Workload and mode | SIC before | SIC after | Paired change | Python | Go |
|---|---:|---:|---:|---:|---:|
| 128-bit fresh | 39.741 ms | 33.734 ms | -16.07%, 19/21 | 24.077 ms | 2.249 ms |
| Negative 768-bit fresh | 41.827 ms | 34.089 ms | -13.18%, 18/21 | 24.485 ms | 1.926 ms |
| 3,072-bit fresh | 44.737 ms | 36.267 ms | -19.17%, 21/21 | 25.788 ms | 2.930 ms |
| 128-bit resident | 31.288 ms | 26.645 ms | -15.32%, 6/7 | 0.612 ms | 0.317 ms |
| Negative 768-bit resident | 31.733 ms | 28.231 ms | -11.43%, 6/7 | 0.996 ms | 0.388 ms |
| 3,072-bit resident | 35.450 ms | 33.162 ms | -6.95%, 4/7 | 2.054 ms | 0.790 ms |

A separate nine-pair resident Go benchmark of full SIC manuscript
executions isolated allocation traffic. At 3,072 bits it fell from
41.70 MB to 11.26 MB per execution (-73%), and allocation count fell
from 213,282 to 90,250 (-58%). The 128-bit case used 48% fewer bytes
and 58% fewer allocations. The 48-bit control had no material change
in time or allocations. Allocation traffic is not peak RSS.

Verified identical exit status, stdout, and stderr for 53 existing
policy and sentinel cases, plus the five new ledger oracle cases in
SIC baseline, SIC candidate, Go and Python. Linux full tests, vet,
race checks, eight H71 pairs and the expected drift-detector negative
control, and H7 signal/rebind were exercised. Native Fold execution
remains pending.

## Reproduction

From a scratch copy of this directory with BASE and OPT set to the
absolute paths of the checked-out baseline/candidate source trees:

```sh
for v in base opt; do
  repo="$BASE"; [ "$v" = base ] || repo="$OPT"
  (cd "$repo" && go build -buildvcs=false -o "$OLDPWD/sic-$v" ./cli)
  mkdir "warm-$v"
  cp wide_resident.go.in "warm-$v/main.go"
  (cd "warm-$v" && go mod init local-ledger &&
   go mod edit -require github.com/RobertP-SyndicateLabs/SIC-lang@v0.0.0 \
        -replace "github.com/RobertP-SyndicateLabs/SIC-lang=$repo" &&
   go build -mod=mod -buildvcs=false -o "../wide-warm-$v" .)
done
go build -buildvcs=false -o ledger-go ledger.go
GOMAXPROCS=1 taskset -c 4 python3 run_wide.py
```

The script regenerates the three timed and two control manuscripts.
For allocations, use the included benchmark template, copying it as
compiler/perf_local_test.go into each disposable worktree and building
test binaries using go test -c -buildvcs=false -o PATH ./compiler.
Name the outputs ledger-bench-base and ledger-bench-opt, set
SIC_WIDE_FIXTURES to the absolute generated fixtures directory, and run
run_wide_alloc.py on one core. Remove the temporary benchmark test afterward.
