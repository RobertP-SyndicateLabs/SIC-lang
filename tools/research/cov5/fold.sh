#!/usr/bin/env bash
set -euo pipefail
umask 077
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOMAXPROCS=2 PYTHONDONTWRITEBYTECODE=1
P="$(cd "$(dirname "$0")";pwd)"
test "$(go env GOVERSION)" = go1.26.4
test "$(go env GOHOSTOS)/$(go env GOHOSTARCH)" = android/arm64
bash "$P/reproduce.sh" "$1" "$2"
test "$(git -C "$2/work" rev-parse HEAD)" = eed00a6f0612fb8cc2b970c6b4e05924c20b1995
test "$(git -C "$2/work" rev-parse HEAD^{tree})" = 5465c3631571723aa19f09e67becc820c2467e8a
echo COV5_FOLD_CORRECTNESS_PASS
