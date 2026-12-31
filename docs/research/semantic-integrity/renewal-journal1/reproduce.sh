#!/usr/bin/env bash
set -Eeuo pipefail
umask 077
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off
PACKET="$(cd "$(dirname "$0")";pwd)"
REPO=$(cd "$1";pwd)
W="$2"
mkdir "$W"
W=$(cd "$W";pwd)
BASE=00141f30c62c8296606b12af1a67ad30ace3f3a6
BASE_TREE=74dce856804b7e7d916855a3ef7adc803350f65b
PRE=$(head -1 "$PACKET/prebind.txt")
PRE_TREE=$(sed -n '2p' "$PACKET/prebind.txt")
CAND=$(head -1 "$PACKET/candidate.txt")
CAND_TREE=$(sed -n '2p' "$PACKET/candidate.txt")
(cd "$PACKET";sha256sum -c SHA256SUMS)
git clone --no-hardlinks --no-checkout "$REPO" "$W/work"
cd "$W/work"
git checkout --detach "$BASE"
test "$(git rev-parse HEAD^{tree})" = "$BASE_TREE"
go version
test "$(go env GOVERSION)" = go1.26.4
go build -buildvcs=false -pgo=off -o "$W/base-sic" ./cli
git apply --index "$PACKET/prebind.patch"
test "$(git write-tree)" = "$PRE_TREE"
test "$(git hash-object -w -t commit "$PACKET/prebind.commit")" = "$PRE"
git reset --hard "$PRE"
git apply --index "$PACKET/binding.patch"
test "$(git write-tree)" = "$CAND_TREE"
test "$(git hash-object -w -t commit "$PACKET/candidate.commit")" = "$CAND"
git reset --hard "$CAND"
test "$(git rev-parse HEAD^{tree})" = "$CAND_TREE"
test -z "$(git status --porcelain)"
go build -buildvcs=false -pgo=off -o "$W/sic" ./cli
go vet ./...
python3 "$PACKET/qualify-aic.py" "$W/sic" "$W/work" "$W/aic" | tee "$W/aic.log"
python3 "$PACKET/aic_parity.py" "$W/sic" "$PACKET/aic-base-reference.jsonl" "$W/aic/process-rows.jsonl" | tee "$W/aic-parity.log"
printf "%s  %s\n" fea89644cf7ccc5e125b67be0caaece55ec2adb12e449f5a5aa6547c1ecea91b "$W/aic/process-rows.jsonl" | sha256sum -c -
if python3 -c "import jsonschema" >/dev/null 2>&1; then
    python3 "$PACKET/validate-schemas.py" "$W/aic/process-rows.jsonl" "$W/work" | tee "$W/aic-schema.log"
else
    echo SCHEMA_VALIDATOR_UNAVAILABLE
fi
go test -count=1 -v -run '^TestRenewalJournal' ./compiler | tee "$W/focused.log"
if test "$(go env GOHOSTOS)" = linux; then
    python3 "$PACKET/cli_oracle.py" "$W/sic" "$W/base-sic" | tee "$W/cli.log"
    SIC_RACE=1 bash tools/qualify-h7.sh | tee "$W/h7-race.log"
    git clone --no-hardlinks "$W/work" "$W/mutant-work"
    python3 "$PACKET/mutants.py" "$W/mutant-work" "$W/mutants" | tee "$W/mutations.log"
else
    echo LINUX_ONLY_PROCESS_FAULTS_RACE_AND_MUTANTS_NOT_RUN
    python3 "$PACKET/cli_oracle.py" "$W/sic" "$W/base-sic" --portable | tee "$W/cli.log"
    SIC_RACE=0 bash tools/qualify-h7.sh | tee "$W/h7.log"
fi
test -z "$(git status --porcelain)"
echo RENEWAL_JOURNAL_REPRODUCTION_PASS
