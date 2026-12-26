#!/usr/bin/env bash
set -euo pipefail
d="$(cd "$(dirname "$0")" && pwd)"
w="$(mktemp -d)"
out="${1:-$w/results}"
mkdir -p "$out"
out="$(cd "$out" && pwd)"
bash "$d/setup.sh" "$w/timing" timing
(cd "$w/timing"; go test -pgo=off -count=1 -v -run '^(TestR3B2d|TestR2D2Qualification)' ./compiler) > "$out/qualification.txt"
bash "$d/setup.sh" "$w/trace" trace
(cd "$w/trace"; go test -pgo=off -c -o "$w/trace.test" ./compiler)
for lane in typed adaptive; do R3B2D_REPLAY=$lane "$w/trace.test" -test.v -test.run '^(TestR3B1Fixtures|TestR3B1Wide)$' > "$out/trace-$lane.txt"; done
(cd "$w/timing"; go test -pgo=off -race -count=1 -v -run '^(TestR3B2dReplayOwnership|TestR2D2QualificationConcurrent)$' ./compiler) > "$out/race.txt"
(cd "$w/timing"; go test -pgo=off -c -o "$w/timing.test" ./compiler)
for s in 1 2; do
 cpu=$((s+3))
 R3B2D_SESSION=$s taskset -c "$cpu" "$w/timing.test" -test.run '^TestR3B2d(Measure|Retained)$' -test.benchtime=20ms -test.v > "$out/session-$s.txt"
done
python3 "$d/summary.py" "$out" > "$out/summary.txt"
echo "$out"
