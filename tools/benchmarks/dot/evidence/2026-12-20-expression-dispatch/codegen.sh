#!/usr/bin/env bash
set -euo pipefail
cd "$1"
for lane in base plan-only always expression; do
 echo "--- $lane ---"
 go tool nm -size "$lane.test" | grep -E 'canonical\.prepareGuardPlan$|canonicalExecutor\)\.admitCanonicalControl$|canonicalExecutor\)\.binary$'
 go tool objdump -s 'canonicalExecutor\)\.binary$' "$lane.test" | grep -E 'CALL.*canonicalProtectedLogical'
done
