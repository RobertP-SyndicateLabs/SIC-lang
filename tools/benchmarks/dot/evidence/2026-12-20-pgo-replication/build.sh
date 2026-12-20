#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=4
unset GOFLAGS SIC_DOT_ROW_CONTROL SIC_DOT_GUARD_PLAN SIC_DOT_PRIVATE_READS SIC_DOT_EXPR_MASK
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
rev=ef70e8da56827e913befd8228362f090f64dc88d
tree=b212c327553c8b877734de411fd02b5c46175e29
test "$(git -C "$repo" rev-parse "$rev^{tree}")" = "$tree"
test "$(go env GOVERSION)" = go1.26.4
arch="$(go env GOOS)/$(go env GOARCH)"
case "$arch" in linux/amd64|android/arm64) ;; *) exit 2 ;; esac
test "$(go env GOHOSTOS)/$(go env GOHOSTARCH)" = "$arch"
pin=()
if [[ "$arch" == linux/amd64 ]]; then
    pin=(taskset -c "$2")
else
    test "$2" = android-managed
fi
w="$(mkdir -p "$1"; cd "$1"; pwd)"
export SIC_CAPACITY_PROFILE_ROOT="$repo" SIC_ROW_PROFILE_FIXTURES="$w/fixtures.json"
python3 -B -O "$d/../2026-12-19-policy-row-profile/fixtures.py" "$w/fixtures.json"
root="$w/src"
mkdir -p "$root"
git -C "$repo" archive "$rev" | tar -x -C "$root"
cp "$d/../2026-12-19-policy-row-profile/row_profile_test.go.txt" "$root/compiler/dot_row_profile_test.go"
sed 's/e := \&canonicalExecutor{/e := \&canonicalExecutor{ownsCheckedTree:true,/' \
   "$d/../2026-12-19-capacity-profile/dot_capacity_profile_test.go.txt" > "$root/compiler/dot_capacity_profile_test.go"
cp "$d/../2026-12-20-config-qualification/source-fingerprint.go.txt" "$root/compiler/h8g_source_fingerprint_test.go"
cp "$d/../2026-12-20-warm-metadata-tail/sentinel.go.txt" "$root/compiler/dot_control_sentinel_test.go"
cd "$root"
go test -c -pgo=off -buildvcs=false -o "$w/base.test" ./compiler
go build -pgo=off -buildvcs=false -o "$w/base-cli" ./cli
profiles=()
for name in json-8000 governed-spill fraction-12000 decision-5000; do
    printf 'TRAIN %s: ' "$name"
    sha256sum "$repo/tools/benchmarks/dot/evidence/2026-12-18-cumulative/sentinels/cases/$name.sic" | cut -d' ' -f1
    GOMAXPROCS=1 SIC_SMALL_SENTINEL="$name" "${pin[@]}" "$w/base.test" -test.run='^$' \
        -test.bench='^BenchmarkDotSmallIntSentinel$' -test.benchtime=2s -test.cpuprofile="$w/$name.pprof"
    profiles+=("$w/$name.pprof")
done
go tool pprof -proto "${profiles[@]}" > "$w/mixed.pprof"
test -s "$w/mixed.pprof"
go tool pprof -top -nodecount=20 "$w/mixed.pprof"
go test -c -pgo="$w/mixed.pprof" -buildvcs=false -o "$w/pgo.test" ./compiler
go build -pgo="$w/mixed.pprof" -buildvcs=false -o "$w/pgo-cli" ./cli
bash "$d/binaries.sh" "$w"
