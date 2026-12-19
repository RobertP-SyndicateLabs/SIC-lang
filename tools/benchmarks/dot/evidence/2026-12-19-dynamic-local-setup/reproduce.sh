#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=1
unset GOFLAGS
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$here" rev-parse --show-toplevel)"
ref=fb4e202d5a50c1a39158cd305f22298089a1eca1
tree=8f27fa38bc6cc9d11ae96908da1abb6d7df62a3e
test "$(go env GOVERSION)" = go1.26.4
test "$(git -C "$repo" rev-parse "${ref}^{tree}")" = "$tree"
w="$(mktemp -d)"
printf 'RESULTS: %s\n' "$w"
git clone -q --no-checkout --no-hardlinks "$repo" "$w/base"
git -C "$w/base" checkout -q --detach "$ref"
cp "$here/setup_test.go.txt" "$w/base/compiler/dot_dynamic_setup_test.go"
cp "$w/base/tools/benchmarks/dot/evidence/2026-12-19-indexed-local-reads/slots_test.go.txt" "$w/base/compiler/dot_indexed_local_test.go"
(
    cd "$w/base"
    git diff --exit-code -- compiler
    go test -c -buildvcs=false -o "$w/probe.test" ./compiler
)
"$w/probe.test" -test.run '^TestDotSetupBoundary$' -test.v | tee "$w/parity.txt"
python3 -B -O "$here/run.py" "$w" | tee "$w/timing.txt"
(
    cd "$w/base"
    go test -race -run '^TestDot(SetupBoundary|IndexedLiveParity)$' -v ./compiler
) | tee "$w/race.txt"
