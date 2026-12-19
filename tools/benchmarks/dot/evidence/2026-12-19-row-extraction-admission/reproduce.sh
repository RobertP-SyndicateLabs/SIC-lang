#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOMAXPROCS=1 GOWORK=off
unset GOFLAGS
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$here" rev-parse --show-toplevel)"
ref=c81d1f52297553a9b69d73f920503ca3635022f3
tree=106c6be3c26cd2b87b96b9ae529664a6acac32c1
test "$(go env GOVERSION)" = go1.26.4
test "$(git -C "$repo" rev-parse "${ref}^{tree}")" = "$tree"
w="$(mktemp -d)"
printf 'RESULTS: %s\n' "$w"
for lane in clean overlay; do
    git clone -q --no-checkout --no-hardlinks "$repo" "$w/$lane"
    git -C "$w/$lane" checkout -q --detach "$ref"
    python3 -B -O "$here/prepare.py" "$w/$lane" "$lane"
    (
        cd "$w/$lane"
        gofmt -w compiler/dot_row_admission*.go compiler/row_profile_test.go compiler/canonical_consequence_admission.go
        if [ "$lane" = "clean" ]; then git diff --exit-code -- compiler; fi
        go test -c -buildvcs=false -o "$w/$lane.test" ./compiler
    )
done
python3 -B -O "$here/../2026-12-19-policy-row-profile/fixtures.py" "$w/fixtures.json"
export SIC_CAPACITY_PROFILE_ROOT="$w/clean" SIC_ROW_PROFILE_FIXTURES="$w/fixtures.json"
(
    cd "$w/overlay/compiler"
    "$w/overlay.test" -test.run '^TestDot(RowAdmission|RowProfileParity)' -test.v
) | tee "$w/parity.txt"
python3 -B -O "$here/run.py" "$w" | tee "$w/timing.txt"
python3 -B -O "$here/run.py" "$w" --confirm | tee "$w/confirm.txt"
cp -a "$w/overlay" "$w/count"
python3 -B -O "$here/count.py" "$w/count"
(
    cd "$w/count"
    gofmt -w compiler/dot_row_admission_count_test.go compiler/canonical_consequence_admission.go
    go test -run '^TestDotRowAdmissionCount$' -v ./compiler
) | tee "$w/count.txt"
(
    cd "$w/overlay"
    SIC_ROW_ADMISSION_MODE=fast go test ./compiler
    SIC_ROW_ADMISSION_MODE=fast go test -race -run 'TestDot(RowAdmission|RowProfileParity)|TestCanonical.*(Extract|Protected|Observation)|TestH8c' ./compiler
) | tee "$w/qualification.txt"
