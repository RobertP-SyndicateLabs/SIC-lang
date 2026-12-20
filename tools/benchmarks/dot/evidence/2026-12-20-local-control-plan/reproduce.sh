#!/usr/bin/env bash
set -euo pipefail
d="$(cd "$(dirname "$0")" && pwd)"
w="$(mktemp -d "${TMPDIR:-/tmp}/sic-row-control.XXXXXXXX")"
bash "$d/build.sh" "$w" | tee "$w/build.log"
bash "$d/qualify.sh" "$w" | tee "$w/qualification.txt"
export GOMAXPROCS=1
export SIC_CAPACITY_PROFILE_ROOT="$(git -C "$d" rev-parse --show-toplevel)" SIC_ROW_PROFILE_FIXTURES="$w/fixtures.json"
taskset -c "${SIC_BENCH_CPU:-4}" python3 -B -O "$d/time.py" "$w" | tee "$w/summary.txt"
taskset -c "${SIC_BENCH_CPU:-4}" python3 -B -O "$d/time.py" "$w" --confirm | tee "$w/confirm.txt"
