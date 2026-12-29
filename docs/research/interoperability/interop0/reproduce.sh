#!/usr/bin/env bash
set -euo pipefail
umask 077
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOMAXPROCS=2
here=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "$1" && pwd)
mkdir "$2"
out=$(cd "$2" && pwd)
base=b7e080f0e00a842ed3f044d5045fb80a47498fb8
test "$(go env GOVERSION)" = go1.26.4
test "$(git -C "$repo" rev-parse "$base^{tree}")" = bacfb164c2b359230796e18a3aff9630d65ecaa2
(cd "$here"; sha256sum -c SHA256SUMS)
mkdir "$out/work"
git -C "$repo" archive "$base" | tar -xf - -C "$out/work"
cp "$here/witness_test.go.in" "$out/work/compiler/interop0_witness_test.go"
(cd "$out/work"; INTEROP_ROWS="$out/rows.jsonl" go test -p 2 -pgo=off ./compiler -run '^TestInterop0$' -count=1 -v)
go build -p 2 -buildvcs=false -o "$out/target" "$here/target.go"
python3 "$here/check.py" "$out/rows.jsonl" "$out/target" | tee "$out/check.log"
cmp "$out/check.log" "$here/evidence/check.log"
if test -f "$here/evidence/rows.jsonl.gz"; then gzip -dc "$here/evidence/rows.jsonl.gz" | cmp - "$out/rows.jsonl"; fi
echo INTEROP0_REPRODUCTION_PASS
