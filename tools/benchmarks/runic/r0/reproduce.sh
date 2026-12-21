#!/usr/bin/env bash
set -euo pipefail
d="$(cd "$(dirname "$0")" && pwd)"
w="$(mktemp -d)"
echo "RESULTS: $w"
case "$(go env GOHOSTOS)" in
    android) test "$#" -eq 1 && test "$1" = android-managed || exit 2 ;;
    linux) test "$#" -eq 3 || exit 2 ;;
    *) exit 2 ;;
esac
bash "$d/build.sh" "$w" | tee "$w/build.log"
bash "$d/qualify.sh" "$w" | tee "$w/qualify.log"
python3 -B -O "$d/run.py" "$w" "$d" "$@" | tee "$w/r0-summary.txt"
