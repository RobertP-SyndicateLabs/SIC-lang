#!/usr/bin/env bash
set -Eeuo pipefail
umask 077
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off PYTHONDONTWRITEBYTECODE=1
test "$#" = 2
P="$(cd "$(dirname "$0")";pwd)"
R="$(cd "$1";pwd)"
mkdir "$2"
W="$(cd "$2";pwd)"
BASE=5e346d7125f367e3ea2890ce1bf01167160fb0c1
BT=18ce6cdb4f91b079b4c7078ee3719b30ebcfeced
PRE=$(head -1 "$P/prebind.txt"); PT=$(sed -n '2p' "$P/prebind.txt")
PIN=$(head -1 "$P/candidate.txt"); TREE=$(sed -n '2p' "$P/candidate.txt")
test "$(go env GOVERSION)" = go1.26.4
(cd "$P";sha256sum -c SHA256SUMS)
git clone --no-hardlinks "$R" "$W/work"
cd "$W/work";git checkout --detach "$BASE"
test "$(git rev-parse HEAD^{tree})" = "$BT"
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
go version;go env GOHOSTOS GOHOSTARCH CGO_ENABLED;python3 --version
python3 "$P/refresh_manifest.py" .
go run ./tools/diagnostic_registry --check
go vet ./...
go build -buildvcs=false -pgo=off -o "$W/sic" ./cli
RACE=0
if test "$(go env GOHOSTOS)" = linux && test "$(go env CGO_ENABLED)" = 1;then RACE=1;fi
SIC_RACE=$RACE bash tools/qualify-h7.sh 2>&1 | tee "$W/h7.log"
grep -q "H7_AUTOMATED_PASS revision=$PIN race=$RACE" "$W/h7.log"
cp "$P/convergence_overlay_test.go.in" "$W/overlay_test.go"
python3 - "$W" <<'PY'
import json,pathlib,sys
w=pathlib.Path(sys.argv[1]);(w/'overlay.json').write_text(json.dumps({'Replace':{str(w/'work/compiler/convergence_overlay_test.go'):str(w/'overlay_test.go')}}))
PY
if test "$RACE" = 1;then
 go test -race -overlay "$W/overlay.json" -count=1 -v -run '^TestCONVERGENCE' ./compiler 2>&1 | tee "$W/focused.log"
 python3 "$P/mutants.py" "$PWD" "$W/mutants" | tee "$W/mutations.log"
 python3 "$P/cli_oracle.py" "$W/base-sic" "$W/sic" | tee "$W/cli.log"
else
 go test -overlay "$W/overlay.json" -count=1 -v -run '^TestCONVERGENCE' ./compiler 2>&1 | tee "$W/focused.log"
 python3 "$P/cli_oracle.py" "$W/base-sic" "$W/sic" portable | tee "$W/cli.log"
 echo NON_LINUX_RACE_MUTANTS_AND_PROCESS_FAULTS_NOT_RUN
fi
cp "$P/prior_fresh8_witness_test.go.in" "$W/prior_fresh8_test.go"
python3 - "$W" <<'PY2'
import json,pathlib,sys
w=pathlib.Path(sys.argv[1]);(w/'prior-fresh8-overlay.json').write_text(json.dumps({'Replace':{str(w/'work/compiler/fresh8_packet_witness_test.go'):str(w/'prior_fresh8_test.go')}}))
PY2
FRESH8_ONE_SIDED=1 go test -overlay "$W/prior-fresh8-overlay.json" -count=1 -v -run '^TestFRESH8Packet(DomainAndOrdinary|GeneratedPairs)$' ./compiler
python3 "$P/schedule_oracle.py"
python3 "$P/prior_cli.py" "$W/base-sic" "$W/sic" | tee "$W/prior-cli.log"
python3 "$P/qualify-aic.py" "$W/sic" "$PWD" "$W/aic" | tee "$W/aic.log"
python3 "$P/compare-aic.py" "$P/base-aic-rows.jsonl" "$W/aic/process-rows.jsonl"
cmp "$P/evidence/process-rows.jsonl" "$W/aic/process-rows.jsonl"
python3 "$P/aic_nonexecution.py" "$W/sic"
if python3 -c 'import jsonschema';then python3 "$P/validate-schemas.py" "$W/aic/process-rows.jsonl" "$PWD";else echo SCHEMA_VALIDATOR_UNAVAILABLE;fi
test -z "$(git status --porcelain)"
sha256sum "$W/sic" "$W/aic/process-rows.jsonl"
echo CONVERGENCE_REPRODUCTION_PASS
