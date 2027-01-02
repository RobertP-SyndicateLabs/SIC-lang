#!/usr/bin/env bash
set -euo pipefail
umask 077
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOMAXPROCS=2 PYTHONDONTWRITEBYTECODE=1
P="$(cd "$(dirname "$0")";pwd)"
R="$(cd "$1";pwd)"
W="$2";test ! -e "$W";mkdir "$W";W="$(cd "$W";pwd)"
BASE=614f54126fe32f0f36cdc6933395a2702ff63637
BASE_TREE=0ba90bf28df4f0129e211b371dc56841a6611012
PRE=$(head -1 "$P/prebind.txt");PT=$(sed -n '2p' "$P/prebind.txt")
PIN=$(head -1 "$P/candidate.txt");TREE=$(sed -n '2p' "$P/candidate.txt")
test "$(go env GOVERSION)" = go1.26.4
(cd "$P";sha256sum -c SHA256SUMS)
test "$(git -C "$R" rev-parse "$BASE^{tree}")" = "$BASE_TREE"
git clone --no-hardlinks --no-checkout "$R" "$W/work"
cd "$W/work";git checkout --detach "$BASE"
git apply --index "$P/prebind.patch"
test "$(git write-tree)" = "$PT"
test "$(git hash-object -w -t commit "$P/prebind.commit")" = "$PRE"
git reset --hard "$PRE"
git apply --index "$P/binding.patch"
test "$(git write-tree)" = "$TREE"
test "$(git hash-object -w -t commit "$P/candidate.commit")" = "$PIN"
git reset --hard "$PIN"
test "$(git rev-parse HEAD^^)" = "$BASE"
test "$(git rev-parse HEAD^{tree})" = "$TREE"
test -z "$(git status --porcelain)"
# Check grammar and all existing independent Runic path sources unchanged.
git diff --quiet "$BASE" "$PIN" -- canonical compiler/cov4_records.go compiler/cov4_source.go compiler/cov4_evaluator.go compiler/runic_typed_research.go cli/runic_typed_research.go compiler/runic_nested.go cli/runic_nested.go compiler/runic_preview.go cli/runic_preview.go compiler/fraction.go compiler/fraction_compare.go
go version;go env GOHOSTOS GOHOSTARCH CGO_ENABLED;python3 --version
python3 "$P/refresh_manifest.py" .
go run ./tools/diagnostic_registry --check
go vet ./...
go build -buildvcs=false -pgo=off -o "$W/sic" ./cli
go test -count=1 -v -run '^TestCOV5' ./compiler | tee "$W/focused.log"
python3 "$P/cli.py" "$W/sic" "$W/cli-results" | tee "$W/cli.log"
cmp "$P/evidence/cli-rows.jsonl" "$W/cli-results/rows.jsonl"
bash "$P/record-witness.sh" "$PWD" "$W" | tee "$W/records.log"
cmp "$P/evidence/records.json" "$W/records.json"
python3 "$P/aic/qualify-aic.py" "$W/sic" "$PWD" "$W/aic" | tee "$W/aic.log"
python3 "$P/aic/compare-exact.py" "$P/aic/base-aic-reference.jsonl" "$W/aic/process-rows.jsonl" | tee "$W/aic-parity.log"
cmp "$P/evidence/aic-process-rows.jsonl" "$W/aic/process-rows.jsonl"
if python3 -c 'import jsonschema';then
 python3 "$P/aic/validate-schemas.py" "$W/aic/process-rows.jsonl" "$PWD" | tee "$W/schema.log"
else
 echo SCHEMA_VALIDATOR_UNAVAILABLE
fi
if test "$(go env GOHOSTOS)" = linux && test "$(go env CGO_ENABLED)" = 1;then
 go test -race -count=1 -v -run '^TestCOV5' ./compiler | tee "$W/focused-race.log"
 SIC_RACE=1 bash tools/qualify-h7.sh 2>&1 | tee "$W/h7.log"
 python3 "$P/mutations.py" "$PWD" "$W/mutants" | tee "$W/mutations.log"
else
 SIC_RACE=0 bash tools/qualify-h7.sh 2>&1 | tee "$W/h7.log"
 echo NON_LINUX_RACE_AND_MUTANTS_NOT_RUN
fi
test -z "$(git status --porcelain)"
test "$(git rev-parse HEAD^{tree})" = "$TREE"
sha256sum "$W/sic" "$W/aic/process-rows.jsonl" "$W/cli-results/rows.jsonl" "$W/records.json"
echo COV5_REPRODUCTION_PASS
