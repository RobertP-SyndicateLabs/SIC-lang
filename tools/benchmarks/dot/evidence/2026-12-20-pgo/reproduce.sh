#!/usr/bin/env bash
set -euo pipefail
d="$(cd "$(dirname "$0")" && pwd)"
w="$(mktemp -d "${TMPDIR:-/tmp}/sic-pgo-trial.XXXXXXXX")"
echo "RESULTS: $w"
bash "$d/build.sh" "$w" "${1:-2}" | tee "$w/build.txt"
export SIC_CAPACITY_PROFILE_ROOT="$(git -C "$d" rev-parse --show-toplevel)" SIC_ROW_PROFILE_FIXTURES="$w/fixtures.json"
bash "$d/qualify.sh" "$w" | tee "$w/qualification.txt"
python3 -B -O "$d/run.py" "$w" "${1:-2}" "${2:-4}" "${3:-6}" | tee "$w/parity-and-sessions.txt"
python3 -B -O "$d/summarize.py" "$w" | tee "$w/summary.txt"
