#!/usr/bin/env bash
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
w="$(cd "$1" && pwd)"
export GOMAXPROCS=1
read -r first second < <(python3 -c 'import os; a=sorted(os.sched_getaffinity(0));print(a[0],a[min(1,len(a)-1)])')
for session in 1 2; do
  cpu="$first"; [[ "$session" == 1 ]] || cpu="$second"
  (cd "$w/work/candidate"; SIC_R4C3_SESSION="$session" taskset -c "$cpu" "$w/bench" -test.run '^TestR4C3Timing$' -test.v -test.benchtime=15ms -test.count=1) | tee "$w/results/timing-session-$session.txt"
done
for session in 1 2; do
  cpu="$first"; [[ "$session" == 1 ]] || cpu="$second"
  (cd "$w/work/candidate"; SIC_R4C3_SESSION="$session" SIC_R4C3_FOCUS=1 taskset -c "$cpu" "$w/bench" -test.run '^TestR4C3Timing$' -test.v -test.benchtime=60ms -test.count=1) | tee "$w/results/focus-session-$session.txt"
done
(cd "$w/work/candidate"; SIC_R4C3_MEMORY=1 taskset -c "$first" "$w/bench" -test.run '^TestR4C3Retention$' -test.v -test.count=1) | tee "$w/results/memory.txt"
python3 "$here/summarize.py" "$w/results"
python3 "$here/summarize.py" "$w/results" focus
