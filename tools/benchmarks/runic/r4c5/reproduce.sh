#!/usr/bin/env bash
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(cd "$1" && pwd)";mkdir -p "$2";w="$(cd "$2" && pwd)"
mode="${3:-qualify}"
export GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off GOMAXPROCS=2 GOCACHE="${SIC_R4C5_CACHE:-$w/../r4c5-cache}" GOPATH="$w/gopath"
unset GOFLAGS SIC_R4C4_SESSION SIC_R4C4_FOCUS SIC_R4C4_MEMORY SIC_R4C5_SESSION SIC_R4C5_FOCUS SIC_R4C5_MEMORY SIC_R3C2_SESSION SIC_R3C1_SESSION SIC_R4C1_SESSION
export GOFLAGS=-p=2
test "$(go env GOVERSION)" = go1.26.4
if [[ "$mode" == qualify || "$mode" == all ]]; then
 parent="$(mktemp -d "$w/../r4c5-prior.XXXXXXXX")"
 trap 'rm -rf "$parent"' EXIT
 git -C "$repo" archive 5f8ac0350dc000e0e49c982abc4118a8469951d2 tools/benchmarks/runic/r4c4 | tar -xf - -C "$parent"
 git -C "$repo" archive 0f4971643805caa2a686eb032a1a1c70df77afcc tools/benchmarks/runic/r4c2 | tar -xf - -C "$parent"
 prior="$parent/tools/benchmarks/runic"
 (cd "$prior/r4c4";sha256sum -c SHA256SUMS >/dev/null)
 (cd "$prior/r4c2";sha256sum -c SHA256SUMS >/dev/null)
 bash "$prior/r4c4/setup.sh" "$repo" "$w"
 mkdir "$w/results"
 python3 "$here/overlay.py" "$w/work" "$prior"
 cd "$w/work"
 gofmt -w compiler/r4c5*.go
 cmp "$here/admission-generated.go.txt" compiler/r4c5_admit_test.go
 cmp "$prior/r4c4/evaluate.go.txt" compiler/r4c4_evaluator.go
 cmp "$prior/r4c2/direct.go.txt" compiler/r4c2_direct.go
 go test -pgo=off ./compiler -run '^TestR4C5' -count=1 -v | tee "$w/results/qualification.txt"
 python3 "$prior/r4c4/diagnostics.py" . | tee "$w/results/diagnostics.txt"
 go test -pgo=off ./... -count=1 | tee "$w/results/suite.txt"
 go vet ./... > "$w/results/vet.txt";echo 'go vet ./...: PASS' >> "$w/results/vet.txt"
 if [[ "$(go env GOOS)" == android ]]; then echo 'Android ARM64 race not run' | tee "$w/results/race.txt"
 else go test -pgo=off -race ./compiler -run '^TestR4C5' -count=1 -v | tee "$w/results/race.txt"; fi
 cp compiler/canonical_bridge.go "$w/guarded.go"
 python3 - <<'PY'
from pathlib import Path
p=Path('compiler/canonical_bridge.go');s=p.read_text()
assert s.count('v != nil && v.eligible(arguments)')==1
p.write_text(s.replace('v != nil && v.eligible(arguments)','v != nil && (v.eligible(arguments) || v.plan.r4cCode != nil)'))
PY
 if go test -pgo=off ./compiler -run '^TestR4C5Boundaries$' -count=1 -v > "$w/results/negative-unguarded.txt" 2>&1; then
  cp "$w/guarded.go" compiler/canonical_bridge.go
  echo 'guard omission escaped qualification' >&2;exit 1
 fi
 cp "$w/guarded.go" compiler/canonical_bridge.go
 grep -q 'route=3.*specialized=' "$w/results/negative-unguarded.txt"
 go test -pgo=off -c -o "$w/bench" ./compiler
 mkdir "$w/trace" "$w/clq"
 cp -a "$w/work/." "$w/trace"
 git -C "$repo" archive 693979888207af54635741f94a1405ca23384c01 tools/benchmarks/clq/clq2b | tar -xf - -C "$w/clq"
 clq="$w/clq/tools/benchmarks/clq/clq2b"
 python3 "$clq/evidence.py" "$clq/results" "$w/clq/unused" --decode > "$w/clq/oracle.jsonl"
 export R4C1_CLQ_ORACLE="$w/clq/oracle.jsonl"
 python3 "$prior/r4c4/trace.py" "$w/trace"
 sed -i -e 's/TestR4C4TracePrefixes/TestR4C5TracePrefixes/g' -e 's/TestR4C4CLQ/TestR4C5CLQ/g' -e 's/r4c4Prep(/r4c5Prep(/g' -e 's/r4c4Routes(/r4c5Routes(/g' -e 's/each of four routes/each of five routes/g' "$w/trace/compiler/r4c_trace_test.go"
 (cd "$w/trace";gofmt -w compiler/r4c*.go compiler/runic_preview_evaluator.go compiler/r3c1_evaluator.go compiler/canonical_bridge.go;go test -pgo=off ./compiler -run '^TestR4C5(TracePrefixes|CLQ)$' -count=1 -v |tee "$w/results/trace.txt")
fi
if [[ "$mode" == measure || "$mode" == all ]];then bash "$here/measure.sh" "$w";fi
