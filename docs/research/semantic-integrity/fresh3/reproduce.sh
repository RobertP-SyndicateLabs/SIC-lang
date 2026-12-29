#!/usr/bin/env bash
set -euo pipefail
umask 077
root=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "$1" && pwd)
mkdir "$2"; out=$(cd "$2" && pwd)
base=b7e080f0e00a842ed3f044d5045fb80a47498fb8
test "$(git -C "$repo" rev-parse "$base^{tree}")" = bacfb164c2b359230796e18a3aff9630d65ecaa2
test "$(go env GOVERSION)" = go1.26.4
(cd "$root";sha256sum -c SHA256SUMS)
mkdir "$out/work"
git -C "$repo" archive "$base" | tar -xf - -C "$out/work"
cp "$root/fresh3_shadow_test.go.in" "$out/work/compiler/fresh3_shadow_test.go"
gofmt -w "$out/work/compiler/fresh3_shadow_test.go"
export GOMAXPROCS=2
export GOCACHE="$out/cache" GOPATH="$out/gopath" GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOENV=off
cd "$out/work"
go test -p 2 ./compiler -run '^TestFresh3' -count=1 -v | tee "$out/focused.log"
go test -p 2 ./... -count=1 | tee "$out/full.log"
go vet -p 2 ./...
if test "$(go env GOOS)" = linux; then go test -p 2 -race ./compiler -run '^TestFresh3|^TestMetadata.*Generation' -count=1 | tee "$out/race.log"; else echo RACE_NOT_RUN;fi
python3 "$root/model.py" | tee "$out/model.log"
cp compiler/fresh3_shadow_test.go "$out/good.go"
for mode in retired alias worker digest pc value dependency history; do
 cp "$out/good.go" compiler/fresh3_shadow_test.go
 case "$mode" in
 retired) sed -i 's/ || a.retired//' compiler/fresh3_shadow_test.go;;
 alias) sed -i 's/ || a.alias//' compiler/fresh3_shadow_test.go;;
 worker) sed -i 's/a.worker || //' compiler/fresh3_shadow_test.go;;
 pc) sed -i 's/ || o.pc != 2//' compiler/fresh3_shadow_test.go;;
 value) sed -i 's/ || n.String() != "12"//' compiler/fresh3_shadow_test.go; sed -i 's/n, ok := entry.canonical.asInteger()/_, ok := entry.canonical.asInteger()/' compiler/fresh3_shadow_test.go;;
 dependency) sed -i 's/entry.canonical.observation != nil/false/' compiler/fresh3_shadow_test.go;;
 history) sed -i 's/ || e.observation != o.history//' compiler/fresh3_shadow_test.go;;
 digest) sed -i 's/c.digest != sha256.Sum256(\[\]byte(o.source)) || //' compiler/fresh3_shadow_test.go;;
 esac
 if go test -p 2 ./compiler -run '^TestFresh3(StateModel|Certificate|ActualStoreAndControl)$' -count=1 > "$out/negative-$mode.log" 2>&1; then echo SURVIVED "$mode"; exit 1;fi
 grep -q -- '--- FAIL: TestFresh3' "$out/negative-$mode.log"
 echo NEGATIVE_CAUGHT "$mode"
done
cp "$out/good.go" compiler/fresh3_shadow_test.go
go test -p 2 ./compiler -run '^TestFresh3(StateModel|Certificate|ActualStoreAndControl)$' -count=1
echo FRESH3_SHADOW_QUALIFICATION_PASS
