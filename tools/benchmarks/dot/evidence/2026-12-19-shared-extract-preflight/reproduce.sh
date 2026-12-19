#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOMAXPROCS=1 GOWORK=off
unset GOFLAGS
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$here" rev-parse --show-toplevel)"
ref=dd70b52de464577e25a7988169a000d402734f26
tree=0c31f8c645003cacc4cde8e9b0200d2bbef68bd9
test "$(go env GOVERSION)" = go1.26.4
test "$(git -C "$repo" rev-parse "${ref}^{tree}")" = "$tree"
w="$(mktemp -d)"
printf 'RESULTS: %s\n' "$w"
for lane in clean overlay; do
    git clone -q --no-checkout --no-hardlinks "$repo" "$w/$lane"
    git -C "$w/$lane" checkout -q --detach "$ref"
    python3 -B -O "$here/prepare.py" "$w/$lane" "$lane"
    if [ "$lane" = overlay ]; then cp "$here/guard_test.go.txt" "$w/$lane/compiler/dot_batch_guard_test.go"; fi
    (
        cd "$w/$lane"
        gofmt -w compiler/dot*.go compiler/canonical_consequence_admission.go
        if [ "$lane" = clean ]; then git diff --exit-code -- compiler; fi
        go test -c -buildvcs=false -o "$w/$lane.test" ./compiler
    )
done
python3 -B -O "$here/../2026-12-19-policy-row-profile/fixtures.py" "$w/fixtures.json"
export SIC_CAPACITY_PROFILE_ROOT="$w/clean" SIC_ROW_PROFILE_FIXTURES="$w/fixtures.json"
"$w/overlay.test" -test.run '^TestDot(SharedPreflightMatrix|RowAdmissionExecutionParity|RowProfileParity)$' -test.v | tee "$w/parity.txt"
python3 -B -O "$here/run.py" "$w" | tee "$w/timing.txt"
python3 -B -O "$here/run.py" "$w" --confirm | tee "$w/confirm.txt"
cp -a "$w/overlay" "$w/count"
python3 -B -O "$here/count.py" "$w/count"
(
    cd "$w/count"
    gofmt -w compiler/dot_batch{_preflight,_count_test}.go
    go test -run '^TestDotSharedPreflightCounts$' -v ./compiler
) | tee "$w/count.txt"
(
    cd "$w/overlay"
    SIC_ROW_ADMISSION_MODE=fast go test ./compiler
    go test -race -run '^TestDot(SharedPreflightMatrix|RowAdmissionExecutionParity|RowProfileParity)' -v ./compiler
) | tee "$w/qualification.txt"
