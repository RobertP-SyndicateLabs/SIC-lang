#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off
unset GOFLAGS
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
rev="${1:?expected full commit}"
tree="${2:?expected tree hash}"
mode="${3:-fold}"
test "$(git -C "$repo" rev-parse HEAD)" = "$rev"
test "$(git -C "$repo" rev-parse 'HEAD^{tree}')" = "$tree"
test -z "$(git -C "$repo" status --porcelain --untracked-files=all)"
host="$(go env GOHOSTOS)/$(go env GOHOSTARCH)"
target="$(go env GOOS)/$(go env GOARCH)"
test "$host" = "$target"
case "$mode:$host" in
 fold:android/arm64) test "$(uname -m)" = aarch64 ;;
 linux:linux/amd64) ;;
 *) echo "Unexpected mode/host: $mode $host" >&2; exit 2 ;;
esac
test "$(go env GOVERSION)" = go1.26.4
if [[ "$mode" == fold ]]; then
    cores=( "$(python3 -c 'import os; print(sorted(os.sched_getaffinity(0))[-1])')" )
    cores+=("${cores[0]}" "${cores[0]}")
else
    cores=("${4:-1}" "${5:-3}" "${6:-7}")
fi
for cpu in "${cores[@]}"; do taskset -c "$cpu" true; done
w="$(mktemp -d "${TMPDIR:-$HOME}/sic-pgo-native.XXXXXXXX")"
report="$w/report.log"
echo "REPORT: $report"
export SIC_CAPACITY_PROFILE_ROOT="$repo" SIC_ROW_PROFILE_FIXTURES="$w/fixtures.json"
{
    date -u
    go version
    python3 --version
    printf 'MODE: %s HOST: %s TARGET: %s CGO: %s\n' "$mode" "$host" "$target" "$(go env CGO_ENABLED)"
    printf 'REVISION: %s\nTREE: %s\nCPUS: %s\n' "$rev" "$tree" "${cores[*]}"
    bash "$d/build.sh" "$w" "${cores[0]}"
    bash "$d/qualify.sh" "$w"
    python3 -B -O "$d/run.py" "$w" "${cores[@]}"
    python3 -B -O "$d/summarize.py" "$w"
    test -z "$(git -C "$repo" status --porcelain --untracked-files=all)"
    echo "DOT_PGO_REPLICATION_PASS $mode $rev"
    echo "RAW: $w/session-{1,2,3}.csv"
    echo "REPORT: $report"
} 2>&1 | tee "$report"
