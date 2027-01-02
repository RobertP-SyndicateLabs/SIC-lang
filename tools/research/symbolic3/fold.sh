#!/usr/bin/env bash
set -euo pipefail
umask 077
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOMAXPROCS=2 PYTHONDONTWRITEBYTECODE=1
P="$(cd "$(dirname "$0")" && pwd)"
test "$(go env GOVERSION)" = go1.26.4
test "$(go env GOHOSTOS)/$(go env GOHOSTARCH)" = android/arm64
unset SIC_SYMBOLIC_MEASURE
bash "$P/reproduce.sh" "$1" "$2"
echo SYMBOLIC3_FOLD_CORRECTNESS_PASS
