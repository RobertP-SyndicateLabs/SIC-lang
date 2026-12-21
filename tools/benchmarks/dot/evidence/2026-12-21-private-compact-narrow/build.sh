#!/usr/bin/env bash
set -euo pipefail
test "$#" -eq 1
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=4
unset GOFLAGS
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
rev=40a07df2ae4d9f382d962451347a5132458fb6fb
test "$(git -C "$repo" rev-parse "$rev^{tree}")" = 627f882e3263b3800ca00be1ac3151d4d17172e9
test "$(go env GOVERSION)" = go1.26.4
w="$(cd "$1" && pwd)"
echo "SCRATCH: $w"
git clone -q --no-hardlinks --no-checkout "$repo" "$w/pinned"
git -C "$w/pinned" checkout -q --detach "$rev"
orig="$w/pinned/tools/benchmarks/dot/evidence/2026-12-21-private-compact-rows"
# Existing evidence has the same runtime and builds the baseline and broad inputs.
mkdir "$w/previous" "$w/wide" "$w/lanes"
bash "$orig/build.sh" "$w/previous"
bash "$orig/build-guarded.sh" "$w/previous" "$w/wide"
lanes="$w/lanes"
ln -s "$w/previous/fixtures.json" "$lanes/fixtures.json"
ln -s "$w/previous/base-cli" "$lanes/base-cli"
ln -s "$w/wide/private-cli" "$lanes/layout-cli"
ln -s "$w/previous/base-src" "$lanes/base-src"
cp -a "$w/wide/private-src" "$lanes/private-src"
python3 -B -O "$d/narrow.py" "$lanes/private-src"
for lane in base layout private; do
    case "$lane" in
        base) src="$w/previous/base-src" ;;
        layout) src="$w/wide/private-src" ;;
        private) src="$lanes/private-src" ;;
    esac
    cp "$d/layout-test.go.txt" "$src/compiler/dot_storage_width_test.go"
    (
        cd "$src"
        go test -pgo=off -buildvcs=false -c -o "$lanes/$lane.test" ./compiler
        if [[ "$lane" == private ]]; then go build -pgo=off -buildvcs=false -o "$lanes/private-cli" ./cli; fi
        "$lanes/$lane.test" -test.run '^TestDotSharedStorageWidth$' -test.v | sed "s/SIGIL_SHARED_WIDTH/$lane SIGIL_SHARED_WIDTH/"
    )
done
