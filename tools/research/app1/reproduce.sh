#!/usr/bin/env bash
set -euo pipefail
umask 077
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOMAXPROCS=2
here=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "$1" && pwd)
mkdir "$2"
out=$(cd "$2" && pwd)
main=b7e080f0e00a842ed3f044d5045fb80a47498fb8
research=f287e0be16c9abe8cfc96cf9cf46a7c2f25a16ae
test "$(go env GOVERSION)" = go1.26.4
test "$(git -C "$repo" rev-parse "$main^{tree}")" = bacfb164c2b359230796e18a3aff9630d65ecaa2
(cd "$here"; sha256sum -c SHA256SUMS)
mkdir "$out/work"
git -C "$repo" archive "$main" | tar -xf - -C "$out/work"
git -C "$repo" show "$research:tools/research/cov3a/evidence/cov3a-prefix.jsonl.gz" > "$out/prefix.jsonl.gz"
gzip -dc "$out/prefix.jsonl.gz" | sha256sum | grep -q '^2ab1a9eb518a6da1706f53ee38b5a8840600629347adb94020aa631beeb13af8 '
(cd "$out/work"; go build -p 2 -buildvcs=false -pgo=off -o "$out/sic" ./cli)
python3 "$here/qualify.py" "$out/sic" "$out/prefix.jsonl.gz" | tee "$out/qualification.jsonl"
cmp "$out/qualification.jsonl" "$here/evidence/qualification.jsonl"
echo APP1_REPRODUCTION_PASS
