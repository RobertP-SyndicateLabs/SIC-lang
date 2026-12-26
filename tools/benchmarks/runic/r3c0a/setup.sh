#!/usr/bin/env bash
set -euo pipefail
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
ref=3ecade0
[[ "$(git -C "$repo" rev-parse "$ref^{tree}")" = 1a90307ad15847d84dd0003b4ba7be63ca0885a1 ]]
for f in setup.sh facts.go.txt checker.go.txt qualification.go.txt measure.go.txt; do
 git -C "$repo" show "$ref:tools/benchmarks/runic/r3c0/$f" | cmp - "$d/../r3c0/$f"
done
bash "$d/../r3c0/setup.sh" "$1" "$2"
for f in supplier qualification measure; do
 [[ "$f" != measure || "$2" != trace ]] || continue
 cp "$d/$f.go.txt" "$1/compiler/r3c0a_${f}_test.go"
done
python3 - "$1/compiler/r3c0_qualification_test.go" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
assert s.count('fcSupply(')==2
p.write_text(s.replace('fcSupply(', 'fcaSelectedSupply('))
PY
