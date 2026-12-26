#!/usr/bin/env bash
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(cd "$1" && pwd)"
mkdir -p "$2"; w="$(cd "$2" && pwd)"; test -z "$(ls -A "$w")"
base=e8c118f2e8ffba2c1f664214bd94b00d08883cb2
research=e1a55ea3971de21eb96cf18fd06c97f2967ee2d3
r4a=693979888207af54635741f94a1405ca23384c01
test "$(git -C "$repo" rev-parse "$base^{tree}")" = f78f1296a194f6fb205e61b4d47adcc7d8680825
test "$(git -C "$repo" rev-parse "$research^{tree}")" = 7a1cc45d6743e63c6f64f0a6e2d0d85ca62e1404
export GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off GOMAXPROCS=4 GOCACHE="${SIC_R4C3_CACHE:-$w/cache}" GOPATH="$w/gopath"
unset GOFLAGS SIC_DOT_GUARD_PLAN SIC_DOT_PRIVATE_READS SIC_DOT_EXPR_MASK SIC_DOT_COMPOUND SIC_DOT_WRITE_MODE SIC_R4C3_SESSION SIC_R4C3_MEMORY SIC_R4C3_FOCUS SIC_R4C3_PROFILE_OUT
test "$(go env GOVERSION)" = go1.26.4
mkdir -p "$w/work/count" "$w/work/candidate" "$w/work/trace" "$w/results" "$w/history" "$w/clq"
git -C "$repo" archive "$research" tools/benchmarks/runic/r4c1 | tar -xf - -C "$w/history"
prior="$w/history/tools/benchmarks/runic/r4c1"
(cd "$prior"; sha256sum -c SHA256SUMS)
for target in count candidate trace; do git -C "$repo" archive "$base" | tar -xf - -C "$w/work/$target"; done
python3 "$prior/overlay.py" "$w/work/count"
python3 "$prior/trace.py" "$w/work/count"
cp "$here/movement.go.txt" "$w/work/count/compiler/r4c3_movement_test.go"
python3 - "$w/work/count/compiler/r4c_trace_test.go" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text().replace('func r4c1TraceRun(', 'var r4c3Observe func(int,uint8)\n\nfunc r4c1TraceRun(').replace('visits++','if r4c3Observe!=nil {r4c3Observe(pc,k)}\n visits++');p.write_text(s)
PY
(cd "$w/work/count"; go test -pgo=off ./compiler -run '^TestR4C3Movement$' -count=1 -v) | tee "$w/results/movement-before.txt"
python3 "$here/overlay.py" "$w/work/candidate" "$prior"
(cd "$w/work/candidate"
 gofmt -w compiler/r4c3*.go compiler/canonical_bridge.go compiler/runic_preview_codec.go
 go test -pgo=off ./compiler -run '^TestR4C3' -count=1 -v | tee "$w/results/qualification.txt"
 python3 "$here/diagnostics.py" . | tee "$w/results/diagnostics.txt"
 go test -pgo=off ./... -count=1 | tee "$w/results/suite.txt"
 go vet ./... > "$w/results/vet.txt"; echo 'go vet ./... PASS' >> "$w/results/vet.txt"
 go test -pgo=off -race ./compiler -run '^TestR4C3(Projection|Qualification|WideAndAPI|Concurrent|DeepAndOwnership|LiveCancellation|DirectLiteralWide)$' -count=1 -v | tee "$w/results/race.txt"
 go test -pgo=off -c -o "$w/bench" ./compiler
)
go tool nm -size "$w/bench" | grep -E 'compiler\.\(\*r3bPrivate\)\.execute(PC|R4c1|R4c3)$' > "$w/results/machine-size.txt"
go tool objdump -s 'compiler\.\(\*r3bPrivate\)\.executeR4c[13]$' "$w/bench" | awk '/^TEXT / {f=$2;next} /0x[0-9a-f]+/ {n[f]++} END {for(f in n) print f,n[f]}' | sort > "$w/results/static-instruction-counts.txt"
python3 "$here/overlay.py" "$w/work/trace" "$prior"
python3 "$here/trace.py" "$w/work/trace"
cp "$here/movement-after.go.txt" "$w/work/trace/compiler/r4c3_movement_test.go"
git -C "$repo" archive "$r4a" tools/benchmarks/clq/clq2b | tar -xf - -C "$w/clq"
clq="$w/clq/tools/benchmarks/clq/clq2b"
python3 "$clq/evidence.py" "$clq/results" "$w/clq/unused" --decode > "$w/clq/oracle.jsonl"
export R4C3_CLQ_ORACLE="$w/clq/oracle.jsonl"
(cd "$w/work/trace"
 gofmt -w compiler/r4c*.go compiler/canonical_bridge.go
 go test -pgo=off ./compiler -run '^TestR4C3(TracePrefixes|CLQ|Dynamic|MovementAfter)$' -count=1 -v | tee "$w/results/trace.txt"
)
python3 "$here/negative.py" "$w/work/trace" > "$w/results/negative-runtime.txt"
python3 "$here/movement-summary.py" "$w/results"
{ date -u; uname -a;go version;grep -m1 'model name' /proc/cpuinfo||true;taskset -pc $$;echo "PGO off";command -v perf||echo "perf executable unavailable";cat /proc/sys/kernel/perf_event_paranoid 2>/dev/null||true;} > "$w/results/host.txt"
if [[ "${SIC_R4C3_MEASURE:-0}" == 1 ]];then
 bash "$here/measure.sh" "$w"
 bash "$here/profile.sh" "$w"
 python3 "$here/profile-summary.py" "$w/results"
fi
