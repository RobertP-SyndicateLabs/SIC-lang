#!/usr/bin/env bash
set -euo pipefail
[[ $# == 2 ]] || { echo "usage: measure.sh scratch-work results" >&2; exit 2; }
work="$(cd "$1" && pwd)"; out="$(cd "$2" && pwd)"; bench="$work/../bench"
export GOMAXPROCS=1 GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off
[[ "$(go version)" = "go version go1.26.4 "* ]]
mkdir -p "$out/profiles" "$out/raw"
{
 date -u; uname -a; go version; echo 'PGO off; GOMAXPROCS=1'
 taskset -pc $$; grep -m1 'model name' /proc/cpuinfo || true
 grep -E '^processor|^core id|^physical id' /proc/cpuinfo | head -30 || true
 echo "hardware-counter availability:"
 if command -v perf; then
   perf stat -e cycles,instructions,branches,branch-misses,cache-references,cache-misses -- true 2>&1 || true
 else
   echo 'perf executable unavailable'
 fi
 cat /proc/sys/kernel/perf_event_paranoid 2>/dev/null || true
} > "$out/host.txt"
sha256sum "$bench" > "$out/benchmark-sha256.txt"
go tool nm -size "$bench" | grep -E '\(\*r3bPrivate\)\.execute(PC|R4b)$' > "$out/machine-size.txt"
# Separate runs, physical affinity CPU 0 then CPU 1.
if command -v objdump >/dev/null; then
  while read -r addr size kind symbol; do
    end=$((16#$addr+64))
    objdump -d --start-address="0x$addr" --stop-address="$end" "$bench"
  done < "$out/machine-size.txt" > "$out/prologues.txt"
else
  echo 'objdump unavailable' > "$out/prologues.txt"
fi
read -r cpu0 cpu1 < <(python3 -c 'import os; a=sorted(os.sched_getaffinity(0)); print(a[0],a[min(1,len(a)-1)])')
echo "CPUs: $cpu0 $cpu1" >> "$out/host.txt"
cd "$work"
for session in 1 2; do
 cpu="$cpu0"; [[ "$session" == 1 ]] || cpu="$cpu1"
 R4B1_SESSION="$session" taskset -c "$cpu" "$bench" -test.run '^TestR4B1Timing$' -test.v -test.count=1 > "$out/timing-session-$session.txt"
done
cases=(counter:prepared nested:prepared local:prepared wide:prepared counter:fresh nested:fresh)
lanes=(generic blocks singleton noise)
for session in 1 2; do
 cpu="$cpu0"; [[ "$session" == 1 ]] || cpu="$cpu1"
 for ix in "${!cases[@]}"; do
  i="$ix"; [[ "$session" == 1 ]] || i=$((${#cases[@]}-1-ix))
  shape="${cases[$i]%:*}"; phase="${cases[$i]#*:}"
  for pos in 0 1 2 3; do
   k=$(((pos+ix+session)%4)); [[ "$session" == 1 ]] || k=$((3-k)); lane="${lanes[$k]}"
   echo "ORDER,$session,$shape,$phase,$pos,$lane" >> "$out/profile-order.txt"
   R4B1_SESSION="$session" R4B1_PROFILE_DIR="$out/profiles" R4B1_SHAPE="$shape" R4B1_PHASE="$phase" R4B1_LANE="$lane" taskset -c "$cpu" "$bench" -test.run '^TestR4B1Profile$' -test.v -test.count=1 >> "$out/profile-session-$session.txt"
  done
 done
done
# Post-measurement processing only: original profiles and decoded samples.
for f in "$out/profiles/"*.pprof; do
 tag="$(basename "$f" .pprof)"
 go tool pprof -raw "$bench" "$f" > "$out/raw/$tag.txt"
done
(cd "$out"; tar -czf profiles-1.tar.gz profiles/1-*.pprof raw/1-*.txt; tar -czf profiles-2.tar.gz profiles/2-*.pprof raw/2-*.txt)
# Compressed archives above preserve both original protobuf and decoded text.
# Transport chunks keep each exact binary under the repository upload envelope.
for session in 1 2; do
 split -b 90000 -d -a 2 "$out/profiles-$session.tar.gz" "$out/profiles-$session.tar.gz.part-"
 rm "$out/profiles-$session.tar.gz"
done
rm -rf "$out/profiles" "$out/raw"
