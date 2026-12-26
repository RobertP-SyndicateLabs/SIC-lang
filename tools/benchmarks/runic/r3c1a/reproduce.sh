#!/usr/bin/env bash
# Run from a fresh full clone (all referenced commits available).
# Usage: bash reproduce.sh /path/to/full/clone /path/to/empty/output
set -euo pipefail
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(cd "$1" && pwd)"
mkdir -p "$2"; out="$(cd "$2" && pwd)"
test -z "$(ls -A "$out")"
base=e8c118f2e8ffba2c1f664214bd94b00d08883cb2
research=1226de72ac4e476bb70347d746a0c4420374cc4b
test "$(git -C "$repo" rev-parse "$base^{tree}")" = f78f1296a194f6fb205e61b4d47adcc7d8680825
test "$(git -C "$repo" rev-parse "$research^{tree}")" = 04f00613e0e55758fc5f5ee1ec7ccc205585cbc7
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=4
unset GOFLAGS SIC_DOT_GUARD_PLAN SIC_DOT_PRIVATE_READS SIC_DOT_EXPR_MASK SIC_DOT_COMPOUND SIC_DOT_WRITE_MODE
test "$(go env GOVERSION)" = go1.26.4
mkdir "$out/base" "$out/overlay" "$out/results"
git -C "$repo" archive "$base" | tar -x -C "$out/base"
git -C "$repo" archive "$base" | tar -x -C "$out/overlay"
for item in r3c0/facts r3c0/checker r3c0a/supplier; do
 git -C "$repo" show "$research:tools/benchmarks/runic/$item.go.txt" > "$out/overlay/compiler/r3c1_$(basename "$item")_test.go"
done
cp "$d/specialize.go.txt" "$out/overlay/compiler/r3c1_specialize_test.go"
cp "$d/qualification-primary.go.txt" "$out/overlay/compiler/r3c1_qualification_test.go"
python3 "$d/overlay.py" "$out/overlay"
cd "$out/overlay"
gofmt -w compiler/r3c1*.go compiler/canonical_bridge.go compiler/runic_preview_codec.go
cmp compiler/r3c1_evaluator.go "$d/evaluate.go.txt"
python3 "$d/diagnostics.py" . | tee "$out/results/diagnostics.txt"
go test -pgo=off -count=1 ./compiler -run '^TestR3C1(Historical|SourceFacts|RefusalAndInvalidation|Adversarial|Concurrent|Concrete)$' -v | tee "$out/results/qualification.txt"
go test -pgo=off -count=1 ./... | tee "$out/results/suite.txt"
go vet ./... | tee "$out/results/vet.txt"
go test -pgo=off -race -count=1 ./compiler -run '^TestR3C1(Historical|SourceFacts|RefusalAndInvalidation|Adversarial|Concurrent|Concrete)$' -v | tee "$out/results/race.txt"
(cd "$out/base"; go test -pgo=off -count=1 ./...) | tee "$out/results/clean-suite.txt"
go test -pgo=off -c -o "$out/research.test" ./compiler
# Timing sessions are sequential; no qualification or other benchmarks run concurrently.
cd "$out/overlay/compiler"
read -r cpu1 cpu2 < <(python3 -c 'import os; a=sorted(os.sched_getaffinity(0));print(a[0],a[min(1,len(a)-1)])')
{ date -u; uname -a; go version; echo "CPUs: $cpu1 $cpu2 PGO off"; grep -m1 'model name' /proc/cpuinfo || true; } > "$out/results/host.txt"
for session in 1 2; do
 cpu="$cpu1"; [[ "$session" == 1 ]] || cpu="$cpu2"
 SIC_R3C1_SESSION="$session" GOMAXPROCS=1 taskset -c "$cpu" "$out/research.test" -test.run '^TestR3C1Timing$' -test.benchtime=15ms -test.v > "$out/results/timing-session-$session.txt"
done
python3 "$d/summarize.py" "$out/results"
go tool objdump -s 'github.com/RobertP-SyndicateLabs/SIC-lang/compiler\.\(\*r3bPrivate\)\.executeR3c1' "$out/research.test" > "$out/results/objdump-full.txt"
grep -E 'r3c1_evaluator.go:(65|66|76|78|80)' "$out/results/objdump-full.txt" > "$out/results/native-dispatch.txt"
# Focus extends the test timing harness only. Recompile and conduct the
# independently scheduled longer focus sessions, including preparation-only.
cp "$d/qualification.go.txt" "$out/overlay/compiler/r3c1_qualification_test.go"
cd "$out/overlay"
go test -pgo=off -c -o "$out/focus.test" ./compiler
cd compiler
for session in 1 2; do
 cpu="$cpu1"; [[ "$session" == 1 ]] || cpu="$cpu2"
 SIC_R3C1_SESSION="$session" SIC_R3C1_FOCUS=1 GOMAXPROCS=1 taskset -c "$cpu" "$out/focus.test" -test.run '^TestR3C1Timing$' -test.benchtime=60ms -test.v > "$out/results/focus-session-$session.txt"
done
python3 "$d/summarize.py" "$out/results" focus
echo R3C1A_REPRODUCED
