#!/usr/bin/env bash
set -Eeuo pipefail
umask 077
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off
repo="$(realpath "$1")"
out="$(realpath -m "$2")"
here="$(cd "$(dirname "$0")"; pwd)"
BASE=540cd017fc7090c27f6e1944537b5027230982f7
BASE_TREE=706d4c36c212d0002a614fd42e2e71036c7d95f9
test ! -e "$out"
test "$(git -C "$repo" rev-parse "$BASE^{tree}")" = "$BASE_TREE"
(cd "$here"; sha256sum -c SHA256SUMS)
mkdir -p "$out"
git clone --no-hardlinks --no-checkout "$repo" "$out/work"
cd "$out/work"
git checkout --detach "$BASE"
git apply --index "$here/FRESH7-prebind.patch"
read -r PREBIND PRETREE < "$here/prebind.txt"
test "$(git write-tree)" = "$PRETREE"
export GIT_AUTHOR_NAME='SIC research' GIT_AUTHOR_EMAIL='research@example.invalid'
export GIT_COMMITTER_NAME='SIC research' GIT_COMMITTER_EMAIL='research@example.invalid'
export GIT_AUTHOR_DATE='2026-12-30T23:00:00Z' GIT_COMMITTER_DATE='2026-12-30T23:00:00Z'
test "$(printf '%s\n' 'FRESH.7 runtime and grammar before AIC rebinding' | git commit-tree "$PRETREE" -p "$BASE")" = "$PREBIND"
git reset --hard "$BASE"
git apply --index "$here/FRESH7.patch"
TREE="$(cat "$here/candidate-tree.txt")"
PIN="$(cat "$here/candidate-commit.txt")"
test "$(git write-tree)" = "$TREE"
export GIT_AUTHOR_DATE='2026-12-30T23:01:00Z' GIT_COMMITTER_DATE='2026-12-30T23:01:00Z'
test "$(printf '%s\n' 'FRESH.7 isolated renewal preview candidate' | git commit-tree "$TREE" -p "$BASE")" = "$PIN"
git checkout --detach "$PIN"
test -z "$(git status --porcelain)"
test "$(go env GOVERSION)" = go1.26.4
go version
go env GOHOSTOS GOHOSTARCH CGO_ENABLED
python3 --version
go test -count=1 -v -run '^TestFRESH7' ./compiler 2>&1 | tee "$out/focused.log"
python3 "$here/oracle.py" "$out/focused.log" | tee "$out/oracle.log"
python3 "$here/supplemental.py" "$PWD" 2>&1 | tee "$out/supplemental.log"
if test "$(go env GOHOSTOS)" = linux; then
    go test -race -count=1 -v -run '^TestFRESH7' ./compiler 2>&1 | tee "$out/focused-race.log"
    python3 "$here/oracle.py" "$out/focused-race.log" | tee "$out/oracle-race.log"
    SIC_RACE=1 bash tools/qualify-h7.sh 2>&1 | tee "$out/h7.log"
    python3 "$here/mutations.py" "$PWD" "$out/mutants" | tee "$out/mutations.log"
else
    SIC_RACE=0 bash tools/qualify-h7.sh 2>&1 | tee "$out/h7.log"
    echo NON_LINUX_RACE_AND_MUTANTS_NOT_RUN
fi
go vet ./...
go build -buildvcs=false -pgo=off -o "$out/sic" ./cli
python3 "$here/qualify-aic.py" "$out/sic" "$PWD" "$out/aic" | tee "$out/aic.log"
python3 "$here/historical-aic.py" "$here/aic-historical-reference.jsonl" "$out/aic/process-rows.jsonl" | tee "$out/aic-historical.log"
printf '%s  %s\n' fc5f4238659b9d81f43b84d85fd37acd550321c21c85e480e5cd95e9d5f9bd93 "$out/aic/process-rows.jsonl" | sha256sum -c -
if python3 -c 'import jsonschema' 2>/dev/null; then
    python3 "$here/validate-schemas.py" "$out/aic/process-rows.jsonl" "$PWD" | tee "$out/aic-schema.log"
else
    echo SCHEMA_VALIDATOR_UNAVAILABLE
fi
test -z "$(git status --porcelain)"
test "$(git rev-parse HEAD^{tree})" = "$TREE"
echo FRESH7_REPRODUCTION_PASS
