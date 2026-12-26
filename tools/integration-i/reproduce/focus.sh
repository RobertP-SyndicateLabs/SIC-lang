#!/usr/bin/env bash
# One longer replication of material or uncertain adverse primary cells.
set -euo pipefail
d="$(cd "$(dirname "$0")" && pwd)";w="$(cd "$1" && pwd)"
(cd "$w";sha256sum -c binary-hashes.txt)
python3 -B "$d/benchmark.py" "$w" 1 "$2" focus
if [[ ! -f "$w/focus-session-1.csv" ]]; then exit 0; fi
python3 -B "$d/benchmark.py" "$w" 2 "$3" focus
python3 -B "$d/summarize-default.py" "$w" focus
