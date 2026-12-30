#!/usr/bin/env bash
# Physical Android ARM64 correctness-only replay of the maintained Go witness.
set -euo pipefail
test "$#" -eq 2
here=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "$1" && pwd)
test ! -e "$2";mkdir "$2";out=$(cd "$2" && pwd)
case "$out/" in "$repo/"*)exit 2;;esac
(cd "$here";sha256sum -c SHA256SUMS)
base=540cd017fc7090c27f6e1944537b5027230982f7
tree=706d4c36c212d0002a614fd42e2e71036c7d95f9
test "$(git -C "$repo" rev-parse "$base^{tree}")" = "$tree"
mkdir "$out/src" "$out/evidence"
git -C "$repo" archive "$base" | tar xf - -C "$out/src"
(cd "$out/src";git init -q;git add -f .;test "$(git write-tree)" = "$tree")
cp "$here/fv1i_test.go.in" "$out/src/compiler/fv1i_test.go"
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOENV=off GOMAXPROCS=2 GOCACHE="$out/cache" GOPATH="$out/gopath"
test "$(go env GOVERSION)" = go1.26.4
test "$(go env GOHOSTOS)/$(go env GOHOSTARCH)" = android/arm64
e="$out/evidence";export FV1I_RECORDS="$e/records.jsonl" FV1I_OUTCOMES="$e/outcomes.jsonl"
(cd "$out/src";go test -buildvcs=false -pgo=off -count=1 -run '^TestFV1iWitness$' -v ./compiler | tee "$e/go.log")
python3 "$here/check.py" "$e" | tee "$e/python.log"
(cd "$out/src";go vet ./...;go build -buildvcs=false -pgo=off -o "$e/sic" ./cli)
python3 "$here/cli.py" "$e/sic" "$e"
(cd "$e";grep -E '  (records.jsonl|outcomes.jsonl|model-input.tsv|Specs.lean|cli.jsonl)$' "$here/evidence/DECODED.sha256" | sha256sum -c -)
echo LEAN_AND_RACE_NOT_RUN_ON_ANDROID
echo FV1I_FOLD_CORRECTNESS_PASS
