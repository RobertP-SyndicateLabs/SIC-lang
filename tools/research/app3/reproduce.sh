#!/usr/bin/env bash
set -Eeuo pipefail
umask 077
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off
test "$#" -eq 2
repo=$(cd "$1" && pwd)
out="$2"
mkdir -p "$out"
out=$(cd "$out" && pwd)
here=$(cd "$(dirname "$0")" && pwd)
base=f9963d434850457e7fa5917676a0bee28cb27471
base_tree=061be9dad4c4bc05a8d6c5d84186b3197f8ff57e
tree=1c1fd3c22a30b270844483cb2a1fcdd8069178ac
test "$(go env GOVERSION)" = go1.26.4
test "$(cat "$here/candidate-tree.txt")" = "$tree"
(cd "$here"; sha256sum -c SHA256SUMS)
test "$(git -C "$repo" rev-parse "$base^{tree}")" = "$base_tree"
test ! -e "$out/work"
git clone -q --no-hardlinks "$repo" "$out/work"
cd "$out/work"
git checkout --detach "$base"
git apply --index "$here/APP3.patch"
test "$(git write-tree)" = "$tree"
git diff --cached --name-only > "$out/CHANGED_PATHS"
cmp "$out/CHANGED_PATHS" "$here/CHANGED_PATHS"
git -c user.name="Research reproduction" -c user.email=local-reproduction@example.invalid commit -m 'APP.3 isolated reproduction'
test "$(git rev-parse HEAD^{tree})" = "$tree"
test -z "$(git status --porcelain)"
python3 "$here/normalize.py" "$here/catalog.csv" > "$out/catalog.jsonl"
cmp "$out/catalog.jsonl" "$here/catalog.jsonl"
go build -o "$out/sic" ./cli
go test -count=1 -v -run '^(TestAPP3|TestMetadataResourceContinuationSuccess)' ./compiler | tee "$out/focused.log"
grep -q 'APP3_COLLECTION_PREFIX COLLECTION_COUNT charges=2 polls=4' "$out/focused.log"
grep -q 'APP3_COLLECTION_PREFIX COLLECTION_KEYS charges=2 polls=7' "$out/focused.log"
grep -q 'APP3_COLLECTION_PREFIX COLLECTION_MERGE charges=3 polls=10' "$out/focused.log"
python3 "$here/qualify.py" "$out/sic" "$out/work" "$here" > "$out/cli.jsonl"
cmp "$out/cli.jsonl" "$here/evidence/cli.jsonl"
cp "$here/stats.go.in" "$out/stats.go"
go run "$out/stats.go" examples/seismic_catalog_audit.sic "$out/catalog.jsonl" > "$out/api.txt"
cmp "$out/api.txt" "$here/evidence/api.txt"
python3 "$here/negative.py" "$out/work" > "$out/negative.log"
cmp "$out/negative.log" "$here/evidence/negative.log"
python3 "$here/poll_negative.py" "$out/work" > "$out/poll-negative.log"
cmp "$out/poll-negative.log" "$here/evidence/poll-negative.log"
"$out/sic" run "$here/uppercase.sic" > "$out/uppercase.txt"
cmp "$out/uppercase.txt" "$here/evidence/uppercase.txt"
if test "$(go env GOHOSTOS)" = linux; then
  SIC_RACE=1 bash tools/qualify-h7.sh | tee "$out/h7.log"
  grep -q 'H7_AUTOMATED_PASS.*race=1' "$out/h7.log"
else
  SIC_RACE=0 bash tools/qualify-h7.sh | tee "$out/h7.log"
  grep -q 'H7_AUTOMATED_PASS.*race=0' "$out/h7.log"
  echo NON_LINUX_RACE_NOT_RUN
fi
test "$(git rev-parse HEAD^{tree})" = "$tree"
test -z "$(git status --porcelain)"
echo APP3_REPRODUCTION_PASS
