#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=4
unset GOFLAGS
d=$(cd "$(dirname "$0")" && pwd)
r=$(git -C "$d" rev-parse --show-toplevel)
ref=6710349b9dea93e6278fa0b1475bfe212e24ea6b
tree=74ed06eed4accba808df77c98c2d7a34e5ff33a6
test "$(go env GOVERSION)" = go1.26.4
test "$(git -C "$r" rev-parse "${ref}^{tree}")" = "$tree"
w=${1:-$(mktemp -d)}
mkdir -p "$w"; w=$(cd "$w" && pwd)
echo "RESULTS: $w"
for lane in clean overlay; do
 git clone -q --no-hardlinks --no-checkout "$r" "$w/$lane"
 git -C "$w/$lane" checkout -q --detach "$ref"
 python3 -B -O "$d/prepare.py" "$w/$lane" "$lane"
 (
 cd "$w/$lane"
 for seed in default 7; do
  flags=(); if [ "$seed" = 7 ]; then flags+=("-ldflags=-randlayout=7"); fi
  go test -c -buildvcs=false "${flags[@]}" -o "$w/$lane-$seed.test" ./compiler
 done
 )
done
python3 -B -O "$d/../2026-12-19-policy-row-profile/fixtures.py" "$w/fixtures.json"
export SIC_CAPACITY_PROFILE_ROOT="$w/clean" SIC_ROW_PROFILE_FIXTURES="$w/fixtures.json" SIC_DOT_GUARD_PLAN=plan
export SIC_DOT_PRIVATE_READS=1
for seed in default 7; do
 "$w/overlay-$seed.test" -test.run '^TestDot(RowPrivate|PreparedGuard|RowProfileParity)' -test.v
done | tee "$w/parity.txt"
(
 cd "$w/overlay"
 go test ./canonical ./compiler
 go test -race -run '^TestDot(RowPrivate|PreparedGuard|RowProfileParity)' ./compiler
) | tee "$w/qualification.txt"
git clone -q --no-hardlinks --no-checkout "$r" "$w/count"
git -C "$w/count" checkout -q --detach "$ref"
python3 -B -O "$d/prepare.py" "$w/count" count
(cd "$w/count"; go test -run '^TestDotPrivateReadCounts$' -v ./compiler) | tee "$w/counts.txt"
export GOMAXPROCS=1
python3 -B -O "$d/run.py" "$w" | tee "$w/timing.txt"
SIC_DOT_PRIVATE_CONFIRM=1 python3 -B -O "$d/run.py" "$w" | tee "$w/confirm.txt"
