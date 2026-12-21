#!/usr/bin/env bash
set -euo pipefail
d="$(cd "$(dirname "$0")" && pwd)"
w="$(cd "$1" && pwd)"
export GOMAXPROCS=1 R0_FIXTURES="$w/fixtures"
export SIC_CAPACITY_PROFILE_ROOT="$w/assets" SIC_ROW_PROFILE_FIXTURES="$w/policy.json"
unset SIC_DOT_EXPR_MASK SIC_DOT_PRIVATE_READS SIC_DOT_GUARD_PLAN
"$w/canonical.test" -test.run='^Test(RunicR0Reference|DotRowProfileParity)$' -test.v
"$w/canonical.test" -test.run='^TestH8GSourceFingerprints$' -test.v | grep '^SOURCE_PARITY ' > "$w/policy-fingerprints.txt"
test "$(wc -l < "$w/policy-fingerprints.txt")" = 36
cmp "$w/policy-fingerprints.txt" "$d/policy-fingerprints.txt"
echo '36 locked execution/cancellation fingerprints matched'
cd "$w/src"
python3 -B -O tools/h71_differential.py "$w/sic-canonical"
python3 -B -O tools/h7_signal.py "$w/sic-canonical"
