#!/usr/bin/env bash
set -Eeuo pipefail
umask 077
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off PYTHONDONTWRITEBYTECODE=1
test "$#" = 2
P="$(cd "$(dirname "$0")";pwd)"
R="$(cd "$1";pwd)"
test ! -e "$2"; mkdir "$2"; W="$(cd "$2";pwd)"
BASE=5e346d7125f367e3ea2890ce1bf01167160fb0c1
BT=18ce6cdb4f91b079b4c7078ee3719b30ebcfeced
ORIG=99a3d38c6e5e40ee9eb039e602c1561c0e539acb
OT=f53c4e353680f6ce2d9a48129acc05381894a6ca
PRE=$(head -1 "$P/prebind.txt"); PT=$(sed -n '2p' "$P/prebind.txt")
PIN=$(head -1 "$P/candidate.txt"); TREE=$(sed -n '2p' "$P/candidate.txt")
test "$(go env GOVERSION)" = go1.26.4
(cd "$P";sha256sum -c SHA256SUMS)
test "$(git -C "$R" rev-parse "$BASE^{tree}")" = "$BT"
test "$(git -C "$R" rev-parse "$ORIG^{tree}")" = "$OT"
mkdir "$W/prior"
git -C "$R" archive "$ORIG" docs/research/semantic-integrity/convergence1 tools/research/app5 tools/research/cov4 tools/research/sys1 | tar -x -C "$W/prior"
C="$W/prior/docs/research/semantic-integrity/convergence1"
A="$W/prior/tools/research/app5"
V="$W/prior/tools/research/cov4"
S="$W/prior/tools/research/sys1"
for d in "$C" "$A" "$V" "$S"; do (cd "$d"; sha256sum -c SHA256SUMS); done
git clone --no-hardlinks --no-checkout "$R" "$W/work"
cd "$W/work";git checkout --detach "$BASE"
go build -buildvcs=false -pgo=off -o "$W/base-sic" ./cli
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
go version;go env GOHOSTOS GOHOSTARCH CGO_ENABLED;python3 --version
python3 "$P/refresh_manifest.py" .
go run ./tools/diagnostic_registry --check
go vet ./...
go build -buildvcs=false -pgo=off -o "$W/sic" ./cli
RACE=0
if test "$(go env GOHOSTOS)" = linux && test "$(go env CGO_ENABLED)" = 1;then RACE=1;fi
SIC_RACE=$RACE bash tools/qualify-h7.sh 2>&1 | tee "$W/h7.log"
grep -q "H7_AUTOMATED_PASS revision=$PIN race=$RACE" "$W/h7.log"
python3 - "$W" "$C" "$S" <<'PY'
import json,pathlib,sys
w,c,s=map(pathlib.Path,sys.argv[1:])
replace={str(w/'work/compiler/convergence_overlay_test.go'):str(c/'convergence_overlay_test.go.in'),str(w/'work/compiler/fresh8_packet_witness_test.go'):str(c/'prior_fresh8_witness_test.go.in'),str(w/'work/compiler/sys1_supplement_test.go'):str(s/'supplement_test.go.in')}
(w/'overlay.json').write_text(json.dumps({'Replace':replace}))
PY
FRESH8_ONE_SIDED=1 go test -overlay "$W/overlay.json" -count=1 -v -run '^(TestCONVERGENCE|TestFRESH8Packet(DomainAndOrdinary|GeneratedPairs)|TestAPP5|TestCOV4|TestSYS1|TestCombinedCapability)' ./compiler | tee "$W/focused.log"
if test "$RACE" = 1; then
 FRESH8_ONE_SIDED=1 go test -race -overlay "$W/overlay.json" -count=1 -v -run '^(TestCONVERGENCE|TestFRESH8Packet(DomainAndOrdinary|GeneratedPairs)|TestAPP5|TestCOV4|TestSYS1|TestCombinedCapability)' ./compiler | tee "$W/focused-race.log"
 python3 "$C/cli_oracle.py" "$W/base-sic" "$W/sic" | tee "$W/convergence-cli.log"
else
 python3 "$C/cli_oracle.py" "$W/base-sic" "$W/sic" portable | tee "$W/convergence-cli.log"
