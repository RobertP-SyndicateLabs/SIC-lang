#!/usr/bin/env bash
# Run on the physical Fold with a public pinned repository that contains
# the exact FRESH.7 patch; caller supplies its authenticated path.
set -euo pipefail
test "$(go env GOHOSTOS)/$(go env GOHOSTARCH)" = android/arm64
test "$(go env GOVERSION)" = go1.26.4
here=$(cd "$(dirname "$0")";pwd)
bash "$here/reproduce.sh" "$@" 
echo APP4_FOLD_CORRECTNESS_PASS
