#!/usr/bin/env bash
set -euo pipefail
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
ref=3fab5584f4cf554949fe0a6bb6cc66700261d123
[[ "$(go env GOVERSION)" = go1.26.4 ]]
[[ "$(git -C "$repo" rev-parse "$ref^{tree}")" = 74dca5e14a51df328dcc18d534c30e4faefe0c29 ]]
for f in setup.sh evaluate.go.txt differential.go.txt invoke.go.txt replay.go.txt timing.go.txt; do
 git -C "$repo" show "$ref:tools/benchmarks/runic/r3b1a/$f" | cmp - "$d/../r3b1a/$f"
done
bash "$d/../r3b1a/setup.sh" "$1" "$2"
for f in direct qualification measure; do
 [[ "$f" != measure || "$2" != trace ]] || continue
 cp "$d/$f.go.txt" "$1/compiler/r3b2a_${f}_test.go"
done

if [[ "$2" == trace ]]; then
 python3 - "$1/compiler/r3b1_qualification_test.go" <<'PY2'
import pathlib,sys
p=pathlib.Path(sys.argv[1]);s=p.read_text()
assert s.count('r3bFull(')==2
p.write_text(s.replace('r3bFull(', 'r3b2Full('))
PY2
fi
