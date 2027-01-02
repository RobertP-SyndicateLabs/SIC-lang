#!/usr/bin/env bash
set -euo pipefail
umask 077
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOMAXPROCS=2 PYTHONDONTWRITEBYTECODE=1
P="$(cd "$(dirname "$0")";pwd)";R="$(cd "$1";pwd)"
test ! -e "$2"
(cd "$P";sha256sum -c SHA256SUMS)
bash "$P/prepare.sh" "$R" "$2"
W="$(cd "$2";pwd)";cd "$W/work"
PIN=$(head -1 "$P/candidate.txt");TREE=$(sed -n '2p' "$P/candidate.txt")
mkdir "$W/evidence" "$W/tmp"
export TMPDIR="$W/tmp"
go version;go env GOHOSTOS GOHOSTARCH CGO_ENABLED;python3 --version
python3 "$P/refresh_manifest.py" "$PWD"
go run ./tools/diagnostic_registry --check
go vet ./...
go test ./compiler -count=1 -v -run '^TestAPP6' | tee "$W/evidence/focused.log"
RACE=0
if test "$(go env GOHOSTOS)" = linux && test "$(go env CGO_ENABLED)" = 1;then RACE=1;fi
SIC_RACE=$RACE bash tools/qualify-h7.sh 2>&1 | tee "$W/evidence/h7.log"
grep -q "H68_QUALIFICATION_PASS commit=$PIN race=$RACE" "$W/evidence/h7.log"
grep -q "H7_AUTOMATED_PASS revision=$PIN race=$RACE" "$W/evidence/h7.log"
if [ "$RACE" = 1 ];then
  go test -race ./compiler -count=1 -v -run '^TestAPP6' | tee "$W/evidence/focused-race.log"
  python3 "$P/mutations.py" "$PWD" "$W/mutant-work" | tee "$W/evidence/mutations.log"
  grep -Fxq 'APP6_MUTATION_PASS 9' "$W/evidence/mutations.log"
else
  echo NON_LINUX_RACE_AND_MUTANTS_NOT_RUN
fi
python3 "$P/oracle.py" "$W/sic" "$W/base-sic" "$PWD" "$P" "$W/evidence" | tee "$W/evidence/oracle.log"
cmp "$P/evidence/oracle.log" "$W/evidence/oracle.log"
cmp "$P/evidence/catalog-output.json" "$W/evidence/catalog-output.json"
python3 "$P/route-controls.py" "$W/sic" "$P" "$W/evidence" | tee "$W/evidence/routes.log"
cmp "$P/evidence/routes.log" "$W/evidence/routes.log"
python3 "$P/aic-prior/qualify-aic.py" "$W/sic" "$PWD" "$W/evidence/aic-prior" | tee "$W/evidence/aic-prior.log"
python3 "$P/aic-prior/verify-ix.py" "$P/aic-prior/reference.jsonl" "$W/evidence/aic-prior/process-rows.jsonl" | tee "$W/evidence/aic-parity.log"
cmp "$P/evidence/aic-prior/process-rows.jsonl" "$W/evidence/aic-prior/process-rows.jsonl"
python3 "$P/aic-new.py" "$W/sic" "$PWD" "$W/evidence/aic-new" | tee "$W/evidence/aic-new.log"
cmp "$P/evidence/aic-new/new-process-rows.jsonl" "$W/evidence/aic-new/new-process-rows.jsonl"
test -z "$(git status --porcelain)"
test "$(git rev-parse HEAD^{tree})" = "$TREE"
sha256sum "$W/sic" "$W/evidence/catalog-output.json" "$W/evidence/aic-prior/process-rows.jsonl" "$W/evidence/aic-new/new-process-rows.jsonl"
echo APP6_REPRODUCTION_PASS
