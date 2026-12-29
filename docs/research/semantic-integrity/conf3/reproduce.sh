#!/usr/bin/env bash
set -euo pipefail
umask 077
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOMAXPROCS=2
root=$(cd "$(dirname "$0")";pwd);repo=$(cd "$1";pwd);mkdir "$2";out=$(cd "$2";pwd)
base=b7e080f0e00a842ed3f044d5045fb80a47498fb8
test "$(go env GOVERSION)" = go1.26.4
test "$(git -C "$repo" rev-parse "$base^{tree}")" = bacfb164c2b359230796e18a3aff9630d65ecaa2
(cd "$root";sha256sum -c SHA256SUMS)
mkdir "$out/work";git -C "$repo" archive "$base" | tar -xf - -C "$out/work"
cd "$out/work";go test -p 2 ./... -count=1;go vet -p 2 ./...
cp "$root/"*_test.go compiler/;python3 "$root/instrument.py"
go test -p 2 ./compiler -run '^TestCONF(2|3)' -count=1 -v | tee "$out/focused.log"
grep -o 'CONF3_.*' "$out/focused.log" > "$out/summary.txt"
cmp "$out/summary.txt" "$root/evidence/summary.txt"
if test "$(go env GOOS)" = linux;then go test -p 2 -race ./compiler -run '^TestCONF3' -count=1;else echo RACE_NOT_RUN;fi
cp compiler/conf3_test.go "$out/good.go"
for fault in stale replay;do cp "$out/good.go" compiler/conf3_test.go;python3 "$root/negative.py" "$fault";case "$fault" in stale) target=Generation;;replay) target=SingleConsume;;esac
if go test -p 2 ./compiler -run "^TestCONF3${target}$" -count=1 > "$out/negative-$fault.log" 2>&1;then echo NEGATIVE_SURVIVED "$fault";exit 1;fi
grep -q -- "--- FAIL: TestCONF3${target}" "$out/negative-$fault.log";echo NEGATIVE_CAUGHT "$fault"
done
cp "$out/good.go" compiler/conf3_test.go;go test -p 2 ./compiler -run '^TestCONF3' -count=1
echo CONF3_REPRODUCED
