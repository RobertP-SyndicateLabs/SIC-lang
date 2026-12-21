#!/usr/bin/env bash
set -euo pipefail
test "$#" -eq 2
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
test "$(git -C "$repo" rev-parse 7e49cd031ca4b15266138ca761e791ca045c7167^{tree})" = 27e85afe30df264c6e2cc8dc5596af253ccb9930
w="$(mktemp -d)"
echo "RESULTS: $w"
# The existing training harness authenticates the maintained runtime revision via git archive.
# Make an isolated clone so that both the pinned runtime and its tools exist.
git clone -q --no-hardlinks --no-checkout "$repo" "$w/pinned"
git -C "$w/pinned" checkout -q --detach 7e49cd031ca4b15266138ca761e791ca045c7167
bash "$w/pinned/tools/benchmarks/dot/evidence/2026-12-20-pgo-replication/build.sh" "$w/build" "$1" | tee "$w/build.log"
bash "$d/qualify.sh" "$w/build" | tee "$w/qualify.log"
bash "$d/measure.sh" "$w/build" "$2" | tee "$w/measure.log"
