#!/usr/bin/env bash
set -euo pipefail
d="$(cd "$(dirname "$0")" && pwd)"
src="$1"
w="$2"
export GOMAXPROCS=1
cd "$src"
python3 -B -O tools/h71_differential.py "$w/nohttp"
python3 -B -O tools/h7_signal.py "$w/baseline"
python3 -B -O tools/benchmarks/dot/evidence/2026-12-19-h8b-runtime/compare_runtime.py \
  --gate-h "$w/baseline" --candidate "$w/nohttp" --qualify-only
python3 -B -O "$d/service-trap.py" "$w/nohttp"
