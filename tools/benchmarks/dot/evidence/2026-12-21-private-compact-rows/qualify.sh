#!/usr/bin/env bash
set -euo pipefail
w="$(cd "$1" && pwd)"
repo="$w/base-src"
export GOMAXPROCS=1 SIC_CAPACITY_PROFILE_ROOT="$repo" SIC_ROW_PROFILE_FIXTURES="$w/fixtures.json"
for lane in base layout private; do
   "$w/$lane.test" -test.run='^Test(DotRowProfileParity|DotPrivateCompactSpillAndMarker|CanonicalPrivateIteration.*|CanonicalCompactCaptureLoop.*)' -test.v
   "$w/$lane.test" -test.run='^TestH8GSourceFingerprints$' -test.v | grep '^SOURCE_PARITY ' > "$w/$lane.fingerprints"
   test "$(wc -l < "$w/$lane.fingerprints")" = 36
   cmp "$w/"{base,"$lane"}.fingerprints
done
echo '36 source-execution fingerprints match across three lanes'
cd "$repo"
python3 -B -O tools/benchmarks/dot/evidence/2026-12-19-h8b-runtime/compare_runtime.py \
    --gate-h "$w/base-cli" --candidate "$w/private-cli" --qualify-only
python3 -B -O tools/h71_differential.py "$w/private-cli"
python3 -B -O tools/h7_signal.py "$w/private-cli"
