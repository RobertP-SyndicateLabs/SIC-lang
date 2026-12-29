#!/usr/bin/env bash
set -euo pipefail
umask 077
here=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "$1" && pwd)
out="$2"
base=4d7748b59a3b36973155a69b9e769979c104ae1c
test "$(git -C "$repo" rev-parse "$base^{tree}")" = 081c3091acdfac0df599c51605bf41e133902e7b
test "$(go env GOVERSION)" = go1.26.4
(cd "$here"; sha256sum -c SHA256SUMS)
mkdir "$out"; out=$(cd "$out" && pwd)
mkdir "$out/src"
git -C "$repo" archive "$base" | tar -xf - -C "$out/src"
test ! -e "$out/src/compiler/conf2_test.go"
cp "$here/conf2_test.go" "$out/src/compiler/"
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOENV=off
export GOCACHE="$out/cache" GOPATH="$out/gopath"
(cd "$out/src"; go test ./compiler -run '^TestCONF2Proof$' -count=1 -v) | tee "$out/focused.log"
grep -o 'CONF2_PROOF .*' "$out/focused.log" > "$out/summary.txt"
cmp "$out/summary.txt" "$here/evidence/summary.txt"
(cd "$out/src"; go test ./... -count=1; go vet ./...)
if test "$(go env GOOS)" = linux; then
 (cd "$out/src"; go test -race ./compiler -run '^TestCONF2Proof$' -count=1 -v)
else echo RACE_NOT_RUN; fi
echo CONF2_PROOF_ONLY_REPRODUCTION_PASS
