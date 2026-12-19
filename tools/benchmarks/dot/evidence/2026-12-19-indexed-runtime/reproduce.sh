#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOMAXPROCS=1 GOWORK=off
unset GOFLAGS
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$here" rev-parse --show-toplevel)"
ref=1795e8d7db99dc407c41bd19b2469125ab28fc60
tree=3bd2946adc64393a03d752e27b2fcb25df765c5f
test "$(go env GOVERSION)" = go1.26.4
test "$(git -C "$repo" rev-parse "${ref}^{tree}")" = "$tree"
work="$(mktemp -d)"
printf 'RESULTS: %s\n' "$work"
for lane in clean slots; do
    git clone -q --no-checkout --no-hardlinks "$repo" "$work/$lane-source"
    git -C "$work/$lane-source" checkout -q --detach "$ref"
    test "$(git -C "$work/$lane-source" rev-parse 'HEAD^{tree}')" = "$tree"
done
python3 -B -O "$work/clean-source/tools/benchmarks/dot/evidence/2026-12-19-policy-row-profile/fixtures.py" "$work/fixtures.json"
python3 -B -O "$here/prepare.py" "$work/clean-source" "$work/slots-source"
for lane in clean slots; do
    (
        cd "$work/$lane-source"
        gofmt -w compiler/dot*test.go
        if [ "$lane" = clean ]; then git diff --exit-code -- compiler; else gofmt -w compiler/{canonical_bridge,canonical_control_admission,storage,storage_compact,storage_compact_test,dot_index,dot_slots}.go; fi
        go test -c -buildvcs=false -o "$work/$lane" ./compiler
    )
done
cd "$work"
export SIC_ROW_PROFILE_FIXTURES="$work/fixtures.json" SIC_CAPACITY_PROFILE_ROOT="$work/clean-source"
SIC_SLOT_MODE=base SIC_SLOT_FINGERPRINT="$work/clean.json" ./clean -test.run '^TestDotCleanFingerprint$' -test.v | tee clean-parity.txt
for mode in base fast; do
    SIC_SLOT_MODE="$mode" SIC_SLOT_FINGERPRINT="$work/$mode.json" ./slots -test.run '^TestDotCleanFingerprint$' -test.v | tee "$mode-parity.txt"
    cmp clean.json "$mode.json"
done
sha256sum clean.json base.json fast.json > fingerprints.txt
python3 -B -O "$here/run.py" ./clean ./slots | tee timing.txt
python3 -B -O "$here/run.py" ./clean ./slots --confirm | tee confirm.txt

cp "$here/behavior_test.go.txt" "$work/slots-source/compiler/dot_index_behavior_test.go"
cp -a "$work/slots-source" "$work/count-source"
python3 -B -O "$here/count.py" "$work/count-source"
(
    cd "$work/count-source"
    gofmt -w compiler/dot_index{,_count_test}.go
    go test -run '^TestDotActualIndexCount$' -v ./compiler
) | tee count.txt
(
    cd "$work/slots-source"
    export SIC_SLOT_MODE=fast SIC_SLOT_FINGERPRINT="$work/full-fingerprint.json"
    go test ./compiler
    go test -race -run 'TestDot(IndexedGuard|Slot)|TestCompactSigilStorage' -v ./compiler
) | tee qualification.txt
