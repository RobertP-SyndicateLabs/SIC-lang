#!/usr/bin/env bash
set -euo pipefail
umask 077
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off
repo=$(cd "$1"; pwd)
out=$2
here=$(cd "$(dirname "$0")"; pwd)
test ! -e "$out"
test "$(go env GOVERSION)" = go1.26.4
test "$(go env GOHOSTOS)/$(go env GOHOSTARCH)" = linux/amd64
base=a8fd37749dd1f7df0f99e358e2850cccac679116
tree=90cb3393cb15289052637a03b17c47db6ff28e4f
test "$(git -C "$repo" rev-parse "$base^{tree}")" = "$tree"
(cd "$here"; sha256sum -c SHA256SUMS)
mkdir -p "$out/base" "$out/work" "$out/mutants"
out=$(cd "$out"; pwd)
git -C "$repo" archive "$base" | tar -x -C "$out/base"
cp -a "$out/base/." "$out/work/"
cp "$here/fresh5_candidate_test.go.in" "$out/work/compiler/fresh5_candidate_test.go"
cmp "$here/fresh5_candidate_test.go.in" "$out/work/compiler/fresh5_candidate_test.go"
cd "$out/work"
go test -count=1 -v -run '^TestFRESH5' ./compiler | tee "$out/focused.log"
python3 "$here/oracle.py" "$out/focused.log"
go test -count=1 ./... | tee "$out/full.log"
go vet ./... | tee "$out/vet.log"
go build -buildvcs=false -pgo=off -o "$out/sic" ./cli
go test -p 1 -race -count=1 ./... | tee "$out/race.log"
go test -race -count=1 -v -run '^TestFRESH5' ./compiler | tee "$out/focused-race.log"
python3 "$here/oracle.py" "$out/focused-race.log"
python3 "$here/mutations.py" "$out/base" "$out/work/compiler/fresh5_candidate_test.go" "$out/mutants" | tee "$out/negative-summary.log"
cmp "$here/fresh5_candidate_test.go.in" "$out/work/compiler/fresh5_candidate_test.go"
echo FRESH5_REPRODUCTION_PASS
