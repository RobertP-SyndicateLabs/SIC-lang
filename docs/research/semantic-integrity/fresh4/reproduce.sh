#!/usr/bin/env bash
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "$1" && pwd)
out=$(realpath -m "$2")
test ! -e "$out"
pin=a8fd37749dd1f7df0f99e358e2850cccac679116
tree=90cb3393cb15289052637a03b17c47db6ff28e4f
test "$(git -C "$repo" rev-parse "$pin^{tree}")" = "$tree"
test "$(go env GOVERSION)" = go1.26.4
(cd "$here"; sha256sum -c SHA256SUMS)
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOFLAGS=-p=2
mkdir -p "$out/work" "$out/mutants-work"
git -C "$repo" archive "$pin" | tar -x -C "$out/work"
git -C "$repo" archive "$pin" | tar -x -C "$out/mutants-work"
cp "$here/fresh4_candidate_test.go.in" "$out/work/compiler/fresh4_candidate_test.go"
sha256sum "$here/fresh4_candidate_test.go.in"
(cd "$out/work"
  test -z "$(gofmt -l compiler/fresh4_candidate_test.go)"
  go test -p 2 -count=1 -v -run '^TestFresh4' ./compiler | tee "$out/focused.log"
  go test -p 2 -count=1 ./... | tee "$out/full.log"
  go vet ./... | tee "$out/vet.log"
  go build -buildvcs=false -pgo=off -o "$out/sic" ./cli
  if [ "$(go env GOHOSTOS)" = linux ]; then
    go test -race -p 2 -count=1 ./... | tee "$out/race.log"
  else
    echo NON_LINUX_RACE_NOT_RUN
  fi
)
python3 "$here/oracle.py" "$out/focused.log" | tee "$out/oracle.log"
python3 "$here/mutations.py" "$here/fresh4_candidate_test.go.in" "$out/mutants-work" "$out/mutants" | tee "$out/negative-summary.log"
cmp "$here/fresh4_candidate_test.go.in" "$out/work/compiler/fresh4_candidate_test.go"
cmp "$here/fresh4_candidate_test.go.in" "$out/mutants-work/compiler/fresh4_candidate_test.go"
echo FRESH4_REPRODUCTION_PASS
