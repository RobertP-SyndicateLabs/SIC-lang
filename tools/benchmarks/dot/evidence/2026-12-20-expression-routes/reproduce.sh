#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=4
unset GOFLAGS
d=$(cd "$(dirname "$0")" && pwd)
r=$(git -C "$d" rev-parse --show-toplevel)
ref=a2c27ee78c7a209bfc699405e159c4670f529a8c
tree=94ee4d98e39a42833a9bc405595cb9bb86674997
test "$(go env GOVERSION)" = go1.26.4
test "$(git -C "$r" rev-parse "${ref}^{tree}")" = "$tree"
w=${1:-$(mktemp -d)}
mkdir -p "$w"; w=$(cd "$w" && pwd)
echo "RESULTS: $w"
for lane in baseline overlay audit; do
 git clone -q --no-hardlinks --no-checkout "$r" "$w/$lane"
 git -C "$w/$lane" checkout -q --detach "$ref"
 python3 -B -O "$d/prepare.py" "$w/$lane" "$lane"
 (
 cd "$w/$lane"
 for seed in default 7; do
  if [ "$seed" = 7 ] && [ "$lane" = audit ]; then continue; fi
  flags=(); if [ "$seed" = 7 ]; then flags+=("-ldflags=-randlayout=7"); fi
  go test -c -buildvcs=false "${flags[@]}" -o "$w/$lane-$seed.test" ./compiler
 done
 )
done
python3 -B -O "$d/../2026-12-19-policy-row-profile/fixtures.py" "$w/fixtures.json"
bash "$d/qualify.sh" "$w"
export GOMAXPROCS=1 SIC_CAPACITY_PROFILE_ROOT="$w/baseline" SIC_ROW_PROFILE_FIXTURES="$w/fixtures.json"
python3 -B -O "$d/run.py" "$w" | tee "$w/timing.txt"
SIC_DOT_MASK_CONFIRM=1 python3 -B -O "$d/run.py" "$w" | tee "$w/confirm.txt"
