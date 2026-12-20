#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")" && pwd)
w="$1"
export GOMAXPROCS=1 SIC_CAPACITY_PROFILE_ROOT="$w/clean" SIC_ROW_PROFILE_FIXTURES="$w/fixtures.json" SIC_DOT_GUARD_PLAN=plan
export SIC_POLICY_TIMING_DETAIL=0
"$w/timed.test" -test.run '^TestDotTimedPolicy$' -test.v >"$w/timed-test.txt" || { tail -20 "$w/timed-test.txt"; exit 1; }
python3 -B -O "$d/warm.py" "$w" | tee "$w/warm-summary.txt"
python3 -B -O "$d/stage.py" "$w" | tee "$w/cold-summary.txt"
for n in 1 2; do
 SIC_ROW_PROFILE_LIMIT=512 SIC_ROW_PROFILE_PHASE=prepared "$w/clean.test"   -test.run '^$' -test.bench '^BenchmarkDotRowProfile$' -test.benchtime 3s   -test.cpuprofile "$w/run$n.cpu" -test.outputdir "$w" >"$w/cpu$n-bench.txt"
 go tool pprof -raw "$w/clean.test" "$w/run$n.cpu" >"$w/cpu$n-raw.txt"
 go tool pprof -top -nodecount=35 -unit=ms "$w/clean.test" "$w/run$n.cpu" >"$w/cpu$n-top.txt"
done
python3 -B -O "$d/cpu.py" "$w" | tee "$w/cpu-summary.txt"
