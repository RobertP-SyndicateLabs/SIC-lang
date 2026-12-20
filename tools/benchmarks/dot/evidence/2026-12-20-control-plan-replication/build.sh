#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=4
unset GOFLAGS SIC_DOT_ROW_CONTROL
d="$(cd "$(dirname "$0")" && pwd)"
w="$(mkdir -p "$1"; cd "$1"; pwd)"
bash "$d/../2026-12-20-local-control-plan/build.sh" "$w"
cp -a "$w/trial" "$w/always"
python3 -B -O - "$w/always/compiler/dot_local_control.go" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1])
text=p.read_text()
old='var dotRowControlMode = os.Getenv("SIC_DOT_ROW_CONTROL") == "1"'
if text.count(old)!=1 or text.count('\n\t"os"\n')!=1:
    raise RuntimeError("wrong local-control source")
p.write_text(text.replace(old,'const dotRowControlMode = true').replace('\n\t"os"\n','\n'))
PY
(cd "$w/always"; gofmt -w compiler/dot_local_control.go
 go test -c -buildvcs=false -o "$w/always.test" ./compiler
 go build -buildvcs=false -o "$w/always-cli" ./cli
)
