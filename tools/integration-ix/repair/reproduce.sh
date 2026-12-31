#!/usr/bin/env bash
set -euo pipefail
umask 077
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOMAXPROCS=2 PYTHONDONTWRITEBYTECODE=1
P="$(cd "$(dirname "$0")";pwd)"
Q="$P/prior-ix"
R="$(cd "$1";pwd)"
test ! -e "$2";mkdir "$2";W="$(cd "$2";pwd)"
BASE=5e346d7125f367e3ea2890ce1bf01167160fb0c1
BT=18ce6cdb4f91b079b4c7078ee3719b30ebcfeced
PUB=c57120c9c5b59e10d9263ff07fd4a3747aaa78bb
COMB=1219ab135e218d38c89d2ed1af4ebe0a98c3bf57
CT=b64d9d16487605540f2cf6ecbf97bcee15797261
PRE=$(head -1 "$P/prebind.txt");PT=$(sed -n '2p' "$P/prebind.txt")
PIN=$(head -1 "$P/candidate.txt");TREE=$(sed -n '2p' "$P/candidate.txt")
test "$(go env GOVERSION)" = go1.26.4
(cd "$P";sha256sum -c SHA256SUMS)
test "$(git -C "$R" rev-parse "$BASE^{tree}")" = "$BT"
test "$(git -C "$R" rev-parse "$PUB^{tree}")" = 33f74b785416223568376951ad2e3af3be1f268d
mkdir "$W/prior" "$W/tmp" "$W/adapters"
git -C "$R" archive "$PUB" tools/research/combined9 tools/research/app5 tools/research/cov4 tools/research/sys1 docs/research/semantic-integrity/convergence1 | tar -x -C "$W/prior"
C="$W/prior/docs/research/semantic-integrity/convergence1"
A="$W/prior/tools/research/app5"
V="$W/prior/tools/research/cov4"
S="$W/prior/tools/research/sys1"
B="$W/prior/tools/research/combined9"
for d in "$C" "$A" "$V" "$S" "$B";do (cd "$d";sha256sum -c SHA256SUMS);done
git clone --no-hardlinks --no-checkout "$R" "$W/work"
cd "$W/work";git checkout --detach "$BASE"
go build -buildvcs=false -pgo=off -o "$W/base-sic" ./cli
git apply --index "$B/prebind.patch"
test "$(git write-tree)" = "$(sed -n '2p' "$B/prebind.txt")"
CPRE=$(head -1 "$B/prebind.txt")
test "$(git hash-object -w -t commit "$B/prebind.commit")" = "$CPRE"
git reset --hard "$CPRE"
git apply --index "$B/binding.patch"
test "$(git write-tree)" = "$CT"
test "$(git hash-object -w -t commit "$B/candidate.commit")" = "$COMB"
git reset --hard "$COMB"
git clone --shared --no-checkout "$W/work" "$W/frozen"
git -C "$W/frozen" checkout --detach "$COMB"
(cd "$W/frozen";go build -buildvcs=false -pgo=off -o "$W/frozen-sic" ./cli)
OLD=61604021d47bc99456a26266ece0d9d804ffe488
test "$(git rev-parse "$OLD^{tree}")" = 6bb65da851e4101eb687f0329e5c894696f5fa95
git checkout --detach "$OLD"
go build -buildvcs=false -pgo=off -o "$W/old-sic" ./cli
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
python3 "$Q/refresh_manifest.py" .
go run ./tools/diagnostic_registry --check
go vet ./...
go build -buildvcs=false -pgo=off -o "$W/sic" ./cli
# Local test-only interpreter path supports Android; no tracked file altered.
cp "$Q/adapters/translate.py" "$W/adapters/"
{ printf '#!%s\n' "$(command -v python3)";tail -n +2 "$Q/adapters/cli-adapt.py"; } > "$W/adapters/cli-adapt.py"
chmod 700 "$W/adapters/cli-adapt.py"
D="$W/adapters/cli-adapt.py"
export TMPDIR="$W/tmp" IX_TMP_PREFIX="$W" IX_SIC="$W/sic" IX_FROZEN="$W/frozen-sic" IX_ADAPT_LOG="$W/adapt.jsonl"
RACE=0
if test "$(go env GOHOSTOS)" = linux && test "$(go env CGO_ENABLED)" = 1;then RACE=1;fi
SIC_RACE=$RACE bash tools/qualify-h7.sh 2>&1 | tee "$W/h7.log"
grep -q "H7_AUTOMATED_PASS revision=$PIN race=$RACE" "$W/h7.log"
python3 - "$W" "$C" "$Q" <<'PY'
import json,pathlib,sys
w,c,p=map(pathlib.Path,sys.argv[1:])
replace={str(w/'work/compiler/convergence_overlay_test.go'):str(c/'convergence_overlay_test.go.in'),str(w/'work/compiler/fresh8_packet_witness_test.go'):str(c/'prior_fresh8_witness_test.go.in'),str(w/'work/compiler/sys1_supplement_test.go'):str(p/'mutants/supplement_test.go.in')}
(w/'overlay.json').write_text(json.dumps({'Replace':replace}))
(w/'frozen-overlay.json').write_text(json.dumps({'Replace':{str(w/'frozen/compiler/grammar9_research_test.go'):str(p/'adapters/frozen-names.go.in')}}))
PY
(cd "$W/frozen";go test -overlay "$W/frozen-overlay.json" -count=1 -v -run '^(TestGrammar9Names|TestGrammar9SacredExtraction)$' ./compiler) | tee "$W/frozen-contextual.log"
TEST='^(TestCONVERGENCE|TestFRESH8Packet(DomainAndOrdinary|GeneratedPairs)|TestAPP5|TestCOV4|TestSYS1|TestCombinedCapability|TestGrammar9)'
FRESH8_ONE_SIDED=1 go test -overlay "$W/overlay.json" -count=1 -v -run "$TEST" ./compiler | tee "$W/focused.log"
grep -q 'GRAMMAR9_PARITY pairs=49 prefixes=886' "$W/focused.log"
if test "$RACE" = 1;then
 FRESH8_ONE_SIDED=1 go test -race -overlay "$W/overlay.json" -count=1 -v -run "$TEST" ./compiler | tee "$W/focused-race.log"
 python3 "$P/convergence-cli.py" "$W/base-sic" "$W/sic" | tee "$W/convergence-cli.log"
