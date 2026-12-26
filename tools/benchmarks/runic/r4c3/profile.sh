#!/usr/bin/env bash
set -euo pipefail
w="$(cd "$1" && pwd)"
read -r first second < <(python3 -c 'import os; a=sorted(os.sched_getaffinity(0));print(a[0],a[min(1,len(a)-1)])')
mkdir -p "$w/results/profiles"
for session in 1 2; do
 cpu="$first"; [[ "$session" == 1 ]] || cpu="$second"
 for shape in counter nested; do
  lanes=(reference candidate noise); if [[ "$session" == 2 ]]; then lanes=(noise candidate reference);fi
  for lane in "${lanes[@]}"; do
   f="$w/results/profiles/$session-$shape-$lane"
   (cd "$w/work/candidate"; SIC_R4C3_PROFILE_LANE="$lane" SIC_R4C3_PROFILE_SHAPE="$shape" SIC_R4C3_PROFILE_OUT="$f.pprof" GOMAXPROCS=1 taskset -c "$cpu" "$w/bench" -test.run '^TestR4C3Profile$' -test.count=1 -test.v) >> "$w/results/profile-session-$session.txt"
   go tool pprof -top "$w/bench" "$f.pprof" > "$f.top.txt"
   go tool pprof -raw "$w/bench" "$f.pprof" > "$f.raw.txt"
  done
 done
done
# Compact exact raw data and symbolized copies, keep publication artifact count modest.
(cd "$w/results"; tar --sort=name --mtime=@0 --owner=0 --group=0 --numeric-owner -cf - profiles | gzip -n > profiles.tar.gz)
gzip -t "$w/results/profiles.tar.gz"
rm -r "$w/results/profiles"
