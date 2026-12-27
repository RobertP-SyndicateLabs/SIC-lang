#!/usr/bin/env bash
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(cd "$1" && pwd)";mkdir -p "$2";w="$(cd "$2" && pwd)"
mode="${3:-qualify}"
export GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off GOMAXPROCS="${R4C6_BUILD_PROCS:-2}"
unset GOFLAGS SIC_R4C6_SESSION SIC_R4C6_FOCUS SIC_R4C6_MEMORY SIC_R4C4_SESSION SIC_R4C4_FOCUS SIC_R4C4_MEMORY SIC_R3C2_SESSION SIC_R3C2_MEMORY SIC_R3C1_SESSION SIC_R4C1_SESSION
export GOFLAGS=-p=1
test "$(go env GOVERSION)" = go1.26.4
if [[ "$mode" == qualify || "$mode" == all ]]; then
 bash "$here/setup.sh" "$repo" "$w"
 if [[ -n "${R4C6_RESULTS_DIR:-}" ]];then
  mkdir -p "$R4C6_RESULTS_DIR"
  test -z "$(ls -A "$R4C6_RESULTS_DIR")"
  ln -s "$(cd "$R4C6_RESULTS_DIR" && pwd)" "$w/results"
 else mkdir -p "$w/results";fi
 cd "$w/work"
 go test -pgo=off ./compiler -run '^TestR4C(4|6)' -count=1 -v | tee "$w/results/qualification.txt"
 python3 "$here/diagnostics.py" . | tee "$w/results/diagnostics.txt"
 go test -pgo=off ./... -count=1 | tee "$w/results/suite.txt"
 go vet ./... > "$w/results/vet.txt";echo 'go vet ./...: PASS' >> "$w/results/vet.txt"
 if [[ "$(go env GOOS)" != android ]]; then
  go test -pgo=off -race ./compiler -run '^TestR4C(4|6)' -count=1 -v | tee "$w/results/race.txt"
 else echo 'Android race not run' | tee "$w/results/race.txt";fi
 cp compiler/canonical_bridge.go "$w/guarded.go"
 python3 - <<'PY'
from pathlib import Path
p=Path('compiler/canonical_bridge.go');s=p.read_text()
assert s.count('v != nil && v.eligible(arguments)')==1
p.write_text(s.replace('v != nil && v.eligible(arguments)','v != nil && (v.eligible(arguments) || v.plan == e.runicPreview)'))
PY
 if go test -pgo=off ./compiler -run '^TestR4C6Guard$' -count=1 -v > "$w/results/negative-unguarded.txt" 2>&1; then cp "$w/guarded.go" compiler/canonical_bridge.go;exit 1;fi
 cp "$w/guarded.go" compiler/canonical_bridge.go
 grep -q 'shared guard defect' "$w/results/negative-unguarded.txt"
 cp compiler/r4c6_evaluator.go "$w/fallback-original.go"
 # Deliberately corrupt a fallback exact operation, never the specialized route.
 python3 - <<'PY'
from pathlib import Path
p=Path('compiler/r4c6_evaluator.go');s=p.read_text()
assert s.count('n, err = left.add(right)')==1
p.write_text(s.replace('n, err = left.add(right)','n, err = left.sub(right)'))
PY
 if go test -pgo=off ./compiler -run '^TestR4C6Guard$' -count=1 -v > "$w/results/negative-fallback.txt" 2>&1; then cp "$w/fallback-original.go" compiler/r4c6_evaluator.go; exit 1;fi
 cp "$w/fallback-original.go" compiler/r4c6_evaluator.go
 grep -q 'shared guard defect' "$w/results/negative-fallback.txt"
 go test -pgo=off -c -o "$w/bench" ./compiler
 # Native GNU nm invocation problem on Android is avoided by the Go ELF reader.
 cp "$here/inspect_symbols.go.txt" "$w/inspect_symbols.go"
 go run "$w/inspect_symbols.go" "$w/bench" > "$w/results/machine-size.txt"
 mkdir "$w/trace" "$w/clq"
 cp -a "$w/work/." "$w/trace"
 git -C "$repo" archive 693979888207af54635741f94a1405ca23384c01 tools/benchmarks/clq/clq2b | tar -xf - -C "$w/clq"
 clq="$w/clq/tools/benchmarks/clq/clq2b"
 python3 "$clq/evidence.py" "$clq/results" "$w/clq/unused" --decode > "$w/clq/oracle.jsonl"
 export R4C1_CLQ_ORACLE="$w/clq/oracle.jsonl"
 python3 "$here/trace.py" "$w/trace"
 (cd "$w/trace";gofmt -w compiler/r4c*.go compiler/runic_preview_evaluator.go compiler/r3c1_evaluator.go compiler/canonical_bridge.go;go test -pgo=off ./compiler -run '^TestR4C4(TracePrefixes|CLQ)$' -count=1 -v | tee "$w/results/trace.txt")
 printf '%s\n' QUALIFICATION_COMPLETE
fi
if [[ "$mode" == measure || "$mode" == all ]];then
 bash "$here/measure.sh" "$w"
fi
