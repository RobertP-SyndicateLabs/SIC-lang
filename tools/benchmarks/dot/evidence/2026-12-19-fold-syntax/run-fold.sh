#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off
unset GOFLAGS
ref=ba99d630ebacd4cf1457d02bc7451bf6f1d7da56
tree=6c5244b19bb16b2c674bd2356681b7092a48416f
rehearse=false
if [[ "${1:-}" == --rehearse-linux ]]; then rehearse=true; shift; fi
(( $# == 0 )) || { echo 'Unknown argument.' >&2; exit 2; }
for tool in git go gofmt python3 tee mktemp; do
    command -v "$tool" >/dev/null || { printf 'Missing command: %s\n' "$tool" >&2; exit 2; }
done
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$here" rev-parse --show-toplevel)"
test "$(git -C "$repo" rev-parse "${ref}^{tree}")" = "$tree"
test "$(go env GOVERSION)" = go1.26.4 || { echo 'Go 1.26.4 required; no tools changed.' >&2; exit 2; }
host="$(go env GOHOSTOS)/$(go env GOHOSTARCH)"
target="$(go env GOOS)/$(go env GOARCH)"
if "$rehearse"; then
    [[ "$host" == linux/* && "$target" == "$host" ]] ||
        { echo 'Rehearsal requires native Linux.' >&2; exit 2; }
else
    [[ "$host" == android/arm64 && "$target" == "$host" && "$(uname -m)" == aarch64 ]] ||
        { printf 'Native Android ARM64 required, found host=%s target=%s.\n' "$host" "$target" >&2; exit 2; }
fi
test -z "$(git -C "$repo" status --porcelain --untracked-files=no -- tools/benchmarks/dot/evidence)"
work="$(mktemp -d "${SIC_FOLD_REPORT_ROOT:-$HOME}/sic-fold-syntax.XXXXXX")"
printf 'REPORT: %s/report.log\n' "$work"
run() {
    date -u
    go version
    python3 --version
    printf 'Host: %s Target: %s Machine: %s\n' "$host" "$target" "$(uname -m)"
    if "$rehearse"; then echo 'LINUX REHEARSAL ONLY'; fi
    printf 'Source: %s %s\n' "$ref" "$tree"
    git -C "$repo" clone -q --no-checkout --no-hardlinks "$repo" "$work/source"
    git -C "$work/source" checkout -q --detach "$ref"
    test "$(git -C "$work/source" rev-parse 'HEAD^{tree}')" = "$tree"
    # Take the prototype, fixtures and harness from that verified checkout.
    local tools="$work/source/tools/benchmarks/dot/evidence/2026-12-19-delayed-syntax"
    python3 -B -O "$tools/prepare_delayed.py" "$work/source"
    (
        cd "$work/source"
        gofmt -w compiler/canonical_bridge.go compiler/delayed_syntax_probe_test.go
        go test -c -buildvcs=false -o "$work/probe" ./compiler
    )
    (
        cd "$work"
        export SIC_CAPACITY_PROFILE_ROOT="$work/source" GOMAXPROCS=1
        ./probe -test.run '^TestDotDelayedSyntax' -test.v
        echo '== Paired benchmark: 4 cache modes, 6 workloads, 11 blocks =='
        python3 -B -O "$tools/run_delayed.py" ./probe "$work/source"
    )
    test -s "$work/delayed-raw.csv"
    if "$rehearse"; then
        echo 'DOT_SYNTAX_LINUX_REHEARSAL_PASS'
    else
        echo 'DOT_SYNTAX_ANDROID_ARM64_PASS'
    fi
    printf 'REPORT: %s/report.log\nRAW: %s/delayed-raw.csv\n' "$work" "$work"
}
run 2>&1 | tee "$work/report.log"
