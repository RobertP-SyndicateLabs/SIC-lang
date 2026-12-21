#!/usr/bin/env bash
set -euo pipefail
test "$#" -eq 1
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=4
unset GOFLAGS
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
w="$(cd "$1" && pwd)"
baseline=ef70e8da56827e913befd8228362f090f64dc88d
tree=b212c327553c8b877734de411fd02b5c46175e29
assets=17fccddd0dee95ef0f615477d7aa154164b7c13f
assets_tree=2e23e69aa194f62fddd63283a5df761ddfefb645
test "$(git -C "$repo" rev-parse "$baseline^{tree}")" = "$tree"
test "$(git -C "$repo" rev-parse "$assets^{tree}")" = "$assets_tree"
test "$(go env GOVERSION)" = go1.26.4
test "$(go env GOHOSTOS)/$(go env GOHOSTARCH)" = "$(go env GOOS)/$(go env GOARCH)"
case "$(go env GOOS)/$(go env GOARCH)" in linux/amd64|linux/arm64|android/arm64) ;; *) echo 'expected native Linux or Android' >&2; exit 2;; esac
printf 'CANONICAL %s %s\nASSETS %s %s\n' "$baseline" "$tree" "$assets" "$assets_tree"
go version
uname -smr
if [[ -r /proc/cpuinfo ]]; then awk -F" *: *" '/^model name/{print "CPU: " $2; exit}' /proc/cpuinfo; fi
go env GOOS GOARCH CGO_ENABLED GOAMD64 GOARM64 GOEXPERIMENT
python3 --version
mkdir "$w/src" "$w/assets"
git -C "$repo" archive "$baseline" | tar -x -C "$w/src"
git -C "$repo" archive "$assets" tools/benchmarks/dot/evidence | tar -x -C "$w/assets"
assets_dir="$w/assets/tools/benchmarks/dot/evidence"
(cd "$w/src"; go build -pgo=off -buildvcs=false -o "$w/sic-canonical" ./cli)
python3 -B -O "$assets_dir/2026-12-19-policy-row-profile/fixtures.py" "$w/policy.json"
python3 -B -O "$d/fixtures.py" "$w/assets" "$w/policy.json" "$w/fixtures" "$d"
sed 's/e := \&canonicalExecutor{/e := \&canonicalExecutor{ownsCheckedTree:true,/' \
   "$assets_dir/2026-12-19-capacity-profile/dot_capacity_profile_test.go.txt" > "$w/src/compiler/dot_capacity_test.go"
cp "$assets_dir/2026-12-19-policy-row-profile/row_profile_test.go.txt" "$w/src/compiler/dot_row_test.go"
cp "$assets_dir/2026-12-20-config-qualification/source-fingerprint.go.txt" "$w/src/compiler/h8g_source_fingerprint_test.go"
cp "$d/benchmark.go.txt" "$w/src/compiler/dot_runic_r0_test.go"
(cd "$w/src"; go test -pgo=off -buildvcs=false -c -o "$w/canonical.test" ./compiler)
