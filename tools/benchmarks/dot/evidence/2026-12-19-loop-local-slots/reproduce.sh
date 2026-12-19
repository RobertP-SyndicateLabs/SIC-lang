#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOMAXPROCS=1 GOWORK=off
unset GOFLAGS
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$here" rev-parse --show-toplevel)"
ref=8f27f1ca6f435f3b8bc063dea1371a529d2a6540
tree=bb39b946ab670410699b1ac1ece219af9e083d16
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
    gofmt -w compiler/canonical_bridge.go compiler/storage.go compiler/storage_compact.go compiler/dot_slots*.go
    go test -c -buildvcs=false -o "$work/probe" ./compiler
)
cd "$work"
export SIC_ROW_PROFILE_FIXTURES="$work/fixtures.json" SIC_CAPACITY_PROFILE_ROOT="$work/source"
./probe -test.run '^TestDotSlot' -test.v | tee parity.txt
python3 -B -O "$here/run.py" ./probe | tee timings.txt
python3 -B -O "$here/run.py" ./probe --confirm | tee confirm.txt
(cd "$work/source/compiler"; SIC_SLOT_MODE=fast "$work/probe" -test.count=1) > full-fast.txt
(
    cd "$work/source"
    SIC_SLOT_MODE=fast go test -race -count=1 ./compiler -run '^(TestDotSlot|TestCompactSigil|TestCanonicalCaptureLoop)'
) > "$work/race.txt"
