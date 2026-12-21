#!/usr/bin/env bash
set -euo pipefail
w="$(cd "$1" && pwd)"
export SIC_ROW_PROFILE_FIXTURES="$w/fixtures.json" GOMAXPROCS=1
for lane in base pgo; do
    "$w/$lane.test" -test.run='^TestDotRowProfileParity$' -test.v
    "$w/$lane.test" -test.run='^TestH8GSourceFingerprints$' -test.v | grep '^SOURCE_PARITY ' > "$w/$lane.fingerprints"
done
test "$(wc -l < "$w/base.fingerprints")" = 36
cmp "$w/"{base,pgo}.fingerprints
echo '36 source execution fingerprints match'
