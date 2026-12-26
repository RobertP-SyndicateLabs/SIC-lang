#!/usr/bin/env bash
# Usage: bash reproduce.sh /full/clone /new/output
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(cd "$1" && pwd)"
mkdir -p "$2"; out="$(cd "$2" && pwd)"
test -z "$(ls -A "$out")"
base=e8c118f2e8ffba2c1f664214bd94b00d08883cb2
research=a63ac087b7b9556c8e3db5eac81ee346abd33765
test "$(git -C "$repo" rev-parse "$base^{tree}")" = f78f1296a194f6fb205e61b4d47adcc7d8680825
test "$(git -C "$repo" rev-parse "$research^{tree}")" = 9c4bd56e5ac8ba5c73a487efa4ab373a033cf565
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=4
unset GOFLAGS SIC_DOT_GUARD_PLAN SIC_DOT_PRIVATE_READS SIC_DOT_EXPR_MASK SIC_DOT_COMPOUND SIC_DOT_WRITE_MODE
test "$(go env GOVERSION)" = go1.26.4
mkdir "$out/overlay" "$out/results"
git -C "$repo" archive "$base" | tar -x -C "$out/overlay"
cd "$out/overlay"
cp "$here/slots.go.txt" compiler/r4c_slots_test.go
cp "$here/qualification.go.txt" compiler/r4c_qualification_test.go
gofmt -w compiler/r4c_slots_test.go compiler/r4c_qualification_test.go
cmp compiler/r4c_slots_test.go "$here/slots.go.txt"
cmp compiler/r4c_qualification_test.go "$here/qualification.go.txt"
{ date -u; uname -a; go version; echo "PGO off; representation only, no timings"; } > "$out/results/host.txt"
go test -pgo=off -count=1 ./compiler -run '^TestR4C0' -v | tee "$out/results/qualification.txt"
go test -pgo=off -count=1 ./... | tee "$out/results/suite.txt"
go vet ./... | tee "$out/results/vet.txt"
echo "go vet ./...: PASS (exit 0; no diagnostics)" >> "$out/results/vet.txt"
go test -pgo=off -race -count=1 ./compiler -run '^TestR4C0' -v | tee "$out/results/race.txt"
echo R4C0_REPRODUCED
