#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=4
unset GOFLAGS SIC_DOT_GUARD_PLAN SIC_DOT_PRIVATE_READS SIC_DOT_EXPR_MASK
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
test "$(go env GOVERSION)" = go1.26.4
w="$(mktemp -d "${TMPDIR:-/tmp}/sic-cross.XXXXXXXX")"
echo "RESULTS: $w"
if [[ -n "${SIC_BENCH_CPU:-}" ]]; then
 taskset -pc "$SIC_BENCH_CPU" "$$"
fi
{
 uname -sm
 awk -F': ' '/model name/{print $2;exit}' /proc/cpuinfo
 taskset -pc "$$"
 go version
 python3 --version
 node --version
 gcc --version | sed -n '1p'
} | tee "$w/host.txt"
python3 -B -O "$d/build.py" "$repo" "$w"
export GOMAXPROCS=1
python3 -B -O "$d/../2026-12-19-policy-contract/run.py" "$w/candidate/contract-probe" --qualify-only | tee "$w/qualification.txt"
python3 -B -O "$d/run.py" "$w" | tee "$w/summary.txt"
