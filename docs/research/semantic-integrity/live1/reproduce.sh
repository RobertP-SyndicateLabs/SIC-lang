#!/usr/bin/env bash
set -euo pipefail
umask 077
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off PYTHONDONTWRITEBYTECODE=1
if [ "$#" != 2 ]; then echo 'usage: reproduce.sh <SIC repository containing VIII> <new evidence directory>' >&2;exit 2;fi
P=$(cd "$(dirname "$0")" && pwd)
S=$(cd "$1" && pwd)
W=$(realpath -m "$2")
test ! -e "$W"
mkdir -p "$W"
(cd "$P";sha256sum -c SHA256SUMS)
BASE=00141f30c62c8296606b12af1a67ad30ace3f3a6
BT=74dce856804b7e7d916855a3ef7adc803350f65b
PIN=$(cat "$P/candidate-commit.txt")
TREE=$(cat "$P/candidate-tree.txt")
test "$(go env GOVERSION)" = go1.26.4
go version; go env GOHOSTOS GOHOSTARCH CGO_ENABLED; python3 --version
git clone --no-hardlinks "$S" "$W/work"
cd "$W/work"
git checkout --detach "$BASE"
test "$(git rev-parse HEAD^{tree})" = "$BT"
go build -buildvcs=false -pgo=off -o "$W/base-sic" ./cli
git -c user.name='SIC research' -c user.email='research@example.invalid' am --committer-date-is-author-date "$P/LIVE1.mbox"
test "$(git rev-parse HEAD)" = "$PIN"
test "$(git rev-parse HEAD^{tree})" = "$TREE"
test "$(git rev-parse HEAD^^)" = "$BASE"
test -z "$(git status --porcelain)"
python3 "$P/refresh_manifest.py" "$PWD" | tee "$W/rebind.log"
R=0
if [ "$(go env GOHOSTOS)" = linux ] && [ "$(go env CGO_ENABLED)" = 1 ]; then R=1; fi
SIC_RACE=$R bash tools/qualify-h7.sh 2>&1 | tee "$W/h7.log"
grep -q "H7_AUTOMATED_PASS revision=$PIN race=$R" "$W/h7.log"
go test -count=1 -v -run '^TestLIVE1' ./compiler ./cli 2>&1 | tee "$W/focused.log"
if [ "$R" = 1 ]; then go test -race -count=1 -v -run '^TestLIVE1' ./compiler ./cli 2>&1 | tee "$W/focused-race.log"; fi
cp "$P/wakeup_test.go.in" compiler/live_wakeup_overlay_test.go
if [ "$R" = 1 ]; then go test -race -count=1 -v -run '^TestLIVE1SupplementalWakeup$' ./compiler | tee "$W/supplemental.log"; else go test -count=1 -v -run '^TestLIVE1SupplementalWakeup$' ./compiler | tee "$W/supplemental.log"; fi
rm compiler/live_wakeup_overlay_test.go
go vet ./... > "$W/vet.log" 2>&1
go build -buildvcs=false -pgo=off -o "$W/sic" ./cli
python3 "$P/cli.py" "$W/sic" "$W/base-sic" "$W/cli-results" | tee "$W/cli.log"
cmp "$P/evidence/live-normalized.json" "$W/cli-results/live-normalized.json"
python3 "$P/app4-replay/create-specimens.py" "$W/app4-specimens" | tee "$W/app4-replay.log"
python3 "$P/app4-replay/qualify-cli.py" "$W/sic" "$W/app4-specimens" "$W/app4-cli" | tee -a "$W/app4-replay.log"
python3 "$P/aic/qualify-aic.py" "$W/sic" "$PWD" "$W/aic-results" | tee "$W/aic.log"
python3 "$P/aic/compare.py" "$P/aic/base-process-rows.jsonl" "$W/aic-results/process-rows.jsonl" | tee "$W/historical-aic.log"
cmp "$P/evidence/aic-process-rows.jsonl" "$W/aic-results/process-rows.jsonl"
if python3 -c 'import jsonschema' >/dev/null 2>&1; then python3 "$P/aic/validate-schemas.py" "$W/aic-results/process-rows.jsonl" "$PWD" | tee "$W/schema.log"; else echo SCHEMA_VALIDATOR_UNAVAILABLE; fi
if [ "$R" = 1 ]; then
 git clone --no-hardlinks "$PWD" "$W/mutant-work"
 git -C "$W/mutant-work" checkout --detach "$PIN"
 python3 "$P/mutants.py" "$W/mutant-work" "$W/mutants" | tee "$W/mutations.log"
 grep -qx 'LIVE1_MUTANTS_PASS 13' "$W/mutations.log"
 test -z "$(git -C "$W/mutant-work" status --porcelain)"
else
 echo NON_LINUX_RACE_AND_MUTANTS_NOT_RUN
fi
test -z "$(git status --porcelain)"
sha256sum "$W/sic"
echo LIVE1_REPRODUCTION_PASS
