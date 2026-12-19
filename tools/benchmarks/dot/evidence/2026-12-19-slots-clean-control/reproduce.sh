#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOMAXPROCS=1 GOWORK=off
unset GOFLAGS
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$here" rev-parse --show-toplevel)"
ref=265d5f31e528260c1c78284072909d7154c7bb85
tree=aa6a885924bb2703d58e325666626e106d86bfb6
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
        if [ "$lane" = clean ]; then git diff --exit-code -- compiler; fi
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
