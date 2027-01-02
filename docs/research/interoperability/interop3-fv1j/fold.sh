#!/usr/bin/env bash
set -euo pipefail
test "$(go env GOVERSION)" = go1.26.4
test "$(go env GOHOSTOS)/$(go env GOHOSTARCH)" = android/arm64
P=$(cd "$(dirname "$0")";pwd)
bash "$P/reproduce.sh" "$@"
echo INTEROP3_FV1J_FOLD_CORRECTNESS_PASS
