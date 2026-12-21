#!/usr/bin/env bash
set -euo pipefail
test "$#" -eq 2
w="$(cd "$1" && pwd)"
cpu="$2"
export SIC_ROW_PROFILE_FIXTURES="$w/fixtures.json" GOMAXPROCS=1 SIC_ROW_PROFILE_PHASE=prepared
mkdir "$w/profile"
cd "$w/profile"
for lane in base pgo; do
    for n in 0 17 128 256 512; do
        export SIC_ROW_PROFILE_LIMIT="$n"
        echo "BENCH $lane $n"
        taskset -c "$cpu" "$w/$lane.test" -test.run='^$' \
            -test.bench='^BenchmarkDotRowProfile$' -test.benchtime=300ms -test.count=3
    done
done
for lane in pgo base; do
    export SIC_ROW_PROFILE_LIMIT=512
    echo "CPU $lane 512"
    taskset -c "$cpu" "$w/$lane.test" -test.run='^$' \
        -test.bench='^BenchmarkDotRowProfile$' -test.benchtime=3s -test.cpuprofile="$lane.cpu"
    go tool pprof -top -nodecount=20 "$w/$lane.test" "$lane.cpu" > "$lane.cpu-top.txt"
    for n in 0 128 512; do
        export SIC_ROW_PROFILE_LIMIT="$n"
        echo "ALLOC $lane $n"
        # All allocations are sampled in this separate run. Its timing is not a benchmark.
        taskset -c "$cpu" "$w/$lane.test" -test.run='^$' \
            -test.bench='^BenchmarkDotRowProfile$' -test.benchtime=80x \
            -test.memprofilerate=1 -test.memprofile="$lane-$n.mem"
        for kind in alloc_objects alloc_space; do
            go tool pprof -top -sample_index="$kind" -nodecount=20 \
                "$w/$lane.test" "$lane-$n.mem" > "$lane-$n.$kind.txt"
        done
    done
    for kind in alloc_objects alloc_space; do
        go tool pprof -top -base="$lane-0.mem" -sample_index="$kind" -nodecount=20 \
            "$w/$lane.test" "$lane-512.mem" > "$lane-row-delta.$kind.txt"
    done
done