fi
python3 "$C/schedule_oracle.py" | tee "$W/convergence-schedule.log"
python3 "$C/prior_cli.py" "$W/base-sic" "$W/sic" | tee "$W/fresh8-prior-cli.log"
python3 "$A/oracle.py" "$W/sic" "$W/base-sic" "$PWD" | tee "$W/app5-oracle.log"
cmp "$A/evidence/cli-oracle.log" "$W/app5-oracle.log"
python3 "$V/cli.py" "$W/sic" "$V/mixed.sic" | tee "$W/cov4-cli.log"
python3 "$S/oracle.py" "$W/sic" "$W/base-sic" "$W/cli-oracle" | tee "$W/sys1-oracle.log"
cmp "$W/cli-oracle/rows.jsonl" "$S/evidence/cli-rows.jsonl"
python3 "$S/route_controls.py" "$W/sic" "$W/base-sic" "$PWD" "$W/route-controls" | tee "$W/sys1-route.log"
python3 "$S/full_octet.py" "$W/sic" "$W/full-octet.sic" | tee "$W/sys1-full-octet.log"
python3 "$S/aic_bytes.py" "$W/sic" | tee "$W/sys1-aic-static.log"
python3 "$P/cross-routes.py" "$W/sic" "$W/base-sic" "$PWD" "$C/monitor.sic" | tee "$W/cross-routes.log"
python3 "$A/qualify-aic.py" "$W/sic" "$PWD" "$W/aic" | tee "$W/aic.log"
python3 "$A/aic_parity.py" "$A/aic-base-reference.jsonl" "$W/aic/process-rows.jsonl" | tee "$W/aic-parity.log"
python3 "$P/all-aic-parity.py" "$W/aic/process-rows.jsonl" "$C/evidence/process-rows.jsonl" "$A/evidence/process-rows.jsonl" "$V/evidence/process-rows.jsonl" "$S/evidence/process-rows.jsonl"
python3 "$A/aic_no_exec.py" "$W/sic" | tee "$W/app5-noexec.log"
python3 "$C/aic_nonexecution.py" "$W/sic" | tee "$W/convergence-noexec.log"
cmp "$P/evidence/process-rows.jsonl" "$W/aic/process-rows.jsonl"
if python3 -c 'import jsonschema'; then python3 "$A/validate-schemas.py" "$W/aic/process-rows.jsonl" "$PWD" | tee "$W/schema.log";else echo SCHEMA_VALIDATOR_UNAVAILABLE;fi
# Same contextual witness on exact maintained BASE, without candidate source mutation.
git clone --shared --no-checkout "$W/work" "$W/base"
git -C "$W/base" checkout --detach "$BASE"
python3 - "$W" <<'PY'
import json,pathlib,sys
w=pathlib.Path(sys.argv[1]);(w/'base-overlay.json').write_text(json.dumps({'Replace':{str(w/'base/compiler/combined_capability_research_test.go'):str(w/'work/compiler/combined_capability_research_test.go')}}))
PY
(cd "$W/base";go test -overlay "$W/base-overlay.json" -count=1 -v -run '^TestCombinedCapabilityContextual$' ./compiler) | tee "$W/contextual-base.log"
if test "$RACE" = 1;then
 python3 "$P/mutants/app5.py" "$PWD" "$W/mutants-app5" | tee "$W/mutations-app5.log"
 python3 "$P/mutants/sys1.py" "$PWD" "$W/mutants-sys1" | tee "$W/mutations-sys1.log"
 python3 "$V/mutations.py" "$PWD" "$W/mutants-cov4" | tee "$W/mutations-cov4.log"
 python3 "$C/mutants.py" "$PWD" "$W/mutants-convergence" | tee "$W/mutations-convergence.log"
else
 echo NON_LINUX_RACE_MUTANTS_AND_PROCESS_FAULTS_NOT_RUN
fi
test -z "$(git status --porcelain)"
test "$(git rev-parse HEAD^{tree})" = "$TREE"
sha256sum "$W/sic" "$W/aic/process-rows.jsonl"
echo COMBINED9_REPRODUCTION_PASS
