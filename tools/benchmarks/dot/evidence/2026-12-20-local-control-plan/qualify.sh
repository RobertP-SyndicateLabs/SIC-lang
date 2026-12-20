#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=4
unset GOFLAGS SIC_DOT_GUARD_PLAN SIC_DOT_PRIVATE_READS SIC_DOT_EXPR_MASK SIC_DOT_ROW_CONTROL
w="$(cd "$1" && pwd)"
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
export SIC_CAPACITY_PROFILE_ROOT="$repo" SIC_ROW_PROFILE_FIXTURES="$w/fixtures.json"
SIC_DOT_ROW_CONTROL=1 "$w/audit.test" -test.run '^TestDotLocalControlAudit$' -test.v
for mode in 0 1; do
 export SIC_DOT_ROW_CONTROL=$mode
 echo "=== scratch control mode $mode ==="
 python3 -B -O "$d/../2026-12-19-h8b-runtime/compare_runtime.py" \
   --gate-h "$w/base-cli" --candidate "$w/trial-cli" --qualify-only
 (
  cd "$w/trial"
  go test -count=1 ./...
  go vet ./...
  go test -race -count=1 -run '^Test(Metadata|CanonicalPrivateIteration|CanonicalPreparedGuard|Dot(LocalControl|RowProfileParity))' ./compiler
  python3 -B -O tools/h71_differential.py "$w/trial-cli"
  python3 -B -O tools/h7_signal.py "$w/trial-cli"
 )
done
echo DOT_LOCAL_CONTROL_LINUX_PASS
