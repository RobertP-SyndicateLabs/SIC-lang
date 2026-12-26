#!/usr/bin/env bash
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)";w="$(cd "$1" && pwd)"
export GOMAXPROCS=1
read -r cpu1 cpu2 < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0],a[min(1,len(a)-1)])')
{ date -u;uname -a;go version;grep -m1 'model name' /proc/cpuinfo || true;echo "CPUs $cpu1 $cpu2 PGO off"; } > "$w/results/host.txt"
cd "$w/work"
for stage in timing focus batch;do
 for session in 1 2;do
  cpu="$cpu1";[[ "$session" == 1 ]]||cpu="$cpu2"
  f=0;dur=12ms;test=Timing
  if [[ "$stage" == focus ]];then f=1;dur=45ms;fi
  if [[ "$stage" == batch ]];then test=Batch;dur=18ms;fi
  SIC_R4C4_SESSION="$session" SIC_R4C4_FOCUS="$f" taskset -c "$cpu" "$w/bench" -test.run "^TestR4C4${test}$" -test.count=1 -test.benchtime="$dur" -test.v > "$w/results/$stage-session-$session.txt"
 done
done
SIC_R4C4_MEMORY=1 taskset -c "$cpu1" "$w/bench" -test.run '^TestR4C4Memory$' -test.v > "$w/results/memory.txt"
python3 "$here/split-raw.py" "$w/results"
python3 "$here/summarize.py" "$w/results"