else
 python3 "$P/convergence-cli.py" "$W/base-sic" "$W/sic" portable | tee "$W/convergence-cli.log"
fi
python3 "$P/compatibility.py" "$W/base-sic" "$W/old-sic" "$W/sic" | tee "$W/compatibility.log"
python3 "$P/terminal.py" "$W/old-sic" "$W/sic" "$P/monitor.sic" | tee "$W/terminal.log"
python3 "$C/schedule_oracle.py" | tee "$W/convergence-schedule.log"
python3 "$C/prior_cli.py" "$W/base-sic" "$W/sic" | tee "$W/fresh8-prior-cli.log"
python3 "$A/oracle.py" "$D" "$W/base-sic" "$PWD" | tee "$W/app5-oracle.log"
cmp "$A/evidence/cli-oracle.log" "$W/app5-oracle.log"
python3 "$V/cli.py" "$W/sic" "$V/mixed.sic" | tee "$W/cov4-cli.log"
python3 "$S/oracle.py" "$D" "$W/base-sic" "$W/cli-oracle" | tee "$W/sys1-oracle.log"
cmp "$W/cli-oracle/rows.jsonl" "$S/evidence/cli-rows.jsonl"
python3 "$S/route_controls.py" "$D" "$W/base-sic" "$PWD" "$W/route-controls" | tee "$W/sys1-route.log"
python3 "$S/full_octet.py" "$D" "$W/full-octet.sic" | tee "$W/sys1-full-octet.log"
python3 "$Q/cross-routes.py" "$D" "$W/base-sic" "$PWD" "$C/monitor.sic" | tee "$W/cross-routes.log"
python3 "$Q/adapters/alias-check.py" "$W/frozen-sic" "$W/sic" | tee "$W/alias-check.log"
python3 "$Q/adapters/aic_bytes.py" "$W/sic" | tee "$W/sys1-aic-static.log"
python3 "$Q/adapters/qualify-aic.py" "$W/sic" "$PWD" "$W/aic" | tee "$W/aic.log"
python3 "$Q/adapters/verify-parity.py" "$B/evidence/process-rows.jsonl" "$W/aic/process-rows.jsonl" | tee "$W/aic-parity.log"
python3 "$Q/adapters/verify-prior.py" "$W/prior" "$W/aic/process-rows.jsonl" | tee "$W/aic-all-prior.log"
python3 "$P/verify-ix.py" "$Q/evidence/process-rows.jsonl" "$W/aic/process-rows.jsonl"
if python3 -c 'import jsonschema';then python3 "$A/validate-schemas.py" "$W/aic/process-rows.jsonl" "$PWD" | tee "$W/schema.log";else echo SCHEMA_VALIDATOR_UNAVAILABLE;fi
python3 "$A/aic_no_exec.py" "$W/sic" | tee "$W/app5-noexec.log"
python3 "$C/aic_nonexecution.py" "$W/sic" | tee "$W/convergence-noexec.log"
python3 - "$W/adapt.jsonl" <<'PY'
import sys,json
r=[json.loads(l) for l in open(sys.argv[1])]
assert not any(x['reference_match'] is False for x in r)
assert len(r)==148 and sum(x['reference_match'] is True for x in r)==138
print('IX_ADAPTER_PARITY',len(r),sum(x['reference_match'] is True for x in r))
PY
if test "$RACE" = 1;then
 python3 "$Q/mutants/app5.py" "$PWD" "$W/mutants-app5" | tee "$W/mutations-app5.log"
 python3 "$Q/mutants/sys1.py" "$PWD" "$W/mutants-sys1" | tee "$W/mutations-sys1.log"
 python3 "$V/mutations.py" "$PWD" "$W/mutants-cov4" | tee "$W/mutations-cov4.log"
 python3 "$P/convergence-mutants.py" "$PWD" "$W/mutants-convergence" | tee "$W/mutations-convergence.log"
else
 echo NON_LINUX_RACE_MUTANTS_AND_PROCESS_FAULTS_NOT_RUN
fi
test -z "$(git status --porcelain)"
test "$(git rev-parse HEAD^{tree})" = "$TREE"
sha256sum "$W/sic" "$W/aic/process-rows.jsonl"
echo INTEGRATION9_REPAIR_REPRODUCTION_PASS
