#!/usr/bin/env bash
set -euo pipefail
umask 077
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOMAXPROCS=2
test "$#" -eq 3
R=$(cd "$1"; pwd)
PIN=$2
O=$(realpath -m "$3")
H=$(cd "$(dirname "$0")"; pwd)
BASE=540cd017fc7090c27f6e1944537b5027230982f7
OLD=b8cae96293d824d17b274dae8060b0c668a4b999
TREE=74dce856804b7e7d916855a3ef7adc803350f65b
RESEARCH=661f69044af23adbce6ae0a46e6d290f61efbc86
test "$(go env GOVERSION)" = go1.26.4
test "$(go env GOHOSTOS)/$(go env GOHOSTARCH)" = android/arm64
test ! -e "$O"
mkdir "$O"
(cd "$H"; sha256sum -c SHA256SUMS)
test "$(git -C "$R" rev-parse "$PIN^{tree}")" = "$TREE"
test "$(git -C "$R" rev-parse "$PIN^")" = "$OLD"
git -C "$R" diff --name-status "$OLD" "$PIN" | cmp - "$H/CHANGED_PATHS"
git -C "$R" diff --name-status "$BASE" "$PIN" | cmp - "$H/COMBINED_PATHS"
git -C "$R" archive "$RESEARCH" docs/research/semantic-integrity/fresh7 tools/research/app4 | tar xf - -C "$O"
F="$O/docs/research/semantic-integrity/fresh7"
A="$O/tools/research/app4"
(cd "$F"; sha256sum -c SHA256SUMS)
(cd "$A"; sha256sum -c SHA256SUMS)
for role in main old candidate; do
  case "$role" in main) C=$BASE;; old) C=$OLD;; candidate) C=$PIN;; esac
  git clone --no-hardlinks --no-checkout "$R" "$O/$role"
  git -C "$O/$role" checkout --detach "$C"
done
for role in main old; do
  cp "$O/candidate/compiler/renewal_context_compat_test.go" "$O/$role/compiler/"
done
(cd "$O/main"; go test -count=1 -v -run '^TestRenewalContextualMutationCompatibility$' ./compiler) > "$O/main.log" 2>&1
test "$(grep -c '    --- PASS: TestRenewalContextualMutationCompatibility/' "$O/main.log")" = 144
if (cd "$O/old"; go test -count=1 -v -run '^TestRenewalContextualMutationCompatibility$' ./compiler) > "$O/old.log" 2>&1; then
  echo "old candidate unexpectedly passed"; exit 1
fi
test "$(grep -c 'expected OBSERVATIONS after RENEWING' "$O/old.log")" = 144
echo CONTEXTUAL_OLD_REGRESSION_REPRODUCED_144
cd "$O/candidate"
go test -count=1 -v -run '^TestRenewalContextualMutationCompatibility$' ./compiler | tee "$O/contextual.log"
test "$(grep -c '    --- PASS: TestRenewalContextualMutationCompatibility/' "$O/contextual.log")" = 144
go test -count=1 -v -run '^TestFRESH7' ./compiler | tee "$O/focused.log"
python3 "$F/oracle.py" "$O/focused.log"
python3 "$F/supplemental.py" "$PWD"
SIC_RACE=0 bash tools/qualify-h7.sh | tee "$O/h7.log"
grep -q "H7_AUTOMATED_PASS revision=$PIN race=0" "$O/h7.log"
go vet ./...
go build -buildvcs=false -pgo=off -o "$O/sic" ./cli
python3 "$F/qualify-aic.py" "$O/sic" "$PWD" "$O/aic"
python3 "$H/cli.py" "$O/sic"
python3 "$F/historical-aic.py" "$F/aic-historical-reference.jsonl" "$O/aic/process-rows.jsonl"
printf '%s  %s\n' "$(cat "$H/aic-sha256.txt")" "$O/aic/process-rows.jsonl" | sha256sum -c -
if python3 -c 'import jsonschema' 2>/dev/null; then
  python3 "$F/validate-schemas.py" "$O/aic/process-rows.jsonl" "$PWD"
else echo SCHEMA_VALIDATOR_UNAVAILABLE; fi
test -z "$(git status --porcelain)"
# Rebind only the original APP.4 harness's two input identities; its original
# evidence stays historical. The full replay executes on the corrected tree.
printf '%s\n' "$TREE" > "$A/candidate-tree.txt"
sha256sum "$H/corrected-full.patch" | cut -d' ' -f1 > "$A/fresh7-patch-sha256.txt"
(cd "$A"; find . -type f ! -name SHA256SUMS -print0 | sort -z | xargs -0 sha256sum > SHA256SUMS)
bash "$A/fold.sh" "$R" "$H/corrected-full.patch" "$O/app4" | tee "$O/app4.log"
grep -qx APP4_FOLD_CORRECTNESS_PASS "$O/app4.log"
test "$(git -C "$O/app4/work" write-tree)" = "$TREE"
sha256sum "$O/sic" "$O/app4/sic"
echo NON_LINUX_RACE_NOT_RUN
echo SIC_VIII_CONTEXTUAL_FOLD_CORRECTNESS_PASS
