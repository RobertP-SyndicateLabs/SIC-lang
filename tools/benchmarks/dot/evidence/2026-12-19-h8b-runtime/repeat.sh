#!/usr/bin/env bash
# Reproduce full Linux H.8b qualification without rewriting a branch.
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$here" rev-parse --show-toplevel)"
work="$(mktemp -d "${TMPDIR:-/tmp}/sic-h8b.XXXXXX")"
printf 'Evidence directory: %s\n' "$work"
gate=391e294fb69601335d55c3451f3d49e74247a17c
candidate=3b9f461fb686b4bba3503cda0613a3c9285e70c9
test "$(git -C "$repo" rev-parse "${gate}^{tree}")" = 650ba5d48eb86e1d8ee86ca8fac9fbdd9213eae3
test "$(git -C "$repo" rev-parse "${candidate}^{tree}")" = dd64cc70fc7cc3076283b76d47a51b1db859154c
git -C "$repo" diff --quiet e3e08e875ad92246891f3215a23a29c47841a495 "$candidate" -- canonical compiler cli go.mod
for lane in h dot; do
    ref=$gate
    if [[ "$lane" == dot ]]; then ref=$candidate; fi
    mkdir "$work/$lane"
    git -C "$repo" archive "$ref" | tar -x -C "$work/$lane"
    (cd "$work/$lane" && go build -buildvcs=false -o "$work/sic-$lane" ./cli)
done
bench=()
if [[ -n "${SIC_H8B_CPU:-}" ]]; then bench=(taskset -c "$SIC_H8B_CPU"); fi
(
    cd "$work"
    GOMAXPROCS=1 "${bench[@]}" python3 -O "$here/compare_runtime.py" \
        --gate-h ./sic-h --candidate ./sic-dot "$@"
) | tee "$work/timings.txt"
for lane in h dot; do
    (
        cd "$work/$lane"
        echo 'go test -count=1 ./...'; go test -count=1 ./...
        echo 'go vet ./...'; go vet ./...
        echo 'go test -race -count=1 ./...'; go test -race -count=1 ./...
        echo 'H71 paired CLI'; python3 -O tools/h71_differential.py "$work/sic-$lane"
        echo 'H7 native shutdown'; python3 -O tools/h7_signal.py "$work/sic-$lane"
        printf 'QUALIFIED %s\n' "$lane"
    ) 2>&1 | tee "$work/qualification-$lane.txt"
done
printf 'Evidence directory: %s\n' "$work"
