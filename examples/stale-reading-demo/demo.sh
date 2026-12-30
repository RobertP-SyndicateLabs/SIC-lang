#!/usr/bin/env bash
# Usage: bash demo.sh [path to the sic program]
set -u
SIC=${1:-}
# Resolve a caller-relative binary before changing into the demo directory.
if [ -n "$SIC" ]; then
  case "$SIC" in /*) ;; *) SIC="$PWD/$SIC" ;; esac
fi
cd "$(dirname "$0")" || exit 1
if [ -z "$SIC" ]; then
  for p in ./sic ../../sic ../sic "$HOME/SIC-lang/sic" "$HOME/sic-lang/sic"; do
    if [ -f "$p" ] && [ -x "$p" ]; then SIC=$p; break; fi
  done
fi
if [ -z "$SIC" ] || [ ! -x "$SIC" ]; then
  echo "Can't find the sic program. Run: bash demo.sh /path/to/sic"; exit 1
fi
command -v python3 >/dev/null || { echo "This demo needs python3."; exit 1; }

[ -t 1 ] && [ -n "${TERM:-}" ] && clear
echo "The job: check free memory, spend a few"
echo "seconds getting ready, then start (simulated)."
echo "The rule: never act on a reading over 5s old."

results=()
failed=0
log=$(mktemp) || exit 1
trap 'rm -f -- "$log"' EXIT
show() {   # title, expectation, command...
  local title=$1 expectation=$2 out status verdict; shift 2
  printf '\n--- %s\n' "$title"
  # Retain the actual exit code and print the complete observed output.
  "$@" 2>&1 | tee "$log"
  local -a statuses=("${PIPESTATUS[@]}")
  status=${statuses[0]}
  if [ "${statuses[1]}" -ne 0 ]; then failed=1; return; fi
  out=$(cat "$log") || { failed=1; return; }
  verdict=ERROR
  case "$expectation" in
    ordinary|quick)
      if [ "$status" -eq 0 ]; then
        case "$out" in
          *"STARTING BIG JOB"*) verdict=started ;;
          *"NOT ENOUGH MEMORY"*) verdict="low mem" ;;
        esac
      fi ;;
    careful)
      if [ "$status" -eq 1 ] && [[ "$out" == *"REFUSED: memory reading is too old"* && "$out" != *"STARTING BIG JOB"* ]]; then
        verdict=refused
      fi ;;
    slow)
      if [ "$status" -eq 1 ] && [[ "$out" == *"C1-R020: observation freshness exceeded"* && "$out" != *"STARTING BIG JOB"* && "$out" != *"NOT ENOUGH MEMORY"* ]]; then
        verdict=refused
        printf '%s\n' '  ^ In plain words: SIC refused.' '    The memory reading was too old.'
      fi ;;
  esac
  [ "$verdict" != ERROR ] || failed=1
  results+=("$verdict | $title")
}
show "Ordinary script, 6s wait" ordinary python3 1_ordinary.py
show "Careful script, 6s wait" careful python3 2_careful.py
show "SIC, 6s wait" slow "$SIC" run --observe 3_slow.sic
show "SIC, 1s wait" quick "$SIC" run --observe 4_quick.sic

printf '\n=== What happened\n'
printf '%s\n' "${results[@]}"
if [ "$failed" -ne 0 ]; then
  printf '\nDEMO CHECK FAILED: unexpected outcome; no conclusion established.\n'
  exit "$failed"
fi
printf '\nThe careful script needed someone to remember\n'
printf 'the rule. The SIC program never mentions it:\n'
printf 'the language enforces it.\n'
exit 0
