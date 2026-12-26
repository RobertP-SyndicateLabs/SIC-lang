#!/usr/bin/env bash
set -euo pipefail
# Usage: bash reproduce.sh FULL_CLONE EMPTY_OUT [qualify|measure|all]
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(cd "$1" && pwd)"
mkdir -p "$2"; out="$(cd "$2" && pwd)"
mode="${3:-all}"
base=e8c118f2e8ffba2c1f664214bd94b00d08883cb2
research=1226de72ac4e476bb70347d746a0c4420374cc4b
prior=3587268746a07ce6a481b511980490dcb7b20348
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOMAXPROCS=4
unset GOFLAGS SIC_DOT_GUARD_PLAN SIC_DOT_PRIVATE_READS SIC_DOT_EXPR_MASK SIC_DOT_COMPOUND SIC_DOT_WRITE_MODE
test "$(go env GOVERSION)" = go1.26.4
test "$(git -C "$repo" rev-parse "$base^{tree}")" = f78f1296a194f6fb205e61b4d47adcc7d8680825
test "$(git -C "$repo" rev-parse "$research^{tree}")" = 04f00613e0e55758fc5f5ee1ec7ccc205585cbc7
test "$(git -C "$repo" rev-parse "$prior^{tree}")" = 03f88fee00e11f2a4008400c08895fa9359a1514
if [[ "$mode" == qualify || "$mode" == all ]]; then
 test -z "$(ls -A "$out")"
 mkdir "$out/overlay" "$out/results" "$out/prior"
 git -C "$repo" archive "$base" | tar -x -C "$out/overlay"
 for item in r3c0/facts r3c0/checker r3c0a/supplier; do
   git -C "$repo" show "$research:tools/benchmarks/runic/$item.go.txt" > "$out/overlay/compiler/r3c1_$(basename "$item")_test.go"
 done
 for file in specialize.go.txt qualification.go.txt overlay.py diagnostics.py evaluate.go.txt; do
  git -C "$repo" show "$prior:tools/benchmarks/runic/r3c1a/$file" > "$out/prior/$file"
 done
 cp "$out/prior/specialize.go.txt" "$out/overlay/compiler/r3c1_specialize_test.go"
 cp "$out/prior/qualification.go.txt" "$out/overlay/compiler/r3c1_qualification_test.go"
 python3 "$out/prior/overlay.py" "$out/overlay"
 cp "$d/guard.go.txt" "$out/overlay/compiler/r3c2_guard.go"
 cp "$d/conditional.go.txt" "$out/overlay/compiler/r3c2_conditional_test.go"
 cp "$d/qualification.go.txt" "$out/overlay/compiler/r3c2_qualification_test.go"
 cp "$d/timing.go.txt" "$out/overlay/compiler/r3c2_timing_test.go"
 python3 "$d/overlay.py" "$out/overlay"
 cd "$out/overlay"
 gofmt -w compiler/r3c1*.go compiler/r3c2*.go compiler/canonical_bridge.go compiler/runic_preview_codec.go
 cmp compiler/r3c1_evaluator.go "$out/prior/evaluate.go.txt"
 python3 "$out/prior/diagnostics.py" . | tee "$out/results/diagnostics.txt"
 go test -pgo=off -count=1 ./compiler -run '^TestR3C2(Historical|Boundaries|Adversarial|Concurrent|Concrete)$' -v | tee "$out/results/qualification.txt"
 go test -pgo=off -count=1 ./... | tee "$out/results/suite.txt"
 go vet ./... | tee "$out/results/vet.txt"
 go test -pgo=off -race -count=1 ./compiler -run '^TestR3C2(Historical|Boundaries|Adversarial|Concurrent|Concrete)$' -v | tee "$out/results/race.txt"
 # Counterfactual guard omission: actual public-style API must fail outside
 # the verified premise. No mutation of maintained files.
 cp compiler/canonical_bridge.go "$out/good.go"
 python3 - <<'PY'
from pathlib import Path
p=Path('compiler/canonical_bridge.go')
s=p.read_text(); assert s.count('v != nil && v.eligible(arguments)')==1
p.write_text(s.replace('v != nil && v.eligible(arguments)', 'v != nil'))
PY
 if go test -pgo=off -count=1 ./compiler -run '^TestR3C2Boundaries$' -v > "$out/results/negative-unguarded.txt" 2>&1; then
  cp "$out/good.go" compiler/canonical_bridge.go
  echo "guard omission escaped qualification" >&2; exit 1
 fi
 cp "$out/good.go" compiler/canonical_bridge.go
 grep -q 'specialized=' "$out/results/negative-unguarded.txt"
 go test -pgo=off -c -o "$out/research.test" ./compiler
 echo R3C2_CORRECTNESS_PASS
fi
if [[ "$mode" == measure || "$mode" == all ]]; then
 cd "$out/overlay/compiler"
 read -r cpu1 cpu2 < <(python3 -c 'import os; a=sorted(os.sched_getaffinity(0)); print(a[0],a[min(1,len(a)-1)])')
 { date -u; uname -a; go version; echo "CPUs: $cpu1 $cpu2 PGO off"; grep -m1 'model name' /proc/cpuinfo||true; } > "$out/results/host.txt"
 for stage in timing focus; do
  for session in 1 2; do
   cpu="$cpu1"; [[ "$session" == 1 ]] || cpu="$cpu2"
   duration=15ms; focus=0; [[ "$stage" == timing ]] || { duration=60ms; focus=1; }
   SIC_R3C2_SESSION="$session" SIC_R3C2_FOCUS="$focus" GOMAXPROCS=1 taskset -c "$cpu" "$out/research.test" -test.run '^TestR3C2Timing$' -test.benchtime="$duration" -test.v > "$out/results/$stage-session-$session.txt"
  done
 done
 for session in 1 2; do
  cpu="$cpu1"; [[ "$session" == 1 ]] || cpu="$cpu2"
  SIC_R3C2_SESSION="$session" GOMAXPROCS=1 taskset -c "$cpu" "$out/research.test" -test.run '^TestR3C2Batch$' -test.benchtime=30ms -test.v > "$out/results/batch-session-$session.txt"
 done
 for session in 1 2; do
  cpu="$cpu1"; [[ "$session" == 1 ]] || cpu="$cpu2"
  SIC_R3C2_SESSION="$session" GOMAXPROCS=1 taskset -c "$cpu" "$out/research.test" -test.run '^TestR3C2Components$' -test.benchtime=30ms -test.v > "$out/results/component-session-$session.txt"
 done
 SIC_R3C2_MEMORY=1 GOMAXPROCS=1 taskset -c "$cpu1" "$out/research.test" -test.run '^TestR3C2Retained$' -test.v > "$out/results/retained.txt"
 python3 "$d/summarize.py" "$out/results"
 echo R3C2_MEASUREMENTS_COMPLETE
fi
