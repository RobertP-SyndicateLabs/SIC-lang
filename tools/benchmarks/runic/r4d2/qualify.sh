#!/usr/bin/env bash
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(cd "$1" && pwd)"; workroot="$2"
mkdir -p "$workroot"; workroot="$(cd "$workroot" && pwd)"
r="$here/results"; mkdir -p "$r"
export GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off GOMAXPROCS=4 GOCACHE="$workroot/gocache" GOPATH="$workroot/gopath"
unset GOFLAGS SIC_R4D2_SESSION SIC_R4C4_SESSION SIC_R4C4_FOCUS SIC_R4C4_MEMORY SIC_R3C2_SESSION SIC_R3C2_MEMORY SIC_R3C1_SESSION SIC_R4C1_SESSION
export SIC_R4D2_CORPUS="$here/corpus.json"
test "$(go env GOVERSION)" = go1.26.4
test "$(git -C "$repo" rev-parse HEAD)" = 53ad8c6da465849d6908f65bc61ec2f9c1a097a0
test "$(git -C "$repo" rev-parse 5f8ac0350dc000e0e49c982abc4118a8469951d2^{tree})" = 4d7804d4277ab21450a64b6329b6ef64e3fa5141
(cd "$here"; sha256sum -c FREEZE_SHA256SUMS)
test "$(sha256sum "$here/FREEZE_SHA256SUMS" | cut -d' ' -f1)" = 78bfd8004771a091e51893098fed82faa9f931700c2083aef68997e3b59e7f7a
echo "$(date -u +%FT%TZ) BEGIN_QUALIFY freeze=78bfd8004771a091e51893098fed82faa9f931700c2083aef68997e3b59e7f7a" >> "$r/order.log"
prev="$repo/tools/benchmarks/runic/r4c4"
(cd "$prev"; sha256sum -c SHA256SUMS >/dev/null)
mkdir "$workroot/setup"
bash "$prev/setup.sh" "$repo" "$workroot/setup"
w="$workroot/setup"
cp "$here/heldout.go.txt" "$w/work/compiler/r4d2_heldout_test.go"
cd "$w/work"
gofmt -w compiler/r4d2_heldout_test.go
go test -pgo=off ./compiler -run '^TestR4(C4|D2)' -count=1 -v | tee "$r/qualification.txt"
python3 "$prev/diagnostics.py" . | tee "$r/diagnostics.txt"
go test -pgo=off ./... -count=1 | tee "$r/suite.txt"
go vet ./... > "$r/vet.txt"; echo 'go vet ./...: PASS' >> "$r/vet.txt"
if [[ "$(go env GOOS)" == android ]];then
 echo 'Android ARM64 race not run' | tee "$r/race.txt"
else
 go test -pgo=off -race ./compiler -run '^TestR4(C4|D2)' -count=1 -v | tee "$r/race.txt"
fi
cp compiler/canonical_bridge.go "$w/guarded.go"
python3 - <<'PY'
from pathlib import Path
p=Path('compiler/canonical_bridge.go');s=p.read_text()
assert s.count('v != nil && v.eligible(arguments)')==1
p.write_text(s.replace('v != nil && v.eligible(arguments)','v != nil && (v.eligible(arguments) || v.plan.r4cCode != nil)'))
PY
if go test -pgo=off ./compiler -run '^TestR4C4Boundaries$' -count=1 -v > "$r/negative-unguarded.txt" 2>&1;then
 cp "$w/guarded.go" compiler/canonical_bridge.go;echo 'guard omission escaped qualification' >&2;exit 1
fi
cp "$w/guarded.go" compiler/canonical_bridge.go
grep -q 'route=3.*specialized=' "$r/negative-unguarded.txt"
go test -pgo=off -c -o "$workroot/bench" ./compiler
sha256sum "$workroot/bench" | awk '{print $1 "  bench"}' > "$r/bench.sha256"
mkdir "$w/trace" "$w/clq"
cp -a "$w/work/." "$w/trace"
git -C "$repo" archive 693979888207af54635741f94a1405ca23384c01 tools/benchmarks/clq/clq2b | tar -xf - -C "$w/clq"
clq="$w/clq/tools/benchmarks/clq/clq2b"
python3 "$clq/evidence.py" "$clq/results" "$w/clq/unused" --decode > "$w/clq/oracle.jsonl"
export R4C1_CLQ_ORACLE="$w/clq/oracle.jsonl"
python3 "$prev/trace.py" "$w/trace"
cp "$here/trace-heldout.go.txt" "$w/trace/compiler/r4d2_trace_test.go"
(cd "$w/trace";gofmt -w compiler/r4c*.go compiler/r4d*.go compiler/runic_preview_evaluator.go compiler/r3c1_evaluator.go compiler/canonical_bridge.go
go test -pgo=off ./compiler -run '^TestR4(C4(TracePrefixes|CLQ)|D2Trace)$' -count=1 -v | tee "$r/trace.txt")
(cd "$here"; sha256sum -c FREEZE_SHA256SUMS)
echo "$(date -u +%FT%TZ) QUALIFICATION_COMPLETE" >> "$r/order.log"
