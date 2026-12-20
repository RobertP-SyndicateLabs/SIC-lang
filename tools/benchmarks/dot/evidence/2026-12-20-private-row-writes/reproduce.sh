#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=4
unset GOFLAGS
d=$(cd "$(dirname "$0")" && pwd)
r=$(git -C "$d" rev-parse --show-toplevel)
ref=af09fe168a11ced434b667088fcac83c58b0f747
tree=b103bdfb002fd9f26bfd4115298ddcdca9dcabda
test "$(go env GOVERSION)" = go1.26.4
test "$(git -C "$r" rev-parse "${ref}^{tree}")" = "$tree"
w=${1:-$(mktemp -d)}
mkdir -p "$w"; w=$(cd "$w" && pwd)
echo "RESULTS: $w"
for lane in baseline overlay count; do
 git clone -q --no-hardlinks --no-checkout "$r" "$w/$lane"
 git -C "$w/$lane" checkout -q --detach "$ref"
 python3 -B -O "$d/prepare.py" "$w/$lane" "$lane"
 (
 cd "$w/$lane"
 for seed in default 7; do
  if [ "$seed" = 7 ] && [ "$lane" = count ]; then continue; fi
  flags=(); if [ "$seed" = 7 ]; then flags+=("-ldflags=-randlayout=7"); fi
  go test -c -buildvcs=false "${flags[@]}" -o "$w/$lane-$seed.test" ./compiler
 done
 )
done
python3 -B -O "$d/../2026-12-19-policy-row-profile/fixtures.py" "$w/fixtures.json"
export SIC_CAPACITY_PROFILE_ROOT="$w/baseline" SIC_ROW_PROFILE_FIXTURES="$w/fixtures.json" SIC_DOT_GUARD_PLAN=plan SIC_DOT_PRIVATE_READS=1 SIC_DOT_WRITE_MODE=both
"$w/count-default.test" -test.run '^TestDotPrivateWriteCounts$' -test.v | tee "$w/counts.txt"
for seed in default 7; do
 "$w/overlay-$seed.test" -test.run '^TestDot(RowPrivate|PrivateWr|PreparedGuard|RowProfileParity)' -test.v
done | tee "$w/parity.txt"
(
 cd "$w/overlay"
 go test ./canonical ./compiler
 go test -race -run '^TestDot(RowPrivate|PrivateWr|PreparedGuard|RowProfileParity)' ./compiler
) | tee "$w/qualification.txt"
export GOMAXPROCS=1
python3 -B -O "$d/run.py" "$w" | tee "$w/timing.txt"
SIC_DOT_WRITES_CONFIRM=1 SIC_DOT_WRITES_WINNER=reuse python3 -B -O "$d/run.py" "$w" | tee "$w/confirm.txt"
