#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=4
unset GOFLAGS SIC_DOT_GUARD_PLAN SIC_DOT_PRIVATE_READS SIC_DOT_EXPR_MASK SIC_DOT_COMPOUND SIC_DOT_WRITE_MODE
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
old="$d/../2026-12-20-owned-plan-hardening"
ref=021aac0bdfe415f80ab19dbbc61ad6448ab89791
test "$(git -C "$repo" rev-parse "${ref}^{tree}")" = 2a3c61b2a2f16d56d157eb95dfa2b577d13a58f6
test "$(go env GOVERSION)" = go1.26.4
test "$(go env GOHOSTOS)" = linux
w="$(mktemp -d "${TMPDIR:-/tmp}/sic-h8g.XXXXXXXX")"
echo "WORK: $w"
go version
git -C "$repo" archive "$ref" | (mkdir "$w/hard"; cd "$w/hard"; tar xf -)
cd "$w/hard"
python3 -B -O "$old/harden.py" "$PWD" hard
bash "$old/format.sh" "$PWD"
python3 -B -O "$old/reconcile.py" "$PWD"
sha256sum -c "$old/results/candidate-files.sha256"
cp "$d/ownership_test.go.txt" compiler/dot_plan_ownership_test.go
gofmt -w compiler/dot_plan_ownership_test.go
export SIC_CAPACITY_PROFILE_ROOT="$PWD" SIC_ROW_PROFILE_FIXTURES="$w/fixtures.json"
python3 -B -O "$d/../2026-12-19-policy-row-profile/fixtures.py" "$SIC_ROW_PROFILE_FIXTURES"
go build -buildvcs=false -o "$w/cli" ./cli
go test -c -buildvcs=false -o "$w/compiler.test" ./compiler
for mode in unset enabled; do
 if [[ "$mode" == enabled ]]; then
  export SIC_DOT_GUARD_PLAN=plan SIC_DOT_PRIVATE_READS=1 SIC_DOT_EXPR_MASK=1
  expected=TestDotPlanOwnershipRejectsStaleFacts
 else
  expected=TestDotPlanOwnershipDisabledIsConservative
 fi
 printf '\n=== %s: guard=%s reads=%s mask=%s ===\n' "$mode" "${SIC_DOT_GUARD_PLAN-UNSET}" "${SIC_DOT_PRIVATE_READS-UNSET}" "${SIC_DOT_EXPR_MASK-UNSET}"
 "$w/compiler.test" -test.run "^$expected\$" -test.v | tee "$w/$mode-ownership.txt"
 grep -F -- "--- PASS: $expected " "$w/$mode-ownership.txt"
 go test -count=1 ./...
 go vet ./...
 go test -race -count=1 -run '^TestDot(PlanOwnership|ExpressionRoute|RowPrivate|PreparedGuard|RowProfileParity)' ./compiler
 "$w/compiler.test" -test.run '^TestDotExpressionRouteFingerprint$' -test.v >"$w/$mode-probe.log"
 grep '^ROUTE_PARITY ' "$w/$mode-probe.log" >"$w/$mode-fingerprints.txt"
 test "$(wc -l < "$w/$mode-fingerprints.txt")" = 36
 python3 -B -O tools/h71_differential.py "$w/cli"
 python3 -B -O tools/h7_signal.py "$w/cli"
done
cmp "$w/unset-fingerprints.txt" "$w/enabled-fingerprints.txt"
echo 'DOT_H8G_LINUX_BOTH_CONFIGURATIONS_PASS (36 exact fingerprints)'
