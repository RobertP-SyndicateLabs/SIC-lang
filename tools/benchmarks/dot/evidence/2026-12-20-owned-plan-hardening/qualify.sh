#!/usr/bin/env bash
set -euo pipefail
d="$(cd "$(dirname "$0")" && pwd)"
w="$1"
export SIC_CAPACITY_PROFILE_ROOT="$w/hard" SIC_ROW_PROFILE_FIXTURES="$w/fixtures.json"
export SIC_DOT_GUARD_PLAN=plan SIC_DOT_PRIVATE_READS=1 SIC_DOT_EXPR_MASK=1
for lane in prior hard; do
 "$w/$lane.test" -test.run '^TestDotExpressionRouteFingerprint$' -test.v |
   grep '^ROUTE_PARITY' >"$w/$lane-fingerprints.txt"
 test "$(wc -l <"$w/$lane-fingerprints.txt")" = 36
done
cmp "$w/prior-fingerprints.txt" "$w/hard-fingerprints.txt"
echo '36 exact cancellation/output/diagnostic fingerprints match the Fold-tested prototype.'
(
 cd "$w/hard"
 go test -count=1 ./...
 go vet ./...
 go test -race -run '^TestDot(PlanOwnership|ExpressionRoute|RowPrivate|PreparedGuard|RowProfileParity)' ./compiler
 python3 -B -O tools/h71_differential.py "$w/hard-cli"
 python3 -B -O tools/h7_signal.py "$w/hard-cli"
)
