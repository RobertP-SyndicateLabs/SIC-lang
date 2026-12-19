#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOMAXPROCS=1 GOWORK=off
unset GOFLAGS
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$here" rev-parse --show-toplevel)"
ref=50e82b0f7e87e62223b673cfd28adf18f22b92c7
tree=15254fda08b8b073321e6841c9a253cbd701a044
test "$(git -C "$repo" rev-parse "${ref}^{tree}")" = "$tree"
test "$(go env GOVERSION)" = go1.26.4
work="$(mktemp -d)"
printf 'RESULTS: %s\n' "$work"
git clone -q --no-checkout --no-hardlinks "$repo" "$work/source"
git -C "$work/source" checkout -q --detach "$ref"
test "$(git -C "$work/source" rev-parse 'HEAD^{tree}')" = "$tree"
python3 -B -O "$work/source/tools/benchmarks/dot/evidence/2026-12-19-policy-row-profile/fixtures.py" "$work/fixtures.json"
python3 -B -O "$here/overlay.py" "$work/source"
(
    cd "$work/source"
    gofmt -w compiler/canonical_bridge.go compiler/dot_small_int*.go
    go test -c -buildvcs=false -o "$work/probe" ./compiler
)
cd "$work"
export SIC_ROW_PROFILE_FIXTURES="$work/fixtures.json" SIC_CAPACITY_PROFILE_ROOT="$work/source"
./probe -test.run '^TestDotSmallInt' -test.v | tee parity.txt
python3 -B -O "$here/run.py" ./probe | tee timings.txt
python3 -B -O "$here/run.py" ./probe --confirm | tee confirm.txt
(cd "$work/source/compiler"; SIC_SMALL_MODE=fast "$work/probe" -test.count=1) > full-fast.txt
