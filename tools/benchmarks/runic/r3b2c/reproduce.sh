#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=1
unset GOFLAGS
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
test "$(git -C "$repo" rev-parse '761897284351a283c6c1485c8c4d4e49dd0a3a50^{tree}')" = bdd1484bbc6bfcb9c91b4f89896dcb06da772130
test "$(go env GOVERSION)" = go1.26.4
out="$(mkdir -p "${1:?out directory}" && cd "$1" && pwd)"
w="$(mktemp -d)"
trap 'rm -rf "$w"' EXIT
bash "$repo/tools/benchmarks/runic/r3b2b/setup.sh" "$w/trace" trace
(cd "$w/trace";go test -pgo=off -count=1 -v -run '^TestR3B2b' ./compiler) > "$out/trace-smoke.txt"
bash "$repo/tools/benchmarks/runic/r3b2b/setup.sh" "$w/timing" timing
cp "$d/profile.go.txt" "$w/timing/compiler/r3b2c_profile_test.go"
(cd "$w/timing";go test -pgo=off -c -o "$w/admission.test" ./compiler)
for cpu in 4 5; do
 taskset -c "$cpu" "$w/admission.test" -test.run '^$' -test.bench '^BenchmarkR3B2cAdmission$' -test.benchmem -test.benchtime=50ms -test.count=5 > "$out/bench-$cpu.txt"
done
for shape in counter nested conditional wide;do
 taskset -c 4 "$w/admission.test" -test.run '^$' -test.bench "^BenchmarkR3B2cAdmission$/^${shape}$/^fullExact$" -test.benchtime=2s -test.cpuprofile="$w/$shape-cpu.pprof" -test.memprofile="$w/$shape-mem.pprof" -test.memprofilerate=4096 > "$out/profile-$shape-bench.txt"
 go tool pprof -top -nodecount=35 "$w/admission.test" "$w/$shape-cpu.pprof" > "$out/profile-$shape-cpu-flat.txt"
 go tool pprof -top -cum -nodecount=35 "$w/admission.test" "$w/$shape-cpu.pprof" > "$out/profile-$shape-cpu-cum.txt"
 go tool pprof -top -nodecount=35 -sample_index=alloc_space "$w/admission.test" "$w/$shape-mem.pprof" > "$out/profile-$shape-alloc-flat.txt"
 go tool pprof -top -cum -nodecount=35 -sample_index=alloc_space "$w/admission.test" "$w/$shape-mem.pprof" > "$out/profile-$shape-alloc-cum.txt"
done
# Separate CPU-only campaign to avoid memory-collection stack overhead.
for shape in counter nested conditional wide;do
 taskset -c 4 "$w/admission.test" -test.run '^$' -test.bench "^BenchmarkR3B2cAdmission$/^${shape}$/^fullExact$" -test.benchtime=1500ms -test.cpuprofile="$w/$shape-clean-cpu.pprof" > "$out/profile-$shape-clean-bench.txt"
 go tool pprof -top -nodecount=35 "$w/admission.test" "$w/$shape-clean-cpu.pprof" > "$out/profile-$shape-clean-cpu-flat.txt"
 go tool pprof -top -cum -nodecount=35 "$w/admission.test" "$w/$shape-clean-cpu.pprof" > "$out/profile-$shape-clean-cpu-cum.txt"
done
python3 "$d/summary.py" "$out" > "$out/component-summary.txt"
