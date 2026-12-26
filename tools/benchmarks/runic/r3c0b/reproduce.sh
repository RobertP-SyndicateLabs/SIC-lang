#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=1
unset GOFLAGS
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
ref=3ecade088a2288683f6b22249f233482458a798e
[[ "$(git -C "$repo" rev-parse "$ref^{tree}")" = 1a90307ad15847d84dd0003b4ba7be63ca0885a1 ]]
for f in setup.sh facts.go.txt checker.go.txt qualification.go.txt measure.go.txt;do git -C "$repo" show "$ref:tools/benchmarks/runic/r3c0/$f" | cmp - "$d/../r3c0/$f";done
out="$(mkdir -p "${1:?output directory}" && cd "$1" && pwd)"
w="$(mktemp -d)";trap 'rm -rf "$w"' EXIT
bash "$d/../r3c0/setup.sh" "$w/overlay" timing
cp "$d/guard.go.txt" "$w/overlay/compiler/r3c0b_guard_test.go"
(cd "$w/overlay";go test -pgo=off -count=1 -v -run '^TestR3C0b' ./compiler) | tee "$out/qualification.txt"
(cd "$w/overlay";go test -pgo=off -race -count=1 -v -run '^TestR3C0b' ./compiler) | tee "$out/race.txt"
(cd "$w/overlay";go test -pgo=off -c -o "$w/domain.test" ./compiler)
for cpu in 4 5;do s=$((cpu-3));R3C0B_SESSION=$s taskset -c "$cpu" "$w/domain.test" -test.run '^$' -test.bench '^BenchmarkR3C0bGuard$' -test.benchmem -test.benchtime=50ms -test.count=5 > "$out/session-$s.txt";done
python3 "$d/summary.py" "$out" > "$out/summary.txt"
