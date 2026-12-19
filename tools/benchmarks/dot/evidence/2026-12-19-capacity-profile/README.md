# Profile the capacity policy and test reusing its row bindings

Baseline branch commit `5cda38a02b7f788decde460ba12115cbf67b401c`.
The [preceding experiment](../2026-12-19-capacity-policy/README.md)
established a fixed-unit rewrite and the six-lane policy comparator.

## Profile

Linux x86-64 on AMD EPYC 9V74, single logical CPU 4,
GOMAXPROCS=1, Go 1.26.4, CPython 3.12.16. A CPU profile of the normal,
cancellable SIC entry point on the accepted 512-row fixture sampled
3.96 seconds: expression evaluation 44.19% cumulative, binding reads
15.91%, protected-dependency admission 14.39%, and JSON interpretation
5.81%. These overlap and must not be added. The [allocation profile](results/alloc.txt)
attributes 48.88% of sampled allocation traffic cumulatively to binding
publication, including 30.52% flat to storing bindings. Structured array
reading accounted for 31.19% cumulative. These are allocations over the
run, not resident memory.

The phase control reuses a checked manuscript, with a fresh executor
and live context each time; a third lane times source checking alone.
It is a benchmark-only control, not a proposed public cache or runtime
API. Qualifying it on one fixture does not license retaining arbitrary
manuscripts or sharing mutable authority across invocations. Selected
success, refusal, and cancellation cases match the public entry
point in output, diagnostic text, and deterministic poll count.

## Reused-row manuscript

The candidate creates six private row/scratch bindings once in MAIN,
then updates them each iteration. The original retains row-local
declarations. This tests whether allocation and lookup work can be
reduced without changing the business policy. The manuscript keeps the
same exact fixed-unit arithmetic, input checks, order, reserve, quota,
and final-publication rule. Each scratch value is assigned before use
on the relevant path. It does **not** claim equal source spans,
scope tree or internal step counts. Production runtime is not changed.

## Reproduce

Disposable checkout, with this evidence directory present:

```sh
ROOT="$(pwd)"
D="$ROOT/tools/benchmarks/dot/evidence/2026-12-19-capacity-profile"
P="$ROOT/tools/benchmarks/dot/evidence/2026-12-19-capacity-policy"
WORK="$(mktemp -d)"
cp "$D/dot_capacity_profile_test.go.txt" compiler/dot_capacity_profile_test.go
go test -c -buildvcs=false -o "$WORK/profile-probe" ./compiler
python3 "$P/build_probe.py" "$ROOT" "$WORK"
cd "$WORK"
export SIC_CAPACITY_PROFILE_ROOT="$ROOT" GOMAXPROCS=1
taskset -c 4 ./profile-probe -test.run '^$' -test.bench '^BenchmarkDotCapacityProfile/large/full$' -test.benchtime=3s -test.cpuprofile=cpu.pprof -test.memprofile=mem.pprof
go tool pprof -top -nodecount=24 ./profile-probe cpu.pprof
go tool pprof -top -cum -nodecount=36 ./profile-probe cpu.pprof
go tool pprof -top -alloc_space -nodecount=24 ./profile-probe mem.pprof
taskset -c 4 ./profile-probe -test.run '^$' -test.bench '^BenchmarkDotCapacity(Profile|Reuse)$' -test.benchtime=100ms -test.count=7 > phases.txt
python3 "$D/summarize_phases.py" phases.txt
taskset -c 4 python3 "$D/run_reused.py" --exe ./probe --reuse-template "$D/reused.sic.in" --blocks 13
cd "$ROOT"
go test -race -count=1 ./compiler -run '^TestDotCapacityPreparedParity$'
rm compiler/dot_capacity_profile_test.go
```

With the reuse flag, the legacy runner labels `sic-old` and
`sic-scaled` mean row-local and reused-row fixed-unit manuscripts,
respectively. Both still compare with independent reference lanes.
No native Android/Fold timing was obtained.

## Results

- **Checking is not the 512-row bottleneck.** The phase medians were
  5.397 ms full, 5.302 ms prepared, and 0.142 ms check alone on this
  large input. The difference between full and prepared is not a
  paired delta. At eight rows, full was 0.191 ms and prepared was
  0.098 ms. [Phase data](results/phase-summary.txt) are seven Go
  benchmark repetitions per case, not the randomized timing blocks.
- **The row-reuse manuscript cuts allocation traffic, not reliably
  time.** On 512 rows it used about 0.94 MB per run versus 1.36 MB
  (31% less), and 7,926 vs 9,720 allocations (18% fewer). The
  randomized six-lane runner showed a 3.73% median paired speedup
  on 512 rows (8/13); the separate Go benchmark's median was
  slightly slower. Treat the timing as inconclusive and leave
  the original manuscript as the default.
- All 106 policy cases across six lanes and the six SIC cancellation
  checks passed. The two manuscripts preserve tested output and
  refusal categories, not identical source diagnostics after the
  manuscript rewrite. See [paired results](results/reused.txt).

The focused Linux race runs passed for the [phase control](results/race-prepared.txt) and [six-lane corpus](results/race-reused.txt).

## Independent review notes

1. Review production changes separately: compare Gate H
   (`391e294fb69601335d55c3451f3d49e74247a17c`) through
   `e3e08e875ad92246891f3215a23a29c47841a495`. Prioritize exact
   integer/fraction ownership and bounds, structured decoder
   fast-path/fallback, binding protection, and lexical scopes.
2. The later profile, workload, and checkpoint artifacts are evidence,
   not changes to the production executor. In particular, do not
   recommend production adoption of the benchmark-only adaptive
   selector or the channel-only cancellation control.
3. Re-run semantics tests on the exact reviewed branch. Treat Android
   cross-compilation as build evidence only; physical Fold tests and
   measurements remain separate. Do not merge or release from these
   benchmark results alone.
