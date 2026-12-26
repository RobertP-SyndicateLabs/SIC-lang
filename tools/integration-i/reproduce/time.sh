#!/usr/bin/env bash
set -euo pipefail
d="$(cd "$(dirname "$0")" && pwd)";w="$(cd "$1" && pwd)";cpu1="${2:?choose an allowed CPU}";cpu2="${3:?choose an allowed CPU}"
(cd "$w";sha256sum -c binary-hashes.txt)
python3 -B "$d/benchmark.py" "$w" 1 "$cpu1"
python3 -B "$d/benchmark.py" "$w" 2 "$cpu2"
python3 -B "$d/summarize-default.py" "$w"
