#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=4
unset GOFLAGS
d=$(cd "$(dirname "$0")" && pwd)
repo=$(git -C "$d" rev-parse --show-toplevel)
ref=f2cde74cb7c9738ba1c973ee6393d91f4de828db
tree=386c11288678f2c7128c0dcd968b978c13ed4abf
test "$(go env GOVERSION)" = go1.26.4
test "$(git -C "$repo" rev-parse "${ref}^{tree}")" = "$tree"
w="${1:-$(mktemp -d)}"
mkdir -p "$w"
w=$(cd "$w" && pwd)
printf 'RESULTS: %s\n' "$w"
for lane in clean overlay; do
 git clone -q --no-hardlinks --no-checkout "$repo" "$w/$lane"
 git -C "$w/$lane" checkout -q --detach "$ref"
 python3 -B -O "$d/prepare.py" "$w/$lane" "$lane"
 (
   cd "$w/$lane"
   gofmt -w compiler/dot*.go
   if [ "$lane" = overlay ]; then gofmt -w canonical/dot_guard_plan.go; fi
   go test -c -buildvcs=false -o "$w/$lane-default.test" ./compiler
   go test -c -buildvcs=false -ldflags=-randlayout=7 -o "$w/$lane-7.test" ./compiler
 )
done
python3 -B -O "$d/../2026-12-19-policy-row-profile/fixtures.py" "$w/fixtures.json"
export SIC_CAPACITY_PROFILE_ROOT="$w/clean" SIC_ROW_PROFILE_FIXTURES="$w/fixtures.json"
for seed in default 7; do
 for mode in off walk plan fused; do
  echo "=== $seed $mode ==="
  SIC_DOT_GUARD_PLAN="$mode" "$w/overlay-$seed.test" -test.run '^TestDot(PreparedGuard|RowProfileParity)' -test.v
 done
done | tee "$w/parity.txt"
(
 cd "$w/overlay"
 export SIC_DOT_GUARD_PLAN=fused
 go test ./canonical ./compiler
 go test -race -run '^TestDot(PreparedGuard|RowProfileParity)' ./compiler
) | tee "$w/qualification.txt"
export GOMAXPROCS=1
runner=()
if [ -n "${SIC_BENCH_CPU:-}" ]; then runner=(taskset -c "$SIC_BENCH_CPU"); fi
SIC_GUARD_CONFIRM=0 "${runner[@]}" python3 -B -O "$d/run.py" "$w" | tee "$w/timing.txt"
SIC_GUARD_CONFIRM=1 "${runner[@]}" python3 -B -O "$d/run.py" "$w" | tee "$w/confirm.txt"
