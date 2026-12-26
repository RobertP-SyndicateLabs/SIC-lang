#!/usr/bin/env bash
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(cd "$1" && pwd)";mkdir -p "$2";w="$(cd "$2" && pwd)"
mode="${3:-qualify}"
export GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off GOMAXPROCS=4
unset GOFLAGS SIC_R4C4_SESSION SIC_R4C4_FOCUS SIC_R4C4_MEMORY SIC_R3C2_SESSION SIC_R3C2_MEMORY SIC_R3C1_SESSION SIC_R4C1_SESSION
test "$(go env GOVERSION)" = go1.26.4
if [[ "$mode" == qualify || "$mode" == all ]]; then
 bash "$here/setup.sh" "$repo" "$w"
 mkdir "$w/results"
 cd "$w/work"
 go test -pgo=off ./compiler -run '^TestR4C4' -count=1 -v | tee "$w/results/qualification.txt"
 python3 "$here/diagnostics.py" . | tee "$w/results/diagnostics.txt"
 go test -pgo=off ./... -count=1 | tee "$w/results/suite.txt"
 go vet ./... > "$w/results/vet.txt";echo 'go vet ./...: PASS' >> "$w/results/vet.txt"
 if [[ "$(go env GOOS)" == android ]];then
  echo 'Android ARM64 race not run; native ordinary regression and trace qualification required' | tee "$w/results/race.txt"
 else
  go test -pgo=off -race ./compiler -run '^TestR4C4' -count=1 -v | tee "$w/results/race.txt"
 fi
 cp compiler/canonical_bridge.go "$w/guarded.go"
 python3 - <<'PY'
from pathlib import Path
p=Path('compiler/canonical_bridge.go');s=p.read_text()
assert s.count('v != nil && v.eligible(arguments)')==1
p.write_text(s.replace('v != nil && v.eligible(arguments)','v != nil && (v.eligible(arguments) || v.plan.r4cCode != nil)'))
PY
 if go test -pgo=off ./compiler -run '^TestR4C4Boundaries$' -count=1 -v > "$w/results/negative-unguarded.txt" 2>&1; then
  cp "$w/guarded.go" compiler/canonical_bridge.go
  echo 'guard omission escaped qualification' >&2;exit 1
 fi
 cp "$w/guarded.go" compiler/canonical_bridge.go
 grep -q 'route=3.*specialized=' "$w/results/negative-unguarded.txt"
 go test -pgo=off -c -o "$w/bench" ./compiler
 go tool nm -size "$w/bench" | grep -E 'compiler\.\(\*r3bPrivate\)\.execute(PC|R3c1|R4c1|R4c4)$' > "$w/results/machine-size.txt"
 mkdir "$w/trace" "$w/clq"
 cp -a "$w/work/." "$w/trace"
 git -C "$repo" archive 693979888207af54635741f94a1405ca23384c01 tools/benchmarks/clq/clq2b | tar -xf - -C "$w/clq"
 clq="$w/clq/tools/benchmarks/clq/clq2b"
 python3 "$clq/evidence.py" "$clq/results" "$w/clq/unused" --decode > "$w/clq/oracle.jsonl"
 export R4C1_CLQ_ORACLE="$w/clq/oracle.jsonl"
 python3 "$here/trace.py" "$w/trace"
 (cd "$w/trace";gofmt -w compiler/r4c*.go compiler/runic_preview_evaluator.go compiler/r3c1_evaluator.go compiler/canonical_bridge.go;go test -pgo=off ./compiler -run '^TestR4C4(TracePrefixes|CLQ)$' -count=1 -v |tee "$w/results/trace.txt")
fi
if [[ "$mode" == measure || "$mode" == all ]];then
 bash "$here/measure.sh" "$w"
fi
