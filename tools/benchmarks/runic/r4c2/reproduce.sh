#!/usr/bin/env bash
set -euo pipefail
here="$(cd "$(dirname "$0")"&&pwd)"
repo="$(cd "$1" && pwd)"
mkdir -p "$2"; w="$(cd "$2"&&pwd)"; test -z "$(ls -A "$w")"
base=e8c118f2e8ffba2c1f664214bd94b00d08883cb2
research=e1a55ea3971de21eb96cf18fd06c97f2967ee2d3
r4a=693979888207af54635741f94a1405ca23384c01
test "$(git -C "$repo" rev-parse "$base^{tree}")" = f78f1296a194f6fb205e61b4d47adcc7d8680825
test "$(git -C "$repo" rev-parse "$research^{tree}")" = 7a1cc45d6743e63c6f64f0a6e2d0d85ca62e1404
export GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off GOMAXPROCS=4
unset GOFLAGS SIC_DOT_GUARD_PLAN SIC_DOT_PRIVATE_READS SIC_DOT_EXPR_MASK SIC_DOT_COMPOUND SIC_DOT_WRITE_MODE SIC_R4C1_SESSION SIC_R4C1_FOCUS SIC_R4C1_MEMORY SIC_R4C2_SESSION SIC_R4C2_FOCUS SIC_R4C2_MEMORY
export GOCACHE="${SIC_R4C2_CACHE:-$w/cache}" GOPATH="$w/gopath"
test "$(go env GOVERSION)" = go1.26.4
mkdir "$w/prior" "$w/work" "$w/trace" "$w/results" "$w/clq"
git -C "$repo" archive "$research" tools/benchmarks/runic/r4c1 | tar -xf - -C "$w/prior"
prior="$w/prior/tools/benchmarks/runic/r4c1"
(cd "$prior"; sha256sum -c SHA256SUMS)
{ date -u; uname -a; go version; grep -m1 'model name' /proc/cpuinfo || true; taskset -pc $$; echo 'PGO off'; } > "$w/results/host.txt"
for target in work trace; do
 git -C "$repo" archive "$base" | tar -xf - -C "$w/$target"
 python3 "$prior/overlay.py" "$w/$target"
 cp "$here/direct.go.txt" "$w/$target/compiler/r4c2_direct.go"
 cp "$here/qualification.go.txt" "$w/$target/compiler/r4c2_qualification_test.go"
 cp "$here/measurement.go.txt" "$w/$target/compiler/r4c2_measurement_test.go"
 (cd "$w/$target"; gofmt -w compiler/r4c*.go compiler/runic_preview_codec.go compiler/canonical_bridge.go)
done
(cd "$w/work"
 go test -pgo=off ./compiler -run '^TestR4C2' -count=1 -v | tee "$w/results/qualification.txt"
 python3 "$prior/diagnostics.py" . | tee "$w/results/diagnostics.txt"
 go test -pgo=off ./... -count=1 | tee "$w/results/suite.txt"
 go vet ./... > "$w/results/vet.txt"; echo 'go vet ./... PASS' >> "$w/results/vet.txt"
 go test -pgo=off -race ./compiler -run '^TestR4C(0|1|2)' -count=1 -v | tee "$w/results/race.txt"
 go test -pgo=off -c -o "$w/bench" ./compiler
)
git -C "$repo" archive "$r4a" tools/benchmarks/clq/clq2b | tar -xf - -C "$w/clq"
clq="$w/clq/tools/benchmarks/clq/clq2b"
python3 "$clq/evidence.py" "$clq/results" "$w/clq/unused" --decode > "$w/clq/oracle.jsonl"
export R4C1_CLQ_ORACLE="$w/clq/oracle.jsonl"
python3 "$prior/trace.py" "$w/trace"
sed -i 's/r4c1Pair(/r4c2Pair(/g' "$w/trace/compiler/r4c_trace_test.go"
(cd "$w/trace"; gofmt -w compiler/r4c*.go compiler/runic_preview_evaluator.go compiler/canonical_bridge.go
 go test -pgo=off ./compiler -run '^TestR4C1(Trace|CLQ|Dynamic)' -count=1 -v | tee "$w/results/trace.txt"
)
if [[ "${SIC_R4C2_MEASURE:-0}" == 1 ]]; then bash "$here/measure.sh" "$w"; fi
