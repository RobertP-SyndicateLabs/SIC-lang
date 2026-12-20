#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=4
unset GOFLAGS SIC_DOT_GUARD_PLAN SIC_DOT_PRIVATE_READS SIC_DOT_EXPR_MASK SIC_DOT_COMPOUND SIC_DOT_WRITE_MODE
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
ref=c13e01b887a53706740548e286a325a10effd6b1
gate=391e294fb69601335d55c3451f3d49e74247a17c
w="$(mktemp -d "${TMPDIR:-/tmp}/sic-h8g-src.XXXXXXXX")"
echo "WORK: $w"
cd "$repo"
test -z "$(git status --porcelain --untracked-files=all)"
candidate="$(git rev-parse HEAD)"
printf '%s %s\n' "$candidate" "$(git rev-parse "$candidate^{tree}")" > "$w/candidate-revision"
go version
test "$(go env GOVERSION)" = go1.26.4
test "$(git rev-parse "$ref^{tree}")" = e1adadcf64c7ce27961d39ea75bf2ae5e56cdefc
test "$(git rev-parse "$gate^{tree}")" = 650ba5d48eb86e1d8ee86ca8fac9fbdd9213eae3
mkdir "$w/gate" "$w/control" "$w/checkout"
git archive "$gate" | tar -x -C "$w/gate"
git archive "$ref" | tar -x -C "$w/control"
(cd "$w/gate"; go build -buildvcs=false -o "$w/gate-cli" ./cli)
(cd "$w/control"; go build -buildvcs=false -o "$w/control-cli" ./cli)
old="$d/../2026-12-20-owned-plan-hardening"
python3 -B -O "$old/harden.py" "$w/control" hard
bash "$old/format.sh" "$w/control"
python3 -B -O "$old/reconcile.py" "$w/control"
(cd "$w/control"; sha256sum -c "$old/results/candidate-files.sha256"; go build -buildvcs=false -o "$w/overlay-cli" ./cli)
git archive "$candidate" | tar -x -C "$w/checkout"
(cd "$w/checkout"; go build -buildvcs=false -o "$w/candidate-cli" ./cli)
python3 -B -O "$d/../2026-12-19-policy-row-profile/fixtures.py" "$w/fixtures.json"
python3 -B -O "$d/policy-cli-parity.py" "$w/control-cli" "$w/overlay-cli" "$w/candidate-cli" "$w/fixtures.json" "$w/policies"
python3 -B -O "$d/../2026-12-19-h8b-runtime/compare_runtime.py" --gate-h "$w/gate-cli" --candidate "$w/candidate-cli" --qualify-only
echo DOT_H8G_MAINTAINED_CLI_PARITY_PASS
