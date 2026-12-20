#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=4
unset GOFLAGS SIC_DOT_ROW_CONTROL
d="$(cd "$(dirname "$0")" && pwd)"
w="$(cd "$1" && pwd)"
export SIC_CAPACITY_PROFILE_ROOT="$(git -C "$d" rev-parse --show-toplevel)"
export SIC_ROW_PROFILE_FIXTURES="$w/fixtures.json"
cp -a "$w/audit" "$w/attempt-audit"
cd "$w/attempt-audit"
python3 -B -O - <<'PY'
from pathlib import Path
p=Path("compiler/dot_local_control.go")
s=p.read_text()
n="var dotRowControlHits atomic.Uint64"
f="func (e *canonicalExecutor) dotRowControlOrdinary(x *canonical.Expression, f *canonicalFrame) bool {"
if s.count(n)!=1 or s.count(f)!=1:
    raise RuntimeError("missing audit anchors")
p.write_text(s.replace(n,n+"\nvar dotRowControlAttempts atomic.Uint64").replace(f,f+"\n\tdotRowControlAttempts.Add(1)"))
p=Path("compiler/dot_local_control_audit_test.go")
s=p.read_text()
if s.count("before := dotRowControlHits.Load()")!=1:
    raise RuntimeError("missing benchmark fixture")
s=s.replace("before := dotRowControlHits.Load()","before := dotRowControlHits.Load()\n\t\tbeforeAttempts := dotRowControlAttempts.Load()")
s=s.replace('t.Logf("allowance=%d full-control-plan=%d", f.Limit, hits)',
            't.Logf("allowance=%d attempts=%d hits=%d fallbacks=%d", f.Limit, dotRowControlAttempts.Load()-beforeAttempts, hits, dotRowControlAttempts.Load()-beforeAttempts-hits)')
p.write_text(s)
PY
SIC_DOT_ROW_CONTROL=1 go test -count=1 -run '^TestDotLocalControlAudit$' -v ./compiler
