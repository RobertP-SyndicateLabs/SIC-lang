#!/usr/bin/env bash
set -euo pipefail
binary="$1";out="$2"
mkdir -p "$out"
# Inspect precisely the primary timing binary. No inference from source
# opcode names or theoretical cache-density model.
for lane in original numeric; do
 if [[ "$lane" == original ]]; then name='compiler\.\(\*r1Prepared\)\.execute$'; else name='compiler\.\(\*r3bPrivate\)\.executeNumeric$'; fi
 tmp="$(mktemp)"
 go tool objdump -s "$name" "$binary" | sed 's/[[:blank:]]*$//' > "$tmp"
 if [[ "$lane" == original ]]; then
  grep -E 'r1_evaluate_test.go:(128|129|130|131|132|133|134|135|136|137|138|195|197|201|204)|CALL.*(sicInteger|charge|checkLifetime|checkObservationPublication|checkValueObservationPublication|integerResult)' "$tmp" > "$out/$lane-assembly.txt"
 else
  grep -E 'r3b1_evaluate_test.go:(56|57|58|59|60|61|62|63|64|65|66|67|68|69|70|71|72|124)|CALL.*(sicInteger|charge|checkLifetime|checkObservationPublication|checkValueObservationPublication|integerResult)' "$tmp" > "$out/$lane-assembly.txt"
 fi
 printf '\nFull function lines: %s\n' "$(wc -l < "$tmp")" >> "$out/$lane-assembly.txt"
 rm "$tmp"
done
{
 command -v perf || echo "perf unavailable"
 if test -r /proc/sys/kernel/perf_event_paranoid; then printf 'perf_event_paranoid ';cat /proc/sys/kernel/perf_event_paranoid; fi
 echo "No validated cache hardware-counter collection in this experiment."
} > "$out/cache-capability.txt"
