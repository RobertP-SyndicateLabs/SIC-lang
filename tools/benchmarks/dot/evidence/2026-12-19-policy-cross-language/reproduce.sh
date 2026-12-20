#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=3
unset GOFLAGS
d=$(cd "$(dirname "$0")" && pwd)
r=$(git -C "$d" rev-parse --show-toplevel)
test "$(go env GOVERSION)" = go1.26.4
w=$(mktemp -d)
echo "RESULTS: $w"
for lane in hosts gate-h stable plan; do
 python3 -B -O "$d/build.py" "$r" "$w" "$lane"
done
export GOMAXPROCS=1
for lane in gate-h stable plan; do
 mode=off; if [ "$lane" = plan ]; then mode=plan; fi
 SIC_DOT_GUARD_PLAN=$mode python3 -B -O "$d/../2026-12-19-policy-contract/run.py" "$w/$lane/contract-probe" --qualify-only
done | tee "$w/qualify.txt"
python3 -B -O "$d/run.py" "$w" | tee "$w/timings.txt"
