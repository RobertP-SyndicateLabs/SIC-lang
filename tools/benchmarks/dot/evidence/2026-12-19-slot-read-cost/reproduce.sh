#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=1
unset GOFLAGS
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$here" rev-parse --show-toplevel)"
ref=b5afd5b2fe06c2afcfb949bab9f39f619a724201
tree=54577d052cfd55830b6d35f9cc66497624d465a9
test "$(go env GOVERSION)" = go1.26.4
test "$(git -C "$repo" rev-parse "${ref}^{tree}")" = "$tree"
w="$(mktemp -d)"
printf 'RESULTS: %s\n' "$w"
for lane in clean slots; do
    git clone -q --no-checkout --no-hardlinks "$repo" "$w/$lane-source"
    git -C "$w/$lane-source" checkout -q --detach "$ref"
done
python3 -B -O "$here/prepare.py" "$w/clean-source" "$w/slots-source"
evidence="$w/clean-source/tools/benchmarks/dot/evidence"
python3 -B -O "$evidence/2026-12-19-policy-row-profile/fixtures.py" "$w/fixtures.json"
export SIC_CAPACITY_PROFILE_ROOT="$w/clean-source" SIC_ROW_PROFILE_FIXTURES="$w/fixtures.json"
(
    cd "$w/slots-source"
    gofmt -w compiler/dot{_index,_slot_read_cost_test}.go
    go test -c -buildvcs=false -o "$w/probe.test" ./compiler
)
"$w/probe.test" -test.run '^TestDot(ReadCostParity|IndexedGuardAndSpill)$' -test.v | tee "$w/parity.txt"
SIC_SLOT_MODE=fast SIC_SLOT_FINGERPRINT="$w/differential.json" "$w/probe.test" -test.run '^TestDotCleanFingerprint$' -test.v | tee "$w/fingerprint.txt"
test "$(sha256sum "$w/differential.json" | cut -d' ' -f1)" = 8f13ca4ddeec4a0918887e1b2fa6e752ff635249090af04acb12f373cc701cb6
python3 -B -O "$here/run.py" "$w" | tee "$w/timing.txt"
(
    cd "$w/slots-source"
    go test -race -run '^TestDot(ReadCostParity|IndexedGuardAndSpill)$' -v ./compiler
) | tee "$w/race.txt"
