#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=1
unset GOFLAGS
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
ref=3fab5584f4cf554949fe0a6bb6cc66700261d123
test "$(git -C "$repo" rev-parse "$ref^{tree}")" = 74dca5e14a51df328dcc18d534c30e4faefe0c29
test "$(go env GOVERSION)" = go1.26.4
out="$(mkdir -p "${1:?output directory}" && cd "$1" && pwd)"
w="$(mktemp -d)"
trap 'rm -rf "$w"' EXIT
python3 "$d/fixtures.py" > "$w/input.tsv"
python3 "$d/timing_generate.py" "$w"
go build -pgo=off -o "$w/go" "$w/external.go"
gcc -O3 -std=c11 "$w/native.c" -lgmp -o "$w/c"
g++ -O3 -std=c++17 -x c++ "$w/native.c" -lgmp -o "$w/cpp"
bash "$repo/tools/benchmarks/runic/r3b1a/setup.sh" "$w/overlay" timing
cp "$d/timing_sic.go.txt" "$w/overlay/compiler/clq1b_timing_test.go"
(cd "$w/overlay";go test -pgo=off -c ./compiler -o "$w/sic.test")
python3 "$d/timing_run.py" "$w" "$out"
