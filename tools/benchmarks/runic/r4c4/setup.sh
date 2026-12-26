#!/usr/bin/env bash
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(cd "$1" && pwd)";mkdir -p "$2"; w="$(cd "$2" && pwd)"
base=e8c118f2e8ffba2c1f664214bd94b00d08883cb2
research=e1a55ea3971de21eb96cf18fd06c97f2967ee2d3
old=1226de72ac4e476bb70347d746a0c4420374cc4b
prior=3587268746a07ce6a481b511980490dcb7b20348
cond=3aea7c3b7302ee37345fd9366bcda3e24024c9f5
test "$(git -C "$repo" rev-parse "$base^{tree}")" = f78f1296a194f6fb205e61b4d47adcc7d8680825
test "$(git -C "$repo" rev-parse "$research^{tree}")" = 7a1cc45d6743e63c6f64f0a6e2d0d85ca62e1404
test "$(git -C "$repo" rev-parse "$old^{tree}")" = 04f00613e0e55758fc5f5ee1ec7ccc205585cbc7
test "$(git -C "$repo" rev-parse "$prior^{tree}")" = 03f88fee00e11f2a4008400c08895fa9359a1514
test "$(git -C "$repo" rev-parse "$cond^{tree}")" = 8b8821e2c1f9e596a50cac1bfeee24159a8dd980
test -z "$(ls -A "$w")"
mkdir "$w/work" "$w/prior"
git -C "$repo" archive "$base" | tar -xf - -C "$w/work"
git -C "$repo" archive "$research" tools/benchmarks/runic/r4c1 | tar -xf - -C "$w/prior"
git -C "$repo" archive "$prior" tools/benchmarks/runic/r3c1a | tar -xf - -C "$w/prior"
git -C "$repo" archive "$cond" tools/benchmarks/runic/r3c2 | tar -xf - -C "$w/prior"
p="$w/prior/tools/benchmarks/runic"
for item in r3c0/facts r3c0/checker r3c0a/supplier; do
 git -C "$repo" show "$old:tools/benchmarks/runic/$item.go.txt" > "$w/work/compiler/r3c1_$(basename "$item")_test.go"
done
cp "$p/r3c1a/specialize.go.txt" "$w/work/compiler/r3c1_specialize_test.go"
cp "$p/r3c1a/qualification.go.txt" "$w/work/compiler/r3c1_qualification_test.go"
python3 "$p/r3c1a/overlay.py" "$w/work"
cp "$p/r3c2/guard.go.txt" "$w/work/compiler/r3c2_guard.go"
cp "$p/r3c2/conditional.go.txt" "$w/work/compiler/r3c2_conditional_test.go"
cp "$p/r3c2/qualification.go.txt" "$w/work/compiler/r3c2_qualification_test.go"
python3 "$p/r3c2/overlay.py" "$w/work"
python3 "$p/r4c1/overlay.py" "$w/work"
python3 "$here/overlay.py" "$w/work"
(cd "$w/work"; gofmt -w compiler/r3c1*.go compiler/r3c2*.go compiler/r4c*.go compiler/canonical_bridge.go compiler/runic_preview_codec.go)
cmp "$p/r3c1a/evaluate.go.txt" "$w/work/compiler/r3c1_evaluator.go"
cmp "$p/r4c1/evaluate.go.txt" "$w/work/compiler/r4c_evaluator.go"
cmp "$p/r4c1/slots.go.txt" "$w/work/compiler/r4c_slots.go"
cmp "$here/evaluate.go.txt" "$w/work/compiler/r4c4_evaluator.go"
