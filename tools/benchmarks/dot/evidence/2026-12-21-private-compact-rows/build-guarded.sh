#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=4
d="$(cd "$(dirname "$0")" && pwd)"
first="$(cd "$1" && pwd)"
second="$(cd "$2" && pwd)"
for file in base.test base-cli layout.test layout-cli fixtures.json; do
    ln -s "$first/$file" "$second/$file"
done
ln -s "$first/base-src" "$second/base-src"
ln -s "$first/layout-src" "$second/layout-src"
cp -a "$first/private-src" "$second/private-src"
python3 -B -O "$d/guard.py" "$second/private-src"
cd "$second/private-src"
go test -pgo=off -buildvcs=false -c -o "$second/private.test" ./compiler
go build -pgo=off -buildvcs=false -o "$second/private-cli" ./cli
