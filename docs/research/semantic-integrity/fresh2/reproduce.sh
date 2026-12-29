#!/usr/bin/env bash
set -euo pipefail
umask 077
root=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "$1" && pwd)
mkdir "$2"; out=$(cd "$2" && pwd)
base=4d7748b59a3b36973155a69b9e769979c104ae1c
test "$(git -C "$repo" rev-parse "$base^{tree}")" = 081c3091acdfac0df599c51605bf41e133902e7b
test "$(go env GOVERSION)" = go1.26.4
(cd "$root";sha256sum -c SHA256SUMS)
mkdir "$out/work"
git -C "$repo" archive "$base" | tar -xf - -C "$out/work"
cp "$root/fresh2_shadow_test.go.in" "$out/work/compiler/fresh2_shadow_test.go"
export GOCACHE="$out/cache" GOPATH="$out/gopath" GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOENV=off
cd "$out/work"
go test ./compiler -run '^TestFresh2' -count=1 -v | tee "$out/focused.log"
go test ./... -count=1 | tee "$out/full.log"
go vet ./...
if test "$(go env GOOS)" = linux; then go test -race ./compiler -run '^TestFresh2|^TestMetadata.*Generation' -count=1 | tee "$out/race.log"; else echo RACE_NOT_RUN;fi
python3 "$root/model.py" | tee "$out/model.log"
cp compiler/fresh2_shadow_test.go "$out/good.go"
for mode in retired alias worker digest; do
 cp "$out/good.go" compiler/fresh2_shadow_test.go
 case "$mode" in
 retired) sed -i 's/ || a.retired//' compiler/fresh2_shadow_test.go;;
 alias) sed -i 's/ || a.alias//' compiler/fresh2_shadow_test.go;;
 worker) sed -i 's/a.worker || //' compiler/fresh2_shadow_test.go;;
 digest) sed -i 's/c.digest != sha256.Sum256(\[\]byte(o.source)) || //' compiler/fresh2_shadow_test.go;;
 esac
 if go test ./compiler -run '^TestFresh2(StateModel|Certificate)$' -count=1 > "$out/negative-$mode.log" 2>&1; then echo SURVIVED "$mode"; exit 1;fi
 grep -q -- '--- FAIL: TestFresh2' "$out/negative-$mode.log"
 echo NEGATIVE_CAUGHT "$mode"
done
cp "$out/good.go" compiler/fresh2_shadow_test.go
go test ./compiler -run '^TestFresh2(StateModel|Certificate)$' -count=1
echo FRESH2_SHADOW_QUALIFICATION_PASS
