#!/usr/bin/env bash
set -euo pipefail
test "$#" -eq 1
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=4
unset GOFLAGS
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
rev=018be5e83d9bc65ecfede0f614d6f9506dbc7582
test "$(git -C "$repo" rev-parse "$rev^{tree}")" = 92a707fd6972f2eb124a7014efff2a24b97ecdea
test "$(go env GOVERSION)" = go1.26.4
w="$(cd "$1" && pwd)"
e=tools/benchmarks/dot/evidence
mkdir "$w/control" "$w/lanes"
for lane in base layout private; do
    src="$w/lanes/$lane-src"
    mkdir "$src"
    git -C "$repo" archive "$rev" | tar -x -C "$src"
    orig="$src/$e/2026-12-21-private-compact-rows"
    narrow="$src/$e/2026-12-21-private-compact-narrow"
    if [[ "$lane" == base ]]; then
        python3 -B -O "$src/$e/2026-12-19-policy-row-profile/fixtures.py" "$w/lanes/fixtures.json"
    else
        python3 -B -O "$orig/overlay.py" "$src" private
        cp "$orig/storage-test.go.txt" "$src/compiler/dot_private_compact_test.go"
        python3 -B -O "$orig/guard.py" "$src"
        if [[ "$lane" == layout ]]; then
            python3 -B -O "$narrow/narrow.py" "$src"
        else
            python3 -B -O "$d/pack.py" "$src"
        fi
    fi
    cp "$src/$e/2026-12-19-policy-row-profile/row_profile_test.go.txt" "$src/compiler/dot_row_profile_test.go"
    sed 's/e := \&canonicalExecutor{/e := \&canonicalExecutor{ownsCheckedTree:true,/' \
        "$src/$e/2026-12-19-capacity-profile/dot_capacity_profile_test.go.txt" > "$src/compiler/dot_capacity_profile_test.go"
    cp "$src/$e/2026-12-20-config-qualification/source-fingerprint.go.txt" "$src/compiler/h8g_source_fingerprint_test.go"
    cp "$src/$e/2026-12-20-warm-metadata-tail/sentinel.go.txt" "$src/compiler/dot_control_sentinel_test.go"
    cp "$narrow/capture-test.go.txt" "$src/compiler/dot_capture_bench_test.go"
    cp "$d/layout-test.go.txt" "$src/compiler/dot_layout_test.go"
    (
        cd "$src"
        gofmt -w compiler/dot_layout_test.go
        go test -pgo=off -buildvcs=false -c -o "$w/lanes/$lane.test" ./compiler
        go build -pgo=off -buildvcs=false -o "$w/lanes/$lane-cli" ./cli
        echo "WIDTH $lane"
        "$w/lanes/$lane.test" -test.run '^TestDotCompactObjectSizes$' -test.v
    )
    ln -s "$w/lanes/$lane.test" "$w/control/capture-$lane.test"
done
