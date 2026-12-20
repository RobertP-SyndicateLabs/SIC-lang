#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=4
unset GOFLAGS
d="$(cd "$(dirname "$0")" && pwd)"
r="$(git -C "$d" rev-parse --show-toplevel)"
ref=021aac0bdfe415f80ab19dbbc61ad6448ab89791
tree=2a3c61b2a2f16d56d157eb95dfa2b577d13a58f6
test "$(go env GOVERSION)" = go1.26.4
test "$(git -C "$r" rev-parse "${ref}^{tree}")" = "$tree"
w=${1:-$(mktemp -d)}
mkdir -p "$w"; w="$(cd "$w" && pwd)"
printf 'RESULTS: %s\n' "$w"
for lane in prior hard; do
 git clone -q --no-hardlinks --no-checkout "$r" "$w/$lane"
 git -C "$w/$lane" checkout -q --detach "$ref"
 python3 -B -O "$d/harden.py" "$w/$lane" "$lane"
 if [ "$lane" = hard ]; then
  bash "$d/format.sh" "$w/hard"
  python3 -B -O "$d/reconcile.py" "$w/hard" | tee "$w/reconcile.txt"
  (cd "$w/hard"; sha256sum -c "$d/results/candidate-files.sha256")
 fi
 (cd "$w/$lane"; go test -c -buildvcs=false -o "$w/$lane.test" ./compiler; go build -buildvcs=false -o "$w/$lane-cli" ./cli)
done
python3 -B -O "$d/../2026-12-19-policy-row-profile/fixtures.py" "$w/fixtures.json"
bash "$d/qualify.sh" "$w" | tee "$w/qualification.txt"
export GOMAXPROCS=1 SIC_CAPACITY_PROFILE_ROOT="$w/hard" SIC_ROW_PROFILE_FIXTURES="$w/fixtures.json"
python3 -B -O "$d/run.py" "$w" | tee "$w/timing.txt"
SIC_PLAN_CONFIRM=1 python3 -B -O "$d/run.py" "$w" | tee "$w/confirm.txt"
