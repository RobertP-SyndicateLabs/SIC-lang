#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=1
unset GOFLAGS
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$here" rev-parse --show-toplevel)"
ref=b6f6b7c34611c7f345d67e0c7a2dabf7e7e13266
tree=941467fa49cfcfdde374ac21f2890ba81badde37
test "$(go env GOVERSION)" = go1.26.4
test "$(git -C "$repo" rev-parse "${ref}^{tree}")" = "$tree"
w="$(mktemp -d)"
printf 'RESULTS: %s\n' "$w"
for lane in clean count; do
    git clone -q --no-checkout --no-hardlinks "$repo" "$w/$lane-source"
    git -C "$w/$lane-source" checkout -q --detach "$ref"
    python3 -B -O "$here/prepare.py" "$w/$lane-source" "$lane"
done
evidence="$w/clean-source/tools/benchmarks/dot/evidence"
python3 -B -O "$evidence/2026-12-19-policy-row-profile/fixtures.py" "$w/fixtures.json"
export SIC_CAPACITY_PROFILE_ROOT="$w/clean-source" SIC_ROW_PROFILE_FIXTURES="$w/fixtures.json"
(
    cd "$w/clean-source"
    gofmt -w compiler/dot_operand_sentinel_test.go
    git diff --exit-code -- compiler
    go test -c -buildvcs=false -o "$w/probe.test" ./compiler
)
(
    cd "$w/count-source"
    gofmt -w compiler/{dot_operand*,canonical_bridge,canonical_control_admission,canonical_consequence_admission,canonical_fraction}.go
    go test -run '^TestDotOperandCounts$' -v ./compiler
) | tee "$w/count.txt"
bash "$here/profiles.sh" "$w"
