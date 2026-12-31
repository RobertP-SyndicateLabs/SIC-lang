#!/usr/bin/env bash
set -euo pipefail
test "$#" = 2
SOURCE="$(cd "$1"; pwd)"
OUT="$2"
test ! -e "$OUT"
mkdir -p "$OUT"
OUT="$(cd "$OUT";pwd)"
H="$(cd "$(dirname "$0")";pwd)"
(cd "$H"; sha256sum -c SHA256SUMS)
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off
export GIT_AUTHOR_NAME='Syndicate Labs' GIT_AUTHOR_EMAIL='wes@local'
export GIT_COMMITTER_NAME="$GIT_AUTHOR_NAME" GIT_COMMITTER_EMAIL="$GIT_AUTHOR_EMAIL"
BASE=00141f30c62c8296606b12af1a67ad30ace3f3a6
BASE_TREE=74dce856804b7e7d916855a3ef7adc803350f65b
PRE=05626f7c4bec7266350135aba25d697fe5164252
PRE_TREE=006d11544464a2054394816516f994c1b08cdad3
PIN=e08ede2312c6e9ec75f4db4a9df275a645a984fc
TREE=66c2987d1c2524598acb230fc1810d02aaeeef14
test "$(go env GOVERSION)" = go1.26.4
go version; go env GOOS GOARCH CGO_ENABLED; python3 --version
git clone --no-hardlinks "$SOURCE" "$OUT/base"
git -C "$OUT/base" checkout --detach "$BASE"
test "$(git -C "$OUT/base" rev-parse HEAD^{tree})" = "$BASE_TREE"
git clone --no-hardlinks "$OUT/base" "$OUT/candidate"
cd "$OUT/candidate"
git checkout --detach "$BASE"
git apply --index "$H/prebind.patch"
test "$(git write-tree)" = "$PRE_TREE"
GIT_AUTHOR_DATE=2026-12-31T16:00:00Z GIT_COMMITTER_DATE=2026-12-31T16:00:00Z git -c core.hooksPath=/dev/null -c commit.gpgsign=false commit -m "FRESH.8 research: preserve accounting in one-sided observation decisions"
test "$(git rev-parse HEAD)" = "$PRE"
git apply --index "$H/binding.patch"
test "$(git write-tree)" = "$TREE"
GIT_AUTHOR_DATE=2026-12-31T16:00:01Z GIT_COMMITTER_DATE=2026-12-31T16:00:01Z git -c core.hooksPath=/dev/null -c commit.gpgsign=false commit -m "FRESH.8 research: rebind static capability and diagnostic authority"
test "$(git rev-parse HEAD)" = "$PIN"
python3 "$H/refresh_manifest.py" .
go run ./tools/diagnostic_registry --check
go test -count=1 -v -run '^TestFRESH8' ./compiler 2>&1 | tee "$OUT/focused.log"
if test "$(go env GOHOSTOS)" = linux; then
 SIC_RACE=1 bash tools/qualify-h7.sh 2>&1 | tee "$OUT/h7.log"
 python3 "$H/mutations.py" "$PWD" "$OUT/mutants" | tee "$OUT/mutations.log"
else
 SIC_RACE=0 bash tools/qualify-h7.sh 2>&1 | tee "$OUT/h7.log"
 echo NON_LINUX_RACE_AND_MUTANTS_NOT_RUN
fi
go vet ./...
go build -buildvcs=false -pgo=off -o "$OUT/sic" ./cli
(cd "$OUT/base"; go build -buildvcs=false -pgo=off -o "$OUT/base-sic" ./cli)
cp "$H/witness_test.go.in" "$OUT/witness_test.go"
python3 - "$OUT" <<'PY'
import json,pathlib,sys
p=pathlib.Path(sys.argv[1]).resolve()
for n in ("base","candidate"):
    (p/(n+"-overlay.json")).write_text(json.dumps({"Replace":{str(p/n/"compiler/fresh8_packet_witness_test.go"):str(p/"witness_test.go")}}))
PY
(cd "$OUT/base"; go test -overlay "$OUT/base-overlay.json" -count=1 -v -run '^TestFRESH8PacketWitness$' ./compiler) >"$OUT/base-witness.log"
FRESH8_ONE_SIDED=1 go test -overlay "$OUT/candidate-overlay.json" -count=1 -v -run '^TestFRESH8PacketWitness$' ./compiler >"$OUT/candidate-witness.log"
python3 "$H/oracle.py" "$OUT/base-witness.log" "$OUT/candidate-witness.log"
go test -overlay "$OUT/candidate-overlay.json" -count=1 -v -run '^TestFRESH8Packet(DomainAndOrdinary|GeneratedPairs)$' ./compiler
if test "$(go env GOHOSTOS)" = linux; then
 FRESH8_ONE_SIDED=1 go test -race -overlay "$OUT/candidate-overlay.json" -count=1 -v -run '^TestFRESH8Packet(Witness|DomainAndOrdinary|GeneratedPairs)$' ./compiler >"$OUT/packet-race.log"
 python3 "$H/oracle.py" "$OUT/base-witness.log" "$OUT/packet-race.log"
 grep FRESH8_PACKET_DOMAIN_PASS "$OUT/packet-race.log"
 grep FRESH8_PACKET_GENERATED_PAIRS_PASS "$OUT/packet-race.log"
fi
python3 "$H/cli.py" "$OUT/base-sic" "$OUT/sic"
python3 "$H/qualify-aic.py" "$OUT/base-sic" "$OUT/base" "$OUT/base-aic"
python3 "$H/qualify-aic.py" "$OUT/sic" "$PWD" "$OUT/aic"
python3 "$H/compare-aic.py" "$OUT/base-aic/process-rows.jsonl" "$OUT/aic/process-rows.jsonl"
cmp "$H/evidence/aic/process-rows.jsonl" "$OUT/aic/process-rows.jsonl"
if python3 -c 'import jsonschema'; then
 python3 "$H/validate-schemas.py" "$OUT/aic/process-rows.jsonl" "$PWD"
else
 echo SCHEMA_VALIDATOR_UNAVAILABLE
fi
test -z "$(git status --porcelain)"
test -z "$(git -C "$OUT/base" status --porcelain)"
sha256sum "$OUT/sic" "$OUT/aic/process-rows.jsonl"
echo FRESH8_REPRODUCTION_PASS
