#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=1 PYTHONDONTWRITEBYTECODE=1
unset GOFLAGS
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
test "$(git -C "$repo" rev-parse '1235bb39ea0a4064368c6a8fcba83305e3d32147^{tree}')" = c14fed3b1cf7b5e1af1b21ffeb5c06d3b83539cd
test "$(git -C "$repo" rev-parse '3fab5584f4cf554949fe0a6bb6cc66700261d123^{tree}')" = 74dca5e14a51df328dcc18d534c30e4faefe0c29
test "$(go env GOVERSION)" = go1.26.4
out="$(mkdir -p "${1:?output directory}" && cd "$1" && pwd)"
w="$(mktemp -d)"
trap 'rm -rf "$w"' EXIT
bash "$repo/tools/benchmarks/runic/r3b1a/setup.sh" "$w/trace" trace
python3 "$d/trace_patch.py" "$w/trace/compiler"
cp "$d/sic.go.txt" "$w/trace/compiler/clq2b_test.go"
(cd "$w/trace"; CLQ_SPEC="$w/spec.jsonl" CLQ_EXPECT="$w/expect.jsonl" go test -pgo=off -count=1 -v -run '^TestCLQ2B$' ./compiler)
cp "$d/go.txt" "$w/external.go"
go build -pgo=off -o "$w/go" "$w/external.go"
"$w/go" "$w/spec.jsonl" > "$w/go.jsonl"
python3 "$d/python.py" "$w/spec.jsonl" > "$w/python.jsonl"
python3 "$d/python_methods.py" "$w/spec.jsonl" > "$w/python-methods.jsonl"
for mode in skip-mutation skip-false; do python3 "$d/python.py" "$w/spec.jsonl" "$mode" > "$w/python-$mode.jsonl"; done
python3 "$d/check.py" "$w/expect.jsonl" "$w/go.jsonl" "$w/python.jsonl" "$w/python-methods.jsonl" "$w/python-skip-mutation.jsonl" "$w/python-skip-false.jsonl"
python3 "$d/math_oracle.py" "$w/spec.jsonl" "$w/expect.jsonl"
python3 "$d/check_timing_variants.py" "$w/spec.jsonl" "$w/expect.jsonl"
sed 's/func main() {/func qualifyMain() {/' "$d/go.txt" > "$w/extern_timing.go"
python3 "$d/go_timing_patch.py" "$d/go.txt" > "$w/go_timing_variant.go"
cp "$d/check_timing_go.txt" "$w/check_timing_go.go"
go build -pgo=off -o "$w/check-go" "$w/extern_timing.go" "$w/go_timing_variant.go" "$w/check_timing_go.go"
"$w/check-go" "$w/spec.jsonl" "$w/expect.jsonl"
python3 "$d/evidence.py" "$w" "$out"
if [[ "${2:-}" == timing ]]; then
 bash "$repo/tools/benchmarks/runic/r3b1a/setup.sh" "$w/timing" timing
 cp "$d/timing_sic.go.txt" "$w/timing/compiler/clq2b_timing_test.go"
 (cd "$w/timing"; go test -pgo=off -c -o "$w/sic.test" ./compiler)
 cp "$d/timing_go.txt" "$w/timing_go.go"
 go build -pgo=off -o "$w/go-timing" "$w/extern_timing.go" "$w/go_timing_variant.go" "$w/timing_go.go"
 python3 "$d/timing_run.py" "$w" "$out"
 python3 "$d/timing_summary.py" "$out" > "$out/timing-summary.txt"
 python3 "$d/fresh_run.py" "$w" "$out"
 python3 "$d/fresh_summary.py" "$out" > "$out/fresh-summary.txt"
 python3 "$d/split_timing.py" "$out"
fi
