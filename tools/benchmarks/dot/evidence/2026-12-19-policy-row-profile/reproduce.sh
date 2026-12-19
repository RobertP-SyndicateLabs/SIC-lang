#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=1
unset GOFLAGS
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$here" rev-parse --show-toplevel)"
ref=d561ef7ac3e5a31750c1df5841ce7f0522c8ae3e
tree=9c66b47e7b85be75d896bb4afc7fd470d80ba5bb
test "$(git -C "$repo" rev-parse "${ref}^{tree}")" = "$tree"
test "$(go env GOVERSION)" = go1.26.4
test "$(go env GOHOSTOS)/$(go env GOHOSTARCH)" = linux/amd64
test "$(go env GOOS)/$(go env GOARCH)" = linux/amd64
work="$(mktemp -d)"
printf 'RESULTS: %s\n' "$work"
git clone -q --no-checkout --no-hardlinks "$repo" "$work/source"
git -C "$work/source" checkout -q --detach "$ref"
test "$(git -C "$work/source" rev-parse 'HEAD^{tree}')" = "$tree"
python3 -B -O "$here/fixtures.py" "$work/fixtures.json"
cp "$here/row_profile_test.go.txt" "$work/source/compiler/dot_row_profile_test.go"
cp "$work/source/tools/benchmarks/dot/evidence/2026-12-19-capacity-profile/dot_capacity_profile_test.go.txt" "$work/source/compiler/dot_capacity_profile_test.go"
(
  cd "$work/source"
  gofmt -w compiler/dot_row_profile_test.go
  go test -c -buildvcs=false -o "$work/probe" ./compiler
)
cd "$work"
export SIC_ROW_PROFILE_FIXTURES="$work/fixtures.json"
./probe -test.run '^TestDotRowProfileParity$' -test.v | tee parity.txt
python3 -B -O "$here/run.py" ./probe | tee timing.txt
for row in 0 512; do
  SIC_ROW_PROFILE_LIMIT=$row SIC_ROW_PROFILE_PHASE=prepared       ./probe -test.run=^$ -test.bench=^BenchmarkDotRowProfile$ -test.benchtime=3s       -test.cpuprofile="cpu-$row.pprof" -test.memprofile="mem-$row.pprof" > "profile-$row.txt"
  for kind in cpu cpu-cumulative alloc alloc-cumulative; do
    flags=(); input="cpu-$row.pprof"
    [[ $kind != *cumulative ]] || flags+=(-cum)
    [[ $kind != alloc* ]] || { flags+=(-alloc_space); input="mem-$row.pprof"; }
    go tool pprof -top -nodecount=18 "${flags[@]}" ./probe "$input" > "top-$kind-$row.txt"
  done
done
