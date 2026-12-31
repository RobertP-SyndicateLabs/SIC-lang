#!/usr/bin/env bash
set -euo pipefail
umask 077
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off PYTHONDONTWRITEBYTECODE=1
P="$(cd "$(dirname "$0")";pwd)"
SOURCE="$(cd "$1";pwd)"
W="$2"
test ! -e "$W"; mkdir -p "$W"; W="$(cd "$W";pwd)"
(cd "$P"; sha256sum -c SHA256SUMS)
BASE=5e346d7125f367e3ea2890ce1bf01167160fb0c1
BASE_TREE=18ce6cdb4f91b079b4c7078ee3719b30ebcfeced
PRE=$(head -1 "$P/prebind.txt"); PRE_TREE=$(sed -n '2p' "$P/prebind.txt")
PIN=$(head -1 "$P/candidate.txt"); TREE=$(sed -n '2p' "$P/candidate.txt")
test "$(go env GOVERSION)" = go1.26.4
go version; go env GOHOSTOS GOHOSTARCH CGO_ENABLED; python3 --version
git clone --no-hardlinks --no-checkout "$SOURCE" "$W/work"
cd "$W/work"
git checkout --detach "$BASE"
test "$(git rev-parse HEAD^{tree})" = "$BASE_TREE"
git apply --index "$P/prebind.patch"
test "$(git write-tree)" = "$PRE_TREE"
test "$(git hash-object -w -t commit "$P/prebind.commit")" = "$PRE"
git reset --hard "$PRE"
git apply --index "$P/binding.patch"
test "$(git write-tree)" = "$TREE"
test "$(git hash-object -w -t commit "$P/candidate.commit")" = "$PIN"
git reset --hard "$PIN"
test "$(git rev-parse HEAD^^)" = "$BASE"
test "$(git rev-parse HEAD^{tree})" = "$TREE"
test -z "$(git status --porcelain)"
git diff --quiet "$BASE" "$PIN" -- canonical compiler/cov2b_records.go compiler/cov2b_source.go compiler/cov2c_evaluator.go compiler/runic_nested.go cli/runic_nested.go
python3 "$P/refresh_manifest.py" .
go run ./tools/diagnostic_registry --check
go vet ./...
go build -buildvcs=false -pgo=off -o "$W/sic" ./cli
go test -count=1 -v -run '^TestCOV4' ./compiler | tee "$W/focused.log"
python3 "$P/cli.py" "$W/sic" "$P/mixed.sic" | tee "$W/cli.log"
python3 "$P/qualify-aic.py" "$W/sic" "$PWD" "$W/aic" | tee "$W/aic.log"
python3 "$P/compare-aic.py" "$P/base-aic-reference.jsonl" "$W/aic/process-rows.jsonl" | tee "$W/aic-parity.log"
cmp "$P/evidence/process-rows.jsonl" "$W/aic/process-rows.jsonl"
if python3 -c 'import jsonschema'; then
 python3 "$P/validate-schemas.py" "$W/aic/process-rows.jsonl" "$PWD" | tee "$W/schema.log"
else
 echo SCHEMA_VALIDATOR_UNAVAILABLE
fi
if test "$(go env GOHOSTOS)" = linux && test "$(go env CGO_ENABLED)" = 1; then
 SIC_RACE=1 bash tools/qualify-h7.sh 2>&1 | tee "$W/h7.log"
 python3 "$P/mutations.py" "$PWD" "$W/mutants" | tee "$W/mutations.log"
else
 SIC_RACE=0 bash tools/qualify-h7.sh 2>&1 | tee "$W/h7.log"
 echo NON_LINUX_RACE_AND_MUTANTS_NOT_RUN
fi
test -z "$(git status --porcelain)"
sha256sum "$W/sic" "$W/aic/process-rows.jsonl"
echo COV4_REPRODUCTION_PASS
