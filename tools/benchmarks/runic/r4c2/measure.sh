#!/usr/bin/env bash
set -euo pipefail
here="$(cd "$(dirname "$0")"&&pwd)"
w="$(cd "$1"&&pwd)"
export GOMAXPROCS=1
read -r first second < <(python3 -c 'import os; a=sorted(os.sched_getaffinity(0));print(a[0],a[min(1,len(a)-1)])')
for sess in 1 2; do
 cpu="$first"; [[ "$sess" == 1 ]] || cpu="$second"
 (cd "$w/work"; SIC_R4C2_SESSION="$sess" taskset -c "$cpu" "$w/bench" -test.run '^TestR4C2Producer$' -test.v -test.benchtime=25ms -test.count=1) | tee "$w/results/produce-session-$sess.txt"
done
for sess in 1 2; do
 cpu="$first"; [[ "$sess" == 1 ]] || cpu="$second"
 (cd "$w/work"; SIC_R4C2_SESSION="$sess" taskset -c "$cpu" "$w/bench" -test.run '^TestR4C2Timing$' -test.v -test.benchtime=15ms -test.count=1) | tee "$w/results/timing-session-$sess.txt"
done
for sess in 1 2; do
 cpu="$first"; [[ "$sess" == 1 ]] || cpu="$second"
 (cd "$w/work"; SIC_R4C2_SESSION="$sess" SIC_R4C2_FOCUS=1 taskset -c "$cpu" "$w/bench" -test.run '^TestR4C2Timing$' -test.v -test.benchtime=60ms -test.count=1) | tee "$w/results/focus-session-$sess.txt"
done
(cd "$w/work"; SIC_R4C2_MEMORY=1 taskset -c "$first" "$w/bench" -test.run '^TestR4C2Retention$' -test.v -test.count=1) | tee "$w/results/memory.txt"
python3 "$here/summarize.py" "$w/results"
python3 "$here/summarize.py" "$w/results" focus
