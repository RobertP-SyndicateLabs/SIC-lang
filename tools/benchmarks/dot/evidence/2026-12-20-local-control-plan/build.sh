#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=4
unset GOFLAGS SIC_DOT_GUARD_PLAN SIC_DOT_PRIVATE_READS SIC_DOT_EXPR_MASK SIC_DOT_ROW_CONTROL
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
rev=ef70e8da56827e913befd8228362f090f64dc88d
tree=b212c327553c8b877734de411fd02b5c46175e29
test "$(git -C "$repo" rev-parse "$rev^{tree}")" = "$tree"
test "$(go env GOVERSION)" = go1.26.4
test "$(go env GOOS)/$(go env GOARCH)" = linux/amd64
w="$(mkdir -p "$1";cd "$1";pwd)"
echo "RESULTS: $w"
python3 -B -O "$d/../2026-12-19-policy-row-profile/fixtures.py" "$w/fixtures.json"
for lane in base trial audit; do
 root="$w/$lane"
 mkdir "$root"
 git -C "$repo" archive "$rev" | tar -x -C "$root"
 cp "$d/../2026-12-19-policy-row-profile/row_profile_test.go.txt" "$root/compiler/dot_row_profile_test.go"
 sed 's/e := \&canonicalExecutor{/e := \&canonicalExecutor{ownsCheckedTree:true,/' \
   "$d/../2026-12-19-capacity-profile/dot_capacity_profile_test.go.txt" > "$root/compiler/dot_capacity_profile_test.go"
 cp "$d/../2026-12-20-config-qualification/source-fingerprint.go.txt" "$root/compiler/h8g_source_fingerprint_test.go"
 cp "$d/../2026-12-20-warm-metadata-tail/sentinel.go.txt" "$root/compiler/dot_control_sentinel_test.go"
 if [[ "$lane" != base ]]; then
  python3 -B -O "$d/prepare.py" "$root" "$lane"
  gofmt -w "$root/canonical/guard_plan.go" "$root/compiler/"{canonical_control_admission,dot_local_control}.go
  cp "$d/local_test.go.txt" "$root/compiler/dot_local_control_test.go"
  if [[ "$lane" == audit ]]; then
   cp "$d/audit_test.go.txt" "$root/compiler/dot_local_control_audit_test.go"
  else
   python3 -B -O "$d/reconcile.py" "$root"
  fi
 fi
 (cd "$root"; go test -c -buildvcs=false -o "$w/$lane.test" ./compiler)
done
(cd "$w/trial"; go build -buildvcs=false -o "$w/trial-cli" ./cli)
(cd "$w/base"; go build -buildvcs=false -o "$w/base-cli" ./cli)
