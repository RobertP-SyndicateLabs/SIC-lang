#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=1
unset GOFLAGS
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$here" rev-parse --show-toplevel)"
ref=0c77c3284a605b9ca1a06ff4124e847c0214fbea
tree=2f27dcd37f5cd9edd121b010ee7b71c4a1b7c22e
test "$(go env GOVERSION)" = go1.26.4
test "$(git -C "$repo" rev-parse "${ref}^{tree}")" = "$tree"
w="$(mktemp -d)"
printf 'RESULTS: %s\n' "$w"
git clone -q --no-checkout --no-hardlinks "$repo" "$w/base"
git -C "$w/base" checkout -q --detach "$ref"
cp "$here/slots_test.go.txt" "$w/base/compiler/dot_indexed_local_test.go"
(
    cd "$w/base"
    git diff --exit-code -- compiler
    go test -c -buildvcs=false -o "$w/probe.test" ./compiler
)
"$w/probe.test" -test.run '^TestDotIndexedLiveParity$' -test.v | tee "$w/parity.txt"
python3 -B -O "$here/run.py" "$w" | tee "$w/timing.txt"
