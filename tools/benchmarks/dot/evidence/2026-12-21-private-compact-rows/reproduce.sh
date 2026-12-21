#!/usr/bin/env bash
set -euo pipefail
test "$#" -eq 6
d="$(cd "$(dirname "$0")" && pwd)"
w="$(mktemp -d)"
echo "RESULTS: $w"
mkdir "$w/broad" "$w/guarded"
bash "$d/build.sh" "$w/broad"
bash "$d/qualify.sh" "$w/broad" | tee "$w/broad/qualify.txt"
python3 -B -O "$d/run.py" "$w/broad" "$w/broad/base-src" "${@:1:3}" | tee "$w/broad/summary.txt"
bash "$d/build-guarded.sh" "$w/broad" "$w/guarded"
bash "$d/qualify.sh" "$w/guarded" | tee "$w/guarded/qualify.txt"
python3 -B -O "$d/run.py" "$w/guarded" "$w/broad/base-src" "${@:4:3}" | tee "$w/guarded/summary.txt"
