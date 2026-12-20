#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=4
unset GOFLAGS SIC_DOT_ROW_CONTROL
d="$(cd "$(dirname "$0")" && pwd)"
w="$(cd "$1" && pwd)"
export SIC_CAPACITY_PROFILE_ROOT="$(git -C "$d" rev-parse --show-toplevel)"
export SIC_ROW_PROFILE_FIXTURES="$w/fixtures.json"
cd "$w/always"
go test -count=1 ./...
go vet ./...
go test -race -count=1 -run '^Test(Metadata|CanonicalPrivateIteration|CanonicalPreparedGuard|Dot(LocalControl|RowProfileParity))' ./compiler
python3 -B -O tools/h71_differential.py "$w/always-cli"
python3 -B -O tools/h7_signal.py "$w/always-cli"
python3 -B -O "$d/../2026-12-19-h8b-runtime/compare_runtime.py" --gate-h "$w/base-cli" --candidate "$w/always-cli" --qualify-only
echo DOT_LOCAL_CONTROL_ALWAYS_LINUX_PASS
