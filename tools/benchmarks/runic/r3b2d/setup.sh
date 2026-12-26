#!/usr/bin/env bash
set -euo pipefail
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
ref=761897284351a283c6c1485c8c4d4e49dd0a3a50
[[ "$(git -C "$repo" rev-parse "$ref^{tree}")" = bdd1484bbc6bfcb9c91b4f89896dcb06da772130 ]]
for f in r2b/lowering.go.txt r2d2/compact.go.txt r2d2/qualification.go.txt r3b2a/direct.go.txt r3b2b/exact.go.txt r3b2b/setup.sh; do
 git -C "$repo" show "$ref:tools/benchmarks/runic/$f" | cmp - "$d/../$f"
done
bash "$d/../r3b2b/setup.sh" "$1" "$2"
python3 "$d/generate.py" "$1/compiler" "$d/.."
cp "$d/qualification.go.txt" "$1/compiler/r3b2d_qualification_test.go"
if [[ "$2" == timing ]];then cp "$d/measure.go.txt" "$1/compiler/r3b2d_measure_test.go";else
 # Select admission candidate in the historical fixture/wide test, never
 # combine candidates; reference canonical and original evaluator remain.
 python3 - "$1/compiler/r3b1_qualification_test.go" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
assert s.count('r3b2bFull(')==2
s=s.replace('r3b2bFull(', 'r3b2dReplayFull(').replace('import (','import (\n"os"',1)
s += '''
func r3b2dReplayFull(src string)(*r3bPrivate,error){
 switch os.Getenv("R3B2D_REPLAY"){case "typed":return r3b2dFullTyped(src);case "adaptive":return r3b2dFullWidth(src);default:return r3b2bFull(src)}
}
'''
p.write_text(s)
PY
fi
