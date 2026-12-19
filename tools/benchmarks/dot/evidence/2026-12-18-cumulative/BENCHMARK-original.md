# Matched policy benchmark: exact capacity release

SIC revision 10d23827713f5850739660e70c5f4acd06f57df4,
tree f27727c2b30e12e501638157427fc0d828d1a081. No branch changes.
This is a synthetic, operationally shaped task, not a production deployment.

## Contract

Input is a JSON array: a declared row count, then rows of three integers
(capacity, requested numerator, requested denominator). At most 512 rows of
the declared prefix are processed. Extra values after the declared prefix and
extra fields beyond the three used fields are deliberately ignored on the
permitted JSON input domain. Capacity is 0..512, numerator 0..6144,
denominator 1..12. For each valid request in order, accept its exact rational
amount only if it leaves a reserve of at least 3/2 and would not exceed the
320-unit cumulative quota. A business-level denial skips that request.
Malformed input, missing/wrong-typed required fields, a row range failure,
or a declared count outside the cap refuses the entire batch and emits
nothing on stdout, even if earlier rows were eligible. The public result
is one normalized numerator/denominator line; refusals use exit 1. The
harness maps native SIC diagnostics to the corresponding refusal category.

This comparison covers the exercised contract and input subset (regular
bounded JSON, mathematical integers within signed 64-bit range). It does
not assert arbitrary parser compatibility, equivalent host cancellation,
secret noninterference, general effect authority, or equivalence to SIC's
internal step accounting. The controls deliberately exercise an application
quota and an all-or-nothing output rule, not SIC's full runtime.

35 cases were checked on each implementation. The independent oracle uses
integer ticks (27,720 per unit, divisible by all allowed denominators), not
any of the three rational evaluators. Cases include exact reserve equality,
sequential quota skip, zero rows, ordinary no-release, late refusals,
required-field types, missing input, malformed data and generated batches.

## Observations

On one pinned CPU (AMD EPYC 9V74 Linux x86-64, Go 1.26.4, CPython 3.12.16),
fresh-process measures use 31 randomized
runs per cell, two warmups excluded. The warm table reflects 36 in-process
evaluations per cell, made from three randomized host blocks, with five
warmups per host before timed work. All samples were checked.

| 512-row batch | SIC | Go | Python |
|---|---:|---:|---:|
| Fresh CLI, median ms | 17.156 | 2.976 | 22.096 |
| Resident process, median ms | 11.636 | 0.730 | 1.566 |

Fresh CLI includes process launch, source/data file reading, parsing,
validation, execution, and output. SIC's data is embedded in the manuscript;
the Go/Python references load the same JSON from a separate file. The resident
measure holds the inputs in memory and removes process/file overhead, but
still reparses and validates each evaluation; no language caches the parsed
input. The current SIC API parses its manuscript for each invocation. This is
an API-path comparison, not a comparison of fully prepared engines.

SIC consumed 22% less time than Python on this one fresh CLI workload, but
took about 7.4 times Python's time and 16 times Go's in the resident run.
Go led at both. The full example sources contain 46 nonblank lines for SIC,
36 for Python and 94 for Go (including different amounts of parsing, CLI
glue and error rendering). Those counts do not establish readability.
A CPU sample of the large SIC case puts about 97% of samples under
instruction execution, 76% under expression evaluation, with about 17%
under binding reads and 14% under fraction execution. These are overlapping
cumulative shares, not additive, and not percentages assumed removable.
That argues against treating frontend reuse as the only throughput answer.

## Rerun

Use Go 1.26.4 and Python 3.12, with the working directory set to this
archive's extracted directory. Checkout the exact SIC revision into
sic-src and set SIC_TREE to its absolute directory.

```sh
(cd "$SIC_TREE" && go build -buildvcs=false -o "$OLDPWD/sic" ./cli)
go build -buildvcs=false -o policy-go policy.go
# Choose one valid CPU on Linux; CPU pinning may differ on Android.
GOMAXPROCS=1 taskset -c 4 python3 run_policy.py > policy-results.txt
python3 prepare_warm.py
go build -buildvcs=false -o warm-go-bin warm-go/*.go
(cd warm-sic && go mod init dot-policy-benchmark && \
 go mod edit -require github.com/RobertP-SyndicateLabs/SIC-lang@v0.0.0 \
 -replace "github.com/RobertP-SyndicateLabs/SIC-lang=$SIC_TREE" && \
 go build -mod=mod -buildvcs=false -o ../warm-sic-bin .)
GOMAXPROCS=1 taskset -c 4 python3 run_warm.py > warm-results.txt
```

run_policy.py generates all fixtures and supplies the untimed oracle check
also available through --qualify-only. Raw samples are provided, along
with the SIC CPU sample summary. No independent human or native Fold
verification has been performed.
