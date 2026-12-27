#!/usr/bin/env bash
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)";repo="$(cd "$1" && pwd)";mkdir -p "$2";w="$(cd "$2" && pwd)"
pin=53ad8c6da465849d6908f65bc61ec2f9c1a097a0
test "$(git -C "$repo" rev-parse "$pin^{tree}")" = ad8807bc66ec492ac86f55e043d319b9e033c33e
test "$(git -C "$repo" rev-parse e8c118f2e8ffba2c1f664214bd94b00d08883cb2^{tree})" = f78f1296a194f6fb205e61b4d47adcc7d8680825
scratch="$(mktemp -d)";trap 'rm -rf "$scratch"' EXIT
git -C "$repo" archive "$pin" tools/benchmarks/runic/r4c6 | tar -xf - -C "$scratch"
p="$scratch/tools/benchmarks/runic/r4c6";(cd "$p";sha256sum -c SHA256SUMS >/dev/null)
bash "$p/setup.sh" "$repo" "$w";cp -a "$p" "$w/pinned-r4c6"
cp "$here/memory.go.txt" "$w/work/compiler/r4m0_memory_test.go";(cd "$w/work";gofmt -w compiler/r4m0_memory_test.go)
