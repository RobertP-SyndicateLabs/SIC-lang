#!/usr/bin/env bash
# Reconstruct the exact immutable two-stage candidate; no pushes.
set -euo pipefail
umask 077
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOMAXPROCS=2 PYTHONDONTWRITEBYTECODE=1
P="$(cd "$(dirname "$0")";pwd)";R="$(cd "$1";pwd)"
test ! -e "$2";mkdir "$2";W="$(cd "$2";pwd)"
test "$(go env GOVERSION)" = go1.26.4
BASE=614f54126fe32f0f36cdc6933395a2702ff63637
test "$(git -C "$R" rev-parse "$BASE^{tree}")" = 0ba90bf28df4f0129e211b371dc56841a6611012
PRE=$(head -1 "$P/prebind.txt");PT=$(sed -n '2p' "$P/prebind.txt")
PIN=$(head -1 "$P/candidate.txt");TREE=$(sed -n '2p' "$P/candidate.txt")
git clone --no-hardlinks --no-checkout "$R" "$W/work"
cd "$W/work";git checkout --detach "$BASE"
go build -buildvcs=false -pgo=off -o "$W/base-sic" ./cli
git apply --index "$P/prebind.patch"
test "$(git write-tree)" = "$PT"
test "$(git hash-object -w -t commit "$P/prebind.commit")" = "$PRE"
git reset --hard "$PRE"
git apply --index "$P/binding.patch"
test "$(git write-tree)" = "$TREE"
test "$(git hash-object -w -t commit "$P/candidate.commit")" = "$PIN"
git reset --hard "$PIN"
test "$(git rev-parse HEAD^{tree})" = "$TREE"
test -z "$(git status --porcelain)"
go build -buildvcs=false -pgo=off -o "$W/sic" ./cli
echo APP6_EXACT_RECONSTRUCTION_PASS "$PIN" "$TREE"
