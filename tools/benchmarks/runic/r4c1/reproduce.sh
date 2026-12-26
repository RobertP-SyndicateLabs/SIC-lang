#!/usr/bin/env bash
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(cd "$1" && pwd)"
mkdir -p "$2"; w="$(cd "$2" && pwd)"; test -z "$(ls -A "$w")"
base=e8c118f2e8ffba2c1f664214bd94b00d08883cb2
research=a63ac087b7b9556c8e3db5eac81ee346abd33765
r4a=693979888207af54635741f94a1405ca23384c01
test "$(git -C "$repo" rev-parse "$base^{tree}")" = f78f1296a194f6fb205e61b4d47adcc7d8680825
test "$(git -C "$repo" rev-parse "$research^{tree}")" = 9c4bd56e5ac8ba5c73a487efa4ab373a033cf565
export GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off GOMAXPROCS=4
unset GOFLAGS SIC_DOT_GUARD_PLAN SIC_DOT_PRIVATE_READS SIC_DOT_EXPR_MASK SIC_DOT_COMPOUND SIC_DOT_WRITE_MODE SIC_R4C1_SESSION SIC_R4C1_MEMORY SIC_R4C1_FOCUS
export GOCACHE="${SIC_R4C1_CACHE:-$w/cache}" GOPATH="$w/gopath"
test "$(go env GOVERSION)" = go1.26.4
mkdir "$w/work" "$w/trace" "$w/clq" "$w/results"
{ date -u; uname -a; go version; grep -m1 'model name' /proc/cpuinfo || true; taskset -pc $$; echo "PGO off"; } > "$w/results/host.txt"
for target in work trace; do
    git -C "$repo" archive "$base" | tar -xf - -C "$w/$target"
    python3 "$here/overlay.py" "$w/$target"
    (cd "$w/$target"; gofmt -w compiler/r4c*.go compiler/runic_preview_codec.go compiler/canonical_bridge.go)
    cmp "$here/evaluate.go.txt" "$w/$target/compiler/r4c_evaluator.go"
    cmp "$here/slots.go.txt" "$w/$target/compiler/r4c_slots.go"
    cmp "$here/representation-qualification.go.txt" "$w/$target/compiler/r4c_repr_test.go"
done
(cd "$w/work"
  go test -pgo=off ./compiler -run '^TestR4C(0|1)' -count=1 -v | tee "$w/results/qualification.txt"
  python3 "$here/diagnostics.py" "$w/work" | tee "$w/results/diagnostics.txt"
  go test -pgo=off ./... -count=1 | tee "$w/results/suite.txt"
  go vet ./... > "$w/results/vet.txt"
  echo 'go vet ./...: PASS' >> "$w/results/vet.txt"
  go test -pgo=off -race ./compiler -run '^TestR4C(0|1)' -count=1 -v | tee "$w/results/race.txt"
  go test -pgo=off -c -o "$w/bench" ./compiler
)
go tool nm -size "$w/bench" | grep -E 'compiler\.\(\*r3bPrivate\)\.execute(PC|R4c1)$' > "$w/results/machine-size.txt"
git -C "$repo" archive "$r4a" tools/benchmarks/clq/clq2b | tar -xf - -C "$w/clq"
clq="$w/clq/tools/benchmarks/clq/clq2b"
python3 "$clq/evidence.py" "$clq/results" "$w/clq/unused" --decode > "$w/clq/oracle.jsonl"
export R4C1_CLQ_ORACLE="$w/clq/oracle.jsonl"
python3 "$here/trace.py" "$w/trace"
(cd "$w/trace"
  gofmt -w compiler/r4c*.go compiler/runic_preview_evaluator.go compiler/canonical_bridge.go
  go test -pgo=off ./compiler -run '^TestR4C1(Trace|CLQ|Dynamic)' -count=1 -v | tee "$w/results/trace.txt"
)
python3 "$here/negative.py" "$w/trace" > "$w/results/negative-runtime.txt"
if [[ "${SIC_R4C1_MEASURE:-0}" == 1 ]]; then
   bash "$here/measure.sh" "$w"
fi
