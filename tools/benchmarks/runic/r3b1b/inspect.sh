#!/usr/bin/env bash
set -euo pipefail
bin="$1";out="$2";mkdir -p "$out"
for method in executePC executeLazySpan; do
 tmp="$(mktemp)"
 go tool objdump -s "compiler\.\(\*r3bPrivate\)\.$method$" "$bin" | sed 's/[[:blank:]]*$//' > "$tmp"
 # Instruction fetch, source-span sites, arithmetic/error/charge call sites.
 grep -E 'r3b1[ab]_evaluate_test.go:(4[0-9]|5[0-9]|7[0-9]|8[0-9]|9[0-9]|10[0-9]|14[0-9])|CALL.*(sicInteger|charge|checkLifetime|checkObservationPublication|checkValueObservationPublication|integerResult)' "$tmp" > "$out/$method-assembly.txt"
 printf '\nFull function lines: %s\n' "$(wc -l < "$tmp")" >> "$out/$method-assembly.txt"
 rm "$tmp"
done
