#!/usr/bin/env bash
set -euo pipefail
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
ref=78d67af7e44bffa5cf9d518e7298551b1d061647
[[ "$(go env GOVERSION)" = go1.26.4 ]]
[[ "$(git -C "$repo" rev-parse "$ref^{tree}")" = f4e0179f6b876b2b27dc63c8aa8ffd17a41961b4 ]]
for f in setup.sh direct.go.txt qualification.go.txt measure.go.txt; do
 git -C "$repo" show "$ref:tools/benchmarks/runic/r3b2a/$f" | cmp - "$d/../r3b2a/$f"
done
bash "$d/../r3b2a/setup.sh" "$1" "$2"
for f in exact qualification measure; do
 [[ "$f" != measure || "$2" != trace ]] || continue
 cp "$d/$f.go.txt" "$1/compiler/r3b2b_${f}_test.go"
done

if [[ "$2" == trace ]]; then
 python3 - "$1/compiler/r3b1_qualification_test.go" <<'PY2'
import pathlib,sys
p=pathlib.Path(sys.argv[1]);s=p.read_text()
assert s.count('r3b2Full(')==2
p.write_text(s.replace('r3b2Full(', 'r3b2bFull('))
PY2
fi
