#!/usr/bin/env bash
set -euo pipefail
umask 077
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOMAXPROCS=2 PYTHONDONTWRITEBYTECODE=1
P="$(cd "$(dirname "$0")";pwd)";R="$(cd "$1";pwd)";W="$2"
test "$(go env GOVERSION)" = go1.26.4
test "$(go env GOHOSTOS)/$(go env GOHOSTARCH)" = android/arm64
bash "$P/reproduce.sh" "$R" "$W"
test "$(git -C "$W/work" rev-parse HEAD)" = 31fa423ec61a14fc4fa3ab87e972457bd947fc22
test "$(git -C "$W/work" rev-parse HEAD^{tree})" = 0ba90bf28df4f0129e211b371dc56841a6611012
bash "$P/terminal-writer.sh" "$W/work" "$W"
echo IX_REPAIR_FOLD_CORRECTNESS_PASS
