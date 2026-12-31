#!/usr/bin/env bash
set -Eeuo pipefail
umask 077
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off PYTHONDONTWRITEBYTECODE=1
P=$(cd "$(dirname "$0")";pwd)
SOURCE=$(cd "$1";pwd)
W="$2"
test ! -e "$W"; mkdir "$W"; W=$(cd "$W";pwd)
BASE=5e346d7125f367e3ea2890ce1bf01167160fb0c1
BT=18ce6cdb4f91b079b4c7078ee3719b30ebcfeced
PRE=$(head -1 "$P/prebind.txt"); PT=$(sed -n '2p' "$P/prebind.txt")
CAND=$(head -1 "$P/candidate.txt"); CT=$(sed -n '2p' "$P/candidate.txt")
(cd "$P";sha256sum -c SHA256SUMS)
test "$(go env GOVERSION)" = go1.26.4
go version; go env GOOS GOARCH CGO_ENABLED; python3 --version
git clone --no-hardlinks --no-checkout "$SOURCE" "$W/work"
cd "$W/work"
git checkout --detach "$BASE"
test "$(git rev-parse HEAD^{tree})" = "$BT"
go build -buildvcs=false -pgo=off -o "$W/base-sic" ./cli
git apply --index "$P/prebind.patch"; test "$(git write-tree)" = "$PT"
test "$(git hash-object -w -t commit "$P/prebind.commit")" = "$PRE"; git reset --hard "$PRE"
git apply --index "$P/binding.patch"; test "$(git write-tree)" = "$CT"
test "$(git hash-object -w -t commit "$P/candidate.commit")" = "$CAND"; git reset --hard "$CAND"
test "$(git rev-parse HEAD^{tree})" = "$CT"
test -z "$(git status --porcelain)"
python3 "$P/refresh_manifest.py" .
go run ./tools/diagnostic_registry --check
go build -buildvcs=false -pgo=off -o "$W/sic" ./cli
go vet ./...
go test -count=1 -v -run '^TestAPP5' ./compiler | tee "$W/focused.log"
python3 "$P/oracle.py" "$W/sic" "$W/base-sic" "$PWD" | tee "$W/oracle.log"
cmp "$P/evidence/cli-oracle.log" "$W/oracle.log"
python3 "$P/qualify-aic.py" "$W/sic" "$PWD" "$W/aic" | tee "$W/aic.log"
python3 "$P/aic_parity.py" "$P/aic-base-reference.jsonl" "$W/aic/process-rows.jsonl"
python3 "$P/aic_no_exec.py" "$W/sic"
cmp "$P/evidence/process-rows.jsonl" "$W/aic/process-rows.jsonl"
if python3 -c 'import jsonschema' >/dev/null 2>&1; then
 python3 "$P/validate-schemas.py" "$W/aic/process-rows.jsonl" "$PWD"
else
 echo SCHEMA_VALIDATOR_UNAVAILABLE
fi
if test "$(go env GOHOSTOS)" = linux; then
 SIC_RACE=1 bash tools/qualify-h7.sh | tee "$W/h7.log"
 python3 "$P/mutations.py" "$PWD" "$W/mutants" | tee "$W/mutations.log"
else
 SIC_RACE=0 bash tools/qualify-h7.sh | tee "$W/h7.log"
 echo NON_LINUX_RACE_AND_MUTANTS_NOT_RUN
fi
test -z "$(git status --porcelain)"
sha256sum "$W/sic" "$W/aic/process-rows.jsonl"
echo APP5_REPRODUCTION_PASS
