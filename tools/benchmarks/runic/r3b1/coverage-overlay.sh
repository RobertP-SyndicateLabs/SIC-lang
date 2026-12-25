#!/usr/bin/env bash
set -euo pipefail
d="$(cd "$(dirname "$0")" && pwd)"
w="$1"
cp "$d/coverage.go.txt" "$w/compiler/r3b1_coverage_test.go"
python3 - "$w/compiler/r3b1_evaluate_test.go" <<'PY'
import pathlib,sys
p=pathlib.Path(sys.argv[1]);s=p.read_text()
a="op := p.stream.Code[pc]"
assert s.count(a)==1
p.write_text(s.replace(a,a+"\n r3b1MarkKind(op.Kind)"))
PY
