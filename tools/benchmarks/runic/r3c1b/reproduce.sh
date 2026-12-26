#!/usr/bin/env bash
# Usage: reproduce.sh /path/to/full-clone /empty/output
set -euo pipefail
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(cd "$1" && pwd)"; mkdir -p "$2"; out="$(cd "$2" && pwd)"
test -z "$(ls -A "$out")"
base=e8c118f2e8ffba2c1f664214bd94b00d08883cb2
factbase=1226de72ac4e476bb70347d746a0c4420374cc4b
specialized=3587268746a07ce6a481b511980490dcb7b20348
test "$(git -C "$repo" rev-parse "$base^{tree}")" = f78f1296a194f6fb205e61b4d47adcc7d8680825
test "$(git -C "$repo" rev-parse "$factbase^{tree}")" = 04f00613e0e55758fc5f5ee1ec7ccc205585cbc7
test "$(git -C "$repo" rev-parse "$specialized^{tree}")" = 03f88fee00e11f2a4008400c08895fa9359a1514
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=2 GOCACHE="$out/gocache" GOPATH="$out/gopath"
unset GOFLAGS SIC_DOT_GUARD_PLAN SIC_DOT_PRIVATE_READS SIC_DOT_EXPR_MASK SIC_DOT_COMPOUND SIC_DOT_WRITE_MODE SIC_R3C1_SESSION SIC_R3C1_FOCUS SIC_R3C1B_SESSION SIC_R3C1B_FOCUS
test "$(go env GOVERSION)" = go1.26.4
mkdir "$out/work" "$out/results" "$out/prior"
git -C "$repo" archive "$base" | tar -x -C "$out/work"
for item in r3c0/facts r3c0/checker r3c0a/supplier; do
 git -C "$repo" show "$factbase:tools/benchmarks/runic/$item.go.txt" > "$out/work/compiler/r3c1_$(basename "$item")_test.go"
done
for item in specialize.go.txt qualification.go.txt overlay.py diagnostics.py evaluate.go.txt; do
 git -C "$repo" show "$specialized:tools/benchmarks/runic/r3c1a/$item" > "$out/prior/$item"
done
cp "$out/prior/specialize.go.txt" "$out/work/compiler/r3c1_specialize_test.go"
cp "$out/prior/qualification.go.txt" "$out/work/compiler/r3c1_qualification_test.go"
python3 "$out/prior/overlay.py" "$out/work"
cp "$d/selective.go.txt" "$out/work/compiler/r3c1b_selective_test.go"
cp "$d/qualification-selective.go.txt" "$out/work/compiler/r3c1b_qualification_test.go"
cp "$d/memory.go.txt" "$out/work/compiler/r3c1b_memory_test.go"
cp "$d/amortization.go.txt" "$out/work/compiler/r3c1b_amortization_test.go"
python3 "$d/build-timing.py" "$out/prior/qualification.go.txt" "$out/work/compiler/r3c1b_timing_test.go"
cd "$out/work"
gofmt -w compiler/r3c1*.go compiler/canonical_bridge.go compiler/runic_preview_codec.go
cmp compiler/r3c1_evaluator.go "$out/prior/evaluate.go.txt"
cmp compiler/r3c1b_timing_test.go "$d/timing.go.txt"
python3 "$out/prior/diagnostics.py" . | tee "$out/results/diagnostics.txt"
go test -pgo=off -count=1 ./compiler -run '^TestR3C1B' -v | tee "$out/results/qualification-selective.txt"
go test -pgo=off -count=1 ./compiler -run '^TestR3C1(Historical|SourceFacts|RefusalAndInvalidation|Adversarial|Concurrent|Concrete)$' -v | tee "$out/results/historical-authority.txt"
go test -pgo=off -count=1 ./... | tee "$out/results/suite.txt"
go vet ./... | tee "$out/results/vet.txt"
go test -pgo=off -race -count=1 ./compiler -run '^TestR3C1(BHistorical|BSelectorControls|BBoundaries|BConcrete|BConcurrency|BPreparationParity|Adversarial)$' -v | tee "$out/results/race.txt"
go test -pgo=off -c -o "$out/research.test" ./compiler
cd compiler
read -r cpu1 cpu2 < <(python3 -c 'import os; a=sorted(os.sched_getaffinity(0)); print(a[0],a[min(1,len(a)-1)])')
{ date -u; uname -a; go version; echo "CPUs: $cpu1 $cpu2 PGO off"; grep -m1 'model name' /proc/cpuinfo || true; } > "$out/results/host.txt"
# Run all measurement campaigns sequentially on an otherwise idle host.
for prefix in timing focus amort aux; do
 for session in 1 2; do
  cpu="$cpu1"; [[ "$session" == 1 ]] || cpu="$cpu2"
  focus=0; duration=15ms; pattern='^TestR3C1BTiming$'
  if [[ "$prefix" == focus ]]; then focus=1; duration=40ms; fi
  if [[ "$prefix" == amort ]]; then pattern='^TestR3C1BAmortizationTiming$'; fi
  if [[ "$prefix" == aux ]]; then pattern='^TestR3C1B(SelectorTiming|Retained)$'; fi
  SIC_R3C1B_SESSION="$session" SIC_R3C1B_FOCUS="$focus" GOMAXPROCS=1 taskset -c "$cpu" "$out/research.test" -test.run "$pattern" -test.benchtime="$duration" -test.v > "$out/results/$prefix-session-$session.txt"
 done
done
python3 "$d/summarize.py" "$out/results"
echo R3C1B_REPRODUCED
