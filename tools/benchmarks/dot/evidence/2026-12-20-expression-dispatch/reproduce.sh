#!/usr/bin/env bash
set -euo pipefail
d="$(cd "$(dirname "$0")" && pwd)"
w="$(mktemp -d "${TMPDIR:-/tmp}/sic-expression-dispatch.XXXXXXXX")"
echo "RESULTS: $w"
bash "$d/build.sh" "$w" | tee "$w/build.txt"
bash "$d/qualify.sh" "$w" | tee "$w/qualification.txt"
bash "$d/audit.sh" "$w" | tee "$w/attempt-audit.txt"
bash "$d/eval-audit.sh" "$w" | tee "$w/eval-audit.txt"
bash "$d/codegen.sh" "$w" | tee "$w/codegen.txt"
export SIC_CAPACITY_PROFILE_ROOT="$(git -C "$d" rev-parse --show-toplevel)" SIC_ROW_PROFILE_FIXTURES="$w/fixtures.json"
python3 -B -O "$d/run.py" "$w" "${1:-2}" "${2:-4}" "${3:-6}" | tee "$w/parity-and-sessions.txt"
python3 -B -O "$d/summarize.py" "$w" | tee "$w/summary.txt"
