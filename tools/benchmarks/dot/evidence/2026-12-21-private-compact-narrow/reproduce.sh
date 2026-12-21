#!/usr/bin/env bash
set -euo pipefail
test "$#" -eq 7
d="$(cd "$(dirname "$0")" && pwd)"
w="$(mktemp -d)"
echo "RESULTS: $w"
bash "$d/build.sh" "$w" | tee "$w/build.log"
bash "$d/measure.sh" "$w" "${@:1:6}"
taskset -c "$7" bash "$d/capture.sh" "$w" "$7" | tee "$w/capture-summary.txt"
