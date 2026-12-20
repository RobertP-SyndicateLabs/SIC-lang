#!/usr/bin/env bash
set -euo pipefail
w="$1"
export SIC_CAPACITY_PROFILE_ROOT="$w/baseline" SIC_ROW_PROFILE_FIXTURES="$w/fixtures.json"
export SIC_DOT_GUARD_PLAN=plan SIC_DOT_PRIVATE_READS=1 SIC_DOT_EXPR_MASK=1
"$w/audit-default.test" -test.run '^TestDot(ExpressionRouteCounts|RouteAuditNegativeControls)$' -test.v | tee "$w/counts.txt"
for seed in default 7; do
 for route in 0 1; do
  SIC_DOT_EXPR_MASK=$route "$w/overlay-$seed.test" -test.run '^TestDotExpressionRouteFingerprint$' -test.v |
   grep '^ROUTE_PARITY' >"$w/parity-$seed-$route.txt"
  test "$(wc -l <"$w/parity-$seed-$route.txt")" = 36
 done
 cmp "$w/parity-$seed-0.txt" "$w/parity-$seed-1.txt"
 echo "Layout $seed: all 36 route-off/on execution fingerprints match."
done | tee "$w/compare.txt"
(
 cd "$w/overlay"
 go test ./canonical ./compiler
 go test -race -run '^TestDot(ExpressionRoute|RowPrivate|PreparedGuard|RowProfileParity)' ./compiler
) | tee "$w/qualification.txt"
(
 cd "$w/audit"
 go test ./compiler
) | tee "$w/audit.txt"
