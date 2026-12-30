#!/usr/bin/env bash
set -euo pipefail
umask 077
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off
repo=$(cd "$1"; pwd); out=$2; here=$(cd "$(dirname "$0")"; pwd)
test ! -e "$out"
test "$(go env GOVERSION)" = go1.26.4
test "$(go env GOHOSTOS)/$(go env GOHOSTARCH)" = linux/amd64
base=540cd017fc7090c27f6e1944537b5027230982f7
tree=706d4c36c212d0002a614fd42e2e71036c7d95f9
test "$(git -C "$repo" rev-parse "$base^{tree}")" = "$tree"
(cd "$here"; sha256sum -c SHA256SUMS)
mkdir -p "$out/base" "$out/work"
out=$(cd "$out"; pwd)
git -C "$repo" archive "$base" | tar -x -C "$out/base"
cp -a "$out/base/." "$out/work/"
cp "$here/fresh6_candidate_test.go.in" "$out/work/compiler/fresh6_candidate_test.go"
cd "$out/work"
go test -count=1 -v -run '^TestFRESH6' ./compiler | tee "$out/focused.log"
python3 "$here/oracle.py" "$out/focused.log"
go test -count=1 ./... | tee "$out/full.log"
go vet ./...
go build -buildvcs=false -pgo=off -o "$out/sic" ./cli
go test -p 1 -race -count=1 ./... | tee "$out/race.log"
go test -race -count=1 -v -run '^TestFRESH6' ./compiler | tee "$out/focused-race.log"
python3 "$here/oracle.py" "$out/focused-race.log"
python3 "$here/mutations.py" "$out/base" "$out/work/compiler/fresh6_candidate_test.go" "$out/mutants" | tee "$out/negative-summary.log"
mkdir -p "$out/supplemental"
cp "$here/supplemental/fresh6_supplemental_test.go.in" "$out/supplemental/"
python3 "$here/supplemental/run.py" "$out/base" "$out/work/compiler/fresh6_candidate_test.go" "$out/supplemental" | tee "$out/supplemental/summary.log"
cmp "$here/fresh6_candidate_test.go.in" "$out/work/compiler/fresh6_candidate_test.go"
echo FRESH6_REPRODUCTION_COMPLETE
