#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=1
unset GOFLAGS
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$here" rev-parse --show-toplevel)"
ref=03d519d70cce3077ae5d13262d5dd2de57c69fe1
expected_tree=5c83bd1c73f34b241ba87ad7079474fca55ca24d
test "$(git -C "$repo" rev-parse "${ref}^{tree}")" = "$expected_tree"
test "$(go env GOVERSION)" = go1.26.4
test "$(go env GOHOSTOS)/$(go env GOHOSTARCH)" = linux/amd64
test "$(go env GOOS)/$(go env GOARCH)" = linux/amd64
work="$(mktemp -d)"
printf 'RESULTS: %s\n' "$work"
for lane in counts timing; do
    git clone -q --no-checkout --no-hardlinks "$repo" "$work/$lane"
    git -C "$work/$lane" checkout -q --detach "$ref"
    test "$(git -C "$work/$lane" rev-parse 'HEAD^{tree}')" = "$expected_tree"
    python3 -B -O "$here/prepare.py" "$work/$lane" "$lane"
    (
        cd "$work/$lane"
        gofmt -w compiler/holdout_probe_test.go compiler/delayed_syntax_probe_test.go compiler/canonical_bridge.go
        go test -c -buildvcs=false -o "$work/$lane.bin" ./compiler
    )
done
cd "$work"
{ go version; uname -m; python3 --version; } > environment.txt
export SIC_CAPACITY_PROFILE_ROOT="$work/timing"
./timing.bin -test.run '^TestDot(DelayedSyntax|Holdout)' -test.v > parity.txt
SIC_CAPACITY_PROFILE_ROOT="$work/counts" ./counts.bin -test.run '^TestDotHoldoutCacheStats$' -test.v > counts.txt
python3 -B -O "$here/run_paired.py" ./timing.bin "$work/timing" | tee summary.txt
test -s work-cache-raw.csv
python3 -B -O "$here/summarize.py" work-cache-raw.csv | tee paired-intervals.txt
