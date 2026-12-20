#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=4
unset GOFLAGS
d=$(cd "$(dirname "$0")" && pwd)
r=$(git -C "$d" rev-parse --show-toplevel)
ref=2d7dce7904a311c02e22e43c50e1817c59f9d462
tree=b1f0c956ad957296109d937fe74bc8668e39393e
test "$(go env GOVERSION)" = go1.26.4
test "$(git -C "$r" rev-parse "${ref}^{tree}")" = "$tree"
w="${1:-$(mktemp -d)}"
mkdir -p "$w"
w=$(cd "$w" && pwd)
echo "RESULTS: $w"
for lane in clean timed; do
 git clone -q --no-hardlinks --no-checkout "$r" "$w/$lane"
 git -C "$w/$lane" checkout -q --detach "$ref"
 python3 -B -O "$d/prepare.py" "$w/$lane" "$lane"
 (
 cd "$w/$lane"
 go build -buildvcs=false -o "$w/$lane-cli" ./cli
 go test -c -buildvcs=false -o "$w/$lane.test" ./compiler
 )
done
python3 -B -O "$d/../2026-12-19-policy-row-profile/fixtures.py" "$w/fixtures.json"
bash "$d/measure.sh" "$w"
