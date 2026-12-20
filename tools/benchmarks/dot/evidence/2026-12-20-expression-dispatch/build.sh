#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=4
unset GOFLAGS SIC_DOT_ROW_CONTROL SIC_DOT_GUARD_PLAN SIC_DOT_PRIVATE_READS SIC_DOT_EXPR_MASK
d="$(cd "$(dirname "$0")" && pwd)"
w="$(mkdir -p "$1"; cd "$1"; pwd)"
bash "$d/../2026-12-20-control-plan-replication/build.sh" "$w"
cp -a "$w/base" "$w/plan-only"
cp "$w/trial/canonical/guard_plan.go" "$w/plan-only/canonical/"
cp -a "$w/base" "$w/expression"
python3 -B -O "$d/prepare-expression.py" "$w/expression"
gofmt -w "$w/expression/compiler/canonical_bridge.go"
python3 -B -O "$d/../2026-12-20-warm-metadata-tail/reconcile.py" "$w/expression"
for lane in plan-only expression; do
 (
  cd "$w/$lane"
  go test -c -buildvcs=false -o "$w/$lane.test" ./compiler
  if [[ "$lane" == expression ]]; then
    go build -buildvcs=false -o "$w/expression-cli" ./cli
  fi
 )
done
