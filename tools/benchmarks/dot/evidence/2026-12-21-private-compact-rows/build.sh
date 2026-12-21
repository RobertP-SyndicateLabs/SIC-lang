#!/usr/bin/env bash
set -euo pipefail
test "$#" -eq 1
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=4
unset GOFLAGS
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
w="$(cd "$1" && pwd)"
rev=9b13c3fc6822949f77142f77c744bab72fea1db9
test "$(git -C "$repo" rev-parse "$rev^{tree}")" = 27769db74b30810a971b4d5fc7eedf1d8f7d4c0a
test "$(go env GOVERSION)" = go1.26.4
e=tools/benchmarks/dot/evidence
asset() { git -C "$repo" show "$rev:$e/$1"; }
for lane in base layout private; do
    root="$w/$lane-src"
    mkdir "$root"
    git -C "$repo" archive "$rev" | tar -x -C "$root"
    if [[ "$lane" == base ]]; then
        python3 -B -O "$root/$e/2026-12-19-policy-row-profile/fixtures.py" "$w/fixtures.json"
    fi
    if [[ "$lane" != base ]]; then
        python3 -B -O "$d/overlay.py" "$root" "$lane"
    fi
    if [[ "$lane" == private ]]; then cp "$d/storage-test.go.txt" "$root/compiler/dot_private_compact_test.go"; fi
    asset "2026-12-19-policy-row-profile/row_profile_test.go.txt" > "$root/compiler/dot_row_profile_test.go"
    asset "2026-12-19-capacity-profile/dot_capacity_profile_test.go.txt" | \
       sed 's/e := \&canonicalExecutor{/e := \&canonicalExecutor{ownsCheckedTree:true,/' > "$root/compiler/dot_capacity_profile_test.go"
    asset "2026-12-20-config-qualification/source-fingerprint.go.txt" > "$root/compiler/h8g_source_fingerprint_test.go"
    asset "2026-12-20-warm-metadata-tail/sentinel.go.txt" > "$root/compiler/dot_control_sentinel_test.go"
    (
        cd "$root"
        go test -pgo=off -buildvcs=false -c -o "$w/$lane.test" ./compiler
        go build -pgo=off -buildvcs=false -o "$w/$lane-cli" ./cli
    )
done
