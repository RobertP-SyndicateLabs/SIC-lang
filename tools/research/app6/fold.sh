#!/usr/bin/env bash
set -euo pipefail
umask 077
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOMAXPROCS=2 PYTHONDONTWRITEBYTECODE=1
P="$(cd "$(dirname "$0")";pwd)";R="$(cd "$1";pwd)"
test "$(go env GOVERSION)" = go1.26.4
test "$(go env GOHOSTOS)/$(go env GOHOSTARCH)" = android/arm64
bash "$P/reproduce.sh" "$R" "$2"
test "$(git -C "$2/work" rev-parse HEAD)" = "$(head -1 "$P/candidate.txt")"
test "$(git -C "$2/work" rev-parse HEAD^{tree})" = "$(sed -n '2p' "$P/candidate.txt")"
echo APP6_FOLD_CORRECTNESS_PASS
