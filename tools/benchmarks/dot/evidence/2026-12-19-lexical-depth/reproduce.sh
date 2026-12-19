#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=1
unset GOFLAGS
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$here" rev-parse --show-toplevel)"
ref=baa068388e60ff97bf1e0f69879d7bb47105963c
tree=b589230b91bbd4888077a473bc91aab516641143
test "$(go env GOVERSION)" = go1.26.4
test "$(git -C "$repo" rev-parse "${ref}^{tree}")" = "$tree"
w="$(mktemp -d)"
printf 'RESULTS: %s\n' "$w"
for lane in base counts; do
    git clone -q --no-checkout --no-hardlinks "$repo" "$w/$lane"
    git -C "$w/$lane" checkout -q --detach "$ref"
done
evidence="$w/base/tools/benchmarks/dot/evidence"
cp "$here/depth_test.go.txt" "$w/base/compiler/dot_lexical_depth_test.go"
python3 -B -O "$here/instrument.py" "$w/counts"
for aid in 2026-12-19-capacity-profile/dot_capacity_profile_test 2026-12-19-policy-row-profile/row_profile_test; do
    cp "$evidence/$aid.go.txt" "$w/counts/compiler/${aid##*/}.go"
done
python3 -B -O "$evidence/2026-12-19-policy-row-profile/fixtures.py" "$w/fixtures.json"
export SIC_CAPACITY_PROFILE_ROOT="$w/base" SIC_ROW_PROFILE_FIXTURES="$w/fixtures.json"
(
    cd "$w/counts"
    gofmt -w compiler/{canonical_bridge,canonical_control_admission,dot_lexical_count_test}.go
    go test -run '^TestDotLexicalCounts$' -v ./compiler
) | tee "$w/counts.txt"
(
    cd "$w/base"
    git diff --exit-code -- compiler
    go test -c -buildvcs=false -o "$w/probe.test" ./compiler
)
"$w/probe.test" -test.run '^TestDotDepthStillReadsLiveBinding$' -test.v | tee "$w/test.txt"
python3 -B -O "$here/run.py" "$w" | tee "$w/timing.txt"
