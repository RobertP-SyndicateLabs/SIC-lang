#!/usr/bin/env bash
set -euo pipefail
umask 077
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOMAXPROCS=2
here=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "$1" && pwd)
mkdir "$2"
out=$(cd "$2" && pwd)
BASE=b7e080f0e00a842ed3f044d5045fb80a47498fb8
BASE_TREE=bacfb164c2b359230796e18a3aff9630d65ecaa2
RESEARCH=f287e0be16c9abe8cfc96cf9cf46a7c2f25a16ae
TREE=$(cat "$here/candidate-tree.txt")
test "$(go env GOVERSION)" = go1.26.4
test "$(git -C "$repo" rev-parse "$BASE^{tree}")" = "$BASE_TREE"
(cd "$here"; sha256sum -c SHA256SUMS)
mkdir "$out/work"
git -C "$repo" archive "$BASE" | tar -xf - -C "$out/work"
git -C "$out/work" init -q
git -C "$out/work" add --force --all
test "$(git -C "$out/work" write-tree)" = "$BASE_TREE"
git -C "$out/work" apply --index "$here/APP2.patch"
test "$(git -C "$out/work" write-tree)" = "$TREE"
git -C "$out/work" diff --check
git -C "$repo" show "$RESEARCH:tools/research/cov3a/evidence/cov3a-prefix.jsonl.gz" > "$out/prefix.jsonl.gz"
gzip -dc "$out/prefix.jsonl.gz" > "$out/prefix.jsonl"
printf '%s  %s\n' 2ab1a9eb518a6da1706f53ee38b5a8840600629347adb94020aa631beeb13af8 "$out/prefix.jsonl" | sha256sum -c
cd "$out/work"
go build -p 2 -pgo=off -buildvcs=false -o "$out/sic" ./cli
go test -p 2 ./... | tee "$out/full.log"
go vet -p 2 ./...
go test -p 2 ./compiler -run '^TestStream' -v | tee "$out/focused.log"
if test "$(go env GOHOSTOS)" = linux; then
 go test -race -p 2 ./compiler -run '^TestStream' | tee "$out/race.log"
else
 echo NON_LINUX_RACE_NOT_RUN
fi
python3 "$here/qualify.py" "$out/sic" examples/evidence_audit_stream.sic examples/stream_sum.sic "$out/prefix.jsonl" | tee "$out/cli.jsonl"
cmp "$out/cli.jsonl" "$here/evidence/cli.jsonl"
cp "$here/stats.go.in" "$out/stats.go"
go run -p 2 "$out/stats.go" examples/evidence_audit_stream.sic "$out/prefix.jsonl" | tee "$out/api.txt"
cmp "$out/api.txt" "$here/evidence/api.txt"
python3 "$here/negative.py" "$out/sic" examples/evidence_audit_stream.sic "$out/prefix.jsonl" | tee "$out/negative.txt"
cmp "$out/negative.txt" "$here/evidence/negative.txt"
echo APP2_REPRODUCTION_PASS
