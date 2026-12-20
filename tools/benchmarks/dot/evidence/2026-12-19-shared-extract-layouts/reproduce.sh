#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=1
unset GOFLAGS
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$here" rev-parse --show-toplevel)"
ref=82ce93e6b70e596a0e844fe85fbf142f7caa7675
tree=085a43d3dfa87042a947ee92af980fb4299ca65e
test "$(go env GOVERSION)" = go1.26.4
test "$(git -C "$repo" rev-parse "${ref}^{tree}")" = "$tree"
w="${1:-$(mktemp -d)}"
printf 'RESULTS: %s\n' "$w"
for lane in clean overlay; do
    git clone -q --no-checkout --no-hardlinks "$repo" "$w/$lane"
    git -C "$w/$lane" checkout -q --detach "$ref"
done
ev="$w/clean/tools/benchmarks/dot/evidence"
prior="$ev/2026-12-19-shared-extract-preflight"
for lane in clean overlay; do
    python3 -B -O "$prior/prepare.py" "$w/$lane" "$lane"
    if [ "$lane" = overlay ]; then cp "$prior/guard_test.go.txt" "$w/$lane/compiler/dot_batch_guard_test.go"; fi
    (
        cd "$w/$lane"
        gofmt -w compiler/dot*.go compiler/canonical_consequence_admission.go
        if [ "$lane" = clean ]; then git diff --exit-code -- compiler; fi
        for seed in default 7 23; do
            flags=()
            if [ "$seed" != default ]; then flags+=("-ldflags=-randlayout=$seed"); fi
            go test -c -buildvcs=false "${flags[@]}" -o "$w/$lane-$seed.test" ./compiler
        done
    )
done
python3 -B -O "$ev/2026-12-19-policy-row-profile/fixtures.py" "$w/fixtures.json"
export SIC_CAPACITY_PROFILE_ROOT="$w/clean" SIC_ROW_PROFILE_FIXTURES="$w/fixtures.json"
for seed in default 7 23; do
    echo "=== Layout $seed ==="
    "$w/overlay-$seed.test" -test.run '^TestDot(SharedPreflightMatrix|RowAdmissionExecutionParity|RowProfileParity)$' -test.v
done | tee "$w/parity.txt"
(
    cd "$w"
    for seed in default 7 23; do
        for lane in clean overlay; do
            go tool nm "$lane-$seed.test" | awk -v bin="$lane-$seed" '/[.]admitCanonicalConsequences$/{print bin,$1,$3}'
        done
    done
) | tee "$w/placement.txt"
python3 -B -O "$here/run.py" "$w" | tee "$w/timing.txt"
