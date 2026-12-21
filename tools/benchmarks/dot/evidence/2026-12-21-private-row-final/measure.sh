#!/usr/bin/env bash
set -euo pipefail
test "$#" -eq 7
w="$(cd "$1" && pwd)"
shift
lanes="$w/lanes"
orig="$lanes/base-src/tools/benchmarks/dot/evidence/2026-12-21-private-compact-rows"
bash "$orig/qualify.sh" "$lanes" | tee "$w/qualification.txt"
for group in primary repeat; do
    mkdir "$w/$group"
    for file in base.test layout.test private.test fixtures.json; do ln -s "$lanes/$file" "$w/$group/$file"; done
    python3 -B -O "$orig/run.py" "$w/$group" "$lanes/base-src" "${@:1:3}" | tee "$w/$group/summary.txt"
    shift 3
done
