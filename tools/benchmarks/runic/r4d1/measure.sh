#!/usr/bin/env bash
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)";w="$(cd "$1" && pwd)"
export GOMAXPROCS=1 GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off
unset GOFLAGS SIC_R4C4_SESSION SIC_R4C4_FOCUS SIC_R4C4_MEMORY SIC_R3C2_SESSION SIC_R3C1_SESSION SIC_R4C1_SESSION SIC_R4D1_SESSION SIC_R4D1_MEMORY
read -r cpu1 cpu2 < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0],a[min(1,len(a)-1)])')
host_stamp(){ { echo "stage=$1 session=$2 cpu=$3";date -u;uname -a;go version;grep -m1 'model name' /proc/cpuinfo || true;echo "CPUs $cpu1 $cpu2 PGO off";sha256sum "$w/bench" | cut -d' ' -f1; } >> "$w/results/host.txt"; }
cd "$w/base/work"
for stage in timing batch lookup probe;do
 for session in 1 2;do
  cpu="$cpu1";[[ "$session" == 1 ]]||cpu="$cpu2"
  case "$stage" in timing) test=Timing;dur=15ms;;batch) test=Batch;dur=18ms;;lookup) test=Lookup;dur=20ms;;probe) test=InvalidateProbe;dur=1x;;esac
  target="$w/results/$stage-session-$session.txt"
  if [[ -e "$target" ]];then grep -q '^PASS$' "$target";continue;fi
  if [[ -e "$target.part-00" ]];then grep -q '^PASS$' <(cat "$target".part-*);continue;fi
  if [[ -e "$target.partial" ]];then mv "$target.partial" "$target.interrupted.$(date -u +%s)";fi
  host_stamp "$stage" "$session" "$cpu"
  SIC_R4D1_SESSION="$session" taskset -c "$cpu" "$w/bench" -test.run "^TestR4D1${test}$" -test.count=1 -test.benchtime="$dur" -test.v > "$target.partial"
  grep -q '^PASS$' "$target.partial";mv "$target.partial" "$target"
  if [[ "${SIC_R4D1_SINGLE_SESSION:-0}" == 1 ]];then echo "R4D1_SESSION_COMPLETE $stage $session";exit 0;fi
 done
done
if [[ ! -e "$w/results/memory.txt" ]];then
 if [[ -e "$w/results/memory.txt.partial" ]];then mv "$w/results/memory.txt.partial" "$w/results/memory.txt.interrupted.$(date -u +%s)";fi
 host_stamp memory 1 "$cpu1"
 SIC_R4D1_MEMORY=1 taskset -c "$cpu1" "$w/bench" -test.run '^TestR4D1Memory$' -test.v > "$w/results/memory.txt.partial"
 grep -q '^PASS$' "$w/results/memory.txt.partial";mv "$w/results/memory.txt.partial" "$w/results/memory.txt"
fi
python3 "$here/summarize.py" "$w/results";python3 "$here/split-raw.py" "$w/results"
