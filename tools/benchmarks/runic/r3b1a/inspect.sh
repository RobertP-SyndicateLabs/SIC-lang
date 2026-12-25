#!/usr/bin/env bash
set -euo pipefail
bin="$1";out="$2"
mkdir -p "$out"
for lane in numeric pc; do
 if [[ "$lane" == numeric ]]; then name='compiler\.\(\*r3bPrivate\)\.executeNumeric$';else name='compiler\.\(\*r3bPrivate\)\.executePC$';fi
 tmp="$(mktemp)"
 go tool objdump -s "$name" "$bin" | sed 's/[[:blank:]]*$//' > "$tmp"
 if [[ "$lane" == numeric ]]; then
  grep -E 'r3b1_evaluate_test.go:(56|57|58|59|60|124)|CALL.*(sicInteger|charge|checkLifetime|checkObservationPublication|checkValueObservationPublication|integerResult)' "$tmp" > "$out/$lane-assembly.txt"
 else
  # The candidate body starts 11 lines earlier after reusing ordinaryNumeric.
  grep -E 'r3b1a_evaluate_test.go:(4[0-9]|5[0-9]|11[0-9])|CALL.*(sicInteger|charge|checkLifetime|checkObservationPublication|checkValueObservationPublication|integerResult)' "$tmp" > "$out/$lane-assembly.txt"
 fi
 printf '\nFull function lines: %s\n' "$(wc -l < "$tmp")" >> "$out/$lane-assembly.txt"
 rm "$tmp"
done
{
 command -v perf || echo "perf unavailable"
 if test -r /proc/sys/kernel/perf_event_paranoid; then printf 'perf_event_paranoid ';cat /proc/sys/kernel/perf_event_paranoid; fi
 echo "No validated hardware cache counters."
} > "$out/cache-capability.txt"
