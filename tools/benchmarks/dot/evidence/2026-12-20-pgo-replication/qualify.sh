#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=4
unset GOFLAGS SIC_DOT_ROW_CONTROL SIC_DOT_GUARD_PLAN SIC_DOT_PRIVATE_READS SIC_DOT_EXPR_MASK
d="$(cd "$(dirname "$0")" && pwd)"
w="$(cd "$1" && pwd)"
export SIC_CAPACITY_PROFILE_ROOT="$(git -C "$d" rev-parse --show-toplevel)"
export SIC_ROW_PROFILE_FIXTURES="$w/fixtures.json"
cd "$w/src"
go test -pgo="$w/mixed.pprof" -count=1 ./...
go vet -pgo=off ./...
if [[ "$(go env GOOS)" == linux ]]; then
    go test -pgo="$w/mixed.pprof" -race -count=1 -run '^Test(Metadata|Canonical.*(Boolean|ShortCircuit|Protected)|DotRowProfileParity)' ./compiler
else
    test "$(go env GOOS)/$(go env GOARCH)" = android/arm64
    echo 'RACE NOT RUN: native Android'
fi
python3 -B -O tools/h71_differential.py "$w/pgo-cli"
python3 -B -O tools/h7_signal.py "$w/pgo-cli"
python3 -B -O "$d/../2026-12-19-h8b-runtime/compare_runtime.py" --gate-h "$w/base-cli" --candidate "$w/pgo-cli" --qualify-only
echo DOT_PGO_CORRECTNESS_PASS
