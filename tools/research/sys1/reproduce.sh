#!/usr/bin/env bash
set -euo pipefail
umask 077
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off PYTHONDONTWRITEBYTECODE=1
P=$(cd "$(dirname "$0")"; pwd)
R=$(cd "$1"; pwd)
W="$2"
test ! -e "$W"
mkdir "$W"
W=$(cd "$W";pwd)
BASE=5e346d7125f367e3ea2890ce1bf01167160fb0c1
BASE_TREE=18ce6cdb4f91b079b4c7078ee3719b30ebcfeced
PRE=$(head -1 "$P/prebind.txt")
PT=$(sed -n '2p' "$P/prebind.txt")
PIN=$(head -1 "$P/candidate.txt")
TREE=$(sed -n '2p' "$P/candidate.txt")
(cd "$P"; sha256sum -c SHA256SUMS)
test "$(go env GOVERSION)" = go1.26.4
go version; go env GOHOSTOS GOHOSTARCH CGO_ENABLED; python3 --version
git clone --no-hardlinks "$R" "$W/work"
cd "$W/work"
git checkout --detach "$BASE"
test "$(git rev-parse HEAD^{tree})" = "$BASE_TREE"
go build -buildvcs=false -pgo=off -o "$W/base-sic" ./cli
git apply --index "$P/prebind.patch"
test "$(git write-tree)" = "$PT"
test "$(git hash-object -w -t commit "$P/prebind.commit")" = "$PRE"
git reset --hard "$PRE"
git apply --index "$P/binding.patch"
test "$(git write-tree)" = "$TREE"
test "$(git hash-object -w -t commit "$P/candidate.commit")" = "$PIN"
git reset --hard "$PIN"
test "$(git rev-parse HEAD^{tree})" = "$TREE"
test -z "$(git status --porcelain)"
go run ./tools/diagnostic_registry --check
python3 "$P/refresh_manifest.py" "$PWD"
go vet ./...
go build -buildvcs=false -pgo=off -o "$W/sic" ./cli
python3 "$P/oracle.py" "$W/sic" "$W/base-sic" "$W/cli-oracle" | tee "$W/cli-oracle.log"
cmp "$W/cli-oracle/rows.jsonl" "$P/evidence/cli-rows.jsonl"
python3 "$P/route_controls.py" "$W/sic" "$W/base-sic" "$PWD" "$W/route-controls" | tee "$W/route.log"
python3 "$P/full_octet.py" "$W/sic" "$W/full-octet.sic" | tee "$W/full-octet.log"
python3 "$P/aic_bytes.py" "$W/sic"
python3 "$P/qualify-aic.py" "$W/sic" "$PWD" "$W/aic" | tee "$W/aic.log"
python3 "$P/compare-aic.py" "$P/base-aic-rows.jsonl" "$W/aic/process-rows.jsonl"
cmp "$P/evidence/process-rows.jsonl" "$W/aic/process-rows.jsonl"
if python3 -c 'import jsonschema' >/dev/null 2>&1; then python3 "$P/validate-schemas.py" "$W/aic/process-rows.jsonl" "$PWD"; else echo SCHEMA_VALIDATOR_UNAVAILABLE; fi
python3 - "$W" "$P" <<'PY2'
import pathlib,sys,json
w,p=map(pathlib.Path,sys.argv[1:]); (w/'overlay.json').write_text(json.dumps({'Replace':{str(w/'work/compiler/sys1_supplement_test.go'):str(p/'supplement_test.go.in')}}))
PY2
go test -overlay "$W/overlay.json" -count=1 -v -run '^TestSYS1' ./compiler | tee "$W/focused.log"
if [ "$(go env GOHOSTOS)" = linux ] && [ "$(go env CGO_ENABLED)" = 1 ]; then
 SIC_RACE=1 bash tools/qualify-h7.sh | tee "$W/h7.log"
 go test -race -overlay "$W/overlay.json" -count=1 -v -run '^TestSYS1' ./compiler | tee "$W/focused-race.log"
 python3 "$P/mutants.py" "$PWD" "$W/mutants" | tee "$W/mutations.log"
else
 SIC_RACE=0 bash tools/qualify-h7.sh | tee "$W/h7.log"
 echo NON_LINUX_RACE_AND_MUTANTS_NOT_RUN
fi
test -z "$(git status --porcelain)"
sha256sum "$W/sic" "$W/aic/process-rows.jsonl"
echo SYS1_REPRODUCTION_PASS
