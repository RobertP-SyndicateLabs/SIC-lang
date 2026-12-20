#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=1
unset GOFLAGS SIC_DOT_GUARD_PLAN SIC_DOT_PRIVATE_READS SIC_DOT_EXPR_MASK SIC_DOT_COMPOUND SIC_DOT_WRITE_MODE
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
w="$(cd "$1" && pwd)" # WORK directory from qualify-maintained.sh
test -z "$(git -C "$repo" status --porcelain --untracked-files=all)"
candidate="$(git -C "$repo" rev-parse HEAD)"
test "$(cat "$w/candidate-revision")" = "$candidate $(git -C "$repo" rev-parse "$candidate^{tree}")"
old="$d/../2026-12-20-owned-plan-hardening"
(cd "$w/control"; sha256sum -c "$old/results/candidate-files.sha256")
mkdir "$w/candidate" "$w/previous"
git -C "$repo" archive c13e01b887a53706740548e286a325a10effd6b1 | tar -x -C "$w/previous"
git -C "$repo" archive "$candidate" | tar -x -C "$w/candidate"
for lane in previous control candidate; do
 for probe in dot_capacity_profile_test.go row_profile_test.go dot_operand_sentinel_test.go dot_consequence_route_test.go; do
  if [[ "$lane" == control || "$probe" == dot_consequence_route_test.go ]]; then continue; fi
  cp "$w/control/compiler/$probe" "$w/$lane/compiler/$probe"
 done
 if [[ "$lane" == previous ]]; then
  sed -i 's/ownsCheckedTree: true, //' "$w/$lane/compiler/dot_capacity_profile_test.go"
 fi
 # Full-route fingerprints use only the public source execution entry.
 # No candidate production definitions are injected into the probes.
 cp "$d/source-fingerprint.go.txt" "$w/$lane/compiler/h8g_source_fingerprint_test.go"
 (cd "$w/$lane"; go test -c -buildvcs=false -o "$w/$lane.test" ./compiler)
done
export SIC_CAPACITY_PROFILE_ROOT="$repo" SIC_ROW_PROFILE_FIXTURES="$w/fixtures.json"
python3 -B -O "$d/time-maintained.py" "$w"
