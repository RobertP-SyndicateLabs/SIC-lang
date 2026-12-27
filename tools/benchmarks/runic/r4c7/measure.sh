#!/usr/bin/env bash
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)";w="$(cd "$1" && pwd)"
export GOMAXPROCS=1 GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off
unset GOFLAGS SIC_R4C4_SESSION SIC_R4C4_FOCUS SIC_R4C4_MEMORY SIC_R3C2_SESSION SIC_R3C1_SESSION SIC_R4C1_SESSION SIC_R4C7_SESSION SIC_R4C7_FOCUS SIC_R4C7_MEMORY
read -r cpu1 cpu2 < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0],a[min(1,len(a)-1)])')
# Every independently completed session has its own host stamp. A transport
# interruption cannot turn a partial benchmark file into a completed session.
if [[ "${SIC_R4C7_RESUME:-0}" != 1 ]];then
 test ! -e "$w/results/host.txt"
fi
host_stamp(){ { echo "stage=$1 session=$2 cpu=$3"; date -u; uname -a; go version; grep -m1 'model name' /proc/cpuinfo || true; echo "CPUs $cpu1 $cpu2 PGO off"; sha256sum "$w/bench" | cut -d' ' -f1; } >> "$w/results/host.txt"; }
test "$(sha256sum "$w/bench"|cut -d' ' -f1)" = "$(cat "$w/results/bench-sha256.txt")"
cd "$w/work"
for stage in direct timing focus batch;do
 for session in 1 2;do
  cpu="$cpu1";[[ "$session" == 1 ]]||cpu="$cpu2"
  f=0;dur=12ms;test=Timing
  if [[ "$stage" == direct ]];then test=DirectAdmission;dur=20ms;fi
  if [[ "$stage" == focus ]];then f=1;dur=45ms;fi
  if [[ "$stage" == batch ]];then test=Batch;dur=18ms;fi
  target="$w/results/$stage-session-$session.txt"
  if [[ -e "$target" ]];then
   [[ "${SIC_R4C7_RESUME:-0}" == 1 ]] && grep -q '^PASS$' "$target"
   continue
  fi
  if [[ -e "$target.partial" ]];then mv "$target.partial" "$target.interrupted.$(date -u +%s)";fi
  host_stamp "$stage" "$session" "$cpu"
  SIC_R4C7_SESSION="$session" SIC_R4C7_FOCUS="$f" taskset -c "$cpu" "$w/bench" -test.run "^TestR4C7${test}$" -test.count=1 -test.benchtime="$dur" -test.v > "$target.partial"
  grep -q '^PASS$' "$target.partial"
  mv "$target.partial" "$target"
  if [[ "${SIC_R4C7_STOP_AFTER_SESSION:-}" == "$stage-$session" ]];then echo "SESSION_COMPLETE $stage-$session";exit 0;fi
 done
done
if [[ ! -e "$w/results/memory.txt" ]];then
 if [[ -e "$w/results/memory.txt.partial" ]];then mv "$w/results/memory.txt.partial" "$w/results/memory.txt.interrupted.$(date -u +%s)";fi
 host_stamp memory 1 "$cpu1"
 SIC_R4C7_MEMORY=1 taskset -c "$cpu1" "$w/bench" -test.run '^TestR4C7Memory$' -test.v > "$w/results/memory.txt.partial"
 grep -q '^PASS$' "$w/results/memory.txt.partial";mv "$w/results/memory.txt.partial" "$w/results/memory.txt"
fi
python3 "$here/summarize.py" "$w/results"
python3 "$here/split-raw.py" "$w/results"
