#!/usr/bin/env bash
set -euo pipefail
d="$(cd "$(dirname "$0")" && pwd)"
w="$(mktemp -d "${TMPDIR:-/tmp}/sic-arithmetic-chunk.XXXXXXXX")"
echo "RESULTS: $w"
bash "$d/build.sh" "$w" | tee "$w/build.txt"
export SIC_CAPACITY_PROFILE_ROOT="$(git -C "$d" rev-parse --show-toplevel)" SIC_ROW_PROFILE_FIXTURES="$w/fixtures.json"
"$w/audit.test" -test.v -test.run '^TestDotArithmeticChunk' | tee "$w/activation.txt"
go tool objdump -s 'canonicalExecutor\)\.evalArithmeticChunk$' "$w/chunk.test" |
    grep -E 'CALL.*(expressionValue|charge|\.mul|\.sub|\.cmp|binaryOperands|finishChunkNode)' |
    sed -E 's/^.*CALL[[:space:]]+//;s/[[:blank:]]+$//' > "$w/chunk-calls.txt"
bash "$d/qualify.sh" "$w" | tee "$w/qualification.txt"
python3 -B -O "$d/run.py" "$w" "${1:-2}" "${2:-4}" "${3:-6}" | tee "$w/parity-and-sessions.txt"
python3 -B -O "$d/summarize.py" "$w" | tee "$w/summary.txt"
