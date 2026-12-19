# Cumulative SIC-Lang benchmark: Gate H vs the full Dot branch

Baseline: `391e294fb69601335d55c3451f3d49e74247a17c`
(tree `650ba5d48eb86e1d8ee86ca8fac9fbdd9213eae3`).
Candidate: `8b0c5d4820b9d528aa39f4357f6bc6eea2fc5922`
(tree `9934fe2ddbad9ea4ab69e03699107336c52c33ad`).
No GitHub refs or production source changed in this benchmark round.

Fresh CLI: same AMD EPYC 9V74 Linux x86-64 environment and Go 1.26.4,
GOMAXPROCS=1, pinned CPU 4. For each workload, 31 randomized pairs with
two warmup rounds omitted and outputs checked on every sample. Percent
changes are medians of within-pair ratios. These are not sums of previous
experiments. Raw sample CSVs, transcripts, and the exact scripts are included.

| Workload | Gate H median | Dot median | Paired time change |
|---|---:|---:|---:|
| Integer checksum, 25k | 69.40 ms | 44.63 ms | -33.83% |
| Branch-and-call, 25k | 159.67 ms | 104.73 ms | -33.71% |
| Exact fractions, 12k | 46.26 ms | 21.89 ms | -52.45% |
| Protected branch, 12k | 45.65 ms | 32.66 ms | -26.59% |
| Two-destination protected branch | 31.16 ms | 25.88 ms | -16.31% |
| JSON interpretation/extraction | 76.30 ms | 66.01 ms | -13.65% |
| Wide exact comparison, 4,096-bit case | 108.84 ms | 50.69 ms | -52.26% |

Launch-plus-print was effectively unchanged. The CLI table covers governed
and ordinary execution paths, not parallel throughput or arbitrary apps.
Bootstrap intervals describe sampled timing variation, not uncertainty
from other hardware, source programs, or environment designs.

## Matched capacity-policy comparison

This is the same 512-row rule with exact rational reserve and capacity
checks, normalized result, and no partial stdout on late rejection. Each
implementation passed 35 cases with the independent exact integer-tick
oracle. Protocol: bounded JSON and application constraints, not a claim
of equivalent full language governance. See BENCHMARK-original.md.

| 512-row median time | Gate H | Dot tip | Python | Go |
|---|---:|---:|---:|---:|
| Fresh CLI | 19.093 ms | 12.065 ms | 22.749 ms | 2.549 ms |
| Resident process | 14.177 ms | 7.603 ms | 1.652 ms | 0.905 ms |

Fresh matched case: 37.95% less paired time vs Gate H (30/31 wins).
Resident: 45.66% less paired time (11/11 paired blocks). Resident timing
keeps source in memory but executes SIC's usual source-validation API each
time; it does not use a cached parsed manuscript or parsed JSON input.
Fresh timing includes launch/file work. Dot beats Python at this one
fresh CLI task; it still takes about 4.6x Python's and 8.4x Go's time in
this resident comparison. Neither observation generalizes to every workload.

The top CPU profile explains why basic startup work is not the largest
remaining throughput target: in this sample, around 96% of candidate CPU
time was under instruction execution and 49% under expression evaluation.
Structured JSON interpretation was around 16%; source Check was around 4%.
These cumulative shares overlap and do not show removable costs. For the
next targeted experiment I would inspect JSON token processing separately
from consequences and expression dispatch, preserving the current input
validation, exact numbers, refusal precedence, and live lifetime polling.

## Fold qualification

The accompanying fold-qualify.sh fetches only the pinned public Git
revisions, verifies their tree fingerprints, builds both with the locally
installed Go toolchain, runs the Dot Go test suite and vet, exercises H71
and H7, and compares 56 CLI outcomes byte-for-byte. It makes a new temporary
workspace and retains the log and builds. It never pushes or modifies an
existing checkout. From this evidence folder in a checkout on Termux:

```sh
bash fold-qualify.sh
```

The Linux rehearsal is included. Physical Fold execution was not performed
here. The existing Linux race qualification belongs to the candidate
round; this native helper runs ordinary tests and vet, not the race suite.

## Reproduction on Linux

Use Go 1.26.4 and CPython 3.12.16. From this evidence directory, set
H and DOT to disposable worktrees checked out at the exact revisions above:

```sh
for v in h dot; do
  repo="$H"; [ "$v" = h ] || repo="$DOT"
  (cd "$repo" && go build -buildvcs=false -o "$OLDPWD/sic-$v" ./cli)
done
go build -buildvcs=false -o policy-go policy.go
python3 prepare_warm.py
go build -buildvcs=false -o warm-go-bin warm-go/*.go
for v in h dot; do
  repo="$H"; [ "$v" = h ] || repo="$DOT"
  cp -r warm-sic "warm-$v"
  (cd "warm-$v" && go mod init dot-policy-benchmark &&
   go mod edit -require github.com/RobertP-SyndicateLabs/SIC-lang@v0.0.0 \
     -replace "github.com/RobertP-SyndicateLabs/SIC-lang=$repo" &&
   go build -mod=mod -buildvcs=false -o "../warm-$v-bin" .)
done
export GOMAXPROCS=1
# Choose a valid CPU if core 4 is unavailable.
taskset -c 4 python3 run_cumulative_cli.py
taskset -c 4 python3 run_cumulative_policy_fresh.py --sic ./sic-dot
taskset -c 4 python3 run_cumulative_policy_warm.py
```
