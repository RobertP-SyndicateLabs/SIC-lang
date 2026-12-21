#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=1
unset GODEBUG GOFLAGS
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
rev=e406774c181df445fed404912ebd3a7234ce2173
tree=81147565db337ba733c5fa1e9f771db7286f839c
test "$(git -C "$repo" rev-parse "$rev^{tree}")" = "$tree"
test "$(go env GOVERSION)" = go1.26.4
test "$(go env GOHOSTOS)/$(go env GOHOSTARCH)" = linux/amd64
test "$(go env GOOS)/$(go env GOARCH)" = linux/amd64
test "$#" -eq 6
w="$(mktemp -d)"
echo "RESULTS: $w"
mkdir "$w/base-source" "$w/control-source"
for path in "$w/base-source" "$w/control-source"; do
    git -C "$repo" archive "$rev" | tar -x -C "$path"
done
python3 -B -O "$d/probe-edit.py" "$w/control-source"
(
    cd "$w/base-source"
    go build -pgo=off -buildvcs=false -o "$w/baseline" ./cli
    go list -buildvcs=false -deps ./cli > "$w/baseline.deps"
    python3 -B -O tools/benchmarks/dot/evidence/2026-12-19-policy-row-profile/fixtures.py "$w/fixtures.json"
)
(
    cd "$w/control-source"
    go build -pgo=off -buildvcs=false -o "$w/nohttp" ./cli
    go list -buildvcs=false -deps ./cli > "$w/control.deps"
)
for dep in net/http crypto/tls; do
    grep -qx "$dep" "$w/baseline.deps"
    if grep -qx "$dep" "$w/control.deps"; then
        echo "Startup control still links $dep" >&2
        exit 1
    fi
done
grep -qx net "$w/control.deps"
bash "$d/qualify.sh" "$w/base-source" "$w" | tee "$w/qualify.txt"
{
    python3 -B -O "$d/run.py" "$w" "$w/base-source" primary "${@:1:3}"
    python3 -B -O "$d/run.py" "$w" "$w/base-source" repeat "${@:4:3}"
    wc -c "$w/"{baseline,nohttp}
    wc -l "$w/"{baseline,control}.deps
} | tee "$w/timing.txt"
