#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=4
unset GOFLAGS
d=$(cd "$(dirname "$0")" && pwd)
repo=$(git -C "$d" rev-parse --show-toplevel)
ref=20962fb99051f2b697bcbb711432c624b1dfb40a
tree=cd4285451f7d858697fec2eec65496046b038b77
test "$(go env GOVERSION)" = go1.26.4
test "$(git -C "$repo" rev-parse "${ref}^{tree}")" = "$tree"
w="${1:-$(mktemp -d)}"
mkdir -p "$w"
w=$(cd "$w" && pwd)
printf 'RESULTS: %s\n' "$w"
for lane in clean count count-fast overlay; do
 git clone -q --no-hardlinks --no-checkout "$repo" "$w/$lane"
 git -C "$w/$lane" checkout -q --detach "$ref"
 python3 -B -O "$d/prepare.py" "$w/$lane" "$lane"
 (
   cd "$w/$lane"
   gofmt -w compiler/dot*.go
   go test -c -buildvcs=false -o "$w/$lane-default.test" ./compiler
   if [[ "$lane" != count* ]]; then
    go test -c -buildvcs=false -ldflags=-randlayout=7 -o "$w/$lane-7.test" ./compiler
   fi
 )
done
python3 -B -O "$d/../2026-12-19-policy-row-profile/fixtures.py" "$w/fixtures.json"
export SIC_CAPACITY_PROFILE_ROOT="$w/clean" SIC_ROW_PROFILE_FIXTURES="$w/fixtures.json"
for lane in count count-fast; do
 "$w/$lane-default.test" -test.run '^TestDotOperandCounts$' -test.v | tee "$w/$lane.txt"
done
for seed in default 7; do
 SIC_DOT_COMPOUND=1 "$w/overlay-$seed.test" -test.run '^TestDot(CompoundGuardParity|RowProfileParity)$' -test.v
done | tee "$w/parity.txt"
(
 cd "$w/overlay"
 export SIC_DOT_COMPOUND=1
 go test ./compiler
 go test -race -run '^TestDot(CompoundGuardParity|RowProfileParity)$' ./compiler
) | tee "$w/qualification.txt"
export GOMAXPROCS=1
python3 -B -O "$d/run.py" "$w" | tee "$w/timing.txt"
