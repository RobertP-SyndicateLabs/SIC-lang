#!/usr/bin/env bash
set -euo pipefail
w="$1"
here="$(cd "$(dirname "$0")" && pwd)"
export GOMAXPROCS=1 SIC_CAPACITY_PROFILE_ROOT="$w/clean-source" SIC_ROW_PROFILE_FIXTURES="$w/fixtures.json"
mkdir -p "$w/results"
for key in row0 row512 checksum; do
    benchmark=BenchmarkDotRowProfile
    limit=0
    if [ "$key" = row512 ]; then limit=512; fi
    if [ "$key" = checksum ]; then benchmark=BenchmarkDotSmallIntSentinel; fi
    for i in 1 2; do
        SIC_ROW_PROFILE_LIMIT="$limit" SIC_ROW_PROFILE_PHASE=prepared SIC_SMALL_SENTINEL=checksum-25000 \
          "$w/probe.test" -test.run='^$' -test.bench="^${benchmark}$" -test.benchtime=3s \
          -test.cpuprofile="$w/$key-$i.cpu" > "$w/$key-$i.bench"
        go tool pprof -top -nodecount=600 -nodefraction=0 -edgefraction=0 -unit=ms \
          "$w/probe.test" "$w/$key-$i.cpu" > "$w/$key-$i.top"
    done
done
python3 -B -O "$here/summarize.py" "$w" | tee "$w/results/profile-summary.txt"
