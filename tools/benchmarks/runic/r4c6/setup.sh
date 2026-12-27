#!/usr/bin/env bash
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(cd "$1" && pwd)";mkdir -p "$2";w="$(cd "$2" && pwd)"
pin=2bd46ce577629d374f13c19bd644b5ffd533ee43
r4c4=5f8ac0350dc000e0e49c982abc4118a8469951d2
test "$(git -C "$repo" rev-parse "$pin^{tree}")" = a433340839e04b358e4d348eb16f6edc1dfc09af
test "$(git -C "$repo" rev-parse "$r4c4^{tree}")" = 4d7804d4277ab21450a64b6329b6ef64e3fa5141
scratch="$(mktemp -d)"
trap 'rm -rf "$scratch"' EXIT
git -C "$repo" archive "$r4c4" tools/benchmarks/runic/r4c4 | tar -xf - -C "$scratch"
prior="$scratch/tools/benchmarks/runic/r4c4"
(cd "$prior";sha256sum -c SHA256SUMS >/dev/null)
bash "$prior/setup.sh" "$repo" "$w"
python3 "$here/overlay.py" "$w/work"
(cd "$w/work";gofmt -w compiler/r4c6*.go compiler/canonical_bridge.go compiler/r4c4_qualification_test.go)
cmp "$w/work/compiler/r4c4_evaluator.go" "$prior/evaluate.go.txt"
cmp "$w/work/compiler/r4c_evaluator.go" "$w/prior/tools/benchmarks/runic/r4c1/evaluate.go.txt"
if [[ -f "$here/fallback.go.txt" ]];then cmp "$w/work/compiler/r4c6_evaluator.go" "$here/fallback.go.txt";fi
