#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=4
unset GOFLAGS SIC_DOT_ROW_CONTROL
d="$(cd "$(dirname "$0")" && pwd)"
w="$(cd "$1" && pwd)"
export SIC_CAPACITY_PROFILE_ROOT="$(git -C "$d" rev-parse --show-toplevel)"
export SIC_ROW_PROFILE_FIXTURES="$w/fixtures.json"
cp -a "$w/expression" "$w/eval-audit"
cd "$w/eval-audit"
python3 -B -O - <<'PY'
from pathlib import Path
p=Path("compiler/canonical_bridge.go")
s=p.read_text()
anchor="var fixedProtectedLogical bool"
trigger="fixedProtectedLogical = canonicalProtectedLogical(expression, frame)"
if s.count(anchor)!=1 or s.count(trigger)!=1:
    raise RuntimeError("missing trial audit anchors")
p.write_text(s.replace(anchor,"auditBinaryCalls.Add(1)\n\t"+anchor).replace(trigger,"auditLogicalCalls.Add(1)\n\t\t"+trigger))
PY
cat > compiler/dot_expression_counts.go <<'GO'
package compiler
import "sync/atomic"
var auditBinaryCalls, auditLogicalCalls atomic.Uint64
GO
cp "$d/eval_audit_test.go.txt" compiler/dot_expression_counts_test.go
go test -count=1 -run '^TestDotExpressionDispatchAudit$' -v ./compiler
