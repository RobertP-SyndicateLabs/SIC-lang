#!/usr/bin/env bash
set -euo pipefail
test "$#" -eq 7
d="$(cd "$(dirname "$0")" && pwd)"
w="$(mktemp -d)"
echo "RESULTS: $w"
bash "$d/build.sh" "$w" | tee "$w/build.log"
bash "$d/measure.sh" "$w" "${@:1:6}"
python3 -B -O "$w/lanes/base-src/tools/benchmarks/dot/evidence/2026-12-21-private-compact-narrow/capture.py" "$w/control" "$7" | tee "$w/capture-summary.txt"
