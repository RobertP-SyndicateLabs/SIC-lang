#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=1
unset GODEBUG GOFLAGS
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
revision=c4b7d44e71cf5af3446958f47d685b6f1e4b1fe5
tree=2a4018dc51ee563a8d6e04674d2be13be137eb91
test "$(git -C "$repo" rev-parse "$revision^{tree}")" = "$tree"
test "$(go env GOVERSION)" = go1.26.4
test "$(go env GOHOSTOS)/$(go env GOHOSTARCH)" = linux/amd64
test "$(go env GOOS)/$(go env GOARCH)" = linux/amd64
test "$#" -eq 3
w="$(mktemp -d)"
echo "RESULTS: $w"
mkdir "$w/base" "$w/instrumented"
git -C "$repo" archive "$revision" | tar -x -C "$w/base"
git -C "$repo" archive "$revision" | tar -x -C "$w/instrumented"
probe() { go build -pgo=off -buildvcs=false "$@"; }
cd "$w/base"
python3 -B -O tools/benchmarks/dot/evidence/2026-12-19-policy-row-profile/fixtures.py "$w/fixtures.json"
probe -o "$w/baseline" ./cli
probe -ldflags='-s -w' -o "$w/stripped" ./cli
for control in empty-go http-go; do
    cp "$d/$control.go.txt" "$w/$control.go"
    probe -o "$w/$control" "$w/$control.go"
done
(cd "$w/instrumented"; python3 -B -O "$d/probe-edit.py"; probe -o "$w/probe" ./cli)
python3 -B -O "$d/run.py" "$w" "$w/base" "$@" | tee "$w/summary.txt"
{
    python3 -B -O tools/h71_differential.py "$w/stripped"
    python3 -B -O tools/h7_signal.py "$w/stripped"
    python3 -B -O tools/benchmarks/dot/evidence/2026-12-19-h8b-runtime/compare_runtime.py \
        --gate-h "$w/baseline" --candidate "$w/stripped" --qualify-only
} | tee "$w/qualification.txt"
wc -c "$w/"{empty-go,http-go,baseline,stripped}
